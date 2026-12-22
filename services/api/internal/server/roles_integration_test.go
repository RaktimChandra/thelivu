package server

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
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/config"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
)

// The four roles added in 0034 (G-076, G-100, G-135): what each may read, what it is
// refused, and that the database refuses a read-only role's change on its own.
func TestIntegrationRoles(t *testing.T) {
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
	var clinicA string
	must(t, owner.QueryRow(ctx, `insert into clinics (name, city) values ('SRM MCH&RC', 'Chennai') returning id`).Scan(&clinicA))
	for _, s := range [][3]any{{clinicA, "a@srm.test", "clinic_admin"}, {clinicA, "doc@srm.test", "clinician"},
		{clinicA, "view@srm.test", "clinic_viewer"}, {clinicA, "acc@srm.test", "clinic_billing"},
		{nil, "root@thelivu.test", "platform_admin"}, {nil, "help@thelivu.test", "platform_support"}, {nil, "bill@thelivu.test", "platform_billing"}} {
		must(t, noErr(owner.Exec(ctx, `insert into staff (clinic_id, email, name, role, password_hash) values ($1,$2,'Test Person',$3,$4)`, s[0], s[1], s[2], pw)))
	}
	u, _ := url.Parse(ownerURL)
	u.User = url.UserPassword("thelivu_app", "app-test-pw")
	pool, err := pgxpool.New(ctx, u.String())
	must(t, err)
	defer pool.Close()
	cfg := config.Config{TokenSecret: []byte("integration-secret-integration-secret"), TokenTTL: time.Hour, PatientTTL: time.Hour,
		PortalURL: "https://portal.thelivu.test"}
	ts := httptest.NewServer(New(cfg, &db.DB{Pool: pool}, slog.New(slog.NewTextHandler(io.Discard, nil))).Handler())
	defer ts.Close()
	call := func(method, path, token string, body any) int {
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
		_, _ = io.Copy(io.Discard, res.Body)
		return res.StatusCode
	}
	login := func(email string) string {
		b, _ := json.Marshal(map[string]string{"email": email, "password": "correct horse battery"})
		res, err := http.Post(ts.URL+"/v1/auth/staff/login", "application/json", bytes.NewReader(b))
		must(t, err)
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		if res.StatusCode != 200 {
			t.Fatalf("login %s: %d", email, res.StatusCode)
		}
		return out["access_token"].(string)
	}
	admin, viewer, accounts := login("a@srm.test"), login("view@srm.test"), login("acc@srm.test")
	root, support, billing := login("root@thelivu.test"), login("help@thelivu.test"), login("bill@thelivu.test")
	if code := call("POST", "/v1/patients", admin, map[string]string{"display_name": "Arul", "date_of_birth": "1990-01-01", "pin": "4826", "language": "ta"}); code != 201 {
		t.Fatal("enrol", code)
	}

	cases := []struct {
		who, token, method, path string
		body                     any
		want                     int
	}{
		// A clinic's read-only viewer: reads the clinic, changes nothing but themselves.
		{"viewer", viewer, "GET", "/v1/patients", nil, 200},
		{"viewer", viewer, "GET", "/v1/alerts", nil, 200},
		{"viewer", viewer, "GET", "/v1/audit", nil, 200},
		{"viewer", viewer, "GET", "/v1/overview", nil, 200},
		{"viewer", viewer, "POST", "/v1/patients", map[string]string{"display_name": "Bhavani", "date_of_birth": "1990-01-01", "pin": "4826", "language": "ta"}, 403},
		{"viewer", viewer, "PUT", "/v1/clinic/settings", map[string]any{"missed_days": 3}, 403},
		{"viewer", viewer, "POST", "/v1/staff", map[string]any{"email": "x@srm.test", "name": "Someone", "role": "clinician", "invite": true}, 403},
		{"viewer", viewer, "GET", "/v1/billing/invoices", nil, 403},
		{"viewer", viewer, "PUT", "/v1/me/profile", map[string]string{"name": "Viewer Renamed", "email": "view@srm.test", "current_password": "correct horse battery"}, 204},
		// A clinic's accounts staff: invoices only, never patients.
		{"clinic billing", accounts, "GET", "/v1/billing/invoices", nil, 200},
		{"clinic billing", accounts, "GET", "/v1/patients", nil, 403},
		{"clinic billing", accounts, "GET", "/v1/alerts", nil, 403},
		{"clinic billing", accounts, "GET", "/v1/me/sign-ins", nil, 200},
		// The owner's support: reads across clinics, no billing, no changes.
		{"support", support, "GET", "/v1/clinics", nil, 200},
		{"support", support, "GET", "/v1/patients", nil, 200},
		{"support", support, "GET", "/v1/platform/client-errors", nil, 200},
		{"support", support, "POST", "/v1/clinics", map[string]string{"name": "New Clinic", "city": "Madurai"}, 403},
		{"support", support, "GET", "/v1/billing/invoices", nil, 403},
		{"support", support, "POST", "/v1/auth/staff/2fa/setup", nil, 200},
		// The owner's billing staff: billing, never patients or the service's internals.
		{"owner billing", billing, "GET", "/v1/billing/invoices", nil, 200},
		{"owner billing", billing, "GET", "/v1/billing/accounts", nil, 200},
		{"owner billing", billing, "GET", "/v1/patients", nil, 403},
		{"owner billing", billing, "GET", "/v1/platform/client-errors", nil, 403},
		// Who may add owner-side staff.
		{"clinic admin", admin, "POST", "/v1/staff", map[string]any{"email": "s2@thelivu.test", "name": "Support Two", "role": "platform_support", "invite": true}, 403},
		{"clinic admin", admin, "POST", "/v1/staff", map[string]any{"email": "v2@srm.test", "name": "Viewer Two", "role": "clinic_viewer", "invite": true}, 201},
		{"owner", root, "POST", "/v1/staff", map[string]any{"email": "s3@thelivu.test", "name": "Support Three", "role": "platform_support", "invite": true}, 201},
	}
	for _, c := range cases {
		if got := call(c.method, c.path, c.token, c.body); got != c.want {
			t.Errorf("%s %s %s: got %d, want %d", c.who, c.method, c.path, got, c.want)
		}
	}

	// Billing staff never see patients, but see how many count against the plan:
	// the clinic's own accounts staff for their clinic, the owner's billing for each.
	billingCount := func(token string) float64 {
		req, _ := http.NewRequest("GET", ts.URL+"/v1/billing/accounts", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		must(t, err)
		defer res.Body.Close()
		var out struct {
			Accounts []map[string]any `json:"accounts"`
		}
		_ = json.NewDecoder(res.Body).Decode(&out)
		for _, a := range out.Accounts {
			if a["clinic_id"] == clinicA {
				return a["enrolled"].(float64)
			}
		}
		return -1
	}
	if n := billingCount(accounts); n != 1 {
		t.Errorf("clinic billing sees %v patients on the plan, want 1", n)
	}
	if n := billingCount(billing); n != 1 {
		t.Errorf("owner billing sees %v patients on the clinic's plan, want 1", n)
	}

	// Owner trends (G-088): each owner-side role sees what row-level security allows.
	trend := func(token string) (int, map[string]any) {
		req, _ := http.NewRequest("GET", ts.URL+"/v1/platform/trends?months=6", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		must(t, err)
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		if res.StatusCode != 200 {
			return res.StatusCode, nil
		}
		ms := out["months"].([]any)
		return len(ms), ms[len(ms)-1].(map[string]any)
	}
	if n, last := trend(root); n != 6 || last["enrolled"] != 1.0 || last["clinics"] != 1.0 {
		t.Fatal("owner trends", n, last)
	}
	if _, last := trend(support); last["enrolled"] != 1.0 {
		t.Fatal("support sees growth", last)
	}
	if _, last := trend(billing); last["enrolled"] != 0.0 {
		t.Fatal("billing staff see no patient counts", last)
	}
	if code, _ := trend(admin); code != 403 {
		t.Fatal("clinic admins have no owner trends", code)
	}

	// The database refuses a read-only role's change even if a route forgot to.
	tx, err := pool.Begin(ctx)
	must(t, err)
	defer func() { _ = tx.Rollback(ctx) }()
	must(t, noErr(tx.Exec(ctx, `select set_config('app.role', 'clinic_viewer', true), set_config('app.clinic_id', $1, true)`, clinicA)))
	if _, err := tx.Exec(ctx, `update patients set display_name = 'Changed'`); err == nil {
		t.Fatal("a viewer changed a patient in the database")
	}
	tx2, err := pool.Begin(ctx)
	must(t, err)
	defer func() { _ = tx2.Rollback(ctx) }()
	must(t, noErr(tx2.Exec(ctx, `select set_config('app.role', 'clinic_billing', true), set_config('app.clinic_id', $1, true)`, clinicA)))
	var seen int
	must(t, tx2.QueryRow(ctx, `select count(*) from patients`).Scan(&seen))
	if seen != 0 {
		t.Fatal("clinic billing staff see patients in the database:", seen)
	}
	// Owner-side staff have no clinic; clinic staff always have one.
	if _, err := owner.Exec(ctx, `insert into staff (clinic_id, email, name, role, password_hash) values ($1, 'bad@x.test', 'Bad Row', 'platform_support', 'x')`, clinicA); err == nil {
		t.Fatal("owner-side staff with a clinic")
	}
}
