package server

// Integration test for migration 0024: with need-to-know access on, a clinician
// sees only the patients assigned to them or enrolled by them, everywhere.
//
//   THELIVU_TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/postgres go test ./internal/server -run IntegrationNeedToKnow -v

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
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/config"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
	"github.com/RaktimChandra/thelivu/services/api/internal/mail"
)

func TestIntegrationNeedToKnow(t *testing.T) {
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
	for _, s := range [][3]any{{clinicA, "a@srm.test", "clinic_admin"}, {clinicA, "doc@srm.test", "clinician"}, {clinicA, "doc2@srm.test", "clinician"}, {clinicB, "b@other.test", "clinic_admin"}, {clinicB, "docb@other.test", "clinician"},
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
	admA, doc, doc2, admB := tokenOf("a@srm.test"), tokenOf("doc@srm.test"), tokenOf("doc2@srm.test"), tokenOf("b@other.test")
	_ = strings.Contains
	var docID, doc2ID, docBID string
	must(t, owner.QueryRow(ctx, `select (select id::text from staff where email = 'doc@srm.test'), (select id::text from staff where email = 'doc2@srm.test'), (select id::text from staff where email = 'docb@other.test')`).Scan(&docID, &doc2ID, &docBID))
	enrol := func(tok, name string) string {
		code, out := call("POST", "/v1/patients", tok, map[string]string{"display_name": name, "date_of_birth": "1990-01-01", "pin": "4826", "language": "ta"})
		if code != 201 {
			t.Fatal("enrol", code, out)
		}
		return out["id"].(string)
	}
	p1, p2 := enrol(admA, "Arul"), enrol(doc2, "Bhavani")
	must(t, noErr(owner.Exec(ctx, `insert into alerts (clinic_id, patient_id, kind) values ($1, $2, 'not_well'), ($1, $3, 'not_well')`, clinicA, p1, p2)))
	names := func(tok string) []string {
		code, out := call("GET", "/v1/patients", tok, nil)
		if code != 200 {
			t.Fatal(code)
		}
		var n []string
		for _, x := range out["patients"].([]any) {
			n = append(n, x.(map[string]any)["display_name"].(string))
		}
		return n
	}
	openAlerts := func(tok string) (int, float64) {
		_, out := call("GET", "/v1/alerts", tok, nil)
		return len(out["alerts"].([]any)), out["open_total"].(float64)
	}

	t.Run("off by default: every clinician sees every patient", func(t *testing.T) {
		if n := names(doc); len(n) != 2 {
			t.Fatal(n)
		}
	})

	t.Run("on: clinicians see their own patients only", func(t *testing.T) {
		if code, _ := call("PUT", "/v1/clinic/access", doc, map[string]any{"assigned_only": true}); code != 403 {
			t.Fatal("clinicians cannot switch it", code)
		}
		if code, _ := call("PUT", "/v1/clinic/access", admA, map[string]any{"assigned_only": true}); code != 204 {
			t.Fatal(code)
		}
		if n := names(doc); len(n) != 0 {
			t.Fatal("nobody assigned yet", n)
		}
		if n := names(doc2); len(n) != 1 || n[0] != "Bhavani" {
			t.Fatal("a clinician sees the patient they enrolled", n)
		}
		if n := names(admA); len(n) != 2 {
			t.Fatal("the clinic admin sees everyone", n)
		}
		if code, _ := call("GET", "/v1/patients/"+p1+"/progress", doc, nil); code != 404 {
			t.Fatal("an unassigned patient's page is not found", code)
		}
		if n, total := openAlerts(doc); n != 0 || total != 0 {
			t.Fatal("no alerts of unassigned patients", n, total)
		}
		var aid int64
		must(t, owner.QueryRow(ctx, `select id from alerts where patient_id = $1`, p2).Scan(&aid))
		if code, _ := call("POST", "/v1/alerts/"+fmt.Sprint(aid)+"/acknowledge", doc, map[string]any{"note": "called the family"}); code != 404 {
			t.Fatal("nor can they close one", code)
		}
	})

	t.Run("assigning a patient", func(t *testing.T) {
		if code, _ := call("PUT", "/v1/patients/"+p1+"/assignments", doc, map[string]any{"staff_ids": []string{docID}}); code != 403 {
			t.Fatal("clinicians cannot assign", code)
		}
		if code, _ := call("PUT", "/v1/patients/"+p1+"/assignments", admA, map[string]any{"staff_ids": []string{docBID}}); code != 422 {
			t.Fatal("not another clinic's clinician", code)
		}
		if code, _ := call("PUT", "/v1/patients/"+p1+"/assignments", admB, map[string]any{"staff_ids": []string{}}); code != 404 {
			t.Fatal("another clinic's admin", code)
		}
		if code, _ := call("PUT", "/v1/patients/"+p1+"/assignments", admA, map[string]any{"staff_ids": []string{docID}}); code != 204 {
			t.Fatal(code)
		}
		if n := names(doc); len(n) != 1 || n[0] != "Arul" {
			t.Fatal(n)
		}
		if n, total := openAlerts(doc); n != 1 || total != 1 {
			t.Fatal("their patient's alert only", n, total)
		}
		code, out := call("GET", "/v1/patients/"+p1+"/assignments", admA, nil)
		cl, _ := out["clinicians"].([]any)
		if code != 200 || out["assigned_only"] != true || len(cl) != 2 {
			t.Fatal(code, out)
		}
		var action string
		must(t, owner.QueryRow(ctx, `select action from audit_log where entity = 'patient' and action like 'assign:%' order by id desc limit 1`).Scan(&action))
		if action != "assign:1" {
			t.Fatal(action)
		}
		_ = doc2ID
	})

	t.Run("alert emails go only to those who may see the patient (G-075)", func(t *testing.T) {
		// Need-to-know is on: Arul (p1) is assigned to doc; Bhavani (p2) was enrolled by doc2.
		must(t, noErr(owner.Exec(ctx, `delete from email_outbox`)))
		to := func(addr string) (n int) {
			must(t, owner.QueryRow(ctx, `select count(*) from email_outbox where to_addr = $1`, addr).Scan(&n))
			return
		}
		ptok, _ := auth.Issue([]byte("integration-secret-integration-secret"), auth.Principal{Subject: p1, Role: auth.RolePatient, ClinicID: clinicA, PatientID: p1}, time.Hour, time.Now())
		if code, _ := call("POST", "/v1/me/alerts", ptok, map[string]any{"kind": "not_well", "context": "home"}); code != 201 {
			t.Fatal("alert", code)
		}
		if to("a@srm.test") != 1 || to("doc@srm.test") != 1 || to("doc2@srm.test") != 0 {
			t.Fatal("urgent: the admin and the assigned clinician only", to("a@srm.test"), to("doc@srm.test"), to("doc2@srm.test"))
		}
		must(t, noErr(owner.Exec(ctx, `delete from email_outbox`)))
		must(t, noErr(owner.Exec(ctx, `update patients set created_at = now() - interval '20 days' where id = $1`, p2)))
		must(t, noErr(owner.Exec(ctx, `update clinics set missed_days = 3 where id = $1`, clinicA)))
		if _, err := mail.RaiseMissedDays(ctx, pool, 0, "https://portal.thelivu.test"); err != nil {
			t.Fatal(err)
		}
		if to("doc2@srm.test") != 1 || to("doc@srm.test") != 0 || to("a@srm.test") == 0 {
			t.Fatal("routine: the enrolling clinician and the admin, not the other clinician", to("doc2@srm.test"), to("doc@srm.test"), to("a@srm.test"))
		}
		if to("b@other.test") != 0 || to("docb@other.test") != 0 {
			t.Fatal("never another clinic")
		}
		// Leave no open alerts or settings behind for the next steps.
		must(t, noErr(owner.Exec(ctx, `delete from alerts where kind = 'missed_days'`)))
		must(t, noErr(owner.Exec(ctx, `update clinics set missed_days = null where id = $1`, clinicA)))
		must(t, noErr(owner.Exec(ctx, `delete from email_outbox`)))
	})

	t.Run("off again: everyone sees everyone", func(t *testing.T) {
		if code, _ := call("PUT", "/v1/clinic/access", admA, map[string]any{"assigned_only": false}); code != 204 {
			t.Fatal(code)
		}
		if n := names(doc); len(n) != 2 {
			t.Fatal(n)
		}
	})

	t.Run("a clinic requires two-factor of all its staff (G-107)", func(t *testing.T) {
		if code, _ := call("PUT", "/v1/clinic/access", admA, map[string]any{"require_2fa": true}); code != 204 {
			t.Fatal(code)
		}
		code, out := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": "doc@srm.test", "password": "correct horse battery"})
		if code != 200 || out["two_factor_required"] != true {
			t.Fatal("a clinician is told to set up two-factor", code, out)
		}
		tok := out["access_token"].(string)
		code, out = call("GET", "/v1/patients", tok, nil)
		if code != 403 || out["code"] != "two_factor_required" {
			t.Fatal("and can only set it up until they do", code, out)
		}
		if code, _ := call("GET", "/v1/auth/staff/2fa", tok, nil); code != 200 {
			t.Fatal("setting it up stays open", code)
		}
		code, out = call("POST", "/v1/auth/staff/login", "", map[string]string{"email": "b@other.test", "password": "correct horse battery"})
		if code != 200 || out["two_factor_required"] == true {
			t.Fatal("another clinic is not affected", out)
		}
		code, out = call("GET", "/v1/clinic/access", admA, nil)
		if out["require_2fa"] != true {
			t.Fatal(out)
		}
		if code, _ := call("PUT", "/v1/clinic/access", admA, map[string]any{"require_2fa": false}); code != 204 {
			t.Fatal(code)
		}
		code, out = call("POST", "/v1/auth/staff/login", "", map[string]string{"email": "doc@srm.test", "password": "correct horse battery"})
		if out["two_factor_required"] == true {
			t.Fatal("off again from the next sign-in", out)
		}
	})

	t.Run("routine alerts as a morning digest; not-well alerts at once (G-064)", func(t *testing.T) {
		if code, _ := call("PUT", "/v1/me/notifications", doc, map[string]any{"digest": true}); code != 204 {
			t.Fatal(code)
		}
		_, out := call("GET", "/v1/me/notifications", doc, nil)
		if out["digest"] != true || out["alerts"] != true {
			t.Fatal(out)
		}
		must(t, noErr(owner.Exec(ctx, `delete from email_outbox`)))
		must(t, noErr(owner.Exec(ctx, `insert into patients (clinic_id, thelivu_id, display_name, pin_hash, created_at) values ($1, 'SRM-0301-DG', 'Quiet', 'x', now() - interval '20 days')`, clinicA)))
		must(t, noErr(owner.Exec(ctx, `update clinics set missed_days = 3 where id = $1`, clinicA)))
		if _, err := mail.RaiseMissedDays(ctx, pool, 0, "https://portal.thelivu.test"); err != nil {
			t.Fatal(err)
		}
		count := func(addr string) (n int) {
			must(t, owner.QueryRow(ctx, `select count(*) from email_outbox where to_addr = $1`, addr).Scan(&n))
			return
		}
		if count("doc@srm.test") != 0 || count("a@srm.test") == 0 {
			t.Fatal("the digest chooser waits; others hear at once", count("doc@srm.test"), count("a@srm.test"))
		}
		ist := time.FixedZone("IST", 19800)
		early := time.Date(2026, 12, 11, 7, 30, 0, 0, ist)
		if n, err := mail.SendDigestsAt(ctx, pool, "https://portal.thelivu.test", early); err != nil || n != 0 {
			t.Fatal("not before 8 in the morning", n, err)
		}
		morning := time.Now().In(ist)
		if morning.Hour() < 8 {
			morning = morning.Add(time.Duration(8-morning.Hour()) * time.Hour)
		}
		if n, err := mail.SendDigestsAt(ctx, pool, "https://portal.thelivu.test", morning); err != nil || n != 1 {
			t.Fatal("one digest", n, err)
		}
		var body string
		must(t, owner.QueryRow(ctx, `select body from email_outbox where to_addr = 'doc@srm.test'`).Scan(&body))
		if !strings.Contains(body, "SRM-0301-DG: stopped playing") || strings.Contains(body, "Quiet") {
			t.Fatal("Thelivu IDs only", body)
		}
		if n, _ := mail.SendDigestsAt(ctx, pool, "https://portal.thelivu.test", morning); n != 0 {
			t.Fatal("once a day", n)
		}
		var pid string
		must(t, owner.QueryRow(ctx, `select id from patients where thelivu_id = 'SRM-0301-DG'`).Scan(&pid))
		ptok, _ := auth.Issue([]byte("integration-secret-integration-secret"), auth.Principal{Subject: pid, Role: auth.RolePatient, ClinicID: clinicA, PatientID: pid}, time.Hour, time.Now())
		before := count("doc@srm.test")
		if code, _ := call("POST", "/v1/me/alerts", ptok, map[string]any{"kind": "not_well", "context": "home"}); code != 201 {
			t.Fatal("alert", code)
		}
		if count("doc@srm.test") != before+1 {
			t.Fatal("not feeling well reaches the digest chooser at once")
		}
	})
}
