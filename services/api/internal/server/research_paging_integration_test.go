package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/config"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// A research export larger than one page comes in whole-patient pages, each
// saying whether more follow; together they hold every row exactly once. Before
// December 2026 an export stopped mid-patient at the limit without saying so.
func TestIntegrationResearchExportPages(t *testing.T) {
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
	var clinic string
	must(t, owner.QueryRow(ctx, `insert into clinics (name, city) values ('Paging Clinic', 'Chennai') returning id`).Scan(&clinic))
	for _, s := range [][3]any{{clinic, "admin@page.test", "clinic_admin"}, {nil, "root@page.test", "platform_admin"}} {
		_, err := owner.Exec(ctx, `insert into staff (clinic_id, email, name, role, password_hash) values ($1,$2,'Test',$3,$4)`, s[0], s[1], s[2], pw)
		must(t, err)
	}
	u, _ := url.Parse(ownerURL)
	u.User = url.UserPassword("thelivu_app", "app-test-pw")
	pool, err := pgxpool.New(ctx, u.String())
	must(t, err)
	defer pool.Close()
	cfg := config.Config{TokenSecret: []byte("paging-secret-paging-secret-paging"), TokenTTL: time.Hour, PatientTTL: time.Hour}
	ts := httptest.NewServer(New(cfg, &db.DB{Pool: pool}, slog.New(slog.NewTextHandler(io.Discard, nil))).Handler())
	defer ts.Close()
	call := func(method, path, token string, body any) (int, http.Header, map[string]any) {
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
		return res.StatusCode, res.Header, out
	}
	login := func(email string) string {
		_, _, out := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": email, "password": "correct horse battery"})
		return out["access_token"].(string)
	}
	tokA, tokRoot := login("admin@page.test"), login("root@page.test")

	// Three consenting patients with 4, 3 and 5 trials.
	total := 0
	for i, n := range []int{4, 3, 5} {
		code, _, p := call("POST", "/v1/patients", tokA, map[string]string{
			"display_name": fmt.Sprintf("Pager %c", 'A'+i), "date_of_birth": "1990-01-0" + fmt.Sprint(i+1), "pin": "2468", "language": "en"})
		if code != 201 {
			t.Fatalf("patient %d: %d %v", i, code, p)
		}
		if code, _, _ := call("POST", "/v1/patients/"+p["id"].(string)+"/consents", tokA,
			map[string]any{"purpose": "research", "granted": true, "version": "ICF-v1"}); code != 201 {
			t.Fatalf("consent %d: %d", i, code)
		}
		_, _, pl := call("POST", "/v1/auth/patient/login", "", map[string]string{"thelivu_id": p["thelivu_id"].(string), "pin": "2468"})
		tokP := pl["access_token"].(string)
		session := newUUID()
		var trials []any
		for k := 0; k < n; k++ {
			trials = append(trials, map[string]any{"event_id": newUUID(), "session_id": session, "module_id": "d1_catch_your_bus",
				"module_version": "1.0.0", "theme_id": "city", "level": 1, "index": k, "practice": false, "outcome": "correct", "correct": true,
				"rt_ms": 900, "t_onset_ms": 100, "soft_goal_ms": 10000, "stair_success": true, "stimulus": map[string]any{},
				"response": map[string]any{}, "recorded_at": time.Now().UTC().Format(time.RFC3339), "schema_version": "1.0"})
		}
		if code, _, out := call("POST", "/v1/telemetry/trials:batch", tokP, map[string]any{"trials": trials}); code != 200 || out["inserted"].(float64) != float64(n) {
			t.Fatalf("upload %d: %d %v", i, code, out)
		}
		total += n
	}

	base := "/v1/research/trials?recipient=Pager+test&purpose=research&since=2020-01-01&limit=4"
	seenIn := map[string]int{} // pseudonym -> page it came in
	rows, pages, after := 0, 0, ""
	for {
		path := base
		if after != "" {
			path += "&after=" + after
		}
		code, hdr, page := call("GET", path, tokRoot, nil)
		if code != 200 {
			t.Fatalf("page %d: %d %v", pages+1, code, page)
		}
		pages++
		inPage := len(page["trials"].([]any))
		for _, r := range page["trials"].([]any) {
			ps := r.(map[string]any)["pseudonym"].(string)
			if p, ok := seenIn[ps]; ok && p != pages {
				t.Fatalf("patient %s split across pages %d and %d", ps, p, pages)
			}
			seenIn[ps] = pages
			rows++
		}
		next, _ := page["next"].(string)
		if (next == "") != (page["complete"] == true) || hdr.Get("X-Thelivu-Next") != next {
			t.Fatalf("page %d: next %q, complete %v, header %q", pages, next, page["complete"], hdr.Get("X-Thelivu-Next"))
		}
		if next == "" {
			break
		}
		if inPage < 4 {
			t.Fatalf("page %d has %d rows but says more follow: a page before the last reaches the limit", pages, inPage)
		}
		if pages > 5 {
			t.Fatal("paging does not end")
		}
		after = next
	}
	// Patients come in pseudonym (random) order, so with limit 4 the pages are two
	// or three: a page stops at the patient that brings it to the limit.
	if rows != total || pages < 2 || pages > 3 || len(seenIn) != 3 {
		t.Fatalf("pages held %d of %d rows in %d pages for %d patients", rows, total, pages, len(seenIn))
	}
	if code, _, _ := call("GET", base+"&after=P-not-a-pseudonym", tokRoot, nil); code != 422 {
		t.Fatalf("a malformed cursor must be refused: %d", code)
	}
}

// newUUID: a random (version 4) UUID, for event and session IDs.
func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
