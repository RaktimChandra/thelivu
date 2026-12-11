package server

// Integration test for migration 0023: the sign-in budget per address holds across
// two API instances that share the database.
//
//   THELIVU_TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/postgres go test ./internal/server -run IntegrationSharedRateLimit -v

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/config"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
)

func TestIntegrationSharedRateLimit(t *testing.T) {
	ownerURL := os.Getenv("THELIVU_TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("THELIVU_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	owner, err := pgx.Connect(ctx, ownerURL)
	must(t, err)
	defer owner.Close(ctx)
	resetSchema(t, ctx, owner)
	pw, _ := auth.HashSecret("correct horse battery")
	var clinicA, clinicB string
	must(t, owner.QueryRow(ctx, `insert into clinics (name, city) values ('SRM MCH&RC', 'Chennai') returning id`).Scan(&clinicA))
	must(t, owner.QueryRow(ctx, `insert into clinics (name, city) values ('Other Clinic', 'Bengaluru') returning id`).Scan(&clinicB))
	for _, s := range [][3]any{{clinicA, "a@srm.test", "clinic_admin"}, {clinicA, "doc@srm.test", "clinician"}, {clinicB, "b@other.test", "clinic_admin"},
		{nil, "root@thelivu.test", "platform_admin"}} {
		must(t, noErr(owner.Exec(ctx, `insert into staff (clinic_id, email, name, role, password_hash) values ($1,$2,'Dr. Test Person',$3,$4)`, s[0], s[1], s[2], pw)))
	}
	u, _ := url.Parse(ownerURL)
	u.User = url.UserPassword("thelivu_app", "app-test-pw")
	pool, err := pgxpool.New(ctx, u.String())
	must(t, err)
	defer pool.Close()
	cfg := config.Config{TokenSecret: []byte("integration-secret-integration-secret"), TokenTTL: time.Hour, PatientTTL: time.Hour,
		PortalURL: "https://portal.thelivu.test", MissedDays: 0, AuthPerMin: 10}
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	a := httptest.NewServer(New(cfg, &db.DB{Pool: pool}, quiet).Handler())
	defer a.Close()
	b := httptest.NewServer(New(cfg, &db.DB{Pool: pool}, quiet).Handler())
	defer b.Close()
	_, _, _ = clinicA, clinicB, pw
	try := func(base string) int {
		body, _ := json.Marshal(map[string]string{"email": "nobody@srm.test", "password": "wrong password here"})
		res, err := http.Post(base+"/v1/auth/staff/login", "application/json", bytes.NewReader(body))
		must(t, err)
		res.Body.Close()
		return res.StatusCode
	}
	// Six tries on each instance: each instance alone allows ten, together they must not.
	var codes []int
	for i := 0; i < 6; i++ {
		codes = append(codes, try(a.URL), try(b.URL))
	}
	limited := 0
	for _, c := range codes {
		if c == 429 {
			limited++
		}
	}
	if limited < 2 || codes[0] != 401 {
		t.Fatal("the budget is shared by both instances", codes)
	}
	var hits int
	must(t, owner.QueryRow(ctx, `select coalesce(sum(hits), 0) from rate_windows where key like 'auth:%'`).Scan(&hits))
	if hits < 11 {
		t.Fatal("counted in the database", hits)
	}
	if _, err := pool.Exec(ctx, `select * from rate_windows`); err == nil {
		t.Fatal("the app role cannot read the counters directly")
	}

	t.Run("a burst of failed sign-ins from one address is a security event (G-108)", func(t *testing.T) {
		// The memory and shared limits answer 429 long before 30 tries; the counter
		// still sees every failed check. Count failures straight in the database, as
		// a farm of addresses behind one NAT would reach the API.
		for i := 0; i < failureThreshold; i++ {
			var crossed bool
			must(t, pool.QueryRow(ctx, `select security_failure('patient_pin_failures', '203.0.113.9', $1, $2)`, fmt.Sprint("SRM-", i), failureThreshold).Scan(&crossed))
			if crossed != (i == failureThreshold-1) {
				t.Fatal("crossed only once, at the threshold", i, crossed)
			}
		}
		var crossed bool
		must(t, pool.QueryRow(ctx, `select security_failure('patient_pin_failures', '203.0.113.9', 'x', $1)`, failureThreshold).Scan(&crossed))
		if crossed {
			t.Fatal("not again the same hour")
		}
		var accounts int
		must(t, owner.QueryRow(ctx, `select accounts from security_events where ip = '203.0.113.9'`).Scan(&accounts))
		if accounts != 31 {
			t.Fatal("counts distinct accounts tried", accounts)
		}
		var n int64
		must(t, pool.QueryRow(ctx, `select count(*) from security_events_list(7)`).Scan(&n))
		if n != 0 {
			t.Fatal("only the owner reads them", n)
		}
		if _, err := pool.Exec(ctx, `select * from security_failures`); err == nil {
			t.Fatal("the app role cannot read the counters")
		}
	})
}
