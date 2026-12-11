package server

// End-to-end test against a real PostgreSQL: migrations, row-level security,
// sign-in, telemetry ingestion, clinic isolation, overrides and alerts.
//
//   THELIVU_TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/postgres go test ./internal/server -run Integration -v
//
// The URL must be a superuser on a throwaway database: the test recreates the schema.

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
	"github.com/RaktimChandra/thelivu/services/api/internal/migrate"
	"github.com/RaktimChandra/thelivu/services/api/migrations"
)

func TestIntegration(t *testing.T) {
	ownerURL := os.Getenv("THELIVU_TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("THELIVU_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	owner, err := pgx.Connect(ctx, ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close(ctx)
	for _, f := range []string{"0032_research_exports", "0031_monthly_report", "0030_data_quality", "0029_staff_self_service", "0028_alert_digest", "0027_security_events", "0026_clinic_2fa", "0025_patient_move_duplicates", "0024_need_to_know", "0023_shared_rate_limit", "0022_invoice_pdf_mail", "0021_audit_fields", "0020_performance_drop", "0019_client_errors", "0018_clinic_alerts_reminders", "0017_ops", "0016_billing_receipts", "0015_clock_app_version", "0014_invites_escalation_mail_health", "0013_invoice_periods", "0012_scale_indexes", "0011_blinding_pseudonyms_minors", "0010_billing", "0009_mail", "0008_patient_days", "0007_erasure", "0006_legal", "0005_two_factor", "0004_alert_ack", "0003_accounts", "0002_v2_events", "0001_init"} {
		down, _ := os.ReadFile("../../migrations/" + f + ".down.sql")
		_, _ = owner.Exec(ctx, string(down))
	}
	_, _ = owner.Exec(ctx, `drop table if exists schema_migrations`)
	if applied, err := migrate.Up(ctx, owner, migrations.FS); err != nil || len(applied) < 2 {
		t.Fatalf("migrate: %v %v", applied, err)
	}
	if again, err := migrate.Up(ctx, owner, migrations.FS); err != nil || len(again) != 0 {
		t.Fatalf("migrations must apply once: %v %v", again, err)
	}
	if _, err := owner.Exec(ctx, `alter role thelivu_app password 'app-test-pw'`); err != nil {
		t.Fatal(err)
	}
	// Seed two clinics, their admins and a platform admin.
	pw, _ := auth.HashSecret("correct horse battery")
	var clinicA, clinicB string
	must(t, owner.QueryRow(ctx, `insert into clinics (name, city) values ('SRM MCH&RC', 'Chennai') returning id`).Scan(&clinicA))
	must(t, owner.QueryRow(ctx, `insert into clinics (name, city) values ('Other Clinic', 'Madurai') returning id`).Scan(&clinicB))
	for _, s := range [][3]any{{clinicA, "a@srm.test", "clinic_admin"}, {clinicB, "b@other.test", "clinic_admin"}, {nil, "root@thelivu.test", "platform_admin"}} {
		_, err := owner.Exec(ctx, `insert into staff (clinic_id, email, name, role, password_hash) values ($1,$2,'Test',$3,$4)`, s[0], s[1], s[2], pw)
		must(t, err)
	}

	// The clinic admin is the study coordinator here: allowed to see and set arms (migration 0011).
	if _, err := owner.Exec(ctx, `update staff set unblinded = true where email = 'a@srm.test'`); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(ownerURL)
	u.User = url.UserPassword("thelivu_app", "app-test-pw")
	pool, err := pgxpool.New(ctx, u.String())
	must(t, err)
	defer pool.Close()
	cfg := config.Config{TokenSecret: []byte("integration-secret-integration-secret"), TokenTTL: time.Hour, PatientTTL: time.Hour}
	ts := httptest.NewServer(New(cfg, &db.DB{Pool: pool}, slog.New(slog.NewTextHandler(io.Discard, nil))).Handler())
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
	login := func(email string) string {
		code, out := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": email, "password": "correct horse battery"})
		if code != 200 {
			t.Fatalf("staff login %s: %d %v", email, code, out)
		}
		return out["access_token"].(string)
	}
	tokA, tokB, tokRoot := login("a@srm.test"), login("b@other.test"), login("root@thelivu.test")

	if code, _ := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": "a@srm.test", "password": "wrong"}); code != 401 {
		t.Fatalf("wrong password accepted: %d", code)
	}

	// R1: clinic A enrols a patient; the ID is derived from name + DOB.
	code, created := call("POST", "/v1/patients", tokA, map[string]string{
		"display_name": "Meena", "date_of_birth": "1990-12-04", "pin": "2468", "language": "ta", "study_arm": "intervention"})
	if code != 201 || !strings.HasPrefix(created["thelivu_id"].(string), "MEE-0412-") {
		t.Fatalf("create patient: %d %v", code, created)
	}
	tid, pid := created["thelivu_id"].(string), created["id"].(string)
	if code, _ := call("POST", "/v1/patients", tokRoot, map[string]string{"display_name": "X", "date_of_birth": "1990-01-01", "pin": "1234"}); code != 403 {
		t.Fatalf("platform admin must not enrol into a clinic directly: %d", code)
	}

	// Patient signs in (case/dash-insensitive ID) and uploads trials twice (idempotent).
	code, pl := call("POST", "/v1/auth/patient/login", "", map[string]string{"thelivu_id": strings.ToLower(strings.ReplaceAll(tid, "-", "")), "pin": "2468"})
	if code != 200 {
		t.Fatalf("patient login: %d %v", code, pl)
	}
	tokP := pl["access_token"].(string)
	session := "8a7b6c5d-4e3f-4a1b-9c8d-7e6f5a4b3c2d"
	now := time.Now().UTC().Format(time.RFC3339)
	trial := func(id, outcome string, ok bool, rt int) map[string]any {
		return map[string]any{"event_id": id, "session_id": session, "module_id": "d1_catch_your_bus", "module_version": "1.0.0",
			"theme_id": "city", "level": 3, "index": 0, "practice": false, "outcome": outcome, "correct": ok, "rt_ms": rt,
			"t_onset_ms": 100, "soft_goal_ms": 10000, "stair_success": ok, "stimulus": map[string]any{"rows": 6},
			"response": map[string]any{"row": 2}, "recorded_at": now, "schema_version": "1.0"}
	}
	batch := map[string]any{"trials": []any{
		trial("3f1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e6f", "correct", true, 2400),
		trial("4f1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e6f", "omission", false, -1),
	}}
	if code, out := call("POST", "/v1/telemetry/trials:batch", tokP, batch); code != 200 || out["inserted"].(float64) != 2 {
		t.Fatalf("ingest: %d %v", code, out)
	}
	if code, out := call("POST", "/v1/telemetry/trials:batch", tokP, batch); code != 200 || out["duplicates"].(float64) != 2 {
		t.Fatalf("re-ingest should be idempotent: %d %v", code, out)
	}
	if code, _ := call("POST", "/v1/telemetry/trials:batch", tokA, batch); code != 403 {
		t.Fatalf("staff must not post patient telemetry: %d", code)
	}

	// Clinic isolation (RLS): A sees the patient, B does not, platform admin does.
	count := func(tok string) int {
		code, out := call("GET", "/v1/patients", tok, nil)
		if code != 200 {
			t.Fatalf("list: %d %v", code, out)
		}
		return len(out["patients"].([]any))
	}
	if a, b, root := count(tokA), count(tokB), count(tokRoot); a != 1 || b != 0 || root != 1 {
		t.Fatalf("isolation broken: A=%d B=%d root=%d", a, b, root)
	}
	if code, _ := call("GET", "/v1/patients/"+pid+"/progress", tokB, nil); code != 404 {
		t.Fatalf("clinic B read clinic A progress: %d", code)
	}
	code, prog := call("GET", "/v1/patients/"+pid+"/progress?days=7", tokA, nil)
	if code != 200 || len(prog["days"].([]any)) != 1 || len(prog["modules"].([]any)) != 1 {
		t.Fatalf("progress: %d %v", code, prog)
	}

	// R16: clinician override reaches the patient's device; B cannot set one.
	ov := map[string]any{"level": 4, "locked": true, "reason": "Fatigue this week; hold level"}
	if code, _ := call("PUT", "/v1/patients/"+pid+"/modules/d1_catch_your_bus/override", tokB, ov); code != 404 {
		t.Fatalf("clinic B override on A's patient: %d", code)
	}
	if code, out := call("PUT", "/v1/patients/"+pid+"/modules/d1_catch_your_bus/override", tokA, ov); code != 204 {
		t.Fatalf("override: %d %v", code, out)
	}
	if code, out := call("GET", "/v1/me/overrides", tokP, nil); code != 200 || out["overrides"].(map[string]any)["d1_catch_your_bus"] == nil {
		t.Fatalf("my overrides: %d %v", code, out)
	}

	// Safety alert from the patient shows up for clinic A only.
	if code, _ := call("POST", "/v1/me/alerts", tokP, map[string]string{"kind": "not_well", "context": "game:d1_catch_your_bus"}); code != 201 {
		t.Fatalf("alert: %d", code)
	}
	_, al := call("GET", "/v1/alerts", tokA, nil)
	_, bl := call("GET", "/v1/alerts", tokB, nil)
	if len(al["alerts"].([]any)) != 1 || bl["alerts"] != nil && len(bl["alerts"].([]any)) != 0 {
		t.Fatalf("alerts A=%v B=%v", al, bl)
	}

	// API v2 (ADR-0009): block, strategy and transfer events; three outcomes kept apart.
	ev := func(id, typ string, data map[string]any) map[string]any {
		return map[string]any{"event_id": id, "session_id": session, "type": typ, "data": data, "recorded_at": now, "schema_version": "1.0"}
	}
	earlier := func(e map[string]any) map[string]any {
		e["recorded_at"] = time.Now().UTC().Add(-5 * time.Minute).Format(time.RFC3339)
		return e
	}
	events := map[string]any{"events": []any{
		earlier(ev("5a1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e01", "block", map[string]any{"module_id": "d1_catch_your_bus", "level": 3, "next_level": 3,
			"decision": "stay", "reason": "consolidating", "accuracy": 0.82, "fatigue": false})),
		ev("5a1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e02", "block", map[string]any{"module_id": "d1_catch_your_bus", "level": 3, "next_level": 4,
			"decision": "up", "reason": "stable_high_accuracy", "accuracy": 0.9, "fatigue": false}),
		ev("5a1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e03", "strategy_response", map[string]any{"module_id": "d1_catch_your_bus", "answer": "helped"}),
		ev("5a1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e04", "transfer_log", map[string]any{"module_id": "d1_catch_your_bus", "rating": "ok"}),
		ev("5a1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e05", "readiness", map[string]any{"text_scale": 1.15, "captions": false, "motor_factor": 1.2}),
		ev("5a1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e06", "hint", map[string]any{"module_id": "d1_find_on_shelf", "detail": "row"}),
	}}
	if code, out := call("POST", "/v1/events:batch", tokP, events); code != 200 || out["inserted"].(float64) != 6 {
		t.Fatalf("events: %d %v", code, out)
	}
	if code, out := call("POST", "/v1/events:batch", tokP, events); code != 200 || out["duplicates"].(float64) != 6 {
		t.Fatalf("events must be idempotent: %d %v", code, out)
	}
	// A batch with one invalid row: the valid rows are stored, the bad one is reported
	// and dropped, so a phone never retries an unstorable batch forever.
	mixed := map[string]any{"events": []any{
		ev("5a1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e07", "strategy_response", map[string]any{"module_id": "d1_catch_your_bus", "answer": "meh"}),
		ev("5a1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e08", "hint", map[string]any{"module_id": "d1_find_on_shelf", "detail": "row"}),
	}}
	code, out := call("POST", "/v1/events:batch", tokP, mixed)
	if code != 200 || out["inserted"].(float64) != 1 || len(out["rejected"].([]any)) != 1 || out["rejected"].([]any)[0].(map[string]any)["index"].(float64) != 0 {
		t.Fatalf("mixed event batch: %d %v", code, out)
	}
	badTrial := trial("9c1d2e3f-4a5b-4c6d-8e7f-0a1b2c3d4e99", "correct", true, 700)
	badTrial["session_id"] = ""
	code, out = call("POST", "/v1/telemetry/trials:batch", tokP, map[string]any{"trials": []any{badTrial}})
	if code != 200 || out["accepted"].(float64) != 0 || len(out["rejected"].([]any)) != 1 {
		t.Fatalf("trial with empty session must be reported, not block the batch: %d %v", code, out)
	}
	if code, _ := call("GET", "/v1/patients/"+pid+"/outcomes", tokB, nil); code != 404 {
		t.Fatalf("clinic B read A's outcomes: %d", code)
	}
	code, oc := call("GET", "/v1/patients/"+pid+"/outcomes", tokA, nil)
	if code != 200 {
		t.Fatalf("outcomes: %d %v", code, oc)
	}
	game := oc["game"].([]any)[0].(map[string]any)
	if game["blocks"].(float64) != 2 || game["next_level"].(float64) != 4 || game["last_decision"] != "up" {
		t.Fatalf("game outcome: %v", game)
	}
	if st := oc["strategy"].([]any)[0].(map[string]any); st["answers"].(map[string]any)["helped"].(float64) != 1 {
		t.Fatalf("strategy outcome: %v", st)
	}
	if tr := oc["transfer"].([]any)[0].(map[string]any); tr["logs"].(float64) != 1 {
		t.Fatalf("transfer outcome: %v", tr)
	}
	if oc["readiness"] == nil || oc["hints"].(float64) != 2 {
		t.Fatalf("readiness/hints: %v", oc)
	}

	// Research export: platform admin only, consent-gated, pseudonymised.
	if code, _ := call("GET", "/v1/research/trials?purpose=model_training&since=2020-01-01", tokA, nil); code != 403 {
		t.Fatalf("clinic admin must not export research data: %d", code)
	}
	code, ex := call("GET", "/v1/research/trials?recipient=Study+statistician&purpose=model_training&since=2020-01-01", tokRoot, nil)
	if code != 200 || ex["count"].(float64) != 0 {
		t.Fatalf("export without consent must be empty: %d %v", code, ex)
	}
	// Consent goes through the API: validated, clinic-scoped, audited.
	if code, _ := call("POST", "/v1/patients/"+pid+"/consents", tokA, map[string]any{"purpose": "model_training", "granted": true, "version": "v1; drop"}); code != 422 {
		t.Fatalf("bad consent version must be rejected: %d", code)
	}
	if code, _ := call("POST", "/v1/patients/"+pid+"/consents", tokB, map[string]any{"purpose": "model_training", "granted": true, "version": "v1"}); code != 404 {
		t.Fatalf("another clinic must not record consent: %d", code)
	}
	if code, _ := call("POST", "/v1/patients/"+pid+"/consents", tokA, map[string]any{"purpose": "model_training", "granted": true, "version": "SCARF-ICF-v1"}); code != 201 {
		t.Fatalf("record consent: %d", code)
	}
	code, ex = call("GET", "/v1/research/trials?recipient=Study+statistician&purpose=model_training&since=2020-01-01", tokRoot, nil)
	if dc, _ := ex["disclosure"].(map[string]any); dc == nil || dc["people"].(float64) != 1 || len(dc["warnings"].([]any)) == 0 {
		t.Fatalf("one person in the export is flagged for review (G-116): %v", ex["disclosure"])
	}
	if code != 200 || ex["count"].(float64) != 2 {
		t.Fatalf("export with consent: %d %v", code, ex)
	}
	row := ex["trials"].([]any)[0].(map[string]any)
	if !strings.HasPrefix(row["pseudonym"].(string), "P-") || row["display_name"] != nil || row["patient_id"] != nil {
		t.Fatalf("export is not de-identified: %v", row)
	}
	if code, _ := call("POST", "/v1/patients/"+pid+"/consents", tokA, map[string]any{"purpose": "model_training", "granted": false, "version": "SCARF-ICF-v1"}); code != 201 {
		t.Fatalf("withdraw consent: %d", code)
	}
	if code, hist := call("GET", "/v1/patients/"+pid+"/consents", tokA, nil); code != 200 || len(hist["consents"].([]any)) != 2 ||
		hist["consents"].([]any)[0].(map[string]any)["granted"] != false {
		t.Fatalf("consent history (newest first): %d %v", code, hist)
	}
	if _, ex = call("GET", "/v1/research/trials?recipient=Study+statistician&purpose=model_training&since=2020-01-01", tokRoot, nil); ex["count"].(float64) != 0 {
		t.Fatalf("withdrawn consent must stop export: %v", ex)
	}
	// The clinic sees which exports already held this patient's data, and who got
	// them, to pass the withdrawal on (G-115).
	if code, out := call("GET", "/v1/patients/"+pid+"/research-exports", tokA, nil); code != 200 || len(out["exports"].([]any)) != 1 ||
		out["exports"].([]any)[0].(map[string]any)["recipient"] != "Study statistician" {
		t.Fatalf("exports holding the patient's data: %d %v", code, out)
	}
	if code, _ := call("GET", "/v1/patients/"+pid+"/research-exports", tokB, nil); code != 404 {
		t.Fatalf("another clinic: %d", code)
	}
	if code, _ := call("GET", "/v1/research/trials?purpose=research&since=2020-01-01", tokRoot, nil); code != 422 {
		t.Fatalf("an export names who it is for: %d", code)
	}

	// Belt and braces: even raw SQL as the app role with clinic B's context sees nothing.
	var n int
	var staffB string
	must(t, owner.QueryRow(ctx, `select id from staff where email = 'b@other.test'`).Scan(&staffB))
	err = (&db.DB{Pool: pool}).Tx(ctx, auth.Principal{Role: auth.RoleClinicAdmin, ClinicID: clinicB, Subject: staffB, IssuedAt: time.Now().Unix()}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select (select count(*) from trials) + (select count(*) from app_events)`).Scan(&n)
	})
	if err != nil || n != 0 {
		t.Fatalf("raw RLS probe: n=%d err=%v", n, err)
	}
	var audits int
	must(t, owner.QueryRow(ctx, `select count(*) from audit_log where clinic_id = $1`, clinicA).Scan(&audits))
	if audits < 3 {
		t.Fatalf("expected audit entries, got %d", audits)
	}

	// Safety alerts: acknowledged with a note, by the patient's clinic only, once.
	code, ack := call("GET", "/v1/alerts", tokA, nil)
	if code != 200 || len(ack["alerts"].([]any)) == 0 {
		t.Fatalf("alerts: %d %v", code, ack)
	}
	aid := fmt.Sprint(int64(ack["alerts"].([]any)[0].(map[string]any)["id"].(float64)))
	if code, _ := call("POST", "/v1/alerts/"+aid+"/acknowledge", tokA, map[string]string{"note": "x"}); code != 422 {
		t.Fatalf("empty ack note accepted: %d", code)
	}
	if code, _ := call("POST", "/v1/alerts/"+aid+"/acknowledge", tokB, map[string]string{"note": "Called the patient"}); code != 404 {
		t.Fatalf("other clinic acknowledged our alert: %d", code)
	}
	if code, _ := call("POST", "/v1/alerts/abc/acknowledge", tokA, map[string]string{"note": "Called the patient"}); code != 404 {
		t.Fatalf("non-numeric alert id: %d", code)
	}
	if code, _ := call("POST", "/v1/alerts/"+aid+"/acknowledge", tokA, map[string]string{"note": "Called the patient; feeling better"}); code != 204 {
		t.Fatalf("acknowledge alert: %d", code)
	}
	if code, _ := call("POST", "/v1/alerts/"+aid+"/acknowledge", tokA, map[string]string{"note": "again"}); code != 404 {
		t.Fatalf("alert acknowledged twice: %d", code)
	}

	// Access request: a full export of one patient, own clinic only; audit trail for admins.
	if code, _ := call("GET", "/v1/patients/"+pid+"/export", tokB, nil); code != 404 {
		t.Fatalf("other clinic exported our patient: %d", code)
	}
	code, exp := call("GET", "/v1/patients/"+pid+"/export", tokA, nil)
	if code != 200 || exp["patient"].(map[string]any)["thelivu_id"] != tid || len(exp["trials"].([]any)) != 2 || exp["patient"].(map[string]any)["pin_hash"] != nil {
		t.Fatalf("patient export: %d %v", code, exp["patient"])
	}
	code, au := call("GET", "/v1/audit?limit=5", tokA, nil)
	if code != 200 || len(au["entries"].([]any)) != 5 || au["entries"].([]any)[0].(map[string]any)["action"] != "export" {
		t.Fatalf("audit trail: %d %v", code, au)
	}
	if code, _ := call("GET", "/v1/audit", tokP, nil); code != 403 {
		t.Fatalf("patients must not read the audit trail: %d", code)
	}

	// ---------------------------------------------------------------- accounts (0003)
	// Revocation: the clinic signs out the patient's devices; the old token stops at once.
	if code, _ := call("GET", "/v1/me/overrides", tokP, nil); code != 200 {
		t.Fatalf("patient token before sign-out: %d", code)
	}
	if code, _ := call("POST", "/v1/patients/"+pid+"/sign-out-devices", tokB, nil); code != 404 {
		t.Fatalf("other clinic must not sign out our patient: %d", code)
	}
	if code, _ := call("POST", "/v1/patients/"+pid+"/sign-out-devices", tokA, nil); code != 204 {
		t.Fatalf("sign out devices: %d", code)
	}
	if code, _ := call("GET", "/v1/me/overrides", tokP, nil); code != 401 {
		t.Fatalf("revoked patient token still works: %d", code)
	}
	time.Sleep(1100 * time.Millisecond) // new sign-ins are valid from the next second
	// PIN reset by the clinic: old PIN fails, new PIN works; paused patient cannot sign in.
	if code, _ := call("PATCH", "/v1/patients/"+pid, tokA, map[string]any{"pin": "1111"}); code != 422 {
		t.Fatalf("weak PIN must be rejected: %d", code)
	}
	if code, _ := call("PATCH", "/v1/patients/"+pid, tokA, map[string]any{"pin": "12a4"}); code != 422 {
		t.Fatalf("bad PIN must be rejected: %d", code)
	}
	if code, _ := call("PATCH", "/v1/patients/"+pid, tokA, map[string]any{"pin": "9753"}); code != 204 {
		t.Fatalf("reset PIN: %d", code)
	}
	if code, _ := call("POST", "/v1/auth/patient/login", "", map[string]string{"thelivu_id": tid, "pin": "2468"}); code != 401 {
		t.Fatalf("old PIN still works: %d", code)
	}
	code, pl = call("POST", "/v1/auth/patient/login", "", map[string]string{"thelivu_id": tid, "pin": "9753"})
	if code != 200 {
		t.Fatalf("new PIN: %d %v", code, pl)
	}
	tokP2 := pl["access_token"].(string)
	if code, _ := call("PATCH", "/v1/patients/"+pid, tokA, map[string]any{"status": "paused"}); code != 204 {
		t.Fatalf("pause patient: %d", code)
	}
	if code, _ := call("GET", "/v1/me/overrides", tokP2, nil); code != 401 {
		t.Fatalf("paused patient token still works: %d", code)
	}
	if code, _ := call("POST", "/v1/auth/patient/login", "", map[string]string{"thelivu_id": tid, "pin": "9753"}); code != 401 {
		t.Fatalf("paused patient can still sign in: %d", code)
	}
	if code, _ := call("PATCH", "/v1/patients/"+pid, tokA, map[string]any{"status": "active"}); code != 204 {
		t.Fatalf("reactivate patient: %d", code)
	}

	// Staff: clinic admin adds a clinician to their own clinic only; weak passwords rejected.
	if code, _ := call("POST", "/v1/staff", tokA, map[string]any{"email": "c@srm.test", "name": "Clin", "role": "clinician", "password": "short"}); code != 422 {
		t.Fatalf("weak password accepted: %d", code)
	}
	if code, _ := call("POST", "/v1/staff", tokA, map[string]any{"email": "x@srm.test", "name": "X", "role": "platform_admin", "password": "long enough password"}); code != 422 {
		t.Fatalf("clinic admin must not create a platform admin: %d", code)
	}
	if code, _ := call("POST", "/v1/staff", tokA, map[string]any{"clinic_id": clinicB, "email": "x@srm.test", "name": "Xavier", "role": "clinician", "password": "long enough password"}); code != 403 {
		t.Fatalf("clinic admin must not add staff to another clinic: %d", code)
	}
	code, st := call("POST", "/v1/staff", tokA, map[string]any{"email": "c@srm.test", "name": "Clin", "role": "clinician", "password": "first password 1"})
	if code != 201 {
		t.Fatalf("create clinician: %d %v", code, st)
	}
	cid := st["id"].(string)
	if code, _ := call("POST", "/v1/staff", tokA, map[string]any{"email": "c@srm.test", "name": "Again", "role": "clinician", "password": "first password 1"}); code != 409 {
		t.Fatalf("duplicate email: %d", code)
	}
	if code, list := call("GET", "/v1/staff", tokB, nil); code != 200 || len(list["staff"].([]any)) != 1 {
		t.Fatalf("clinic B sees only its own staff: %d %v", code, list)
	}
	code, cl := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": "c@srm.test", "password": "first password 1"})
	if code != 200 {
		t.Fatalf("clinician login: %d", code)
	}
	tokC := cl["access_token"].(string)
	if code, _ := call("GET", "/v1/staff", tokC, nil); code != 403 {
		t.Fatalf("clinicians do not manage staff: %d", code)
	}
	// A clinician changes their own password (RLS would not let them update staff rows).
	if code, _ := call("POST", "/v1/auth/staff/password", tokC, map[string]string{"current_password": "wrong one here", "new_password": "second password 2"}); code != 401 {
		t.Fatalf("password change with wrong current: %d", code)
	}
	code, np := call("POST", "/v1/auth/staff/password", tokC, map[string]string{"current_password": "first password 1", "new_password": "second password 2"})
	if code != 200 {
		t.Fatalf("change password: %d %v", code, np)
	}
	tokC2 := np["access_token"].(string)
	if code, _ := call("GET", "/v1/patients", tokC2, nil); code != 200 {
		t.Fatalf("fresh token after password change: %d", code)
	}
	if code, _ := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": "c@srm.test", "password": "second password 2"}); code != 200 {
		t.Fatalf("login with new password: %d", code)
	}
	// Disable: immediate, and the person cannot sign in again.
	if code, _ := call("POST", "/v1/staff/"+cid+"/disable", tokB, nil); code != 404 {
		t.Fatalf("other clinic must not disable our staff: %d", code)
	}
	if code, _ := call("POST", "/v1/staff/"+cid+"/disable", tokA, nil); code != 204 {
		t.Fatalf("disable clinician: %d", code)
	}
	if code, _ := call("GET", "/v1/patients", tokC2, nil); code != 401 {
		t.Fatalf("disabled clinician's token still works: %d", code)
	}
	if code, _ := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": "c@srm.test", "password": "second password 2"}); code != 401 {
		t.Fatalf("disabled clinician can still sign in: %d", code)
	}

	// Clinics: platform admin onboards a subscriber and can suspend one (everyone in it is cut off).
	if code, _ := call("POST", "/v1/clinics", tokA, map[string]any{"name": "New Clinic", "city": "Salem", "plan": "trial"}); code != 403 {
		t.Fatalf("clinic admin must not create clinics: %d", code)
	}
	code, nc := call("POST", "/v1/clinics", tokRoot, map[string]any{"name": "New Clinic", "city": "Salem", "plan": "trial"})
	if code != 201 {
		t.Fatalf("create clinic: %d %v", code, nc)
	}
	if code, cs := call("GET", "/v1/clinics", tokRoot, nil); code != 200 || len(cs["clinics"].([]any)) != 3 {
		t.Fatalf("list clinics: %d %v", code, cs)
	}
	if code, _ := call("PUT", "/v1/clinics/"+clinicB+"/status", tokRoot, map[string]string{"status": "suspended"}); code != 204 {
		t.Fatalf("suspend clinic: %d", code)
	}
	if code, _ := call("GET", "/v1/patients", tokB, nil); code != 401 {
		t.Fatalf("suspended clinic's staff still have access: %d", code)
	}
	if code, _ := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": "b@other.test", "password": "correct horse battery"}); code != 401 {
		t.Fatalf("suspended clinic's staff can still sign in: %d", code)
	}

	// ---------------------------------------------------------------- two-factor (0005)
	code, st2 := call("GET", "/v1/auth/staff/2fa", tokA, nil)
	if code != 200 || st2["enabled"] != false {
		t.Fatalf("2fa status: %d %v", code, st2)
	}
	code, su := call("POST", "/v1/auth/staff/2fa/setup", tokA, nil)
	if code != 200 || !strings.HasPrefix(su["otpauth_uri"].(string), "otpauth://totp/Thelivu:a@srm.test?") {
		t.Fatalf("2fa setup: %d %v", code, su)
	}
	secret := su["secret"].(string)
	if code, _ := call("POST", "/v1/auth/staff/2fa/confirm", tokA, map[string]string{"code": "000000"}); code != 422 {
		t.Fatalf("wrong code accepted at set-up: %d", code)
	}
	nowStep := time.Now().Unix() / 30
	c0, _ := auth.TOTPCode(secret, nowStep)
	if code, _ := call("POST", "/v1/auth/staff/2fa/confirm", tokA, map[string]string{"code": c0}); code != 200 {
		t.Fatalf("confirm 2fa: %d", code)
	}
	var sealed string
	must(t, owner.QueryRow(ctx, `select totp_secret from staff where email = 'a@srm.test'`).Scan(&sealed))
	if strings.Contains(sealed, secret) {
		t.Fatal("two-factor secret stored in clear")
	}
	if code, _ := call("POST", "/v1/auth/staff/2fa/setup", tokA, nil); code != 409 {
		t.Fatalf("set-up while on must be refused: %d", code)
	}
	code, lo := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": "a@srm.test", "password": "correct horse battery"})
	if code != 401 || lo["code"] != "otp_required" {
		t.Fatalf("password alone must ask for a code: %d %v", code, lo)
	}
	if code, _ := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": "a@srm.test", "password": "correct horse battery", "otp": c0}); code != 401 {
		t.Fatalf("a used code must not work again: %d", code)
	}
	c1, _ := auth.TOTPCode(secret, nowStep+1)
	code, lo = call("POST", "/v1/auth/staff/login", "", map[string]string{"email": "a@srm.test", "password": "correct horse battery", "otp": c1})
	if code != 200 || lo["two_factor"] != true {
		t.Fatalf("login with code: %d %v", code, lo)
	}
	// Enforcement: with the admin rule on, an admin without two-factor can only set it up.
	strict := httptest.NewServer(New(config.Config{TokenSecret: cfg.TokenSecret, TokenTTL: time.Hour, PatientTTL: time.Hour, RequireAdmin2FA: true},
		&db.DB{Pool: pool}, slog.New(slog.NewTextHandler(io.Discard, nil))).Handler())
	defer strict.Close()
	strictCall := func(method, path, token string) int {
		req, _ := http.NewRequest(method, strict.URL+path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		must(t, err)
		res.Body.Close()
		return res.StatusCode
	}
	if c := strictCall("GET", "/v1/clinics", tokRoot); c != 403 {
		t.Fatalf("admin without two-factor reached data: %d", c)
	}
	if c := strictCall("GET", "/v1/auth/staff/2fa", tokRoot); c != 200 {
		t.Fatalf("admin without two-factor must reach set-up: %d", c)
	}
	if c := strictCall("GET", "/v1/patients", lo["access_token"].(string)); c != 200 {
		t.Fatalf("admin with two-factor refused: %d", c)
	}
	// Lost phone: the platform admin resets it; the person signs in with the password again.
	if code, _ := call("POST", "/v1/staff/"+staffAID(t, ctx, owner)+"/reset-2fa", tokRoot, nil); code != 204 {
		t.Fatalf("reset 2fa: %d", code)
	}
	code, relog := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": "a@srm.test", "password": "correct horse battery"})
	if code != 200 {
		t.Fatalf("login after reset: %d", code)
	}
	tokA = relog["access_token"].(string)

	// ---------------------------------------------------------------- legal (0006)
	code, tp := call("GET", "/v1/legal/templates", tokRoot, nil)
	if code != 200 || len(tp["templates"].([]any)) < 7 {
		t.Fatalf("templates: %d %v", code, tp)
	}
	if code, _ := call("GET", "/v1/legal/templates", tokA, nil); code != 403 {
		t.Fatalf("clinic admin must not manage templates: %d", code)
	}
	fill := func(kind, lang string) string {
		for _, x := range tp["templates"].([]any) {
			m := x.(map[string]any)
			if m["kind"] == kind && m["language"] == lang {
				body := m["body"].(string)
				for _, ph := range []string{"OWNER_NAME", "RETENTION", "HOSTING_REGION", "GRIEVANCE_CONTACT", "GRIEVANCE_DAYS",
					"PLAN", "FEES", "PAYMENT_TERMS", "NOTICE_DAYS", "AVAILABILITY", "EXPORT_DAYS", "LIABILITY_CLAUSE", "JURISDICTION_CITY",
					"SUBPROCESSOR_NOTICE_DAYS", "HOSTING_PROVIDER"} {
					body = strings.ReplaceAll(body, "{{"+ph+"}}", "test value")
				}
				return body
			}
		}
		t.Fatalf("no template %s/%s", kind, lang)
		return ""
	}
	mk := func(kind, lang, body string) string {
		code, d := call("POST", "/v1/legal/documents", tokRoot, map[string]string{"kind": kind, "language": lang, "version": "2026-12", "title": kind, "body": body})
		if code != 201 {
			t.Fatalf("create %s: %d %v", kind, code, d)
		}
		return d["id"].(string)
	}
	// Placeholders block publishing.
	raw := mk("clinic_agreement", "en", "# Agreement\n\nBetween {{OWNER_NAME}} and the clinic, plan {{PLAN}}.")
	if code, pr := call("POST", "/v1/legal/documents/"+raw+"/publish", tokRoot, nil); code != 422 || !strings.Contains(pr["detail"].(string), "{{OWNER_NAME}}") {
		t.Fatalf("publish with placeholders: %d %v", code, pr)
	}
	if code, _ := call("PUT", "/v1/legal/documents/"+raw, tokRoot, map[string]string{"version": "2026-12", "title": "Clinic agreement", "body": fill("clinic_agreement", "en")}); code != 204 {
		t.Fatalf("edit draft: %d", code)
	}
	terms := mk("staff_terms", "en", fill("staff_terms", "en"))
	if code, g := call("GET", "/v1/legal/documents/"+raw, tokRoot, nil); code != 200 || len(g["placeholders"].([]any)) != 0 || g["document"].(map[string]any)["status"] != "draft" {
		t.Fatalf("owner reads a filled draft: %d %v", code, g["placeholders"])
	}
	if code, _ := call("GET", "/v1/legal/documents/"+raw, tokA, nil); code != 404 {
		t.Fatalf("staff must not read drafts: %d", code)
	}
	if code, _ := call("GET", "/readyz", "", nil); code != 200 {
		t.Fatalf("readyz: %d", code)
	}
	if code, _ := call("GET", "/v1/patients", tokA, nil); code != 200 {
		t.Fatalf("drafts must not gate anyone: %d", code)
	}
	if code, l := call("GET", "/v1/legal/documents", tokA, nil); code != 200 || len(l["documents"].([]any)) != 0 {
		t.Fatalf("staff must not see drafts: %d %v", code, l)
	}
	for _, id := range []string{raw, terms} {
		if code, _ := call("POST", "/v1/legal/documents/"+id+"/publish", tokRoot, nil); code != 204 {
			t.Fatalf("publish: %d", code)
		}
	}
	if code, _ := call("PUT", "/v1/legal/documents/"+terms, tokRoot, map[string]string{"version": "2026-12", "title": "x x x", "body": "changed after publishing, long enough"}); code != 409 {
		t.Fatalf("published documents must not change: %d", code)
	}
	code, gate := call("GET", "/v1/patients", tokA, nil)
	if code != 403 || gate["code"] != "agreements_required" {
		t.Fatalf("published agreements must gate clinic staff: %d %v", code, gate)
	}
	code, pend := call("GET", "/v1/legal/pending", tokA, nil)
	if code != 200 || len(pend["pending"].([]any)) != 2 {
		t.Fatalf("pending: %d %v", code, pend)
	}
	for _, x := range pend["pending"].([]any) {
		id := x.(map[string]any)["id"].(string)
		if code, _ := call("POST", "/v1/legal/accept", tokA, map[string]string{"document_id": id}); code != 204 {
			t.Fatalf("accept %s: %d", x.(map[string]any)["kind"], code)
		}
	}
	if code, _ := call("GET", "/v1/patients", tokA, nil); code != 200 {
		t.Fatalf("after accepting, work continues: %d", code)
	}
	if code, g := call("GET", "/v1/legal/documents/"+terms, tokA, nil); code != 200 || !strings.Contains(g["document"].(map[string]any)["body"].(string), "2026-12") {
		t.Fatalf("staff read published terms with version filled: %d", code)
	}
	if code, acc := call("GET", "/v1/legal/acceptances", tokRoot, nil); code != 200 || len(acc["acceptances"].([]any)) != 2 {
		t.Fatalf("acceptances: %d %v", code, acc)
	}
	// Patient: notice in their language, acknowledgement, optional choices.
	notice := mk("patient_notice", "ta", fill("patient_notice", "ta"))
	if code, _ := call("POST", "/v1/legal/documents/"+notice+"/publish", tokRoot, nil); code != 204 {
		t.Fatalf("publish notice: %d", code)
	}
	_, pl2 := call("POST", "/v1/auth/patient/login", "", map[string]string{"thelivu_id": tid, "pin": "9753"})
	tokP3 := pl2["access_token"].(string)
	code, ml := call("GET", "/v1/me/legal", tokP3, nil)
	if code != 200 || ml["acknowledged"] != false || ml["notice"].(map[string]any)["language"] != "ta" || !strings.Contains(ml["notice"].(map[string]any)["body"].(string), "2026-12") ||
		!strings.Contains(ml["notice"].(map[string]any)["body"].(string), "SRM MCH&RC") || strings.Contains(ml["notice"].(map[string]any)["body"].(string), "{{") {
		t.Fatalf("my legal: %d %v", code, ml["acknowledged"])
	}
	if code, _ := call("POST", "/v1/me/legal/accept", tokP3, map[string]any{"document_id": notice, "choices": map[string]bool{"care": false}}); code != 422 {
		t.Fatalf("a patient must not change 'care' in the app: %d", code)
	}
	if code, _ := call("POST", "/v1/me/legal/accept", tokP3, map[string]any{"document_id": raw, "choices": map[string]bool{}}); code != 404 {
		t.Fatalf("patients acknowledge only the notice: %d", code)
	}
	if code, _ := call("POST", "/v1/me/legal/accept", tokP3, map[string]any{"document_id": notice, "choices": map[string]bool{"research": true}}); code != 204 {
		t.Fatalf("acknowledge notice: %d", code)
	}
	code, ml = call("GET", "/v1/me/legal", tokP3, nil)
	if ml["acknowledged"] != true || ml["choices"].(map[string]any)["research"] != true {
		t.Fatalf("after acknowledging: %v", ml)
	}
	if code, _ := call("POST", "/v1/me/legal/accept", tokP3, map[string]any{"document_id": notice, "choices": map[string]bool{"research": false}}); code != 204 {
		t.Fatalf("withdraw in app: %d", code)
	}
	var appRows int
	must(t, owner.QueryRow(ctx, `select count(*) from consents where patient_id = $1 and method = 'app' and purpose = 'research'`, pid).Scan(&appRows))
	if appRows != 2 {
		t.Fatalf("expected a grant and a withdrawal recorded from the app, got %d", appRows)
	}
	// Consent given by a representative needs their name; witness recorded.
	if code, _ := call("POST", "/v1/patients/"+pid+"/consents", tokA, map[string]any{"purpose": "care", "granted": true, "version": "ICF-v1", "given_by": "representative"}); code != 422 {
		t.Fatalf("representative without a name: %d", code)
	}
	if code, _ := call("POST", "/v1/patients/"+pid+"/consents", tokA, map[string]any{"purpose": "care", "granted": true, "version": "ICF-v1",
		"given_by": "representative", "representative": "Lakshmi (mother)", "witness": "R. Kumar"}); code != 201 {
		t.Fatalf("consent by representative: %d", code)
	}
	if code, h := call("GET", "/v1/patients/"+pid+"/consents", tokA, nil); code != 200 || h["consents"].([]any)[0].(map[string]any)["representative"] != "Lakshmi (mother)" {
		t.Fatalf("consent history with representative: %d %v", code, h)
	}

	if code, exp := call("GET", "/v1/patients/"+pid+"/export", tokA, nil); code != 200 || len(exp["notices_acknowledged"].([]any)) != 2 {
		t.Fatalf("access-request export must include the notice acknowledgements: %d %v", code, exp["notices_acknowledged"])
	}

	// ---------------------------------------------------------------- monitoring and erasure (0007)
	code, roster := call("GET", "/v1/patients", tokRoot, nil)
	if code != 200 || roster["patients"].([]any)[0].(map[string]any)["clinic_name"] == "" {
		t.Fatalf("owner roster shows each patient's clinic: %d %v", code, roster)
	}
	code, act := call("GET", "/v1/patients/"+pid+"/activity?days=30", tokA, nil)
	if code != 200 {
		t.Fatalf("activity: %d %v", code, act)
	}
	kinds := map[string]int{}
	for _, x := range act["items"].([]any) {
		kinds[x.(map[string]any)["kind"].(string)]++
	}
	for _, k := range []string{"block", "strategy_response", "consent", "alert", "override", "staff_action", "legal"} {
		if kinds[k] == 0 {
			t.Fatalf("activity lacks %s: %v", k, kinds)
		}
	}
	if code, _ := call("PUT", "/v1/clinics/"+clinicB+"/status", tokRoot, map[string]string{"status": "active"}); code != 204 {
		t.Fatalf("reactivate clinic: %d", code)
	}
	_, lb := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": "b@other.test", "password": "correct horse battery"})
	tokB = lb["access_token"].(string)
	_, pb := call("GET", "/v1/legal/pending", tokB, nil)
	for _, x := range pb["pending"].([]any) {
		if code, _ := call("POST", "/v1/legal/accept", tokB, map[string]string{"document_id": x.(map[string]any)["id"].(string)}); code != 204 {
			t.Fatalf("clinic B accepts: %d", code)
		}
	}
	if code, _ := call("GET", "/v1/patients/"+pid+"/activity", tokB, nil); code != 404 {
		t.Fatalf("other clinic's patient activity must be hidden: %d", code)
	}
	// A clinician's RLS no longer allows deleting training data, even with raw SQL.
	var staffC string
	must(t, owner.QueryRow(ctx, `select id from staff where email = 'c@srm.test'`).Scan(&staffC))
	var deleted int64
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// RLS context of a clinician of clinic A (the account check is not the point here).
		if _, err := tx.Exec(ctx, `select set_config('app.role', 'clinician', true), set_config('app.clinic_id', $1, true), set_config('app.user_id', $2, true)`, clinicA, staffC); err != nil {
			return err
		}
		var visible int
		if err := tx.QueryRow(ctx, `select count(*) from trials where patient_id = $1`, pid).Scan(&visible); err != nil || visible == 0 {
			return fmt.Errorf("clinician should see the trials: %d %v", visible, err)
		}
		tag, err := tx.Exec(ctx, `delete from trials where patient_id = $1`, pid)
		deleted = tag.RowsAffected()
		if err != nil {
			return err
		}
		tag, err = tx.Exec(ctx, `delete from consents where patient_id = $1`, pid)
		deleted += tag.RowsAffected()
		return err
	})
	if err != nil || deleted != 0 {
		t.Fatalf("clinician delete must touch nothing: n=%d err=%v", deleted, err)
	}
	// Erasure: only a withdrawn patient, only an admin; final.
	if code, _ := call("POST", "/v1/patients/"+pid+"/erase", tokA, map[string]string{"mode": "all", "reason": "patient asked"}); code != 409 {
		t.Fatalf("erasing an active patient must be refused: %d", code)
	}
	if code, _ := call("POST", "/v1/patients/"+pid+"/erase", tokA, map[string]string{"mode": "everything", "reason": "patient asked"}); code != 422 {
		t.Fatalf("bad mode: %d", code)
	}
	if code, _ := call("PATCH", "/v1/patients/"+pid, tokA, map[string]string{"status": "withdrawn"}); code != 204 {
		t.Fatalf("withdraw: %d", code)
	}
	if code, _ := call("POST", "/v1/patients/"+pid+"/erase", tokB, map[string]string{"mode": "all", "reason": "patient asked"}); code != 404 {
		t.Fatalf("other clinic cannot erase: %d", code)
	}
	code, er := call("POST", "/v1/patients/"+pid+"/erase", tokA, map[string]string{"mode": "all", "reason": "patient asked in writing"})
	if code != 200 || er["trials_deleted"].(float64) < 1 {
		t.Fatalf("erase: %d %v", code, er)
	}
	var left, consentsLeft int
	var name string
	must(t, owner.QueryRow(ctx, `select (select count(*) from trials where patient_id = $1) + (select count(*) from app_events where patient_id = $1)
		+ (select count(*) from sessions where patient_id = $1), (select count(*) from consents where patient_id = $1),
		(select display_name from patients where id = $1)`, pid).Scan(&left, &consentsLeft, &name))
	if left != 0 || consentsLeft == 0 || name != "Erased participant" {
		t.Fatalf("after erasure: data=%d consents=%d name=%q", left, consentsLeft, name)
	}
	if code, _ := call("PATCH", "/v1/patients/"+pid, tokA, map[string]string{"status": "active"}); code != 409 {
		t.Fatalf("an erased patient cannot be reactivated: %d", code)
	}
	if code, _ := call("POST", "/v1/auth/patient/login", "", map[string]string{"thelivu_id": tid, "pin": "9753"}); code != 401 {
		t.Fatalf("an erased patient's ID must look unknown: %d", code)
	}
	var eraseAudit int
	must(t, owner.QueryRow(ctx, `select count(*) from audit_log where action = 'erase:all' and entity_id = $1 and clinic_id = $2 and detail->>'reason' = 'patient asked in writing'`, pid, clinicA).Scan(&eraseAudit))
	if eraseAudit != 1 {
		t.Fatalf("erasure must be audited under the clinic: %d", eraseAudit)
	}

	fmt.Printf("integration ok: patient %s, %d audit entries\n", tid, audits)
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func staffAID(t *testing.T, ctx context.Context, owner *pgx.Conn) string {
	var id string
	must(t, owner.QueryRow(ctx, `select id from staff where email = 'a@srm.test'`).Scan(&id))
	return id
}
