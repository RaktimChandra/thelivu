// Command sim simulates Thelivu in daily use: 10 hospitals, 10,000 patients, their
// staff and the owner, against a real API and PostgreSQL, and checks 50 properties
// after every round. Synthetic data only. Not part of the API image.
//
//	sim seed   build the population (THELIVU_SIM_DB: superuser URL of an empty, migrated database)
//	sim run    -api URL -rounds 50 -out DIR -apibin PATH -apipid PID
//	           (THELIVU_SIM_DB, THELIVU_SIM_APP_DB: the thelivu_app URL, THELIVU_TOKEN_SECRET)
//
// One round is one compressed evening hour: about 600 patients train and upload,
// some press "I'm not feeling well", staff open rosters, patient pages and alerts,
// the owner opens the overview and billing, admins enrol, reset PINs, sign out lost
// phones and withdraw patients, the billing job and the missed-days check run. Then
// 50 checks of correctness, safety, privacy, security, billing and speed run.
// tools/sim/run.sh does the whole thing; docs/testing/SIMULATION-REPORT.md has results.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
)

const simPIN = "5823"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: sim seed | sim run [flags]")
		os.Exit(2)
	}
	ctx := context.Background()
	switch os.Args[1] {
	case "seed":
		must(seed(ctx))
	case "run":
		fs := flag.NewFlagSet("run", flag.ExitOnError)
		api := fs.String("api", "http://127.0.0.1:18200", "API base URL")
		rounds := fs.Int("rounds", 50, "rounds to run")
		perRound := fs.Int("patients", 600, "patients training per round")
		out := fs.String("out", "/tmp/thelivu-sim", "output directory")
		apibin := fs.String("apibin", "/tmp/thelivu-api-sim", "API binary, for the billing job")
		apipid := fs.Int("apipid", 0, "API process ID, for memory readings")
		_ = fs.Parse(os.Args[2:])
		must(run(ctx, *api, *rounds, *perRound, *out, *apibin, *apipid))
	default:
		fmt.Fprintln(os.Stderr, "unknown command")
		os.Exit(2)
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "sim:", err)
		os.Exit(1)
	}
}

// ---------------------------------------------------------------- seed

func seed(ctx context.Context) error {
	conn, err := pgx.Connect(ctx, os.Getenv("THELIVU_SIM_DB"))
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	pinHash, err := auth.HashSecret(simPIN)
	if err != nil {
		return err
	}
	pwHash, err := auth.HashSecret("simulation staff password")
	if err != nil {
		return err
	}
	steps := []struct {
		name string
		sql  string
		args []any
	}{
		{"seller", `update platform_settings set seller_name = 'Thelivu Health (synthetic)', seller_address = 'Chennai 600001',
			seller_gstin = '33ABCDE1234F1Z5', seller_state_code = '33', sac_code = '998314', invoice_prefix = 'TLV', payment_note = 'UPI thelivu@bank (synthetic)'`, nil},
		{"hospitals", `insert into clinics (name, city, plan)
			select 'Hospital ' || lpad(g::text, 2, '0') || ' (synthetic)', (array['Chennai','Madurai','Coimbatore','Salem','Tiruchirappalli','Vellore','Tirunelveli','Bengaluru','Mysuru','Kochi'])[g], 'standard'
			from generate_series(1, 10) g`, nil},
		{"billing", `update billing_accounts b set legal_name = c.name, address = c.city || ' (synthetic address)',
			state_code = case when c.city in ('Bengaluru','Mysuru') then '29' when c.city = 'Kochi' then '32' else '33' end,
			billing_email = 'accounts@' || lower(replace(c.city, ' ', '')) || '.sim.test',
			monthly_fee_paise = (15000 + 2500 * c.n) * 100, cycle_months = (array[1,1,3,12])[1 + c.n % 4], patient_limit = 1200,
			next_period_start = current_date + 400
			from (select id, name, city, (row_number() over (order by name))::int n from clinics) c where c.id = b.clinic_id`, nil},
		{"owner", `insert into staff (clinic_id, email, name, role, password_hash) values (null, 'owner@sim.test', 'Owner (synthetic)', 'platform_admin', $1)`, []any{pwHash}},
		{"staff", `insert into staff (clinic_id, email, name, role, password_hash, unblinded, notify_alerts)
			select c.id, case when g = 1 then 'admin' when g = 2 then 'coordinator' else 'clinician' || g end || '@h' || lpad(n::text, 2, '0') || '.sim.test',
			       case when g = 1 then 'Clinic admin ' when g = 2 then 'Study coordinator ' else 'Clinician ' || g || ' ' end || lpad(n::text, 2, '0'),
			       case when g = 1 then 'clinic_admin' else 'clinician' end, $1, g = 2, g <= 5
			from (select id, row_number() over (order by name) n from clinics) c, generate_series(1, 10) g`, []any{pwHash}},
		{"patients", `insert into patients (clinic_id, thelivu_id, display_name, birth_year, sex, language, study_arm, pin_hash, status, created_at,
			minor_at_enrolment, guardian_name, guardian_relation)
			select c.id, 'SIM-' || lpad(c.n::text, 2, '0') || lpad(g::text, 4, '0'), 'Sim Patient ' || lpad(c.n::text, 2, '0') || '-' || lpad(g::text, 4, '0'),
			       case when g % 31 = 0 then extract(year from now())::int - 16 else 1960 + g % 40 end,
			       (array['female','male','other','undisclosed'])[1 + g % 4], (array['ta','ta','en','hi'])[1 + g % 4],
			       case when g % 2 = 0 then 'intervention' else 'control' end, $1,
			       case when g % 50 = 0 then 'withdrawn' when g % 37 = 0 then 'paused' else 'active' end,
			       now() - make_interval(days => 30 + (g * 7) % 370),
			       g % 31 = 0, case when g % 31 = 0 then 'Guardian ' || g end, case when g % 31 = 0 then 'parent' end
			from (select id, row_number() over (order by name) n from clinics) c, generate_series(1, 1000) g`, []any{pinHash}},
		{"erased", `update patients set status = 'withdrawn', status_changed_at = now() - interval '2 years' where thelivu_id like 'SIM-__0097' or thelivu_id like 'SIM-__0194'`, nil},
		{"erase", `update patients set status = 'erased', display_name = 'Erased participant', birth_year = null, sex = null, pin_hash = '!erased',
			erased_at = now(), erase_mode = 'identifiers' where thelivu_id like 'SIM-__0097' or thelivu_id like 'SIM-__0194'`, nil},
		{"adherence", `create table sim_patients as select id, clinic_id, 0.35 + 0.6 * ((('x' || left(md5(id::text), 6))::bit(24)::int) / 16777215.0) as adherence
			from patients where status = 'active'`, nil},
		{"consents", `insert into consents (clinic_id, patient_id, purpose, granted, version, method)
			select clinic_id, id, 'research', (('x' || left(md5(id::text || 'c'), 2))::bit(8)::int) < 180, 'v1', 'app' from patients where status <> 'erased'`, nil},
		{"trials (last 7 days)", `insert into trials (event_id, clinic_id, patient_id, session_id, module_id, module_version, theme_id, level, idx, practice,
			outcome, correct, rt_ms, t_onset_ms, soft_goal_ms, stair_success, recorded_at, schema_version)
			select gen_random_uuid(), p.clinic_id, p.id, gen_random_uuid(), 'd2_sort_deliveries', '1.0.0', 'post', 3 + d % 3, i, false,
			       case when random() < 0.75 then 'correct' else 'wrong' end, random() < 0.75, 600 + (random() * 1800)::int, i * 1500, 2500, true,
			       date_trunc('day', now() at time zone 'Asia/Kolkata') at time zone 'Asia/Kolkata' - make_interval(days => d) + interval '19 hours' + make_interval(secs => i * 20), '1.1'
			from sim_patients p, generate_series(1, 7) d, generate_series(1, 100) i
			where (('x' || left(md5(p.id::text || d), 4))::bit(16)::int) / 65535.0 < p.adherence`, nil},
		{"history (days 8-120)", `insert into patient_days (patient_id, clinic_id, day, trials, last_at)
			select p.id, p.clinic_id, (now() at time zone 'Asia/Kolkata')::date - d, 90 + (random() * 60)::int,
			       now() - make_interval(days => d)
			from sim_patients p join patients pt on pt.id = p.id, generate_series(8, 120) d
			where (now() at time zone 'Asia/Kolkata')::date - d >= (pt.created_at at time zone 'Asia/Kolkata')::date
			  and (('x' || left(md5(p.id::text || d), 4))::bit(16)::int) / 65535.0 < p.adherence`, nil},
		{"old alerts", `insert into alerts (clinic_id, patient_id, kind, context, created_at, acknowledged_at, acknowledged_by)
			select p.clinic_id, p.id, 'not_well', 'home', now() - interval '3 days', case when random() < 0.8 then now() - interval '2 days' end, null
			from sim_patients p where random() < 0.01`, nil},
		{"analyze", `analyze`, nil},
	}
	for _, st := range steps {
		t0 := time.Now()
		tag, err := conn.Exec(ctx, st.sql, st.args...)
		if err != nil {
			return fmt.Errorf("%s: %w", st.name, err)
		}
		fmt.Printf("seed %-22s %9d rows  %6.1fs\n", st.name, tag.RowsAffected(), time.Since(t0).Seconds())
	}
	return nil
}

// ---------------------------------------------------------------- run

type clinic struct {
	ID, Name           string
	Admin, Coordinator string
	Clinicians         []string
	Patients           []patientRow
}

type patientRow struct {
	ID, ClinicID string
	Adherence    float64
}

type sim struct {
	api, apibin, out string
	apipid           int
	secret           []byte
	owner            *pgxpool.Pool // superuser: checks and job triggers
	app              *pgxpool.Pool // thelivu_app: what the API itself can do
	client           *http.Client
	clinics          []*clinic
	ownerID          string
	ownerName        map[string]string // patient id -> display name (to prove emails and the owner view never show it)

	mu    sync.Mutex
	lat   map[string][]time.Duration
	s5xx  int64
	calls map[string]int
	state *roundState
}

type roundStats struct {
	Round    int                `json:"round"`
	Seconds  float64            `json:"seconds"`
	Requests int                `json:"requests"`
	Trials   int                `json:"trials_uploaded"`
	Alerts   int                `json:"alerts_raised"`
	P95ms    map[string]float64 `json:"p95_ms"`
	P50ms    map[string]float64 `json:"p50_ms"`
	Failed   []string           `json:"failed_checks"`
	Passed   int                `json:"passed_checks"`
	RSSMB    float64            `json:"api_rss_mb"`
	DBConns  int                `json:"db_connections"`
}

func run(ctx context.Context, api string, rounds, perRound int, out, apibin string, apipid int) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	owner, err := pgxpool.New(ctx, os.Getenv("THELIVU_SIM_DB"))
	if err != nil {
		return err
	}
	defer owner.Close()
	app, err := pgxpool.New(ctx, os.Getenv("THELIVU_SIM_APP_DB"))
	if err != nil {
		return err
	}
	defer app.Close()
	s := &sim{api: api, apibin: apibin, out: out, apipid: apipid, secret: []byte(os.Getenv("THELIVU_TOKEN_SECRET")),
		owner: owner, app: app, ownerName: map[string]string{},
		client: &http.Client{Timeout: 60 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: 128, MaxConnsPerHost: 128}}}
	if err := s.load(ctx); err != nil {
		return err
	}
	var all []roundStats
	firstRSS := 0.0
	failures := map[string]int{}
	for r := 1; r <= rounds; r++ {
		st, err := s.round(ctx, r, perRound)
		if err != nil {
			return fmt.Errorf("round %d: %w", r, err)
		}
		if r == 1 {
			firstRSS = st.RSSMB
		}
		results := s.checks(ctx, r, st, firstRSS)
		for _, c := range results {
			if c.ok {
				st.Passed++
			} else {
				st.Failed = append(st.Failed, c.id+" "+c.detail)
				failures[c.id+" "+c.name]++
			}
		}
		all = append(all, st)
		fmt.Printf("round %2d %5.1fs %5d req %6d trials %3d alerts | checks %d/50 | peak p95: upload %4.0f roster %4.0f overview %4.0f page %4.0f owner %4.0f ms | burst p95: upload %4.0f roster %4.0f ms | rss %3.0fMB\n",
			r, st.Seconds, st.Requests, st.Trials, st.Alerts, st.Passed, st.P95ms["peak_upload"], st.P95ms["peak_roster"], st.P95ms["peak_overview"],
			st.P95ms["peak_patient_page"], st.P95ms["peak_owner_roster"], st.P95ms["upload"], st.P95ms["roster"], st.RSSMB)
		for _, f := range st.Failed {
			fmt.Println("   FAIL", f)
		}
	}
	b, _ := json.MarshalIndent(map[string]any{"rounds": all, "failures": failures}, "", " ")
	return os.WriteFile(out+"/results.json", b, 0o644)
}

func (s *sim) load(ctx context.Context) error {
	rows, err := s.owner.Query(ctx, `select c.id, c.name,
		(select id from staff where clinic_id = c.id and role = 'clinic_admin' limit 1),
		(select id from staff where clinic_id = c.id and unblinded limit 1),
		array(select id::text from staff where clinic_id = c.id and role = 'clinician' and not unblinded order by email)
		from clinics c where c.name like 'Hospital %' order by c.name`)
	if err != nil {
		return err
	}
	for rows.Next() {
		c := &clinic{}
		if err := rows.Scan(&c.ID, &c.Name, &c.Admin, &c.Coordinator, &c.Clinicians); err != nil {
			return err
		}
		s.clinics = append(s.clinics, c)
	}
	rows.Close()
	byID := map[string]*clinic{}
	for _, c := range s.clinics {
		byID[c.ID] = c
	}
	rows, err = s.owner.Query(ctx, `select s.id, s.clinic_id, s.adherence, p.display_name from sim_patients s join patients p on p.id = s.id where p.status = 'active'`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var p patientRow
		var name string
		if err := rows.Scan(&p.ID, &p.ClinicID, &p.Adherence, &name); err != nil {
			return err
		}
		byID[p.ClinicID].Patients = append(byID[p.ClinicID].Patients, p)
		s.ownerName[p.ID] = name
	}
	rows.Close()
	return s.owner.QueryRow(ctx, `select id from staff where role = 'platform_admin' and email = 'owner@sim.test'`).Scan(&s.ownerID)
}

func (s *sim) token(p auth.Principal) string {
	t, _ := auth.Issue(s.secret, p, time.Hour, time.Now())
	return t
}
func (s *sim) staffTok(id, role, clinic string) string {
	return s.token(auth.Principal{Subject: id, Role: role, ClinicID: clinic})
}
func (s *sim) patientTok(p patientRow) string {
	return s.token(auth.Principal{Subject: p.ID, Role: auth.RolePatient, ClinicID: p.ClinicID, PatientID: p.ID})
}

// call makes one request and records its latency under group.
func (s *sim) call(group, method, path, tok string, body any) (int, []byte) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, s.api+path, rd)
	req.Header.Set("Content-Type", "application/json")
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	t0 := time.Now()
	res, err := s.client.Do(req)
	d := time.Since(t0)
	code := 0
	var out []byte
	if err == nil {
		out, _ = io.ReadAll(res.Body)
		res.Body.Close()
		code = res.StatusCode
	}
	s.mu.Lock()
	s.lat[group] = append(s.lat[group], d)
	s.calls[group]++
	if code >= 500 || code == 0 {
		s.s5xx++
	}
	s.mu.Unlock()
	return code, out
}

type roundState struct {
	start           time.Time
	trials          int64
	alertPatients   sync.Map
	alerts          int64
	rosterCalls     int64
	revoked         []string // tokens that must now fail
	withdrawn       []string
	signedOut       []string
	enrolled        int64
	uploaded        sync.Map // patient id -> trials this round
	invoicesDue     int      // invoices the billing job should issue this round
	backdateRefused *bool    // once every hospital is invoiced: moving a period back must be refused
}

func (s *sim) round(ctx context.Context, r, perRound int) (roundStats, error) {
	s.lat = map[string][]time.Duration{}
	s.calls = map[string]int{}
	s.s5xx = 0
	rs := &roundState{start: time.Now()}
	rng := rand.New(rand.NewSource(int64(r)))
	var tasks []func()

	// Patients who train this round, weighted by their adherence.
	var pool []patientRow
	for _, c := range s.clinics {
		pool = append(pool, c.Patients...)
	}
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	chosen := 0
	for _, p := range pool {
		if chosen >= perRound {
			break
		}
		if rng.Float64() < p.Adherence {
			p := p
			notWell := rng.Float64() < 0.02
			tasks = append(tasks, func() { s.patientEvening(p, notWell, rs) })
			chosen++
		}
	}
	// Staff work.
	for _, c := range s.clinics {
		c := c
		adm := s.staffTok(c.Admin, auth.RoleClinicAdmin, c.ID)
		doc := s.staffTok(c.Clinicians[rng.Intn(len(c.Clinicians))], auth.RoleClinician, c.ID)
		for i := 0; i < 2; i++ {
			tasks = append(tasks, func() {
				if code, _ := s.call("roster", "GET", "/v1/patients?limit=2000", adm, nil); code == 200 {
					atomic.AddInt64(&rs.rosterCalls, 1)
				}
			})
		}
		tasks = append(tasks, func() {
			if code, _ := s.call("roster", "GET", "/v1/patients?limit=2000", doc, nil); code == 200 {
				atomic.AddInt64(&rs.rosterCalls, 1)
			}
		})
		for i := 0; i < 3; i++ {
			pid := c.Patients[rng.Intn(len(c.Patients))].ID
			tasks = append(tasks, func() {
				s.call("patient_page", "GET", "/v1/patients/"+pid+"/progress?days=30", doc, nil)
				s.call("patient_page", "GET", "/v1/patients/"+pid+"/outcomes", doc, nil)
				s.call("patient_page", "GET", "/v1/patients/"+pid+"/activity?days=30", doc, nil)
			})
		}
		tasks = append(tasks, func() {
			code, b := s.call("alerts", "GET", "/v1/alerts", doc, nil)
			if code != 200 {
				return
			}
			var a struct {
				Alerts []struct {
					ID int64 `json:"id"`
				} `json:"alerts"`
			}
			_ = json.Unmarshal(b, &a)
			if len(a.Alerts) > 0 {
				s.call("alerts", "POST", fmt.Sprintf("/v1/alerts/%d/acknowledge", a.Alerts[len(a.Alerts)-1].ID), doc,
					map[string]string{"note": "Called the patient; feeling better, will train tomorrow"})
			}
		})
		tasks = append(tasks, func() { s.call("overview", "GET", "/v1/overview", adm, nil) })
	}
	// The owner.
	own := s.staffTok(s.ownerID, auth.RolePlatformAdmin, "")
	for i := 0; i < 3; i++ {
		tasks = append(tasks, func() { s.call("overview", "GET", "/v1/overview", own, nil) })
	}
	for i := 0; i < 2; i++ {
		tasks = append(tasks, func() {
			if code, _ := s.call("owner_roster", "GET", "/v1/patients?limit=2000", own, nil); code == 200 {
				atomic.AddInt64(&rs.rosterCalls, 1)
			}
		})
	}
	tasks = append(tasks, func() { s.call("billing", "GET", "/v1/billing/accounts", own, nil) },
		func() { s.call("billing", "GET", "/v1/billing/invoices", own, nil) })
	// Real sign-ins with a PIN (most patients stay signed in for 30 days).
	for i := 0; i < 5; i++ {
		p := pool[rng.Intn(len(pool))]
		tasks = append(tasks, func() { s.call("login", "POST", "/v1/auth/patient/login", "", s.loginBody(ctx, p.ID, simPIN)) })
	}

	runPool(tasks, 48)
	if err := s.adminOps(ctx, r, rng, rs, own); err != nil {
		return roundStats{}, err
	}
	s.peakProbe(rng, rs, own, pool)
	if err := s.jobs(ctx, r, rs, own); err != nil {
		return roundStats{}, err
	}
	s.drainOutbox(ctx)

	st := roundStats{Round: r, Seconds: time.Since(rs.start).Seconds(), Trials: int(rs.trials), Alerts: int(rs.alerts),
		P95ms: map[string]float64{}, P50ms: map[string]float64{}}
	for g, ds := range s.lat {
		sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
		st.P95ms[g] = float64(ds[len(ds)*95/100].Microseconds()) / 1000
		st.P50ms[g] = float64(ds[len(ds)/2].Microseconds()) / 1000
		st.Requests += len(ds)
	}
	st.RSSMB = rss(s.apipid)
	_ = s.owner.QueryRow(ctx, `select count(*) from pg_stat_activity`).Scan(&st.DBConns)
	s.state = rs
	return st, nil
}

// peakProbe measures what staff feel at the real evening peak. The burst above
// packs about 600 patients' training into 15 seconds, roughly 30 times the real
// rate, to stress the system. Here patients upload at about 150 answers a second
// (7,000 daily patients, most training between 6 and 10 pm) while staff and the
// owner open their pages one after another. The speed checks use these numbers.
func (s *sim) peakProbe(rng *rand.Rand, rs *roundState, own string, pool []patientRow) {
	stop := make(chan struct{})
	done := make(chan struct{})
	picks := make([]patientRow, 64)
	for i := range picks {
		picks[i] = pool[rng.Intn(len(pool))]
	}
	go func() {
		defer close(done)
		t := time.NewTicker(333 * time.Millisecond)
		defer t.Stop()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			case <-t.C:
				p := picks[i%len(picks)]
				go func() { atomic.AddInt64(&rs.trials, int64(s.uploadBatch(p, "peak_upload", 50))) }()
			}
		}
	}()
	for i := 0; i < 8; i++ {
		c := s.clinics[rng.Intn(len(s.clinics))]
		adm := s.staffTok(c.Admin, auth.RoleClinicAdmin, c.ID)
		doc := s.staffTok(c.Clinicians[0], auth.RoleClinician, c.ID)
		if code, _ := s.call("peak_roster", "GET", "/v1/patients?limit=2000", adm, nil); code == 200 {
			atomic.AddInt64(&rs.rosterCalls, 1)
		}
		pid := c.Patients[rng.Intn(len(c.Patients))].ID
		s.call("peak_patient_page", "GET", "/v1/patients/"+pid+"/progress?days=30", doc, nil)
		s.call("peak_patient_page", "GET", "/v1/patients/"+pid+"/outcomes", doc, nil)
		s.call("peak_patient_page", "GET", "/v1/patients/"+pid+"/activity?days=30", doc, nil)
		s.call("peak_overview", "GET", "/v1/overview", own, nil)
		if i%2 == 0 {
			if code, _ := s.call("peak_owner_roster", "GET", "/v1/patients?limit=2000", own, nil); code == 200 {
				atomic.AddInt64(&rs.rosterCalls, 1)
			}
		}
	}
	close(stop)
	<-done
	time.Sleep(2 * time.Second) // let the last uploads finish
}

// uploadBatch sends one block of n answers and returns how many were stored.
func (s *sim) uploadBatch(p patientRow, group string, n int) int {
	session := newID()
	now := time.Now().UTC()
	var trials []map[string]any
	for i := 0; i < n; i++ {
		ok := i%4 != 0
		outcome := "correct"
		if !ok {
			outcome = "wrong"
		}
		trials = append(trials, map[string]any{"event_id": newID(), "session_id": session, "module_id": "d2_sort_deliveries",
			"module_version": "1.0.0", "theme_id": "post", "level": 3, "index": i, "practice": false, "outcome": outcome,
			"correct": ok, "rt_ms": 700 + (i*37)%1500, "t_onset_ms": 100, "soft_goal_ms": 2500, "stair_success": ok,
			"stimulus": map[string]any{"n": i}, "response": map[string]any{"r": i % 3},
			"recorded_at": now.Add(time.Duration(i-n) * time.Second).Format(time.RFC3339), "schema_version": "1.1"})
	}
	code, body := s.call(group, "POST", "/v1/telemetry/trials:batch", s.patientTok(p), map[string]any{"trials": trials})
	if code != 200 {
		return 0
	}
	var r struct {
		Inserted int `json:"inserted"`
	}
	_ = json.Unmarshal(body, &r)
	return r.Inserted
}

func runPool(tasks []func(), workers int) {
	ch := make(chan func())
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range ch {
				t()
			}
		}()
	}
	for _, t := range tasks {
		ch <- t
	}
	close(ch)
	wg.Wait()
}

func (s *sim) loginBody(ctx context.Context, pid, pin string) map[string]string {
	var tid string
	_ = s.owner.QueryRow(ctx, `select thelivu_id from patients where id = $1`, pid).Scan(&tid)
	return map[string]string{"thelivu_id": tid, "pin": pin, "device_id": "sim-device"}
}

func uuid4(rng *rand.Rand) string {
	b := make([]byte, 16)
	rng.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

var rngMu sync.Mutex
var shared = rand.New(rand.NewSource(42))

func newID() string {
	rngMu.Lock()
	defer rngMu.Unlock()
	return uuid4(shared)
}

// patientEvening: two blocks of training (60 answers each), the session record, and
// sometimes the "I'm not feeling well" button.
func (s *sim) patientEvening(p patientRow, notWell bool, rs *roundState) {
	tok := s.patientTok(p)
	session := newID()
	now := time.Now().UTC()
	sent := 0
	for b := 0; b < 2; b++ {
		var trials []map[string]any
		for i := 0; i < 60; i++ {
			ok := (i*7+b)%4 != 0
			outcome := "correct"
			if !ok {
				outcome = "wrong"
			}
			trials = append(trials, map[string]any{"event_id": newID(), "session_id": session, "module_id": "d2_sort_deliveries",
				"module_version": "1.0.0", "theme_id": "post", "level": 3, "index": b*60 + i, "practice": false, "outcome": outcome,
				"correct": ok, "rt_ms": 700 + (i*37)%1500, "t_onset_ms": 100, "soft_goal_ms": 2500, "stair_success": ok,
				"stimulus": map[string]any{"n": i}, "response": map[string]any{"r": i % 3},
				"recorded_at": now.Add(time.Duration(-120+b*60+i) * time.Second).Format(time.RFC3339), "schema_version": "1.1"})
		}
		code, body := s.call("upload", "POST", "/v1/telemetry/trials:batch", tok, map[string]any{"trials": trials})
		if code == 200 {
			var r struct {
				Inserted int `json:"inserted"`
			}
			_ = json.Unmarshal(body, &r)
			sent += r.Inserted
		}
	}
	atomic.AddInt64(&rs.trials, int64(sent))
	rs.uploaded.Store(p.ID, sent)
	start := now.Add(-3 * time.Minute)
	s.call("session", "PUT", "/v1/me/sessions/"+session, tok, map[string]any{"started_at": start, "ended_at": now, "minutes": 3.0,
		"games": 2, "complete": false, "focus_domain": "speed"})
	if notWell {
		if code, _ := s.call("alert", "POST", "/v1/me/alerts", tok, map[string]string{"kind": "not_well", "context": "home"}); code == 201 {
			atomic.AddInt64(&rs.alerts, 1)
			rs.alertPatients.Store(p.ID, true)
		}
	}
}

// adminOps: the day's account work at one hospital (rotating).
func (s *sim) adminOps(ctx context.Context, r int, rng *rand.Rand, rs *roundState, own string) error {
	c := s.clinics[(r-1)%len(s.clinics)]
	adm := s.staffTok(c.Admin, auth.RoleClinicAdmin, c.ID)
	coord := s.staffTok(c.Coordinator, auth.RoleClinician, c.ID)
	// Enrolment by the coordinator (sets the arm); every 5th round a 16-year-old with a guardian.
	body := map[string]any{"display_name": fmt.Sprintf("New Patient R%02d", r), "date_of_birth": "1990-05-17", "pin": "7391", "language": "ta",
		"study_arm": []string{"intervention", "control"}[r%2]}
	if r%5 == 0 {
		body["date_of_birth"] = time.Now().AddDate(-16, 0, 0).Format("2006-01-02")
		body["guardian_name"], body["guardian_relation"], body["guardian_consent"] = "Parent R"+fmt.Sprint(r), "mother", true
	}
	if code, _ := s.call("admin", "POST", "/v1/patients", coord, body); code == 201 {
		rs.enrolled++
	}
	// Lost phone: sign out devices; the old token must stop working.
	lost := c.Patients[rng.Intn(len(c.Patients))]
	oldTok := s.patientTok(lost)
	time.Sleep(1100 * time.Millisecond)
	s.call("admin", "POST", "/v1/patients/"+lost.ID+"/sign-out-devices", adm, nil)
	rs.signedOut = append(rs.signedOut, oldTok)
	// Forgotten PIN.
	pinP := c.Patients[rng.Intn(len(c.Patients))]
	s.call("admin", "PATCH", "/v1/patients/"+pinP.ID, adm, map[string]string{"pin": "5824"})
	s.call("admin", "PATCH", "/v1/patients/"+pinP.ID, adm, map[string]string{"pin": simPIN})
	// A patient leaves the programme.
	var leave patientRow
	for {
		leave = c.Patients[rng.Intn(len(c.Patients))]
		if leave.ID != lost.ID && leave.ID != pinP.ID {
			break
		}
	}
	leaveTok := s.patientTok(leave)
	time.Sleep(1100 * time.Millisecond)
	if code, _ := s.call("admin", "PATCH", "/v1/patients/"+leave.ID, adm, map[string]string{"status": "withdrawn"}); code == 204 {
		rs.withdrawn = append(rs.withdrawn, leave.ID)
		rs.revoked = append(rs.revoked, leaveTok)
		// Remove from the population that trains.
		for i, p := range c.Patients {
			if p.ID == leave.ID {
				c.Patients = append(c.Patients[:i], c.Patients[i+1:]...)
				break
			}
		}
	}
	// A staff member forgets their password.
	s.call("admin", "POST", "/v1/auth/staff/password/forgot", "", map[string]string{"email": fmt.Sprintf("clinician3@h%02d.sim.test", (r-1)%10+1)})
	return nil
}

// jobs: the billing job and the hourly missed-days check. In the first rounds one
// hospital's contract starts today, so the job must issue exactly one invoice. Once
// every hospital is invoiced, the owner (by mistake) tries to move a hospital's next
// period back to today: the API must refuse, and the job must issue nothing.
func (s *sim) jobs(ctx context.Context, r int, rs *roundState, own string) error {
	var fresh string
	err := s.owner.QueryRow(ctx, `select b.clinic_id from billing_accounts b join clinics c on c.id = b.clinic_id
		where c.name like 'Hospital %' and not exists (select 1 from invoices i where i.clinic_id = b.clinic_id) order by c.name limit 1`).Scan(&fresh)
	if err == nil {
		if _, err := s.owner.Exec(ctx, `update billing_accounts set next_period_start = (now() at time zone 'Asia/Kolkata')::date where clinic_id = $1`, fresh); err != nil {
			return err
		}
		rs.invoicesDue = 1
	} else {
		c := s.clinics[r%len(s.clinics)]
		body := map[string]any{"legal_name": c.Name, "address": "Synthetic address", "state_code": "33", "gstin": "", "billing_email": "",
			"monthly_fee_paise": 2000000, "cycle_months": 1, "gst_bp": 1800, "patient_limit": 1200,
			"next_period_start": time.Now().Format("2006-01-02")}
		code, _ := s.call("billing", "PUT", "/v1/billing/accounts/"+c.ID, own, body)
		refused := code == 409
		rs.backdateRefused = &refused
	}
	cmd := exec.Command(s.apibin, "billing", "-apply")
	cmd.Env = append(os.Environ(), "THELIVU_DATABASE_URL="+os.Getenv("THELIVU_SIM_APP_DB"), "THELIVU_PORTAL_URL=https://portal.sim.test")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("billing job: %v: %s", err, out)
	}
	for i := 0; i < 2; i++ {
		if _, err := s.app.Exec(ctx, `begin; select set_config('app.role', 'system', true); select count(*) from raise_missed_day_alerts(3); commit`); err != nil {
			return err
		}
	}
	return nil
}

func (s *sim) drainOutbox(ctx context.Context) {
	for i := 0; i < 40; i++ {
		var n int
		_ = s.owner.QueryRow(ctx, `select count(*) from email_outbox where sent_at is null and attempts < 8`).Scan(&n)
		if n == 0 {
			return
		}
		time.Sleep(time.Second)
	}
}

func rss(pid int) float64 {
	if pid == 0 {
		return 0
	}
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "VmRSS:") {
			var kb float64
			fmt.Sscanf(strings.TrimSpace(strings.TrimPrefix(l, "VmRSS:")), "%f", &kb)
			return kb / 1024
		}
	}
	return 0
}
