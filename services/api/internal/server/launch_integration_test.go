package server

// Integration test for the launch features (migrations 0009 and 0010): password
// reset by email, the outbox and its worker, alert and missed-days emails, the
// owner's overview, billing and the patient limit. Same database as TestIntegration:
//
//   THELIVU_TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/postgres go test ./internal/server -run IntegrationLaunch -v

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/billing"
	"github.com/RaktimChandra/thelivu/services/api/internal/config"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
	"github.com/RaktimChandra/thelivu/services/api/internal/mail"
	"github.com/RaktimChandra/thelivu/services/api/internal/migrate"
	"github.com/RaktimChandra/thelivu/services/api/migrations"
)

type fakeSender struct {
	mu   sync.Mutex
	sent []mail.Message
	fail bool
}

func (f *fakeSender) Send(_ context.Context, m mail.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail {
		return errors.New("relay refused")
	}
	f.sent = append(f.sent, m)
	return nil
}

func TestIntegrationLaunch(t *testing.T) {
	ownerURL := os.Getenv("THELIVU_TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("THELIVU_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	owner, err := pgx.Connect(ctx, ownerURL)
	must(t, err)
	defer owner.Close(ctx)
	for _, f := range []string{"0032_research_exports", "0031_monthly_report", "0030_data_quality", "0029_staff_self_service", "0028_alert_digest", "0027_security_events", "0026_clinic_2fa", "0025_patient_move_duplicates", "0024_need_to_know", "0023_shared_rate_limit", "0022_invoice_pdf_mail", "0021_audit_fields", "0020_performance_drop", "0019_client_errors", "0018_clinic_alerts_reminders", "0017_ops", "0016_billing_receipts", "0015_clock_app_version", "0014_invites_escalation_mail_health", "0013_invoice_periods", "0012_scale_indexes", "0011_blinding_pseudonyms_minors", "0010_billing", "0009_mail", "0008_patient_days", "0007_erasure", "0006_legal", "0005_two_factor", "0004_alert_ack", "0003_accounts", "0002_v2_events", "0001_init"} {
		down, _ := os.ReadFile("../../migrations/" + f + ".down.sql")
		_, _ = owner.Exec(ctx, string(down))
	}
	_, _ = owner.Exec(ctx, `drop table if exists schema_migrations`)
	if _, err := migrate.Up(ctx, owner, migrations.FS); err != nil {
		t.Fatal(err)
	}
	must(t, noErr(owner.Exec(ctx, `alter role thelivu_app password 'app-test-pw'`)))
	pw, _ := auth.HashSecret("correct horse battery")
	var clinicA, clinicB string
	must(t, owner.QueryRow(ctx, `insert into clinics (name, city) values ('SRM MCH&RC', 'Chennai') returning id`).Scan(&clinicA))
	must(t, owner.QueryRow(ctx, `insert into clinics (name, city) values ('Other Clinic', 'Bengaluru') returning id`).Scan(&clinicB))
	for _, s := range [][3]any{{clinicA, "a@srm.test", "clinic_admin"}, {clinicA, "doc@srm.test", "clinician"},
		{clinicB, "b@other.test", "clinic_admin"}, {nil, "root@thelivu.test", "platform_admin"}} {
		must(t, noErr(owner.Exec(ctx, `insert into staff (clinic_id, email, name, role, password_hash) values ($1,$2,'Dr. Test Person',$3,$4)`, s[0], s[1], s[2], pw)))
	}
	var accounts int
	must(t, owner.QueryRow(ctx, `select count(*) from billing_accounts`).Scan(&accounts))
	if accounts != 2 {
		t.Fatalf("every new clinic gets a billing account: %d", accounts)
	}

	u, _ := url.Parse(ownerURL)
	u.User = url.UserPassword("thelivu_app", "app-test-pw")
	pool, err := pgxpool.New(ctx, u.String())
	must(t, err)
	defer pool.Close()
	cfg := config.Config{TokenSecret: []byte("integration-secret-integration-secret"), TokenTTL: time.Hour, PatientTTL: time.Hour,
		PortalURL: "https://portal.thelivu.test"}
	srv := New(cfg, &db.DB{Pool: pool}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	call := func(method, path, token string, body any) (int, map[string]any) {
		var rd io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, ts.URL+path, rd)
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := http.DefaultClient.Do(req)
		must(t, err)
		defer res.Body.Close()
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	login := func(email, password string) (int, string) {
		code, out := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": email, "password": password})
		tok, _ := out["access_token"].(string)
		return code, tok
	}
	tokenOf := func(email string) string {
		code, tok := login(email, "correct horse battery")
		if code != 200 {
			t.Fatalf("login %s: %d", email, code)
		}
		return tok
	}
	outbox := func(kind string) (n int) {
		must(t, owner.QueryRow(ctx, `select count(*) from email_outbox where kind = $1`, kind).Scan(&n))
		return
	}

	// ------------------------------------------------ password reset
	t.Run("password reset", func(t *testing.T) {
		oldTok := tokenOf("a@srm.test")
		if code, _ := call("POST", "/v1/auth/staff/password/forgot", "", map[string]string{"email": "nobody@srm.test"}); code != 202 {
			t.Fatalf("unknown address must look the same: %d", code)
		}
		if outbox("password_reset") != 0 {
			t.Fatal("no email for an unknown address")
		}
		if code, _ := call("POST", "/v1/auth/staff/password/forgot", "", map[string]string{"email": " A@SRM.test "}); code != 202 {
			t.Fatalf("forgot: %d", code)
		}
		var body, to string
		must(t, owner.QueryRow(ctx, `select body, to_addr from email_outbox where kind = 'password_reset'`).Scan(&body, &to))
		m := regexp.MustCompile(`https://portal\.thelivu\.test/#/reset-password\?token=([A-Za-z0-9_-]{43})`).FindStringSubmatch(body)
		if m == nil || to != "a@srm.test" || !strings.Contains(body, "Dr. Test Person") {
			t.Fatalf("reset email: %q to %s", body, to)
		}
		token := m[1]
		var stored int
		must(t, owner.QueryRow(ctx, `select count(*) from password_resets where token_hash = sha256($1::bytea)`, []byte(token)).Scan(&stored))
		if stored != 1 {
			t.Fatal("only the token's SHA-256 is stored")
		}
		if code, _ := call("POST", "/v1/auth/staff/password/reset", "", map[string]string{"token": token, "password": "short"}); code != 422 {
			t.Fatalf("weak password: %d", code)
		}
		if code, _ := call("POST", "/v1/auth/staff/password/reset", "", map[string]string{"token": strings.Repeat("x", 43), "password": "a brand new passphrase"}); code != 400 {
			t.Fatalf("made-up token: %d", code)
		}
		if code, _ := call("POST", "/v1/auth/staff/password/reset", "", map[string]string{"token": token, "password": "a brand new passphrase"}); code != 204 {
			t.Fatalf("reset: %d", code)
		}
		if code, _ := call("POST", "/v1/auth/staff/password/reset", "", map[string]string{"token": token, "password": "another new passphrase"}); code != 400 {
			t.Fatalf("a token works once: %d", code)
		}
		time.Sleep(1100 * time.Millisecond) // tokens are compared to the second
		if code, _ := call("GET", "/v1/staff", oldTok, nil); code != 401 {
			t.Fatalf("a reset ends existing sign-ins: %d", code)
		}
		if code, _ := login("a@srm.test", "correct horse battery"); code != 401 {
			t.Fatal("old password must stop working")
		}
		if code, _ := login("a@srm.test", "a brand new passphrase"); code != 200 {
			t.Fatal("new password must work")
		}
		var audited int
		must(t, owner.QueryRow(ctx, `select count(*) from audit_log where action in ('password_reset', 'password_reset_requested')`).Scan(&audited))
		if audited != 2 {
			t.Fatalf("requests and resets are audited: %d", audited)
		}
		for i := 0; i < 4; i++ {
			call("POST", "/v1/auth/staff/password/forgot", "", map[string]string{"email": "b@other.test"})
		}
		var forB int
		must(t, owner.QueryRow(ctx, `select count(*) from email_outbox where to_addr = 'b@other.test'`).Scan(&forB))
		if forB != 3 {
			t.Fatalf("at most 3 reset emails an hour: %d", forB)
		}
		must(t, noErr(owner.Exec(ctx, `update staff set password_hash = $1 where email = 'a@srm.test'`, pw)))
	})

	// ------------------------------------------------ the outbox worker
	t.Run("outbox worker", func(t *testing.T) {
		fs := &fakeSender{fail: true}
		w := &mail.Worker{Pool: pool, Sender: fs, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
		n, err := w.SendDue(ctx, 50)
		must(t, err)
		if n != 4 || len(fs.sent) != 0 {
			t.Fatalf("claimed %d", n)
		}
		var failed int
		must(t, owner.QueryRow(ctx, `select count(*) from email_outbox where sent_at is null and attempts = 1 and last_error = 'relay refused' and next_attempt_at > now()`).Scan(&failed))
		if failed != 4 {
			t.Fatalf("a failed send is kept for a later retry: %d", failed)
		}
		if n, _ := w.SendDue(ctx, 50); n != 0 {
			t.Fatal("nothing is retried before its back-off")
		}
		must(t, noErr(owner.Exec(ctx, `update email_outbox set next_attempt_at = now()`)))
		fs.fail = false
		n, err = w.SendDue(ctx, 50)
		must(t, err)
		if n != 4 || len(fs.sent) != 4 {
			t.Fatalf("retry sent %d of %d", len(fs.sent), n)
		}
		var leftover int
		must(t, owner.QueryRow(ctx, `select count(*) from email_outbox where kind = 'password_reset' and (sent_at is null or body <> '')`).Scan(&leftover))
		if leftover != 0 {
			t.Fatal("a sent reset email's link is wiped from the outbox")
		}
		if _, err := pool.Exec(ctx, `select * from email_outbox`); err == nil {
			t.Fatal("the API role must not read the outbox")
		}
	})

	// ------------------------------------------------ alert emails and missed days
	tokA := tokenOf("a@srm.test")
	code, created := call("POST", "/v1/patients", tokA, map[string]string{"display_name": "Meena", "date_of_birth": "1990-12-04", "pin": "2468", "language": "ta"})
	if code != 201 {
		t.Fatalf("enrol: %d %v", code, created)
	}
	tid := created["thelivu_id"].(string)
	t.Run("alert emails", func(t *testing.T) {
		_, pl := call("POST", "/v1/auth/patient/login", "", map[string]string{"thelivu_id": tid, "pin": "2468"})
		tokP := pl["access_token"].(string)
		if code, _ := call("POST", "/v1/me/alerts", tokP, map[string]string{"kind": "not_well", "context": "home <b>click here</b>"}); code != 201 {
			t.Fatalf("alert: %d", code)
		}
		rows, err := owner.Query(ctx, `select to_addr::text, body from email_outbox where kind = 'alert' order by to_addr`)
		must(t, err)
		got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) ([2]string, error) {
			var x [2]string
			return x, r.Scan(&x[0], &x[1])
		})
		must(t, err)
		if len(got) != 2 || got[0][0] != "a@srm.test" || got[1][0] != "doc@srm.test" {
			t.Fatalf("alert goes to clinic A's staff only: %v", got)
		}
		if !strings.Contains(got[0][1], tid) || strings.Contains(got[0][1], "Meena") || strings.Contains(got[0][1], "<b>") {
			t.Fatalf("the email names the pseudonym only and no device markup: %q", got[0][1])
		}
		tokDoc := tokenOf("doc@srm.test")
		if code, _ := call("PUT", "/v1/me/notifications", tokDoc, map[string]bool{"alerts": false}); code != 204 {
			t.Fatalf("opt out: %d", code)
		}
		if code, out := call("GET", "/v1/me/notifications", tokDoc, nil); code != 200 || out["alerts"] != false {
			t.Fatalf("read setting: %d %v", code, out)
		}
		call("POST", "/v1/me/alerts", tokP, map[string]string{"kind": "not_well"})
		if outbox("alert") != 3 {
			t.Fatalf("an opted-out clinician gets no email: %d", outbox("alert"))
		}
		// A patient cannot use the function to email another clinic.
		tx, err := pool.Begin(ctx)
		must(t, err)
		defer func() { _ = tx.Rollback(ctx) }()
		var pid string
		must(t, owner.QueryRow(ctx, `select id from patients where thelivu_id = $1`, tid).Scan(&pid))
		must(t, noErr(tx.Exec(ctx, `select set_config('app.role', 'patient', true), set_config('app.clinic_id', $1, true), set_config('app.patient_id', $2, true)`, clinicA, pid)))
		if _, err := tx.Exec(ctx, `select outbox_alert($1, 'x', 'y')`, clinicB); err == nil {
			t.Fatal("patient emailed another clinic")
		}
	})
	t.Run("missed days", func(t *testing.T) {
		must(t, noErr(owner.Exec(ctx, `update patients set created_at = now() - interval '5 days'`)))
		n, err := mail.RaiseMissedDays(ctx, pool, 3, cfg.PortalURL)
		must(t, err)
		if n != 1 {
			t.Fatalf("one patient has not played for 3 days: %d", n)
		}
		if n, _ := mail.RaiseMissedDays(ctx, pool, 3, cfg.PortalURL); n != 0 {
			t.Fatal("no second alert while the first is open")
		}
		var body string
		must(t, owner.QueryRow(ctx, `select body from email_outbox where kind = 'alert' and subject like '%not played%'`).Scan(&body))
		if !strings.Contains(body, "has not played since enrolment") {
			t.Fatalf("missed-days email: %q", body)
		}
	})

	// ------------------------------------------------ overview
	tokRoot, tokB, tokDoc := tokenOf("root@thelivu.test"), tokenOf("b@other.test"), tokenOf("doc@srm.test")
	t.Run("overview", func(t *testing.T) {
		code, out := call("GET", "/v1/overview", tokRoot, nil)
		clinics, _ := out["clinics"].([]any)
		days, _ := out["days"].([]any)
		if code != 200 || len(clinics) != 2 || len(days) != 30 {
			t.Fatalf("owner overview: %d %v", code, out)
		}
		code, out = call("GET", "/v1/overview", tokA, nil)
		clinics, _ = out["clinics"].([]any)
		if code != 200 || len(clinics) != 1 {
			t.Fatalf("a clinic admin sees their own clinic: %d %v", code, out)
		}
		first := clinics[0].(map[string]any)
		if first["enrolled"].(float64) != 1 || first["open_alerts"].(float64) != 3 {
			t.Fatalf("clinic totals: %v", first)
		}
		if code, _ := call("GET", "/v1/overview", tokDoc, nil); code != 403 {
			t.Fatalf("clinicians do not see the business dashboard: %d", code)
		}
	})

	// ------------------------------------------------ roster search and paging
	t.Run("roster search and paging", func(t *testing.T) {
		var totalAs func(tok, q string) float64
		total := func(q string) float64 { return totalAs(tokRoot, q) }
		totalAs = func(tok, q string) float64 {
			code, out := call("GET", "/v1/patients?"+q, tok, nil)
			if code != 200 {
				t.Fatalf("%s: %d %v", q, code, out)
			}
			return out["total"].(float64)
		}
		if total("q=mee") != 0 {
			t.Fatal("the owner sees no names by default, so cannot search by name")
		}
		if _, out := call("GET", "/v1/patients?q=mee", tokA, nil); out["total"].(float64) != 1 {
			t.Fatal("the clinic searches by name")
		}
		if total("q="+tid[:3]) != 0 {
			t.Fatal("the Thelivu ID holds name letters: the owner cannot search by it either")
		}
		if totalAs(tokA, "q="+url.QueryEscape(strings.ToLower(strings.ReplaceAll(tid, "-", "")))) != 1 || totalAs(tokA, "q=zzz") != 0 {
			t.Fatal("the clinic searches by ID, any case, dashes optional")
		}
		if total("q="+url.QueryEscape("100%_")) != 0 || total("clinic="+clinicB) != 0 || total("clinic="+clinicA+"&limit=1&offset=0") != 1 {
			t.Fatal("wildcards are literal; clinic filter")
		}
		if _, out := call("GET", "/v1/patients?limit=1&offset=1", tokRoot, nil); len(out["patients"].([]any)) != 0 || out["total"].(float64) != 1 {
			t.Fatalf("offset past the end: %v", out)
		}
		if code, _ := call("GET", "/v1/patients?clinic=not-an-id", tokRoot, nil); code != 422 {
			t.Fatal("bad clinic id")
		}
		if code, _ := call("GET", "/v1/patients?limit=99999", tokRoot, nil); code != 422 {
			t.Fatal("limit cap")
		}
		_, out := call("GET", "/v1/patients?clinic="+clinicA, tokB, nil)
		if out["total"].(float64) != 0 {
			t.Fatal("clinic B asking for clinic A's roster gets nothing")
		}
	})

	// ------------------------------------------------ blinding, owner pseudonyms, minors
	t.Run("blinding, pseudonyms and minors", func(t *testing.T) {
		_, out := call("GET", "/v1/patients", tokRoot, nil)
		first := out["patients"].([]any)[0].(map[string]any)
		pseud, _ := first["thelivu_id"].(string)
		if !regexp.MustCompile(`^P-[0-9A-F]{8}$`).MatchString(pseud) || first["display_name"] != "Patient "+pseud {
			t.Fatalf("the owner sees a pseudonym, not the name or the Thelivu ID: %v", first)
		}
		if total := func() float64 {
			_, o := call("GET", "/v1/patients?q="+pseud, tokRoot, nil)
			return o["total"].(float64)
		}(); total != 1 {
			t.Fatal("the owner finds a patient by pseudonym")
		}
		_, audit := call("GET", "/v1/audit", tokRoot, nil)
		if strings.Contains(fmtJSON(audit), "Meena") {
			t.Fatal("the owner's audit trail must not show patient names either")
		}
		if code, _ := call("PUT", "/v1/platform/owner-identity", tokA, map[string]bool{"owner_sees_identity": true}); code != 403 {
			t.Fatal("only the owner switches names on")
		}
		call("PUT", "/v1/platform/owner-identity", tokRoot, map[string]bool{"owner_sees_identity": true})
		_, out = call("GET", "/v1/patients", tokRoot, nil)
		if out["patients"].([]any)[0].(map[string]any)["display_name"] != "Meena" {
			t.Fatal("names shown once switched on")
		}
		call("PUT", "/v1/platform/owner-identity", tokRoot, map[string]bool{"owner_sees_identity": false})

		code, out := call("POST", "/v1/patients", tokDoc, map[string]string{"display_name": "Ravi", "date_of_birth": "1985-02-01", "pin": "8642", "study_arm": "intervention"})
		if code != 403 || out["code"] != "blinded" {
			t.Fatalf("a blinded clinician cannot set an arm: %d %v", code, out)
		}
		code, out = call("POST", "/v1/patients", tokDoc, map[string]string{"display_name": "Ravi", "date_of_birth": "1985-02-01", "pin": "8642"})
		if code != 201 {
			t.Fatalf("enrol without arm: %d %v", code, out)
		}
		ravi := out["id"].(string)
		var docID string
		must(t, owner.QueryRow(ctx, `select id from staff where email = 'doc@srm.test'`).Scan(&docID))
		if code, _ := call("PUT", "/v1/staff/"+docID+"/unblinded", tokDoc, map[string]bool{"unblinded": true}); code != 403 {
			t.Fatal("a clinician cannot unblind anyone")
		}
		if code, _ := call("PUT", "/v1/staff/"+docID+"/unblinded", tokA, map[string]bool{"unblinded": true}); code != 204 {
			t.Fatal("the clinic admin unblinds the coordinator")
		}
		if code, _ := call("PATCH", "/v1/patients/"+ravi, tokDoc, map[string]string{"study_arm": "control"}); code != 204 {
			t.Fatal("the unblinded coordinator sets the arm")
		}
		arms := func(tok string) any {
			_, o := call("GET", "/v1/patients?q=ravi", tok, nil)
			return o["patients"].([]any)[0].(map[string]any)["study_arm"]
		}
		if arms(tokDoc) != "control" || arms(tokA) != nil {
			t.Fatalf("arm visible only to unblinded staff: doc %v admin %v", arms(tokDoc), arms(tokA))
		}
		if _, acc := call("GET", "/v1/me/access", tokA, nil); acc["study_arm"] != false || acc["patient_names"] != true {
			t.Fatalf("access: %v", acc)
		}
		if code, _ := call("PATCH", "/v1/patients/"+ravi, tokA, map[string]string{"study_arm": "intervention"}); code != 403 {
			t.Fatal("a blinded admin cannot change the arm")
		}
		_, exp := call("GET", "/v1/patients/"+ravi+"/export", tokA, nil)
		if exp["patient"].(map[string]any)["study_arm"] != nil {
			t.Fatal("a blinded export leaves the arm out")
		}

		child := time.Now().AddDate(-15, 0, 0).Format("2006-01-02")
		code, out = call("POST", "/v1/patients", tokA, map[string]string{"display_name": "Kiran", "date_of_birth": child, "pin": "8642"})
		if code != 422 || out["code"] != "guardian_required" {
			t.Fatalf("a 15-year-old needs a guardian: %d %v", code, out)
		}
		code, out = call("POST", "/v1/patients", tokA, map[string]any{"display_name": "Kiran", "date_of_birth": child, "pin": "8642",
			"guardian_name": "Lakshmi", "guardian_relation": "mother", "guardian_consent": true})
		if code != 201 {
			t.Fatalf("minor with guardian: %d %v", code, out)
		}
		var g string
		must(t, owner.QueryRow(ctx, `select guardian_name from patients where id = $1 and minor_at_enrolment`, out["id"]).Scan(&g))
		eighteen := time.Now().AddDate(-18, 0, 0).Format("2006-01-02")
		if code, _ := call("POST", "/v1/patients", tokA, map[string]string{"display_name": "Anu", "date_of_birth": eighteen, "pin": "8642"}); code != 201 {
			t.Fatal("18 today is an adult")
		}
	})

	// ------------------------------------------------ billing
	t.Run("billing", func(t *testing.T) {
		if code, out := call("POST", "/v1/billing/accounts/"+clinicA+"/invoices", tokRoot, nil); code != 409 {
			t.Fatalf("no invoice before the seller's details are set: %d %v", code, out)
		}
		settings := map[string]any{"seller_name": "Thelivu Health Pvt Ltd", "seller_address": "Chennai 600001", "seller_gstin": "33ABCDE1234F1Z5",
			"seller_state_code": "33", "sac_code": "998314", "invoice_prefix": "TLV", "payment_terms_days": 15, "payment_note": "UPI thelivu@bank"}
		if code, _ := call("PUT", "/v1/billing/settings", tokA, settings); code != 403 {
			t.Fatalf("only the owner sets billing details: %d", code)
		}
		bad := map[string]any{}
		for k, v := range settings {
			bad[k] = v
		}
		bad["seller_state_code"] = "29"
		if code, _ := call("PUT", "/v1/billing/settings", tokRoot, bad); code != 422 {
			t.Fatalf("state must match the GSTIN: %d", code)
		}
		if code, out := call("PUT", "/v1/billing/settings", tokRoot, settings); code != 204 {
			t.Fatalf("settings: %d %v", code, out)
		}
		acct := func(state, gstin string, fee, cycle int, limit *int) map[string]any {
			return map[string]any{"legal_name": "Buyer Hospital", "address": "Somewhere", "state_code": state, "gstin": gstin,
				"billing_email": "accounts@buyer.test", "monthly_fee_paise": fee, "cycle_months": cycle, "gst_bp": 1800, "patient_limit": limit}
		}
		if code, out := call("PUT", "/v1/billing/accounts/"+clinicA, tokRoot, acct("33", "", 500000, 3, nil)); code != 204 {
			t.Fatalf("account A: %d %v", code, out)
		}
		if code, _ := call("PUT", "/v1/billing/accounts/"+clinicB, tokRoot, acct("29", "29ABCDE1234F1Z5", 1000000, 1, nil)); code != 204 {
			t.Fatal("account B")
		}
		if code, _ := call("POST", "/v1/billing/accounts/"+clinicA+"/invoices", tokA, nil); code != 403 {
			t.Fatalf("a clinic cannot invoice itself: %d", code)
		}
		code, inv := call("POST", "/v1/billing/accounts/"+clinicA+"/invoices", tokRoot, nil)
		if code != 201 || inv["subtotal_paise"].(float64) != 1500000 || inv["cgst_paise"].(float64) != 135000 ||
			inv["sgst_paise"].(float64) != 135000 || inv["igst_paise"].(float64) != 0 || inv["total_paise"].(float64) != 1770000 {
			t.Fatalf("intra-state invoice: %d %v", code, inv)
		}
		if !regexp.MustCompile(`^TLV/\d{4}/00001$`).MatchString(inv["number"].(string)) || inv["title"] != "Tax invoice" {
			t.Fatalf("number/title: %v", inv)
		}
		_, invB := call("POST", "/v1/billing/accounts/"+clinicB+"/invoices", tokRoot, nil)
		if invB["igst_paise"].(float64) != 180000 || invB["cgst_paise"].(float64) != 0 || !strings.HasSuffix(invB["number"].(string), "/00002") {
			t.Fatalf("inter-state invoice: %v", invB)
		}
		if outbox("invoice") != 2 {
			t.Fatal("each invoice is emailed to the billing address")
		}
		_, own := call("GET", "/v1/billing/invoices", tokA, nil)
		if list := own["invoices"].([]any); len(list) != 1 {
			t.Fatalf("a clinic admin sees only their invoices: %v", list)
		}
		if code, _ := call("GET", "/v1/billing/invoices/"+inv["id"].(string), tokB, nil); code != 404 {
			t.Fatalf("another clinic's invoice is invisible: %d", code)
		}
		if code, _ := call("GET", "/v1/billing/invoices", tokDoc, nil); code != 403 {
			t.Fatalf("clinicians do not see billing: %d", code)
		}
		id := inv["id"].(string)
		if code, _ := call("PUT", "/v1/billing/invoices/"+id+"/payment", tokRoot, map[string]string{"status": "paid", "paid_on": "2999-01-01", "payment_ref": "UTR123"}); code != 422 {
			t.Fatal("payment in the future")
		}
		if code, _ := call("PUT", "/v1/billing/invoices/"+id+"/payment", tokRoot, map[string]string{"status": "paid", "paid_on": "2026-01-02", "payment_ref": "UTR 4421"}); code != 204 {
			t.Fatal("mark paid")
		}
		if _, err := owner.Exec(ctx, `update invoices set total_paise = 1 where id = $1`, id); err == nil {
			t.Fatal("an issued invoice's amounts cannot change, even for the database owner")
		}
		if code, _ := call("PUT", "/v1/billing/invoices/"+invB["id"].(string)+"/payment", tokRoot, map[string]string{"status": "void", "void_reason": "wrong fee"}); code != 204 {
			t.Fatal("void")
		}
		if code, _ := call("PUT", "/v1/billing/invoices/"+invB["id"].(string)+"/payment", tokRoot, map[string]string{"status": "paid", "paid_on": "2026-01-02", "payment_ref": "UTR 1"}); code != 404 {
			t.Fatal("a void invoice stays void")
		}
		_, accts := call("GET", "/v1/billing/accounts", tokRoot, nil)
		for _, a := range accts["accounts"].([]any) {
			a := a.(map[string]any)
			if a["clinic_id"] == clinicA && (a["next_period_start"] == nil || a["outstanding_paise"].(float64) != 0) {
				t.Fatalf("after one paid invoice: %v", a)
			}
		}
		// The next period cannot be moved back into invoiced days (found by the simulation).
		back := acct("33", "", 500000, 3, nil)
		back["next_period_start"] = time.Now().Format("2006-01-02")
		if code, out := call("PUT", "/v1/billing/accounts/"+clinicA, tokRoot, back); code != 409 || !strings.Contains(fmt.Sprint(out["detail"]), "already invoiced") {
			t.Fatalf("moving the period back over an invoice: %d %v", code, out)
		}
		if _, err := owner.Exec(ctx, `insert into invoices (clinic_id, number, period_start, period_end, subtotal_paise, total_paise, gst_bp, seller, buyer, issued_on, due_on)
			select clinic_id, 'TLV/9999/99999', period_start, period_end, 1, 1, 0, '{}', '{}', issued_on, due_on from invoices where id = $1`, id); err == nil {
			t.Fatal("the database must refuse a second invoice for the same days")
		}
		// Patient limit: clinic A has 1 patient; a limit of 1 refuses the second.
		one := 1
		if code, _ := call("PUT", "/v1/billing/accounts/"+clinicA, tokRoot, acct("33", "", 500000, 3, &one)); code != 204 {
			t.Fatal("set limit")
		}
		code, out := call("POST", "/v1/patients", tokA, map[string]string{"display_name": "Ravi Two", "date_of_birth": "1988-02-01", "pin": "8642"})
		if code != 409 || out["code"] != "patient_limit" {
			t.Fatalf("patient limit: %d %v", code, out)
		}
	})
}

func fmtJSON(v any) string { b, _ := json.Marshal(v); return string(b) }

func noErr(_ pgconn.CommandTag, err error) error { return err }

func TestIntegrationBillingJobRace(t *testing.T) {
	ownerURL := os.Getenv("THELIVU_TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("THELIVU_TEST_DATABASE_URL not set")
	}
	// Runs after TestIntegrationLaunch on the same schema: two billing jobs at once
	// must invoice a due period once.
	ctx := context.Background()
	owner, err := pgx.Connect(ctx, ownerURL)
	must(t, err)
	defer owner.Close(ctx)
	var clinic string
	if err := owner.QueryRow(ctx, `select id from clinics where name = 'Other Clinic'`).Scan(&clinic); err != nil {
		t.Skip("run with TestIntegrationLaunch")
	}
	must(t, noErr(owner.Exec(ctx, `update billing_accounts set next_period_start = current_date - 1 where clinic_id = $1`, clinic)))
	var before int
	must(t, owner.QueryRow(ctx, `select count(*) from invoices`).Scan(&before))
	u, _ := url.Parse(ownerURL)
	u.User = url.UserPassword("thelivu_app", "app-test-pw")
	pool, err := pgxpool.New(ctx, u.String())
	must(t, err)
	defer pool.Close()
	var wg sync.WaitGroup
	issued := make(chan bool, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
				if _, err := tx.Exec(ctx, `select set_config('app.role', 'platform_admin', true)`); err != nil {
					return err
				}
				_, ok, err := billing.IssueIfDue(ctx, tx, clinic, time.Now().UTC().Truncate(24*time.Hour), "https://p.test")
				issued <- ok
				return err
			})
		}()
	}
	wg.Wait()
	close(issued)
	n := 0
	for ok := range issued {
		if ok {
			n++
		}
	}
	var after int
	must(t, owner.QueryRow(ctx, `select count(*) from invoices`).Scan(&after))
	if n != 1 || after != before+1 {
		t.Fatalf("two jobs at once issued %d invoices (%d new rows)", n, after-before)
	}
}
