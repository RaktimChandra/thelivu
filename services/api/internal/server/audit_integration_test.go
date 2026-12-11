package server

// Integration test for migration 0021: every audit entry records the caller's
// address, browser or app and request ID; repeated views within 10 minutes are
// recorded once; changes are always recorded.
//
//   THELIVU_TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/postgres go test ./internal/server -run IntegrationAuditFields -v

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

func TestIntegrationAuditFields(t *testing.T) {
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
		req.Header.Set("User-Agent", "AuditTest/1.0")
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
	admA, doc := tokenOf("a@srm.test"), tokenOf("doc@srm.test")
	_ = clinicB
	var pid string
	must(t, owner.QueryRow(ctx, `insert into patients (clinic_id, thelivu_id, display_name, pin_hash) values ($1, 'SRM-0201-AU', 'Audit Pt', 'x') returning id`, clinicA).Scan(&pid))
	count := func(action, entity string) (n int) {
		must(t, owner.QueryRow(ctx, `select count(*) from audit_log where action = $1 and entity = $2`, action, entity).Scan(&n))
		return
	}

	t.Run("repeated views within 10 minutes are recorded once", func(t *testing.T) {
		for i := 0; i < 4; i++ {
			if code, _ := raw("GET", "/v1/patients", doc, nil); code != 200 {
				t.Fatal(code)
			}
			if code, _ := raw("GET", "/v1/patients/"+pid+"/progress", doc, nil); code != 200 {
				t.Fatal(code)
			}
		}
		if n := count("list", "patients"); n != 1 {
			t.Fatal("patient list", n)
		}
		if n := count("read", "patient_progress"); n != 1 {
			t.Fatal("progress", n)
		}
		if code, _ := raw("GET", "/v1/patients", admA, nil); code != 200 || count("list", "patients") != 2 {
			t.Fatal("another person's view is its own entry", count("list", "patients"))
		}
		must(t, noErr(owner.Exec(ctx, `update audit_log set at = at - interval '11 minutes' where action = 'read'`)))
		if code, _ := raw("GET", "/v1/patients/"+pid+"/progress", doc, nil); code != 200 || count("read", "patient_progress") != 2 {
			t.Fatal("a look after 10 minutes is recorded again", count("read", "patient_progress"))
		}
	})

	t.Run("changes are recorded every time, with where they came from", func(t *testing.T) {
		before := count("missed_days:4", "clinic")
		for i := 0; i < 2; i++ {
			if code, _ := call("PUT", "/v1/clinic/settings", admA, map[string]any{"missed_days": 4}); code != 204 {
				t.Fatal(code)
			}
		}
		if n := count("missed_days:4", "clinic"); n != before+2 {
			t.Fatal("both changes recorded", n)
		}
		var ip, ua, rid *string
		must(t, owner.QueryRow(ctx, `select ip, user_agent, request_id from audit_log where action = 'missed_days:4' order by id desc limit 1`).Scan(&ip, &ua, &rid))
		if ip == nil || *ip != "127.0.0.1" || ua == nil || *ua != "AuditTest/1.0" || rid == nil || len(*rid) != 16 {
			t.Fatal("fields", ip, ua, rid)
		}
		code, out := call("GET", "/v1/audit?q="+*rid, admA, nil)
		entries, _ := out["entries"].([]any)
		if code != 200 || len(entries) != 1 || entries[0].(map[string]any)["user_agent"] != "AuditTest/1.0" {
			t.Fatal("search by request ID finds the one entry", code, out)
		}
		code, b := raw("GET", "/v1/audit?format=csv", admA, nil)
		if code != 200 || !strings.Contains(strings.SplitN(string(b), "\n", 2)[0], "From address,Browser or app,Request ID") || !strings.Contains(string(b), "AuditTest/1.0") {
			t.Fatal("CSV has the new columns", code, string(b)[:200])
		}
	})

	t.Run("roster figures count every patient, not one page (G-079)", func(t *testing.T) {
		must(t, noErr(owner.Exec(ctx, `insert into patients (clinic_id, thelivu_id, display_name, pin_hash, status, created_at)
			values ($1, 'SRM-0202-AU', 'Second', 'x', 'active', now() - interval '10 days'), ($1, 'SRM-0203-AU', 'Paused', 'x', 'paused', now())`, clinicA)))
		must(t, noErr(owner.Exec(ctx, `insert into alerts (clinic_id, patient_id, kind) values ($1, $2, 'not_well')`, clinicA, pid)))
		code, out := call("GET", "/v1/patients?limit=1", admA, nil)
		c, _ := out["counts"].(map[string]any)
		if code != 200 || len(out["patients"].([]any)) != 1 || c == nil {
			t.Fatal(code, out)
		}
		if c["total"].(float64) != 3 || c["active"].(float64) != 2 || c["open_alerts"].(float64) != 1 || c["not_seen_3"].(float64) != 1 || c["signed_in_today"].(float64) != 0 {
			t.Fatal("counts over all matching patients", c)
		}
	})

	t.Run("entries from scheduled jobs have no address", func(t *testing.T) {
		tx, err := pool.Begin(ctx)
		must(t, err)
		must(t, noErr(tx.Exec(ctx, `select set_config('app.role', 'system', true)`)))
		must(t, noErr(tx.Exec(ctx, `insert into audit_log (actor_id, actor_role, action, entity, entity_id) values ('system', 'system', 'job_test', 'job', 'x')`)))
		must(t, tx.Commit(ctx))
		var ip *string
		must(t, owner.QueryRow(ctx, `select ip from audit_log where action = 'job_test'`).Scan(&ip))
		if ip != nil {
			t.Fatal("no address for a job", *ip)
		}
	})

	t.Run("staff look after their own account (G-095, G-118)", func(t *testing.T) {
		tok := tokenOf("doc@srm.test")
		code, out := call("GET", "/v1/me/sign-ins", tok, nil)
		ins, _ := out["sign_ins"].([]any)
		if code != 200 || len(ins) == 0 || ins[0].(map[string]any)["user_agent"] != "AuditTest/1.0" && ins[0].(map[string]any)["user_agent"] != "Go-http-client/1.1" {
			t.Fatal("recent sign-ins with where they came from", code, out)
		}
		if code, _ := call("PUT", "/v1/me/profile", tok, map[string]any{"name": "Dr. Renamed", "email": "a@srm.test", "current_password": "correct horse battery"}); code != 409 {
			t.Fatal("not another account's email", code)
		}
		if code, _ := call("PUT", "/v1/me/profile", tok, map[string]any{"name": "Dr. Renamed", "email": "doc2@srm.test", "current_password": "wrong"}); code != 401 {
			t.Fatal("the password is checked", code)
		}
		if code, _ := call("PUT", "/v1/me/profile", tok, map[string]any{"name": "Dr. Renamed", "email": "Doc.New@SRM.test", "current_password": "correct horse battery"}); code != 204 {
			t.Fatal(code)
		}
		var name, email string
		must(t, owner.QueryRow(ctx, `select name, email::text from staff where email = 'doc.new@srm.test'`).Scan(&name, &email))
		if name != "Dr. Renamed" {
			t.Fatal(name)
		}
		if code, _ := call("POST", "/v1/me/sign-out-everywhere", tok, nil); code != 204 {
			t.Fatal(code)
		}
		if code, _ := call("GET", "/v1/me/sign-ins", tok, nil); code != 401 {
			t.Fatal("this session ended too", code)
		}
		var n int
		must(t, owner.QueryRow(ctx, `select count(*) from audit_log where action in ('update_own_profile', 'sign_out_everywhere')`).Scan(&n))
		if n != 2 {
			t.Fatal("both audited", n)
		}
	})
}
