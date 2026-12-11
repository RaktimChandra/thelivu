package server

// Integration test for migration 0014: staff invitations and admin-sent links,
// last sign-in, escalation of alerts nobody followed up, and email health
// (bounces, complaints, the owner's view, sending again).
//
//   THELIVU_TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/postgres go test ./internal/server -run IntegrationStaffMail -v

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
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/config"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
	"github.com/RaktimChandra/thelivu/services/api/internal/mail"
	"github.com/RaktimChandra/thelivu/services/api/internal/migrate"
	"github.com/RaktimChandra/thelivu/services/api/migrations"
)

const testEventsToken = "events-token-0123456789abcdef0123456789"

func TestIntegrationStaffMail(t *testing.T) {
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
	for _, s := range [][3]any{{clinicA, "a@srm.test", "clinic_admin"}, {clinicA, "doc@srm.test", "clinician"},
		{clinicB, "b@other.test", "clinic_admin"}, {nil, "root@thelivu.test", "platform_admin"}} {
		must(t, noErr(owner.Exec(ctx, `insert into staff (clinic_id, email, name, role, password_hash) values ($1,$2,'Dr. Test Person',$3,$4)`, s[0], s[1], s[2], pw)))
	}

	u, _ := url.Parse(ownerURL)
	u.User = url.UserPassword("thelivu_app", "app-test-pw")
	pool, err := pgxpool.New(ctx, u.String())
	must(t, err)
	defer pool.Close()
	cfg := config.Config{TokenSecret: []byte("integration-secret-integration-secret"), TokenTTL: time.Hour, PatientTTL: time.Hour,
		PortalURL: "https://portal.thelivu.test", MailEventsToken: testEventsToken, MinAppVersion: "0.3.4",
		MetricsToken: "metrics-token-0123456789abcdef0123456789"}
	srv := New(cfg, &db.DB{Pool: pool}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	call := func(method, path, token string, body any) (int, map[string]any) {
		var rd io.Reader
		if s, ok := body.(string); ok {
			rd = strings.NewReader(s)
		} else if body != nil {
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
	staffRow := func(tok, email string) map[string]any {
		code, out := call("GET", "/v1/staff", tok, nil)
		if code != 200 {
			t.Fatalf("staff list: %d", code)
		}
		for _, x := range out["staff"].([]any) {
			if m := x.(map[string]any); m["email"] == email {
				return m
			}
		}
		t.Fatalf("%s not listed", email)
		return nil
	}
	tokenIn := regexp.MustCompile(`token=([A-Za-z0-9_-]{43})`)
	lastLink := func(to string) (kind, token, body string) {
		must(t, owner.QueryRow(ctx, `select kind, body from email_outbox where to_addr = $1 order by id desc limit 1`, to).Scan(&kind, &body))
		if m := tokenIn.FindStringSubmatch(body); m != nil {
			token = m[1]
		}
		return
	}
	admA, admB, root := tokenOf("a@srm.test"), tokenOf("b@other.test"), tokenOf("root@thelivu.test")
	doc := tokenOf("doc@srm.test")

	t.Run("invite by email", func(t *testing.T) {
		if code, _ := call("POST", "/v1/staff", admA, map[string]any{"email": "new@srm.test", "name": "New Doctor", "role": "clinician",
			"invite": true, "password": "a password the admin typed"}); code != 422 {
			t.Fatalf("an invitation carries no password: %d", code)
		}
		code, out := call("POST", "/v1/staff", admA, map[string]any{"email": "new@srm.test", "name": "New Doctor", "role": "clinician", "invite": true})
		if code != 201 || out["invited"] != true {
			t.Fatal(code, out)
		}
		kind, token, body := lastLink("new@srm.test")
		if kind != "invite" || token == "" || !strings.Contains(body, "&welcome=1") || !strings.Contains(body, "for SRM MCH&RC") || !strings.Contains(body, "72 hours") {
			t.Fatal(kind, body)
		}
		row := staffRow(admA, "new@srm.test")
		if row["invite_pending"] != true || row["last_sign_in_at"] != nil {
			t.Fatal(row)
		}
		for _, guess := range []string{"", "!invited", "correct horse battery"} {
			if code, _ := login("new@srm.test", guess); code != 401 {
				t.Fatalf("no password can open an invited account before it is set (%q): %d", guess, code)
			}
		}
		if code, _ := call("POST", "/v1/auth/staff/password/reset", "", map[string]string{"token": token, "password": "my own long password"}); code != 204 {
			t.Fatal("set password", code)
		}
		if code, _ := login("new@srm.test", "my own long password"); code != 200 {
			t.Fatal("sign in with the chosen password", code)
		}
		row = staffRow(admA, "new@srm.test")
		if row["invite_pending"] != false || row["last_sign_in_at"] == nil {
			t.Fatal("after setting the password and signing in", row)
		}
		if code, _ := call("POST", "/v1/auth/staff/password/reset", "", map[string]string{"token": token, "password": "another long password"}); code != 400 {
			t.Fatal("an invitation link works once", code)
		}
	})

	t.Run("admin sends a set-password link", func(t *testing.T) {
		var docID, bID, aID string
		must(t, owner.QueryRow(ctx, `select id from staff where email = 'doc@srm.test'`).Scan(&docID))
		must(t, owner.QueryRow(ctx, `select id from staff where email = 'b@other.test'`).Scan(&bID))
		must(t, owner.QueryRow(ctx, `select id from staff where email = 'a@srm.test'`).Scan(&aID))
		code, out := call("POST", "/v1/staff/"+docID+"/send-link", admA, nil)
		if code != 202 || out["kind"] != "password_reset" {
			t.Fatal(code, out)
		}
		kind, token, body := lastLink("doc@srm.test")
		if kind != "password_reset" || token == "" || !strings.Contains(body, "administrator has sent you") {
			t.Fatal(kind, body)
		}
		if code, _ := call("POST", "/v1/staff/"+bID+"/send-link", admA, nil); code != 404 {
			t.Fatalf("another clinic's staff are invisible: %d", code)
		}
		if code, _ := call("POST", "/v1/staff/"+docID+"/send-link", doc, nil); code != 403 {
			t.Fatalf("clinicians cannot send links: %d", code)
		}
		if code, _ := call("POST", "/v1/staff/"+aID+"/send-link", admA, nil); code != 422 {
			t.Fatalf("not to yourself: %d", code)
		}
		if code, _ := call("POST", "/v1/staff/"+bID+"/send-link", root, nil); code != 202 {
			t.Fatalf("the owner may send to anyone: %d", code)
		}
		if code, _ := call("POST", "/v1/staff/"+docID+"/send-link", admA, nil); code != 202 {
			t.Fatal(code)
		}
		if code, _ := call("POST", "/v1/staff/"+docID+"/send-link", admA, nil); code != 202 {
			t.Fatal(code)
		}
		if code, out := call("POST", "/v1/staff/"+docID+"/send-link", admA, nil); code != 429 {
			t.Fatalf("a fourth link in an hour is refused: %d %v", code, out)
		}
		var audited int
		must(t, owner.QueryRow(ctx, `select count(*) from audit_log where action = 'password_link_sent' and entity_id = $1`, docID).Scan(&audited))
		if audited != 3 {
			t.Fatal("each link is audited", audited)
		}
		// Using any one of the links spends the others and ends the person's sign-ins.
		_, latest, _ := lastLink("doc@srm.test")
		if code, _ := call("POST", "/v1/auth/staff/password/reset", "", map[string]string{"token": token, "password": "a fresh long password"}); code != 204 {
			t.Fatal("the first link still works", code)
		}
		if code, _ := call("POST", "/v1/auth/staff/password/reset", "", map[string]string{"token": latest, "password": "yet another password"}); code != 400 {
			t.Fatal("the other links are spent", code)
		}
		if code, _ := call("GET", "/v1/me/access", doc, nil); code != 401 {
			t.Fatal("old sign-ins end", code)
		}
		_ = admB
	})

	t.Run("last sign-in is recorded only for successful sign-ins", func(t *testing.T) {
		must(t, noErr(owner.Exec(ctx, `update staff set last_sign_in_at = null where email = 'b@other.test'`)))
		if code, _ := login("b@other.test", "wrong password here"); code != 401 {
			t.Fatal(code)
		}
		if row := staffRow(root, "b@other.test"); row["last_sign_in_at"] != nil {
			t.Fatal("a failed attempt is not a sign-in", row)
		}
		tokenOf("b@other.test")
		if row := staffRow(root, "b@other.test"); row["last_sign_in_at"] == nil {
			t.Fatal(row)
		}
	})

	t.Run("escalation of alerts nobody followed up", func(t *testing.T) {
		var pid, alertID, acked string
		must(t, owner.QueryRow(ctx, `insert into patients (clinic_id, thelivu_id, display_name, pin_hash) values ($1, 'SRM-0001-ES', 'Esc Patient', 'x') returning id`, clinicA).Scan(&pid))
		must(t, owner.QueryRow(ctx, `insert into alerts (clinic_id, patient_id, kind, created_at) values ($1, $2, 'not_well', now() - interval '25 hours') returning id`, clinicA, pid).Scan(&alertID))
		must(t, owner.QueryRow(ctx, `insert into alerts (clinic_id, patient_id, kind, created_at, acknowledged_at, ack_note) values ($1, $2, 'not_well', now() - interval '80 hours', now(), 'called') returning id`, clinicA, pid).Scan(&acked))
		if _, err := pool.Exec(ctx, `select * from escalate_alerts(24)`); err == nil {
			t.Fatal("only the worker (role system) may escalate")
		}
		n, err := mail.EscalateAlerts(ctx, pool, 24, cfg.PortalURL)
		must(t, err)
		if n != 1 {
			t.Fatalf("one alert is due: %d", n)
		}
		var to []string
		rows, _ := owner.Query(ctx, `select to_addr::text from email_outbox where kind = 'escalation' order by id`)
		to, _ = pgx.CollectRows(rows, pgx.RowTo[string])
		if len(to) != 1 || to[0] != "a@srm.test" {
			t.Fatal("level 1 goes to the clinic's administrators only", to)
		}
		if n, _ := mail.EscalateAlerts(ctx, pool, 24, cfg.PortalURL); n != 0 {
			t.Fatal("each step happens once", n)
		}
		must(t, noErr(owner.Exec(ctx, `update alerts set created_at = now() - interval '49 hours' where id = $1`, alertID)))
		if n, _ := mail.EscalateAlerts(ctx, pool, 24, cfg.PortalURL); n != 1 {
			t.Fatal("level 2 after twice the time", n)
		}
		var toOwner, body string
		must(t, owner.QueryRow(ctx, `select to_addr::text, body from email_outbox where kind = 'escalation' order by id desc limit 1`).Scan(&toOwner, &body))
		if toOwner != "root@thelivu.test" || strings.Contains(body, "SRM-0001-ES") || !regexp.MustCompile(`P-[0-9A-F]{8}`).MatchString(body) {
			t.Fatal("level 2 goes to the owner with the pseudonym only", toOwner, body)
		}
		var level int
		must(t, owner.QueryRow(ctx, `select escalation_level from alerts where id = $1`, acked).Scan(&level))
		if level != 0 {
			t.Fatal("a followed-up alert never escalates")
		}
		if n, _ := mail.EscalateAlerts(ctx, pool, 24, cfg.PortalURL); n != 0 {
			t.Fatal("nothing past level 2", n)
		}
	})

	t.Run("the clinic sees when the owner opened a patient's record", func(t *testing.T) {
		var pid string
		must(t, owner.QueryRow(ctx, `select id from patients where thelivu_id = 'SRM-0001-ES'`).Scan(&pid))
		if code, _ := call("GET", "/v1/patients/"+pid+"/progress?days=30", root, nil); code != 200 {
			t.Fatal(code)
		}
		code, out := call("GET", "/v1/audit/owner-access?days=7", admA, nil)
		rows := out["access"].([]any)
		if code != 200 || len(rows) != 1 {
			t.Fatal("the clinic sees the owner's look at its patient", code, out)
		}
		r := rows[0].(map[string]any)
		if r["patient"] != "Esc Patient (SRM-0001-ES)" || r["what"] != "patient_progress" || r["clinic"] != "SRM MCH&RC" {
			t.Fatal(r)
		}
		if _, out := call("GET", "/v1/audit/owner-access", admB, nil); len(out["access"].([]any)) != 0 {
			t.Fatal("another clinic sees nothing", out)
		}
		_, out = call("GET", "/v1/audit/owner-access", root, nil)
		if p := out["access"].([]any)[0].(map[string]any)["patient"].(string); !strings.HasPrefix(p, "Patient P-") {
			t.Fatal("the owner sees the pseudonym only", p)
		}
		if code, _ := call("GET", "/v1/audit/owner-access", doc, nil); code != 403 {
			t.Fatal("clinicians do not", code)
		}
	})

	t.Run("app version gate and wrong phone clocks", func(t *testing.T) {
		pinHash, _ := auth.HashSecret("2468")
		var pid string
		must(t, owner.QueryRow(ctx, `insert into patients (clinic_id, thelivu_id, display_name, pin_hash) values ($1, 'SRM-0002-AV', 'Clock Patient', $2) returning id`,
			clinicA, pinHash).Scan(&pid))
		send := func(method, path, token, version, deviceTime string, body any) (int, map[string]any) {
			b, _ := json.Marshal(body)
			req, _ := http.NewRequest(method, ts.URL+path, bytes.NewReader(b))
			req.Header.Set("Content-Type", "application/json")
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			if version != "" {
				req.Header.Set("X-Thelivu-App", version)
			}
			if deviceTime != "" {
				req.Header.Set("X-Thelivu-Device-Time", deviceTime)
			}
			res, err := http.DefaultClient.Do(req)
			must(t, err)
			defer res.Body.Close()
			out := map[string]any{}
			_ = json.NewDecoder(res.Body).Decode(&out)
			return res.StatusCode, out
		}
		login := map[string]string{"thelivu_id": "SRM-0002-AV", "pin": "2468"}
		if code, out := send("POST", "/v1/auth/patient/login", "", "0.3.3", "", login); code != 426 || out["code"] != "update_required" || out["min_app_version"] != "0.3.4" {
			t.Fatal("an app below the minimum is asked to update", code, out)
		}
		if code, out := send("GET", "/v1/app/status", "", "0.3.3", "", nil); code != 200 || out["update_required"] != true || out["api_version"] != APIVersion {
			t.Fatal(code, out)
		}
		if code, _ := send("POST", "/v1/auth/patient/login", "", "", "", login); code != 200 {
			t.Fatal("an app too old to send its version is let through", code)
		}
		code, out := send("POST", "/v1/auth/patient/login", "", "0.3.4", "", login)
		if code != 200 {
			t.Fatal(code, out)
		}
		tok := out["access_token"].(string)
		var ver string
		must(t, owner.QueryRow(ctx, `select coalesce(app_version, '') from patients where id = $1`, pid).Scan(&ver))
		if ver != "0.3.4" {
			t.Fatal("the version is recorded at sign-in", ver)
		}
		if code, _ := send("GET", "/v1/me/overrides", tok, "0.3.3", "", nil); code != 426 {
			t.Fatal("every patient call is gated, not only sign-in", code)
		}
		if code, _ := send("GET", "/v1/staff", admA, "0.0.1", "", nil); code != 200 {
			t.Fatal("staff calls are never gated", code)
		}
		// The phone's clock is a day fast: its trials used to be refused. Now they are
		// stored at the true time, with the correction recorded.
		phoneNow := time.Now().Add(24 * time.Hour).UTC()
		tr := map[string]any{"event_id": "5a1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e6f", "session_id": "8a7b6c5d-4e3f-4a1b-9c8d-7e6f5a4b3c2d",
			"module_id": "d1_catch_your_bus", "module_version": "1.0.0", "theme_id": "city", "level": 3, "index": 0, "practice": false,
			"outcome": "correct", "correct": true, "rt_ms": 2400, "t_onset_ms": 100, "soft_goal_ms": 10000, "stair_success": true,
			"stimulus": map[string]any{}, "response": map[string]any{}, "recorded_at": phoneNow.Add(-time.Minute).Format(time.RFC3339), "schema_version": "1.0"}
		if code, out := send("POST", "/v1/telemetry/trials:batch", tok, "0.3.4", "", map[string]any{"trials": []any{tr}}); code != 200 || out["inserted"].(float64) != 0 {
			t.Fatal("without the clock header the row is still refused, as before", code, out)
		}
		tr["event_id"] = "6a1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e6f"
		if code, out := send("POST", "/v1/telemetry/trials:batch", tok, "0.3.4", phoneNow.Format(time.RFC3339), map[string]any{"trials": []any{tr}}); code != 200 || out["inserted"].(float64) != 1 {
			t.Fatal("with the phone's clock the row is corrected and kept", code, out)
		}
		var skew int
		var off time.Duration
		var at time.Time
		must(t, owner.QueryRow(ctx, `select clock_skew_s, recorded_at from trials where event_id = '6a1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e6f'`).Scan(&skew, &at))
		if off = time.Since(at); skew > -86390 || skew < -86410 || off < 0 || off > 5*time.Minute {
			t.Fatal("stored at the true time, a minute ago", skew, off)
		}
		ev := map[string]any{"events": []any{map[string]any{"event_id": "7a1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e6f", "session_id": "8a7b6c5d-4e3f-4a1b-9c8d-7e6f5a4b3c2d",
			"type": "hint", "data": map[string]any{"module_id": "d1_catch_your_bus"}, "recorded_at": phoneNow.Format(time.RFC3339), "schema_version": "1.0"}}}
		if code, out := send("POST", "/v1/events:batch", tok, "0.3.4", phoneNow.Format(time.RFC3339), ev); code != 200 || out["inserted"].(float64) != 1 {
			t.Fatal("events are corrected the same way", code, out)
		}
	})

	t.Run("monitoring numbers", func(t *testing.T) {
		get := func(token string) (int, string) {
			req, _ := http.NewRequest("GET", ts.URL+"/metrics", nil)
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			res, err := http.DefaultClient.Do(req)
			must(t, err)
			defer res.Body.Close()
			b, _ := io.ReadAll(res.Body)
			return res.StatusCode, string(b)
		}
		if code, _ := get(""); code != 404 {
			t.Fatal("no token, no endpoint", code)
		}
		if code, _ := get(root); code != 404 {
			t.Fatal("a staff sign-in is not the metrics token", code)
		}
		if _, err := pool.Exec(ctx, `select job_run_finish('backup', true, 'x', now())`); err == nil {
			t.Fatal("the API role records job runs only as the scheduler")
		}
		tx, err := pool.Begin(ctx)
		must(t, err)
		must(t, noErr(tx.Exec(ctx, `select set_config('app.role', 'system', true)`)))
		must(t, noErr(tx.Exec(ctx, `select job_run_finish('billing', true, 'exit 0', now() - interval '3 seconds')`)))
		must(t, tx.Commit(ctx))
		must(t, noErr(owner.Exec(ctx, `select job_run_finish('backup', false, 'disk full', now())`)))
		code, body := get("metrics-token-0123456789abcdef0123456789")
		for _, want := range []string{"thelivu_db_up 1", `thelivu_http_requests_total{class="2xx"}`, "thelivu_alerts_open_escalated 1",
			`thelivu_job_last_success_timestamp_seconds{job="backup"} 0`, "thelivu_jobs_failed_24h 1", `thelivu_db_connections{state="max"}`,
			`api_version="` + APIVersion + `"`} {
			if !strings.Contains(body, want) {
				t.Fatalf("missing %q in\n%s", want, body)
			}
		}
		if code != 200 || strings.Contains(body, `job="billing"} 0`) {
			t.Fatal("billing has run", code)
		}
		for _, private := range []string{"@", "SRM-", "Esc Patient"} {
			if strings.Contains(body, private) {
				t.Fatal("no personal data in monitoring", private)
			}
		}
	})

	t.Run("bounces, complaints and the owner's email view", func(t *testing.T) {
		bounce := `{"Type":"Notification","Message":"{\"notificationType\":\"Bounce\",\"bounce\":{\"bounceType\":\"Permanent\",\"bounceSubType\":\"General\",\"bouncedRecipients\":[{\"emailAddress\":\"doc@srm.test\",\"diagnosticCode\":\"550 user unknown\"}]}}"}`
		if code, _ := call("POST", "/v1/mail/events", "", bounce); code != 404 {
			t.Fatalf("no token, no endpoint: %d", code)
		}
		if code, _ := call("POST", "/v1/mail/events?token=wrong", "", bounce); code != 404 {
			t.Fatalf("wrong token: %d", code)
		}
		if code, _ := call("POST", "/v1/mail/events?token="+testEventsToken, "", `{"Type":"SubscriptionConfirmation","SubscribeURL":"https://sns.example/confirm"}`); code != 204 {
			t.Fatal(code)
		}
		if code, _ := call("POST", "/v1/mail/events?token="+testEventsToken, "", bounce); code != 204 {
			t.Fatal(code)
		}
		// Everything already queued for that address is set aside, not sent.
		fs := &fakeSender{}
		w := &mail.Worker{Pool: pool, Sender: fs, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
		for {
			n, err := w.SendDue(ctx, 50)
			must(t, err)
			if n == 0 {
				break
			}
		}
		for _, m := range fs.sent {
			if m.To == "doc@srm.test" {
				t.Fatal("a bounced address was mailed")
			}
		}
		if code, _ := call("GET", "/v1/platform/mail", admA, nil); code != 403 {
			t.Fatalf("clinic admins do not see email health: %d", code)
		}
		code, out := call("GET", "/v1/platform/mail", root, nil)
		h := out["health"].(map[string]any)
		if code != 200 || h["suppressed"].(float64) != 1 || h["failed"].(float64) < 1 {
			t.Fatal(code, out)
		}
		problems := out["problems"].([]any)
		var setAside map[string]any
		for _, p := range problems {
			if m := p.(map[string]any); m["to"] == "doc@srm.test" {
				setAside = m
				if _, hasBody := m["body"]; hasBody {
					t.Fatal("the owner's view never shows an email's body")
				}
			}
		}
		if setAside == nil || setAside["suppressed"] != "bounce" {
			t.Fatal(problems)
		}
		id := int64(setAside["id"].(float64))
		if code, _ := call("POST", "/v1/platform/mail/"+itoa(id)+"/retry", root, nil); code != 409 {
			t.Fatalf("not sent again while blocked, nor a set-password link: %d", code)
		}
		// A given-up alert email can be sent again once the relay works.
		var alertMail int64
		must(t, owner.QueryRow(ctx, `insert into email_outbox (clinic_id, to_addr, subject, body, kind, attempts, last_error)
			values ($1, 'a@srm.test', 'Thelivu alert', 'body', 'alert', 8, 'relay refused') returning id`, clinicA).Scan(&alertMail))
		if code, _ := call("POST", "/v1/platform/mail/"+itoa(alertMail)+"/retry", root, nil); code != 204 {
			t.Fatal(code)
		}
		fs.sent = nil
		_, _ = w.SendDue(ctx, 50)
		if len(fs.sent) != 1 || fs.sent[0].To != "a@srm.test" {
			t.Fatal("sent again", fs.sent)
		}
		complaint := `{"Type":"Notification","Message":"{\"notificationType\":\"Complaint\",\"complaint\":{\"complainedRecipients\":[{\"emailAddress\":\"b@other.test\"}]}}"}`
		if code, _ := call("POST", "/v1/mail/events?token="+testEventsToken, "", complaint); code != 204 {
			t.Fatal(code)
		}
		if code, _ := call("POST", "/v1/platform/mail/suppressions", root, map[string]string{"email": "left@srm.test", "detail": "left the hospital"}); code != 204 {
			t.Fatal(code)
		}
		if code, _ := call("POST", "/v1/platform/mail/suppressions/remove", root, map[string]string{"email": "doc@srm.test"}); code != 204 {
			t.Fatal(code)
		}
		if code, _ := call("POST", "/v1/platform/mail/suppressions/remove", root, map[string]string{"email": "doc@srm.test"}); code != 404 {
			t.Fatal(code)
		}
		_, out = call("GET", "/v1/platform/mail", root, nil)
		if n := len(out["suppressions"].([]any)); n != 2 {
			t.Fatal("complaint and manual remain", out["suppressions"])
		}
		if _, err := pool.Exec(ctx, `select mail_suppress('x@y.in', 'manual', '')`); err == nil {
			t.Fatal("the API role cannot block addresses outside the owner's or the worker's role")
		}
	})
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// resetSchema takes the test database down to nothing and migrates it up again.
func resetSchema(t *testing.T, ctx context.Context, owner *pgx.Conn) {
	t.Helper()
	for _, f := range []string{"0032_research_exports", "0031_monthly_report", "0030_data_quality", "0029_staff_self_service", "0028_alert_digest", "0027_security_events", "0026_clinic_2fa", "0025_patient_move_duplicates", "0024_need_to_know", "0023_shared_rate_limit", "0022_invoice_pdf_mail", "0021_audit_fields", "0020_performance_drop", "0019_client_errors", "0018_clinic_alerts_reminders", "0017_ops", "0016_billing_receipts", "0015_clock_app_version", "0014_invites_escalation_mail_health", "0013_invoice_periods", "0012_scale_indexes", "0011_blinding_pseudonyms_minors",
		"0010_billing", "0009_mail", "0008_patient_days", "0007_erasure", "0006_legal", "0005_two_factor", "0004_alert_ack", "0003_accounts",
		"0002_v2_events", "0001_init"} {
		down, _ := os.ReadFile("../../migrations/" + f + ".down.sql")
		_, _ = owner.Exec(ctx, string(down))
	}
	_, _ = owner.Exec(ctx, `drop table if exists schema_migrations`)
	if _, err := migrate.Up(ctx, owner, migrations.FS); err != nil {
		t.Fatal(err)
	}
	must(t, noErr(owner.Exec(ctx, `alter role thelivu_app password 'app-test-pw'`)))
}
