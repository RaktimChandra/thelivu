package server

// Integration test for migration 0019: error reports from phones and browsers
// arrive without sign-in, are scrubbed and counted, are capped per day, and only
// the owner can read them.
//
//   THELIVU_TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/postgres go test ./internal/server -run IntegrationClientErrors -v

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/config"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
)

func TestIntegrationClientErrors(t *testing.T) {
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
		PortalURL: "https://portal.thelivu.test", MissedDays: 0}
	ts := httptest.NewServer(New(cfg, &db.DB{Pool: pool}, slog.New(slog.NewTextHandler(io.Discard, nil))).Handler())
	defer ts.Close()
	raw := func(method, path, token string, body any) (int, []byte) {
		var rd io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, ts.URL+path, rd)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		must(t, err)
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, b
	}
	call := func(method, path, token string, body any) (int, map[string]any) {
		code, b := raw(method, path, token, body)
		out := map[string]any{}
		_ = json.Unmarshal(b, &out)
		return code, out
	}
	tokenOf := func(email string) string {
		code, out := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": email, "password": "correct horse battery"})
		if code != 200 {
			t.Fatalf("login %s: %d", email, code)
		}
		return out["access_token"].(string)
	}
	admA, root := tokenOf("a@srm.test"), tokenOf("root@thelivu.test")
	_, _ = clinicB, strings.Contains
	report := func(header, value string, body any) int {
		b, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", ts.URL+"/v1/client-errors", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		if header != "" {
			req.Header.Set(header, value)
		}
		res, err := http.DefaultClient.Do(req)
		must(t, err)
		res.Body.Close()
		return res.StatusCode
	}
	one := func(msg, place string, n int) map[string]any {
		return map[string]any{"message": msg, "place": place, "count": n}
	}

	t.Run("reports need no sign-in and are scrubbed and counted", func(t *testing.T) {
		body := map[string]any{"source": "app", "platform": "Android 14", "errors": []any{
			one("Invalid call in d5 for SRM-0412-K7 at /storage/emulated/0/x mail a.b@c.org", "res://games/d5/game.gd:120", 2)}}
		if code := report("X-Thelivu-App", "0.3.5", body); code != 204 {
			t.Fatal(code)
		}
		if code := report("X-Thelivu-App", "0.3.5", body); code != 204 {
			t.Fatal(code)
		}
		if code := report("X-Thelivu-Portal", "0.4.4", map[string]any{"source": "portal", "platform": "Chrome 120",
			"errors": []any{one("TypeError: x is undefined", "/patients", 1)}}); code != 204 {
			t.Fatal(code)
		}
		var rows, total int
		var msg, ver string
		must(t, owner.QueryRow(ctx, `select count(*), sum(count) from client_errors where source = 'app'`).Scan(&rows, &total))
		must(t, owner.QueryRow(ctx, `select message, app_version from client_errors where source = 'app'`).Scan(&msg, &ver))
		if rows != 1 || total != 4 || ver != "0.3.5" {
			t.Fatal("identical errors are counted in one row", rows, total, ver)
		}
		for _, leak := range []string{"SRM-0412-K7", "emulated", "a.b@c.org"} {
			if strings.Contains(msg, leak) {
				t.Fatal("not scrubbed:", msg)
			}
		}
	})

	t.Run("bad reports are refused", func(t *testing.T) {
		if code := report("", "", map[string]any{"source": "server", "errors": []any{one("x", "", 1)}}); code != 422 {
			t.Fatal(code)
		}
		if code := report("", "", map[string]any{"source": "app", "errors": []any{}}); code != 422 {
			t.Fatal(code)
		}
		many := make([]any, 51)
		for i := range many {
			many[i] = one("x", "", 1)
		}
		if code := report("", "", map[string]any{"source": "app", "errors": many}); code != 422 {
			t.Fatal(code)
		}
		if code := report("X-Thelivu-Portal", "<script>", map[string]any{"source": "portal", "errors": []any{one("odd version", "", 1)}}); code != 204 {
			t.Fatal(code)
		}
		var ver string
		must(t, owner.QueryRow(ctx, `select app_version from client_errors where message = 'odd version'`).Scan(&ver))
		if ver != "" {
			t.Fatal("a version that is not a version is not stored:", ver)
		}
	})

	t.Run("a flood cannot fill the database", func(t *testing.T) {
		must(t, noErr(owner.Exec(ctx, `insert into client_errors (source, message) select 'app', 'filler ' || g from generate_series(1, 2000) g`)))
		if code := report("", "", map[string]any{"source": "app", "errors": []any{one("brand new error", "", 1)}}); code != 204 {
			t.Fatal(code)
		}
		var n int
		must(t, owner.QueryRow(ctx, `select count(*) from client_errors where message = 'brand new error'`).Scan(&n))
		if n != 0 {
			t.Fatal("new errors stop at 2,000 a day")
		}
		if code := report("", "", map[string]any{"source": "app", "errors": []any{one("filler 7", "", 5000)}}); code != 204 {
			t.Fatal(code)
		}
		must(t, owner.QueryRow(ctx, `select count from client_errors where message = 'filler 7'`).Scan(&n))
		if n != 1001 {
			t.Fatal("known errors still count, at most 1,000 per report", n)
		}
		must(t, noErr(owner.Exec(ctx, `delete from client_errors where message like 'filler %'`)))
	})

	t.Run("only the owner can read them", func(t *testing.T) {
		code, out := call("GET", "/v1/platform/client-errors?days=7", root, nil)
		if code != 200 || len(out["errors"].([]any)) != 3 {
			t.Fatal(code, out)
		}
		first := out["errors"].([]any)[0].(map[string]any)
		if first["source"] == nil || first["count"] == nil || first["last_at"] == nil {
			t.Fatal(first)
		}
		if code, _ := call("GET", "/v1/platform/client-errors", admA, nil); code != 403 {
			t.Fatal("clinic admins cannot", code)
		}
		var err error
		_, err = pool.Exec(ctx, `select * from client_errors`)
		if err == nil {
			t.Fatal("the app role cannot read the table directly")
		}
		var n int64
		must(t, pool.QueryRow(ctx, `select count(*) from client_errors_list(7)`).Scan(&n))
		if n != 0 {
			t.Fatal("the list function returns nothing without the owner's role", n)
		}
	})
}
