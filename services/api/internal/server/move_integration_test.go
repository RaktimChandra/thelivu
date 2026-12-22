package server

// Integration test for migration 0025: a likely duplicate enrolment is caught
// before it happens, and the owner moves a patient with their records to another
// clinic.
//
//   THELIVU_TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/postgres go test ./internal/server -run IntegrationMoveAndDuplicates -v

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

func TestIntegrationMoveAndDuplicates(t *testing.T) {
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
	rawCall := func(method, path, token string) (int, []byte, http.Header) {
		req, _ := http.NewRequest(method, ts.URL+path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		must(t, err)
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, b, res.Header
	}
	tokenOf := func(email string) string {
		code, out := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": email, "password": "correct horse battery"})
		if code != 200 {
			t.Fatalf("login %s: %d", email, code)
		}
		return out["access_token"].(string)
	}
	admA, admB, doc, root := tokenOf("a@srm.test"), tokenOf("b@other.test"), tokenOf("doc@srm.test"), tokenOf("root@thelivu.test")
	_ = strings.Contains
	enrol := func(tok, name, dob string, confirm bool) (int, map[string]any) {
		return call("POST", "/v1/patients", tok, map[string]any{"display_name": name, "date_of_birth": dob, "pin": "4826", "language": "ta", "confirm_duplicate": confirm})
	}
	var pid string

	t.Run("a likely duplicate is caught before enrolment (G-087)", func(t *testing.T) {
		code, out := enrol(doc, "Meena K.", "1990-02-03", false)
		if code != 201 {
			t.Fatal(code, out)
		}
		pid = out["id"].(string)
		code, out = enrol(doc, "meena k", "1990-11-30", false)
		m, _ := out["matches"].([]any)
		if code != 409 || out["code"] != "possible_duplicate" || len(m) != 1 || m[0].(map[string]any)["display_name"] != "Meena K." {
			t.Fatal("same name and birth year", code, out)
		}
		if code, _ := enrol(doc, "Meena K.", "1991-02-03", false); code != 201 {
			t.Fatal("another birth year is another person", code)
		}
		if code, _ := enrol(admB, "Meena K.", "1990-02-03", false); code != 201 {
			t.Fatal("another clinic's patient is not shown or counted", code)
		}
		if code, _ := enrol(doc, "Meena K", "1990-02-03", true); code != 201 {
			t.Fatal("confirmed after checking", code)
		}
	})

	t.Run("the owner moves a patient with their records (G-086)", func(t *testing.T) {
		must(t, noErr(owner.Exec(ctx, `insert into alerts (clinic_id, patient_id, kind) values ($1, $2, 'not_well')`, clinicA, pid)))
		must(t, noErr(owner.Exec(ctx, `insert into consents (clinic_id, patient_id, purpose, granted, version, recorded_by) select $1, $2, 'care', true, 'v1', id from staff where email = 'doc@srm.test'`, clinicA, pid)))
		if code, _ := call("POST", "/v1/patients/"+pid+"/move", admA, map[string]any{"clinic_id": clinicB, "reason": "moved to Bengaluru"}); code != 403 {
			t.Fatal("only the owner", code)
		}
		if code, _ := call("POST", "/v1/patients/"+pid+"/move", root, map[string]any{"clinic_id": clinicB, "reason": "x"}); code != 422 {
			t.Fatal("a reason is required", code)
		}
		if code, _ := call("POST", "/v1/patients/"+pid+"/move", root, map[string]any{"clinic_id": clinicA, "reason": "same clinic test"}); code != 422 {
			t.Fatal("not to the same clinic", code)
		}
		if code, out := call("POST", "/v1/patients/"+pid+"/move", root, map[string]any{"clinic_id": clinicB, "reason": "family moved to Bengaluru"}); code != 204 {
			t.Fatal(code, out)
		}
		var pc, ac, cc string
		var revoked bool
		must(t, owner.QueryRow(ctx, `select p.clinic_id::text, (select clinic_id::text from alerts where patient_id = p.id), (select clinic_id::text from consents where patient_id = p.id), p.tokens_valid_after is not null
			from patients p where p.id = $1`, pid).Scan(&pc, &ac, &cc, &revoked))
		if pc != clinicB || ac != clinicB || cc != clinicB || !revoked {
			t.Fatal("records follow the patient; the phone signs in again", pc, ac, cc, revoked)
		}
		if code, _ := call("GET", "/v1/patients/"+pid+"/progress", admA, nil); code != 404 {
			t.Fatal("the old clinic no longer sees them", code)
		}
		if code, _ := call("GET", "/v1/patients/"+pid+"/progress", admB, nil); code != 200 {
			t.Fatal("the new clinic does", code)
		}
		var n int
		must(t, owner.QueryRow(ctx, `select count(*) from audit_log where entity_id = $1 and action in ('move_out', 'move_in')`, pid).Scan(&n))
		if n != 2 {
			t.Fatal("both clinics' trails record it", n)
		}
	})

	t.Run("bulk enrolment from a spreadsheet (G-085)", func(t *testing.T) {
		rows := []map[string]string{
			{"display_name": "Kavya R", "date_of_birth": "1988-04-01", "sex": "female", "language": "ta"},
			{"display_name": "Sanjay P", "date_of_birth": "1979-12-20", "sex": "male", "language": "en"},
		}
		bad := append([]map[string]string{}, rows...)
		bad = append(bad, map[string]string{"display_name": "Teen", "date_of_birth": "2012-01-01"}, map[string]string{"display_name": "Kavya R.", "date_of_birth": "1988-09-09"})
		code, out := call("POST", "/v1/patients/bulk", doc, map[string]any{"patients": bad})
		probs, _ := out["rows"].([]any)
		if code != 422 || len(probs) != 2 {
			t.Fatal("every bad row listed, nothing enrolled", code, out)
		}
		var n int
		must(t, owner.QueryRow(ctx, `select count(*) from patients where display_name in ('Kavya R', 'Sanjay P')`).Scan(&n))
		if n != 0 {
			t.Fatal("all or nothing", n)
		}
		code, out = call("POST", "/v1/patients/bulk", doc, map[string]any{"patients": rows})
		got, _ := out["enrolled"].([]any)
		if code != 201 || len(got) != 2 {
			t.Fatal(code, out)
		}
		first := got[0].(map[string]any)
		pin := first["pin"].(string)
		if len(pin) != 5 {
			t.Fatal("a 5-digit PIN", pin)
		}
		if code, _ := call("POST", "/v1/auth/patient/login", "", map[string]string{"thelivu_id": first["thelivu_id"].(string), "pin": pin}); code != 200 {
			t.Fatal("the printed PIN signs in", code)
		}
		code, out = call("POST", "/v1/patients/bulk", doc, map[string]any{"patients": rows[:1]})
		if code != 409 || out["code"] != "possible_duplicate" {
			t.Fatal("sending the sheet twice is caught", code, out)
		}
		must(t, owner.QueryRow(ctx, `select count(*) from audit_log where action = 'create:bulk'`).Scan(&n))
		if n != 2 {
			t.Fatal("each enrolment audited", n)
		}
	})

	t.Run("data-quality report (G-068)", func(t *testing.T) {
		// The report groups by the day in India; set the records at midday yesterday
		// there, so a run just after midnight does not split them across two days.
		const noonYesterday = `((((now() at time zone 'Asia/Kolkata')::date - 1) + time '12:00') at time zone 'Asia/Kolkata')`
		var p2 string
		must(t, owner.QueryRow(ctx, `select id from patients where clinic_id = $1 and status = 'active' limit 1`, clinicA).Scan(&p2))
		ins := func(rt int, skew int) {
			must(t, noErr(owner.Exec(ctx, `insert into trials (event_id, clinic_id, patient_id, session_id, module_id, module_version, theme_id,
				level, idx, practice, outcome, correct, rt_ms, t_onset_ms, stimulus, response, recorded_at, schema_version, clock_skew_s)
				values (gen_random_uuid(), $1, $2, gen_random_uuid(), 'd1_catch_your_bus', '1.0.0', 'city', 1, 1, false, 'correct', true, $3, 100, '{}', '{}', `+noonYesterday+` - interval '1 hour', '1.0', $4)`,
				clinicA, p2, rt, skew)))
		}
		ins(90, 0)
		ins(900, 7200)
		ins(900, 0)
		s1, s2 := "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"
		must(t, noErr(owner.Exec(ctx, `insert into sessions (id, clinic_id, patient_id, started_at, ended_at) values
			($1, $3, $4, `+noonYesterday+` - interval '2 hours', `+noonYesterday+` - interval '90 minutes'), ($2, $3, $4, `+noonYesterday+` - interval '100 minutes', `+noonYesterday+` - interval '80 minutes')`, s1, s2, clinicA, p2)))
		code, out := call("GET", "/v1/data-quality?days=7", admA, nil)
		days, _ := out["days_with_findings"].([]any)
		if code != 200 || len(days) == 0 {
			t.Fatal(code, out)
		}
		d := days[0].(map[string]any)
		if d["fast"].(float64) != 1 || d["clock_corrected"].(float64) != 1 || d["overlapping_sessions"].(float64) != 1 {
			t.Fatal(d)
		}
		if code, out := call("GET", "/v1/data-quality", admB, nil); code != 200 || len(out["days_with_findings"].([]any)) != 0 {
			t.Fatal("another clinic sees none of it", code, out)
		}
		if code, _ := call("GET", "/v1/data-quality", doc, nil); code != 403 {
			t.Fatal("admins only", code)
		}
	})

	t.Run("monthly report for the clinic head (G-074, G-089)", func(t *testing.T) {
		month := time.Now().In(time.FixedZone("IST", 19800)).Format("2006-01")
		code, out := call("GET", "/v1/reports/monthly?month="+month, admA, nil)
		if code != 200 || out["clinic"] != "SRM MCH&RC" || out["month"] != month || out["still_training"] == nil {
			t.Fatal(code, out)
		}
		code, b, hdr := rawCall("GET", "/v1/reports/monthly?format=pdf&month="+month, admA)
		if code != 200 || !bytes.HasPrefix(b, []byte("%PDF")) || !strings.Contains(hdr.Get("Content-Disposition"), "Thelivu-monthly-SRM-MCH-RC-"+month) {
			t.Fatal(code, hdr)
		}
		if code, _ := call("GET", "/v1/reports/monthly?month="+month+"&clinic="+clinicA, admB, nil); code != 403 {
			t.Fatal("not another clinic's", code)
		}
		if code, _ := call("GET", "/v1/reports/monthly?month=2099-01", admA, nil); code != 422 {
			t.Fatal("not the future", code)
		}
		if code, _ := call("GET", "/v1/reports/monthly?month="+month, doc, nil); code != 403 {
			t.Fatal("admins only", code)
		}
	})
}
