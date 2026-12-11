package server

// Integration test for migration 0020: the performance-drop rule is off until a
// clinic sets it, is validated and audited, and then raises one alert (and one
// email) for a patient whose results fell, and none for a steady one.
//
//   THELIVU_TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/postgres go test ./internal/server -run IntegrationPerformanceDrop -v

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
	"github.com/RaktimChandra/thelivu/services/api/internal/mail"
)

func TestIntegrationPerformanceDrop(t *testing.T) {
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
	_ = strings.Contains
	rule := map[string]any{"enabled": true, "metric": "either", "recent_days": 7, "baseline_days": 28, "min_trials": 20,
		"drop_pct": 20, "level_drop": 1, "min_modules": 1}
	raise := func() int {
		n, err := mail.RaisePerformanceDrops(ctx, pool, "https://portal.thelivu.test")
		must(t, err)
		return n
	}
	// Two patients in clinic A: one whose accuracy fell from 90% to 50%, one steady at 80%.
	var drop, steady string
	must(t, owner.QueryRow(ctx, `insert into patients (clinic_id, thelivu_id, display_name, pin_hash) values ($1, 'SRM-0101-PD', 'Falls', 'x') returning id`, clinicA).Scan(&drop))
	must(t, owner.QueryRow(ctx, `insert into patients (clinic_id, thelivu_id, display_name, pin_hash) values ($1, 'SRM-0102-ST', 'Steady', 'x') returning id`, clinicA).Scan(&steady))
	addTrials := func(pid string, daysAgo, n int, correctEvery int, level int) {
		must(t, noErr(owner.Exec(ctx, `insert into trials (event_id, clinic_id, patient_id, session_id, module_id, module_version, theme_id,
			level, idx, practice, outcome, correct, rt_ms, t_onset_ms, stimulus, response, recorded_at, schema_version)
			select gen_random_uuid(), $1, $2, gen_random_uuid(), 'd1_catch_your_bus', '1.0.0', 'city', $3, g, false,
			       case when g % 10 < $4 then 'correct' else 'wrong' end, g % 10 < $4, 900, 100, '{}', '{}',
			       now() - make_interval(days => $5) + g * interval '1 second', '1.0'
			  from generate_series(1, $6) g`, clinicA, pid, level, correctEvery, daysAgo, n)))
	}
	addTrials(drop, 20, 60, 9, 4)   // baseline: 90% correct at level 4
	addTrials(drop, 2, 60, 5, 4)    // recent: 50% correct
	addTrials(steady, 20, 60, 8, 3)
	addTrials(steady, 2, 60, 8, 3)

	t.Run("off until a clinic sets a rule", func(t *testing.T) {
		code, out := call("GET", "/v1/clinic/performance-rule", admA, nil)
		r := out["rule"].(map[string]any)
		if code != 200 || out["saved"] != false || r["enabled"] != false || r["metric"] != "either" {
			t.Fatal(code, out)
		}
		if n := raise(); n != 0 {
			t.Fatal("no alerts while off", n)
		}
	})

	t.Run("the rule is checked and only admins set it", func(t *testing.T) {
		bad := map[string]any{}
		for k, v := range rule {
			bad[k] = v
		}
		bad["drop_pct"] = 95
		if code, _ := call("PUT", "/v1/clinic/performance-rule", admA, bad); code != 422 {
			t.Fatal(code)
		}
		bad["drop_pct"], bad["baseline_days"] = 20, 5
		if code, _ := call("PUT", "/v1/clinic/performance-rule", admA, bad); code != 422 {
			t.Fatal(code)
		}
		if code, _ := call("PUT", "/v1/clinic/performance-rule", doc, rule); code != 403 {
			t.Fatal("clinicians cannot", code)
		}
		if code, _ := call("PUT", "/v1/clinic/performance-rule?clinic="+clinicA, admB, rule); code != 403 {
			t.Fatal("another clinic's admin cannot", code)
		}
		if code, _ := call("PUT", "/v1/clinic/performance-rule?clinic="+clinicA, root, rule); code != 204 {
			t.Fatal("the owner can", code)
		}
		code, out := call("GET", "/v1/clinic/performance-rule", admA, nil)
		if code != 200 || out["saved"] != true || out["rule"].(map[string]any)["enabled"] != true {
			t.Fatal(code, out)
		}
		var action string
		must(t, owner.QueryRow(ctx, `select action from audit_log where action like 'perf_rule:%' order by id desc limit 1`).Scan(&action))
		if action != "perf_rule:on, either, last 7 vs 28 days, 20 answers, accuracy -20%, level -1, 1 game(s)" {
			t.Fatal("audited with the numbers", action)
		}
	})

	t.Run("raises one alert for the patient whose results fell", func(t *testing.T) {
		if n := raise(); n != 1 {
			t.Fatal("one alert", n)
		}
		var pid, context string
		must(t, owner.QueryRow(ctx, `select patient_id::text, context from alerts where kind = 'performance_drop'`).Scan(&pid, &context))
		if pid != drop || !strings.Contains(context, "d1_catch_your_bus accuracy 90%→50%") {
			t.Fatal(pid, context)
		}
		var mails int
		must(t, owner.QueryRow(ctx, `select count(*) from email_outbox where kind = 'alert' and subject like '%results have dropped%'`).Scan(&mails))
		if mails != 2 {
			t.Fatal("emailed to the clinic's opted-in staff (admin and clinician)", mails)
		}
		if n := raise(); n != 0 {
			t.Fatal("not again while the alert is open", n)
		}
		must(t, noErr(owner.Exec(ctx, `update alerts set acknowledged_at = now() where kind = 'performance_drop'`)))
		if n := raise(); n != 0 {
			t.Fatal("not again from the same data after it was acknowledged", n)
		}
	})

	t.Run("switching it off stops new alerts", func(t *testing.T) {
		must(t, noErr(owner.Exec(ctx, `delete from alerts where kind = 'performance_drop'`)))
		off := map[string]any{}
		for k, v := range rule {
			off[k] = v
		}
		off["enabled"] = false
		if code, _ := call("PUT", "/v1/clinic/performance-rule", admA, off); code != 204 {
			t.Fatal(code)
		}
		if n := raise(); n != 0 {
			t.Fatal(n)
		}
		on := map[string]any{}
		for k, v := range rule {
			on[k] = v
		}
		on["metric"] = "level"
		if code, _ := call("PUT", "/v1/clinic/performance-rule", admA, on); code != 204 {
			t.Fatal(code)
		}
		if n := raise(); n != 0 {
			t.Fatal("level did not fall, so a level-only rule raises nothing", n)
		}
	})

	t.Run("only the system job can raise alerts", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `select * from raise_performance_drop_alerts()`); err == nil {
			t.Fatal("the app role cannot call it outside the job")
		}
	})
}
