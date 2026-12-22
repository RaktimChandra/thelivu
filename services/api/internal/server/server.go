// Package server wires routes to handlers. Every authenticated handler runs its
// database work through db.Tx with the caller's principal, so row-level
// security scopes every query to the caller's clinic or to the patient.
package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/RaktimChandra/thelivu/services/api/internal/accounts"
	"github.com/RaktimChandra/thelivu/services/api/internal/appver"
	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/config"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
	"github.com/RaktimChandra/thelivu/services/api/internal/events"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
	"github.com/RaktimChandra/thelivu/services/api/internal/patients"
	"github.com/RaktimChandra/thelivu/services/api/internal/telemetry"
)

type Server struct {
	cfg config.Config
	db  *db.DB
	log *slog.Logger
	now func() time.Time
	box *auth.SecretBox
	met *httpx.Metrics
}

func New(cfg config.Config, d *db.DB, log *slog.Logger) *Server {
	key := cfg.DataKey
	if len(key) == 0 {
		key = cfg.TokenSecret
	}
	box, err := auth.NewSecretBox(key)
	if err != nil {
		panic(err) // only fails on an AES implementation error
	}
	if len(cfg.DataKeyPrevious) > 0 {
		if box.Previous, err = auth.NewSecretBox(cfg.DataKeyPrevious); err != nil {
			panic(err)
		}
	}
	return &Server{cfg: cfg, db: d, log: log, now: time.Now, box: box, met: httpx.NewMetrics()}
}

// Who may call what. Read-only roles (support, viewer) are admitted to reading
// routes only; the guard below refuses them anything that changes data, apart from
// their own account, and the database refuses it again (migration 0034).
var (
	// Every staff member: their own account, agreements.
	anyStaff = []string{auth.RolePlatformAdmin, auth.RolePlatformSupport, auth.RolePlatformBilling,
		auth.RoleClinicAdmin, auth.RoleClinician, auth.RoleClinicViewer, auth.RoleClinicBilling}
	// Reading clinical data (never the billing roles).
	staffRoles = []string{auth.RolePlatformAdmin, auth.RolePlatformSupport, auth.RoleClinicAdmin, auth.RoleClinician, auth.RoleClinicViewer}
	// A clinic's staff, all four roles (they accept the owner's agreements).
	clinicStaff = []string{auth.RoleClinicAdmin, auth.RoleClinician, auth.RoleClinicViewer, auth.RoleClinicBilling}
	// Reading a clinic's own clinical lists (alerts).
	clinicReaders = []string{auth.RoleClinicAdmin, auth.RoleClinician, auth.RoleClinicViewer}
	// Changing clinical data.
	clinicRoles = []string{auth.RoleClinicAdmin, auth.RoleClinician}
	// The owner only.
	platform = []string{auth.RolePlatformAdmin}
	// Everyone on the owner's side; row-level security then limits what each sees.
	ownerSide = []string{auth.RolePlatformAdmin, auth.RolePlatformSupport, auth.RolePlatformBilling}
	// The owner and support: reading the service's own state.
	platformReaders = []string{auth.RolePlatformAdmin, auth.RolePlatformSupport}
	// Administrators (changes) and those who may read what administrators read.
	admins       = []string{auth.RolePlatformAdmin, auth.RoleClinicAdmin}
	adminReaders = []string{auth.RolePlatformAdmin, auth.RolePlatformSupport, auth.RoleClinicAdmin, auth.RoleClinicViewer}
	// Billing: who reads invoices, who changes them.
	billingReaders = []string{auth.RolePlatformAdmin, auth.RolePlatformBilling, auth.RoleClinicAdmin, auth.RoleClinicBilling}
	billingWriters = []string{auth.RolePlatformAdmin, auth.RolePlatformBilling}
	patientRoles   = []string{auth.RolePatient}
)

// ownAccount: requests a read-only person may still make, all about themselves.
var ownAccount = []string{"/v1/auth/staff/", "/v1/me/profile", "/v1/me/sign-out-everywhere", "/v1/me/notifications", "/v1/legal/accept"}

// readOnlyGate refuses a read-only role any request that could change data.
func readOnlyGate(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, _ := auth.From(r.Context())
		if auth.IsReadOnly(p.Role) && r.Method != http.MethodGet && r.Method != http.MethodHead {
			own := false
			for _, prefix := range ownAccount {
				if strings.HasPrefix(r.URL.Path, prefix) {
					own = true
				}
			}
			if !own {
				httpx.Problem(w, r, http.StatusForbidden, "Forbidden", "your role can view but not change anything")
				return
			}
		}
		h(w, r)
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	req := func(roles []string, h http.HandlerFunc) http.HandlerFunc {
		return auth.Require(s.cfg.TokenKeys(), roles, func(w http.ResponseWriter, r *http.Request, code int, msg string) {
			httpx.Problem(w, r, code, http.StatusText(code), msg)
		}, readOnlyGate(s.twoFactorGate(s.agreementGate(h))))
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { httpx.JSON(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("GET /readyz", s.ready)
	mux.HandleFunc("GET /v1/app/status", s.appStatus)
	mux.HandleFunc("GET /metrics", s.metrics)
	mux.HandleFunc("POST /v1/client-errors", s.clientErrors)
	mux.HandleFunc("GET /v1/platform/client-errors", req(platformReaders, s.listClientErrors))
	mux.HandleFunc("GET /v1/patients/{id}/research-exports", req(staffRoles, s.patientResearchExports))
	mux.HandleFunc("GET /v1/reports/monthly", req(adminReaders, s.monthlyReport))
	mux.HandleFunc("GET /v1/data-quality", req(adminReaders, s.dataQuality))
	mux.HandleFunc("GET /v1/platform/security-events", req(platformReaders, s.listSecurityEvents))
	mux.HandleFunc("GET /v1/platform/trends", req(ownerSide, s.trends))

	mux.HandleFunc("POST /v1/auth/patient/login", s.patientLogin)
	mux.HandleFunc("POST /v1/auth/staff/login", s.staffLogin)

	// Patient device
	mux.HandleFunc("POST /v1/telemetry/trials:batch", req(patientRoles, s.ingestTrials))
	mux.HandleFunc("POST /v1/events:batch", req(patientRoles, s.ingestEvents))
	mux.HandleFunc("PUT /v1/me/sessions/{id}", req(patientRoles, s.putSession))
	mux.HandleFunc("POST /v1/me/alerts", req(patientRoles, s.raiseAlert))
	mux.HandleFunc("GET /v1/me/overrides", req(patientRoles, s.myOverrides))

	// Clinic portal
	mux.HandleFunc("GET /v1/patients", req(staffRoles, s.listPatients))
	mux.HandleFunc("POST /v1/patients", req(clinicRoles, s.createPatient))
	mux.HandleFunc("POST /v1/patients/bulk", req(clinicRoles, s.bulkEnrol))
	mux.HandleFunc("POST /v1/patients/{id}/move", req([]string{auth.RolePlatformAdmin}, s.movePatient))
	mux.HandleFunc("GET /v1/patients/{id}/progress", req(staffRoles, s.progress))
	mux.HandleFunc("GET /v1/patients/{id}/outcomes", req(staffRoles, s.outcomes))
	mux.HandleFunc("GET /v1/patients/{id}/activity", req(staffRoles, s.activity))
	mux.HandleFunc("GET /v1/research/trials", req(platform, s.researchTrials))
	mux.HandleFunc("GET /v1/research/redcap-dictionary", req(platform, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="thelivu-redcap-dictionary.csv"`)
		_, _ = w.Write(patients.RedcapDictionary())
	}))
	mux.HandleFunc("PUT /v1/patients/{id}/modules/{module}/override", req(clinicRoles, s.putOverride))
	mux.HandleFunc("GET /v1/patients/{id}/consents", req(staffRoles, s.consents))
	mux.HandleFunc("POST /v1/patients/{id}/consents", req(clinicRoles, s.recordConsent))
	mux.HandleFunc("GET /v1/alerts", req(clinicReaders, s.listAlerts))

	s.accountRoutes(mux, req)
	s.mailRoutes(mux, req)
	s.twoFactorRoutes(mux, req)
	s.legalRoutes(mux, req)
	s.launchRoutes(mux, req)
	s.needToKnowRoutes(mux, req)
	s.selfServiceRoutes(mux, req)

	var h http.Handler = mux
	if s.cfg.AuthPerMin > 0 {
		authPaths := []string{"/v1/auth/patient/login", "/v1/auth/staff/login",
			"/v1/auth/staff/password/forgot", "/v1/auth/staff/password/reset"}
		h = s.sharedLimit(authPaths, h) // across instances (database)
		h = httpx.NewRateLimit(s.cfg.AuthPerMin, time.Minute/time.Duration(s.cfg.AuthPerMin), s.cfg.TrustProxy).
			Middleware(authPaths, h) // this instance (memory), checked first
	}
	// Error reports need no sign-in, so they get their own, separate allowance per address:
	// 20 reports a minute (each up to 50 errors) is far above any real client.
	h = httpx.NewRateLimit(20, 3*time.Second, s.cfg.TrustProxy).Middleware([]string{"/v1/client-errors"}, h)
	h = s.appVersionGate(h)
	h = httpx.CORS(s.cfg.AllowedOrigins, h)
	h = httpx.Security(h)
	h = s.met.Middleware(h)
	h = httpx.ClientInfo(s.cfg.TrustProxy, h)
	return httpx.Logging(s.log, h)
}

// APIVersion is the contract version (contracts/openapi.yaml info.version).
const APIVersion = "2.21.1"

// appStatus tells the patient app, before or after sign-in, the lowest app version
// this server still serves (GAP G-005, G-053). No sign-in needed; nothing private.
func (s *Server) appStatus(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, 200, map[string]any{"api_version": APIVersion, "min_app_version": s.cfg.MinAppVersion,
		"update_required": appver.TooOld(r, s.cfg.MinAppVersion)})
}

// appVersionGate answers 426 to patient-app requests from versions below the
// minimum. Training keeps working offline on the phone and stays queued; the app
// asks the patient to update, and the updated app sends the queue.
func (s *Server) appVersionGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		patientPath := p == "/v1/auth/patient/login" || strings.HasPrefix(p, "/v1/me/") ||
			p == "/v1/telemetry/trials:batch" || p == "/v1/events:batch"
		if patientPath && appver.TooOld(r, s.cfg.MinAppVersion) {
			httpx.JSON(w, http.StatusUpgradeRequired, map[string]any{"type": "about:blank", "title": "Update required", "status": 426,
				"code": "update_required", "min_app_version": s.cfg.MinAppVersion,
				"detail": "this version of the Thelivu app is too old; please update it"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.Pool.Ping(ctx); err != nil {
		httpx.Problem(w, r, http.StatusServiceUnavailable, "Database unavailable", "")
		return
	}
	httpx.JSON(w, 200, map[string]string{"status": "ready"})
}

// dbUnavailable: the database could not be reached (connection refused or lost,
// or it is shutting down), as opposed to a query that failed.
func dbUnavailable(err error) bool {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return pg.Code == "57P01" || pg.Code == "57P02" || pg.Code == "57P03" || strings.HasPrefix(pg.Code, "08")
	}
	var ce *pgconn.ConnectError
	return errors.As(err, &ce) || pgconn.SafeToRetry(err) ||
		strings.Contains(err.Error(), "connection refused") || strings.Contains(err.Error(), "failed to connect")
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, db.ErrRevoked):
		httpx.Problem(w, r, http.StatusUnauthorized, "Signed out", "this sign-in is no longer valid; please sign in again")
	case errors.Is(err, errBlinded):
		httpx.JSON(w, http.StatusForbidden, map[string]any{"type": "about:blank", "title": "Blinded", "status": 403, "code": "blinded",
			"detail": "only staff your clinic admin has marked as unblinded can see or set the study arm"})
	case errors.Is(err, patients.ErrNotFound), errors.Is(err, pgx.ErrNoRows):
		httpx.Problem(w, r, http.StatusNotFound, "Not found", "")
	case errors.As(err, &pg) && pg.Code == "42501":
		httpx.Problem(w, r, http.StatusForbidden, "Forbidden", "row-level security denied this change")
	case errors.As(err, &pg) && pg.Code == "22P02":
		// Not a valid ID (for example not a UUID): nothing by that name exists.
		httpx.Problem(w, r, http.StatusNotFound, "Not found", "")
	case errors.As(err, &pg) && pg.Code == "55000":
		httpx.Problem(w, r, http.StatusConflict, "Erased", "this patient's data was erased and cannot be changed")
	case errors.As(err, &pg) && pg.Code == "23P01":
		httpx.Problem(w, r, http.StatusConflict, "Already invoiced", pg.Message)
	case errors.As(err, &pg) && pg.Code == "53400":
		httpx.JSON(w, http.StatusConflict, map[string]any{"type": "about:blank", "title": "Patient limit reached", "status": 409,
			"code": "patient_limit", "detail": pg.Message + "; withdraw a patient or ask Thelivu to raise the limit"})
	case errors.As(err, &pg) && pg.Code == "TL429":
		httpx.Problem(w, r, http.StatusTooManyRequests, "Too many links", pg.Message)
	case errors.As(err, &pg) && pg.Code == "23505":
		httpx.Problem(w, r, http.StatusConflict, "Already exists", alreadyExists(pg.ConstraintName))
	case dbUnavailable(err):
		// The database is down or restarting (GAP G-194): say so, and when to retry;
		// the phone keeps its data and the portal can show a clear message.
		s.log.Warn("database unavailable", "request_id", httpx.RequestID(r.Context()), "err", err)
		w.Header().Set("Retry-After", "30")
		httpx.Problem(w, r, http.StatusServiceUnavailable, "Temporarily unavailable", "the service is restarting; try again in a minute")
	default:
		s.log.Error("handler", "request_id", httpx.RequestID(r.Context()), "err", err)
		httpx.Problem(w, r, http.StatusInternalServerError, "Internal error", "")
	}
}

// ---------------------------------------------------------------- auth

type patientLoginReq struct {
	ThelivuID string `json:"thelivu_id"`
	PIN       string `json:"pin"`
	DeviceID  string `json:"device_id"`
}

func (s *Server) patientLogin(w http.ResponseWriter, r *http.Request) {
	var in patientLoginReq
	if !httpx.Decode(w, r, &in) {
		return
	}
	id := auth.NormalizeID(in.ThelivuID)
	var pid, clinic, hash, status, lang, name string
	var locked *time.Time
	var ok bool
	err := s.db.Tx(r.Context(), db.System, func(tx pgx.Tx) error {
		err := tx.QueryRow(r.Context(), `select id, clinic_id, pin_hash, locked_until, status, language, display_name from auth_patient_lookup($1)`, id).
			Scan(&pid, &clinic, &hash, &locked, &status, &lang, &name)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if locked != nil && locked.After(s.now()) {
			return nil
		}
		ok = status == "active" && auth.CheckSecret(hash, in.PIN)
		if _, err = tx.Exec(r.Context(), `select auth_patient_result($1, $2)`, pid, ok); err != nil || !ok {
			return err
		}
		if v := appver.From(r); v != "" {
			_, err = tx.Exec(r.Context(), `select auth_patient_app_version($1, $2)`, pid, v)
		}
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !ok {
		s.noteFailure(r, "patient_pin_failures", id)
		// One message for unknown ID, wrong PIN and lockout: no account probing.
		httpx.Problem(w, r, http.StatusUnauthorized, "Sign-in failed", "check the Thelivu ID and PIN, or ask your clinic")
		return
	}
	p := auth.Principal{Subject: pid, Role: auth.RolePatient, ClinicID: clinic, PatientID: pid}
	tok, err := auth.Issue(s.cfg.TokenSecret, p, s.cfg.PatientTTL, s.now())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"access_token": tok, "patient_id": pid, "display_name": name, "language": lang})
}

type staffLoginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	OTP      string `json:"otp"` // authenticator code, when two-factor sign-in is on
}

func (s *Server) staffLogin(w http.ResponseWriter, r *http.Request) {
	var in staffLoginReq
	if !httpx.Decode(w, r, &in) {
		return
	}
	var uid, role, hash, name string
	var clinic, sealed *string
	var locked *time.Time
	var lastStep int64
	var ok, needOTP, mfa bool
	err := s.db.Tx(r.Context(), db.System, func(tx pgx.Tx) error {
		err := tx.QueryRow(r.Context(), `select id, clinic_id, role, password_hash, locked_until, name, totp_secret, totp_last_step
			from auth_staff_lookup($1)`, strings.ToLower(strings.TrimSpace(in.Email))).
			Scan(&uid, &clinic, &role, &hash, &locked, &name, &sealed, &lastStep)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if locked != nil && locked.After(s.now()) {
			return nil
		}
		ok = auth.CheckSecret(hash, in.Password)
		if ok && sealed != nil {
			if strings.TrimSpace(in.OTP) == "" {
				// Right password, code still to come: not a failed attempt.
				ok, needOTP = false, true
				return nil
			}
			secret, _, err := s.box.OpenAny(*sealed)
			if err != nil {
				return err
			}
			step, good := auth.CheckTOTP(secret, in.OTP, s.now(), lastStep)
			ok, mfa = good, good
			if good {
				if _, err := tx.Exec(r.Context(), `select auth_staff_totp_used($1, $2)`, uid, step); err != nil {
					return err
				}
			}
		}
		_, err = tx.Exec(r.Context(), `select auth_staff_result($1, $2)`, uid, ok)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if needOTP {
		httpx.JSON(w, http.StatusUnauthorized, map[string]any{"type": "about:blank", "title": "Code required", "status": 401,
			"code": "otp_required", "detail": "enter the 6-digit code from your authenticator app"})
		return
	}
	if !ok {
		s.noteFailure(r, "staff_password_failures", strings.ToLower(strings.TrimSpace(in.Email)))
		httpx.Problem(w, r, http.StatusUnauthorized, "Sign-in failed", "")
		return
	}
	p := auth.Principal{Subject: uid, Role: role, MFA: mfa}
	clinicName := ""
	if clinic != nil {
		p.ClinicID = *clinic
		// The clinic requires two-factor of all its staff (GAP G-107, migration 0026);
		// its name is shown in the portal, so staff always see which clinic they are in.
		if err := s.db.Tx(r.Context(), db.System, func(tx pgx.Tx) error {
			return tx.QueryRow(r.Context(), `select clinic_requires_2fa($1), clinic_display_name($1)`, *clinic).
				Scan(&p.MFARequired, &clinicName)
		}); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	tok, err := auth.Issue(s.cfg.TokenSecret, p, s.cfg.TokenTTL, s.now())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.recordSignIn(r, uid, mfa)
	httpx.JSON(w, 200, map[string]any{"access_token": tok, "role": role, "clinic_id": p.ClinicID, "clinic_name": clinicName, "name": name,
		"two_factor": sealed != nil, "two_factor_required": s.mustUse2FA(p) && !mfa})
}

// ---------------------------------------------------------------- patient device

func (s *Server) ingestTrials(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var b telemetry.Batch
	if !httpx.Decode(w, r, &b) {
		return
	}
	if len(b.Trials) == 0 || len(b.Trials) > telemetry.MaxBatch {
		httpx.Problem(w, r, http.StatusUnprocessableEntity, "Invalid batch", "send 1 to 500 trials")
		return
	}
	// A phone with a wrong clock: correct each row by the difference (GAP G-010).
	if d, ok := appver.Skew(r, s.now()); ok {
		b.ShiftClock(d)
		s.log.Info("phone clock corrected", "request_id", httpx.RequestID(r.Context()), "patient", p.PatientID, "skew_s", int(d.Seconds()))
	}
	// Rows that can never be valid are reported and left out; the valid rows are
	// stored. Refusing the whole batch would leave the phone retrying it forever.
	problems := b.Validate(s.now())
	rejected := rejectedList(problems)
	if len(problems) > 0 {
		valid := b.Trials[:0:0]
		for i, t := range b.Trials {
			if _, bad := problems[i]; !bad {
				valid = append(valid, t)
			}
		}
		b.Trials = valid
		s.log.Warn("trials rejected", "request_id", httpx.RequestID(r.Context()), "patient", p.PatientID, "count", len(problems), "first", rejected[0]["problem"])
	}
	var inserted int64
	if len(b.Trials) > 0 {
		err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
			var err error
			inserted, err = telemetry.Insert(r.Context(), tx, p.ClinicID, p.PatientID, &b)
			return err
		})
		if err != nil {
			s.fail(w, r, err)
			return
		}
	}
	httpx.JSON(w, 200, map[string]any{"accepted": len(b.Trials), "inserted": inserted, "duplicates": int64(len(b.Trials)) - inserted, "rejected": rejected})
}

// rejectedList turns {index: problem} into a stable, sorted list for the reply.
func rejectedList(problems map[int]string) []map[string]any {
	out := make([]map[string]any, 0, len(problems))
	for i, msg := range problems {
		out = append(out, map[string]any{"index": i, "problem": msg})
	}
	sort.Slice(out, func(a, b int) bool { return out[a]["index"].(int) < out[b]["index"].(int) })
	return out
}

func (s *Server) ingestEvents(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var b events.Batch
	if !httpx.Decode(w, r, &b) {
		return
	}
	if len(b.Events) == 0 || len(b.Events) > events.MaxBatch {
		httpx.Problem(w, r, http.StatusUnprocessableEntity, "Invalid batch", "send 1 to 500 events")
		return
	}
	if d, ok := appver.Skew(r, s.now()); ok {
		b.ShiftClock(d)
	}
	problems := b.Validate(s.now())
	rejected := rejectedList(problems)
	if len(problems) > 0 {
		valid := b.Events[:0:0]
		for i, e := range b.Events {
			if _, bad := problems[i]; !bad {
				valid = append(valid, e)
			}
		}
		b.Events = valid
		s.log.Warn("events rejected", "request_id", httpx.RequestID(r.Context()), "patient", p.PatientID, "count", len(problems), "first", rejected[0]["problem"])
	}
	var inserted int64
	if len(b.Events) > 0 {
		err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
			var err error
			inserted, err = events.Insert(r.Context(), tx, p.ClinicID, p.PatientID, &b)
			return err
		})
		if err != nil {
			s.fail(w, r, err)
			return
		}
	}
	httpx.JSON(w, 200, map[string]any{"accepted": len(b.Events), "inserted": inserted, "duplicates": int64(len(b.Events)) - inserted, "rejected": rejected})
}

func (s *Server) outcomes(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var out patients.Outcomes
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var err error
		if out, err = patients.GetOutcomes(r.Context(), tx, r.PathValue("id")); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "read", "patient_outcomes", r.PathValue("id"))
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, out)
}

// researchTrials: de-identified, consent-gated export for the platform admin.
func (s *Server) researchTrials(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	purpose := r.URL.Query().Get("purpose")
	if !patients.ResearchPurposes[purpose] {
		httpx.Problem(w, r, 422, "Invalid purpose", "purpose must be research, model_training or product_improvement")
		return
	}
	since := s.now().AddDate(0, 0, -30)
	if v := r.URL.Query().Get("since"); v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			httpx.Problem(w, r, 422, "Invalid since", "use YYYY-MM-DD")
			return
		}
		since = t
	}
	limit := 10000
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v >= 1 && v <= 50000 {
		limit = v
	}
	// Who the export is for, recorded with the pseudonyms it holds, so a later
	// withdrawal of consent can be passed on to them (GAP G-115).
	recipient := strings.TrimSpace(r.URL.Query().Get("recipient"))
	if len(recipient) < 2 || len(recipient) > 200 {
		httpx.Problem(w, r, 422, "Who is it for?", "add recipient=<who will receive this export>, for example the study statistician's name")
		return
	}
	// The next page starts after the pseudonym the previous page gave as "next".
	after := r.URL.Query().Get("after")
	if after != "" && !pseudonymRe.MatchString(after) {
		httpx.Problem(w, r, 422, "Invalid after", "use the \"next\" value of the previous page")
		return
	}
	var rows []patients.ResearchTrial
	var next string
	var dc patients.Disclosure
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var err error
		if rows, next, err = patients.ExportTrials(r.Context(), tx, purpose, since, limit, after); err != nil {
			return err
		}
		// Small groups and free text are flagged, in the answer and in the audit
		// trail, for the study team to review before sharing (GAP G-116).
		dc = patients.CheckDisclosure(rows)
		seen := map[string]bool{}
		var ps []string
		for _, t := range rows {
			if !seen[t.Pseudonym] {
				seen[t.Pseudonym] = true
				ps = append(ps, t.Pseudonym)
			}
		}
		if _, err := tx.Exec(r.Context(), `select research_export_record($1, $2, $3, $4, $5)`, purpose, since, recipient, len(rows), ps); err != nil {
			return err
		}
		action := "export:" + purpose
		if len(dc.Warnings) > 0 {
			action += ":review"
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, "", action, "trials", since.Format("2006-01-02"))
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if rows == nil {
		rows = []patients.ResearchTrial{}
	}
	if len(dc.Warnings) > 0 {
		w.Header().Set("X-Thelivu-Disclosure", "review")
	}
	if next != "" {
		w.Header().Set("X-Thelivu-Next", next) // more pages: ask again with after=<this>
	}
	if r.URL.Query().Get("format") == "redcap" {
		// The same export, as REDCap import rows (G-091); recorded and audited above.
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="thelivu-redcap-`+since.Format("2006-01-02")+`.csv"`)
		_, _ = w.Write(patients.RedcapCSV(rows))
		return
	}
	httpx.JSON(w, 200, map[string]any{"purpose": purpose, "since": since.Format("2006-01-02"), "count": len(rows), "trials": rows, "disclosure": dc,
		"next": next, "complete": next == ""})
}

type sessionReq struct {
	StartedAt   time.Time  `json:"started_at"`
	EndedAt     *time.Time `json:"ended_at"`
	Minutes     float64    `json:"minutes"`
	Games       int        `json:"games"`
	Complete    bool       `json:"complete"`
	FocusDomain string     `json:"focus_domain"`
}

func (s *Server) putSession(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in sessionReq
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Minutes < 0 || in.Minutes > 600 || in.Games < 0 || in.Games > 200 {
		httpx.Problem(w, r, http.StatusUnprocessableEntity, "Invalid session", "minutes or games out of range")
		return
	}
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `insert into sessions (id, clinic_id, patient_id, started_at, ended_at, minutes, games, complete, focus_domain)
			values ($1,$2,$3,$4,$5,$6,$7,$8,nullif($9,''))
			on conflict (id) do update set ended_at = excluded.ended_at, minutes = excluded.minutes,
			  games = excluded.games, complete = excluded.complete`,
			r.PathValue("id"), p.ClinicID, p.PatientID, in.StartedAt, in.EndedAt, in.Minutes, in.Games, in.Complete, in.FocusDomain)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type alertReq struct {
	Kind    string `json:"kind"`
	Context string `json:"context"`
}

func (s *Server) raiseAlert(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in alertReq
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Kind != "not_well" {
		httpx.Problem(w, r, http.StatusUnprocessableEntity, "Invalid alert", "patients can raise kind=not_well")
		return
	}
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `insert into alerts (clinic_id, patient_id, kind, context) values ($1,$2,$3,left($4, 120))`,
			p.ClinicID, p.PatientID, in.Kind, in.Context); err != nil {
			return err
		}
		return queueAlertEmail(r, tx, p, in.Context, s.cfg.PortalURL)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (s *Server) myOverrides(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var out map[string]patients.Override
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var err error
		out, err = patients.OverridesFor(r.Context(), tx, p.PatientID)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"overrides": out})
}

// ---------------------------------------------------------------- clinic portal

// errBlinded: a blinded staff member tried to see or set a study arm (migration 0011).
var errBlinded = errors.New("blinded")

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// A research pseudonym ("P-" and ten hex digits, migration 0002), as used for paging.
var pseudonymRe = regexp.MustCompile(`^P-[0-9A-F]{10}$`)

func (s *Server) listPatients(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	qs := r.URL.Query()
	f := patients.Filter{Q: qs.Get("q"), Clinic: qs.Get("clinic")}
	f.Limit, _ = strconv.Atoi(qs.Get("limit"))
	f.Offset, _ = strconv.Atoi(qs.Get("offset"))
	if f.Limit < 0 || f.Limit > 5000 || f.Offset < 0 || len(f.Q) > 80 || (f.Clinic != "" && !uuidRe.MatchString(f.Clinic)) {
		httpx.Problem(w, r, 422, "Invalid query", "limit is 1 to 5000, offset 0 or more, q at most 80 characters, clinic a clinic ID")
		return
	}
	var list []patients.Summary
	var counts patients.Counts
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var err error
		if list, counts, err = patients.List(r.Context(), tx, f); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "list", "patients", "*")
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"patients": nonNil(list), "total": counts.Total, "counts": counts})
}

func (s *Server) createPatient(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in patients.NewPatient
	if !httpx.Decode(w, r, &in) {
		return
	}
	dob, err := time.Parse("2006-01-02", in.DateOfBirth)
	switch {
	case len(strings.TrimSpace(in.DisplayName)) < 2:
		httpx.Problem(w, r, 422, "Invalid patient", "display_name is required")
		return
	case err != nil || dob.After(s.now()) || dob.Year() < 1900:
		httpx.Problem(w, r, 422, "Invalid patient", "date_of_birth must be YYYY-MM-DD")
		return
	case len(in.PIN) < 4 || len(in.PIN) > 6 || strings.Trim(in.PIN, "0123456789") != "":
		httpx.Problem(w, r, 422, "Invalid patient", "pin must be 4 to 6 digits")
		return
	case auth.WeakPIN(in.PIN):
		httpx.Problem(w, r, 422, "Invalid patient", "choose a PIN that is not one repeated digit or a simple run like 1234")
		return
	}
	minor := patients.AgeOn(dob, s.today()) < 18
	if minor {
		g, rel := strings.TrimSpace(in.GuardianName), strings.TrimSpace(in.GuardianRelation)
		if len(g) < 2 || len(g) > 120 || len(rel) < 2 || len(rel) > 60 || !in.GuardianConsent {
			httpx.JSON(w, 422, map[string]any{"type": "about:blank", "title": "Guardian consent required", "status": 422, "code": "guardian_required",
				"detail": "this patient is under 18: record the parent's or lawful guardian's name and relationship, and confirm they consented"})
			return
		}
	}
	// Probably the same person enrolled twice (GAP G-087): ask before going ahead.
	if !in.ConfirmDuplicate {
		var dups []patients.Similar
		if err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
			dups, err = patients.LikelyDuplicates(r.Context(), tx, in.DisplayName, dob.Year())
			return
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		if len(dups) > 0 {
			httpx.JSON(w, http.StatusConflict, map[string]any{"type": "about:blank", "title": "Possible duplicate", "status": 409, "code": "possible_duplicate",
				"detail":  "a patient with the same name and birth year is already enrolled; check it is not the same person, then send confirm_duplicate: true to enrol anyway",
				"matches": dups})
			return
		}
	}
	hash, err := auth.HashSecret(in.PIN)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var id, tid string
	for attempt := 0; attempt < 5; attempt++ {
		if tid, err = auth.NewThelivuID(in.DisplayName, dob); err != nil {
			break
		}
		err = s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
			if in.StudyArm == "intervention" || in.StudyArm == "control" {
				if ok, e := patients.MaySeeArm(r.Context(), tx); e != nil || !ok {
					if e == nil {
						e = errBlinded
					}
					return e
				}
			}
			var e error
			if id, e = patients.Create(r.Context(), tx, p.ClinicID, tid, hash, in, dob.Year(), minor); e != nil {
				return e
			}
			action := "create"
			if minor {
				action = "create:minor_with_guardian_consent"
			}
			return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, action, "patient", id)
		})
		var pg *pgconn.PgError
		if !(errors.As(err, &pg) && pg.Code == "23505") {
			break // success or a non-collision error
		}
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]string{"id": id, "thelivu_id": tid})
}

func (s *Server) progress(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	days := 30
	if v, err := strconv.Atoi(r.URL.Query().Get("days")); err == nil && v >= 1 && v <= 365 {
		days = v
	}
	var out patients.Progress
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var err error
		if out, err = patients.GetProgress(r.Context(), tx, r.PathValue("id"), days); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "read", "patient_progress", r.PathValue("id"))
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, out)
}

// activity: the patient's timeline (sessions, games, answers, alerts, consent,
// overrides, staff actions), newest first. ?days=1..365 (default 30).
func (s *Server) activity(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	days := 30
	if v, err := strconv.Atoi(r.URL.Query().Get("days")); err == nil && v >= 1 && v <= 365 {
		days = v
	}
	var out []patients.ActivityItem
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		if out, err = patients.Activity(r.Context(), tx, r.PathValue("id"), days, 500); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "read", "patient_activity", r.PathValue("id"))
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"days": days, "items": nonNil(out)})
}

func (s *Server) putOverride(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in patients.Override
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.Validate(); msg != "" {
		httpx.Problem(w, r, 422, "Invalid override", msg)
		return
	}
	pid, mod := r.PathValue("id"), r.PathValue("module")
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if err := patients.PutOverride(r.Context(), tx, p.ClinicID, pid, mod, p.Subject, in); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "override:"+mod, "patient", pid)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// recordConsent appends a grant or withdrawal; the latest row per purpose is in force.
func (s *Server) recordConsent(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in patients.ConsentIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.Validate(); msg != "" {
		httpx.Problem(w, r, 422, "Invalid consent", msg)
		return
	}
	pid := r.PathValue("id")
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if err := patients.RecordConsent(r.Context(), tx, p.ClinicID, pid, p.Subject, in); err != nil {
			return err
		}
		action := "consent_withdrawn:" + in.Purpose
		if *in.Granted {
			action = "consent_granted:" + in.Purpose
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, action, "patient", pid)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (s *Server) consents(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var out []patients.Consent
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var err error
		if out, err = patients.ConsentHistory(r.Context(), tx, r.PathValue("id")); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "read", "patient_consents", r.PathValue("id"))
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if out == nil {
		out = []patients.Consent{}
	}
	httpx.JSON(w, 200, map[string]any{"consents": out})
}

func (s *Server) listAlerts(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	type alert struct {
		ID          int64     `json:"id"`
		PatientID   string    `json:"patient_id"`
		DisplayName string    `json:"display_name"`
		Kind        string    `json:"kind"`
		Context     string    `json:"context"`
		CreatedAt   time.Time `json:"created_at"`
		Escalation  int16     `json:"escalation_level"` // 1: clinic admins emailed; 2: the owner too
	}
	// Pages of 100, newest first; ?before=<id> gives the next older page (GAP G-078).
	before, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
	var out []alert
	var total int
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `select count(*)::int from alerts a join patients p on p.id = a.patient_id where a.acknowledged_at is null`).Scan(&total); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `select a.id, a.patient_id, p.display_name, a.kind, a.context, a.created_at, a.escalation_level
			from alerts a join patients p on p.id = a.patient_id where a.acknowledged_at is null and ($1 = 0 or a.id < $1)
			order by a.id desc limit 100`, before)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (alert, error) {
			var a alert
			err := r.Scan(&a.ID, &a.PatientID, &a.DisplayName, &a.Kind, &a.Context, &a.CreatedAt, &a.Escalation)
			return a, err
		})
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"alerts": nonNil(out), "open_total": total})
}

// trends: the service month by month (G-088). Support staff get zero revenue and
// billing staff zero patient counts: row-level security decides, not this handler.
func (s *Server) trends(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	months, _ := strconv.Atoi(r.URL.Query().Get("months"))
	var out []accounts.MonthTrend
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		out, err = accounts.Trends(r.Context(), tx, s.today(), months)
		return
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"months": nonNil(out)})
}

// alreadyExists says in words what is already there; the database's own name for
// the rule is never shown (it means nothing to staff).
func alreadyExists(constraint string) string {
	switch constraint {
	case "staff_email_key":
		return "someone already has a portal account with this email address; each person needs their own address"
	case "patients_thelivu_id_key":
		return "that Thelivu ID is already in use; try again and a new one is made"
	case "legal_documents_kind_language_version_key":
		return "a document of this kind, language and version already exists; give the new one a new version"
	case "legal_one_published":
		return "another version of this document is already published; retire it first"
	case "invoices_number_key", "credit_notes_number_key":
		return "that number is already used; try again"
	}
	return "that already exists"
}
