package server

// Integration test for migration 0018 and the audit search: each clinic's own
// missed-days threshold, overdue-invoice reminders, and the audit trail's search
// and CSV download.
//
//   THELIVU_TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/postgres go test ./internal/server -run IntegrationClinicSettings -v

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
	"github.com/RaktimChandra/thelivu/services/api/internal/billing"
	"github.com/RaktimChandra/thelivu/services/api/internal/config"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
	"github.com/RaktimChandra/thelivu/services/api/internal/mail"
)

func TestIntegrationClinicSettings(t *testing.T) {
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
	admA, admB, doc, root := tokenOf("a@srm.test"), tokenOf("b@other.test"), tokenOf("doc@srm.test"), tokenOf("root@thelivu.test")

	t.Run("sign-in names the clinic, so staff see which clinic they are in", func(t *testing.T) {
		for email, want := range map[string]string{"a@srm.test": "SRM MCH&RC", "b@other.test": "Other Clinic", "root@thelivu.test": ""} {
			code, out := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": email, "password": "correct horse battery"})
			if code != 200 || out["clinic_name"] != want {
				t.Errorf("%s: %d clinic_name %v, want %q", email, code, out["clinic_name"], want)
			}
		}
	})

	t.Run("each clinic sets its own missed-days alert", func(t *testing.T) {
		code, out := call("GET", "/v1/clinic/settings", admA, nil)
		if code != 200 || out["missed_days"] != nil || out["default_missed_days"].(float64) != 0 {
			t.Fatal("starts on the service's default", code, out)
		}
		if code, _ := call("PUT", "/v1/clinic/settings", admA, map[string]any{"missed_days": 31}); code != 422 {
			t.Fatal(code)
		}
		if code, _ := call("PUT", "/v1/clinic/settings", admA, map[string]any{"missed_days": 2}); code != 204 {
			t.Fatal(code)
		}
		if code, _ := call("PUT", "/v1/clinic/settings?clinic="+clinicB, admA, map[string]any{"missed_days": 9}); code != 403 {
			t.Fatal("a clinic admin cannot set another clinic", code)
		}
		var a, b *int
		must(t, owner.QueryRow(ctx, `select (select missed_days from clinics where id = $1), (select missed_days from clinics where id = $2)`, clinicA, clinicB).Scan(&a, &b))
		if a == nil || *a != 2 || b != nil {
			t.Fatal("nothing changed by the refused request", a, b)
		}
		if code, _ := call("PUT", "/v1/clinic/settings", doc, map[string]any{"missed_days": 5}); code != 403 {
			t.Fatal("clinicians cannot", code)
		}
		if code, _ := call("PUT", "/v1/clinic/settings", root, map[string]any{"missed_days": 5}); code != 422 {
			t.Fatal("the owner names the clinic", code)
		}
		if code, _ := call("GET", "/v1/clinic/settings?clinic="+clinicA, root, nil); code != 200 {
			t.Fatal(code)
		}
		// Two patients enrolled 3 days ago who never played, one per clinic. With the
		// service default off, only clinic A (2 days) raises an alert.
		for _, c := range []string{clinicA, clinicB} {
			must(t, noErr(owner.Exec(ctx, `insert into patients (clinic_id, thelivu_id, display_name, pin_hash, created_at)
				values ($1, 'X-' || left(md5(random()::text), 8), 'Quiet Patient', 'x', now() - interval '3 days')`, c)))
		}
		n, err := mail.RaiseMissedDays(ctx, pool, 0, cfg.PortalURL)
		must(t, err)
		if n != 1 {
			t.Fatal("only the clinic that switched it on", n)
		}
		var subject string
		must(t, owner.QueryRow(ctx, `select subject from email_outbox where kind = 'alert' order by id desc limit 1`).Scan(&subject))
		if subject != "Thelivu: a patient has not played for 2 days" {
			t.Fatal("the email states the clinic's own number", subject)
		}
		if code, _ := call("PUT", "/v1/clinic/settings", admA, map[string]any{"missed_days": 0}); code != 204 {
			t.Fatal(code)
		}
		if code, out := call("GET", "/v1/clinic/settings", admB, nil); code != 200 || out["missed_days"] != nil {
			t.Fatal(code, out)
		}
	})

	t.Run("overdue reminders at 7, 15 and 30 days, each once", func(t *testing.T) {
		must(t, noErr(owner.Exec(ctx, `update platform_settings set seller_name = 'Thelivu Health', seller_address = 'Chennai', seller_state_code = '33'`)))
		must(t, noErr(owner.Exec(ctx, `update billing_accounts set legal_name = 'SRM', address = 'Kattankulathur', state_code = '33',
			monthly_fee_paise = 1000000, billing_email = 'accounts@srm.test' where clinic_id = $1`, clinicA)))
		code, inv := call("POST", "/v1/billing/accounts/"+clinicA+"/invoices", root, nil)
		if code != 201 {
			t.Fatal(code, inv)
		}
		id := inv["id"].(string)
		due, _ := time.Parse("2006-01-02", inv["due_on"].(string))
		remind := func(today time.Time) int {
			tx, err := pool.Begin(ctx)
			must(t, err)
			defer func() { _ = tx.Rollback(ctx) }()
			must(t, noErr(tx.Exec(ctx, `select set_config('app.role', 'system', true)`)))
			n, err := billing.SendReminders(ctx, tx, today, cfg.PortalURL)
			must(t, err)
			must(t, tx.Commit(ctx))
			return n
		}
		if n := remind(due.AddDate(0, 0, 6)); n != 0 {
			t.Fatal("not before 7 days", n)
		}
		if n := remind(due.AddDate(0, 0, 7)); n != 1 {
			t.Fatal("first reminder", n)
		}
		if n := remind(due.AddDate(0, 0, 8)); n != 0 {
			t.Fatal("once", n)
		}
		// Paid in part (₹5,000 of ₹10,000: the test seller has no GSTIN, so no GST):
		// still owed, so reminders continue, with the balance.
		if code, _ := call("POST", "/v1/billing/invoices/"+id+"/receipts", root, map[string]any{"received_on": time.Now().Format("2006-01-02"),
			"amount_paise": 500000, "ref": "UTR part"}); code != 201 {
			t.Fatal(code)
		}
		// Downtime: the job runs again only on day 40. One final reminder, not two.
		if n := remind(due.AddDate(0, 0, 40)); n != 1 {
			t.Fatal("one catch-up reminder", n)
		}
		var subject, body string
		var sent int
		must(t, owner.QueryRow(ctx, `select subject, body from email_outbox where kind = 'invoice' order by id desc limit 1`).Scan(&subject, &body))
		must(t, owner.QueryRow(ctx, `select reminders_sent from invoices where id = $1`, id).Scan(&sent))
		if !strings.HasPrefix(subject, "Final reminder") || !strings.Contains(body, "₹5,000.00") || sent != 3 {
			t.Fatal("final reminder with the balance", subject, sent, body)
		}
		if n := remind(due.AddDate(0, 0, 60)); n != 0 {
			t.Fatal("nothing after the final reminder", n)
		}
		if _, err := pool.Exec(ctx, `select * from billing_reminders_due(current_date)`); err == nil {
			t.Fatal("only the scheduler or the owner may run reminders")
		}
	})

	t.Run("audit trail search and download", func(t *testing.T) {
		code, out := call("GET", "/v1/audit?q=missed_days", admA, nil)
		entries := out["entries"].([]any)
		if code != 200 || len(entries) != 2 {
			t.Fatal("the two threshold changes", code, len(entries))
		}
		if _, out := call("GET", "/v1/audit?q=missed_days", admB, nil); len(out["entries"].([]any)) != 0 {
			t.Fatal("another clinic's entries stay hidden")
		}
		today := time.Now().In(time.FixedZone("IST", 19800)).Format("2006-01-02")
		if _, out := call("GET", "/v1/audit?from=2020-01-01&to=2020-12-31", root, nil); len(out["entries"].([]any)) != 0 {
			t.Fatal("dates filter")
		}
		if _, out := call("GET", "/v1/audit?from="+today+"&to="+today, root, nil); len(out["entries"].([]any)) == 0 {
			t.Fatal("today's entries")
		}
		if code, _ := call("GET", "/v1/audit?q="+strings.Repeat("x", 101), root, nil); code != 422 {
			t.Fatal(code)
		}
		if code, _ := call("GET", "/v1/audit?q=%25", root, nil); code != 200 {
			t.Fatal("a percent sign is searched for, not a wildcard", code)
		}
		code, csv := raw("GET", "/v1/audit?format=csv&q=missed", admA, nil)
		lines := strings.Split(strings.TrimSpace(string(csv)), "\n")
		if code != 200 || len(lines) != 3 || !strings.HasPrefix(lines[0], "When (UTC),Who,Role,Action") || !strings.Contains(lines[1], "missed_days:") {
			t.Fatal(code, string(csv))
		}
		if _, out := call("GET", "/v1/audit?q=export", admA, nil); len(out["entries"].([]any)) != 1 {
			t.Fatal("the download itself is audited")
		}
	})
}
