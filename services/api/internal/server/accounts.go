package server

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/accounts"
	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
	"github.com/RaktimChandra/thelivu/services/api/internal/mail"
	"github.com/RaktimChandra/thelivu/services/api/internal/patients"
)

// Account management: clinic onboarding (platform admin), staff (clinic admin for
// their own clinic, platform admin for any), patient status / PIN reset / sign out
// of devices (clinic staff). Row-level security enforces the clinic boundary; the
// checks here give clear errors and keep roles from escalating.

func (s *Server) accountRoutes(mux *http.ServeMux, req func([]string, http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("GET /v1/clinics", req(platformReaders, s.listClinics))
	mux.HandleFunc("POST /v1/clinics", req(platform, s.createClinic))
	mux.HandleFunc("PUT /v1/clinics/{id}/status", req(platform, s.setClinicStatus))
	mux.HandleFunc("GET /v1/staff", req(adminReaders, s.listStaff))
	mux.HandleFunc("POST /v1/staff", req(admins, s.createStaff))
	mux.HandleFunc("POST /v1/staff/{id}/disable", req(admins, s.disableStaff))
	mux.HandleFunc("POST /v1/staff/{id}/send-link", req(admins, s.sendStaffLink))
	mux.HandleFunc("POST /v1/auth/staff/password", req(anyStaff, s.changePassword))
	mux.HandleFunc("PATCH /v1/patients/{id}", req(clinicRoles, s.patchPatient))
	mux.HandleFunc("POST /v1/patients/{id}/sign-out-devices", req(clinicRoles, s.signOutDevices))
	mux.HandleFunc("POST /v1/alerts/{id}/acknowledge", req(clinicRoles, s.ackAlert))
	mux.HandleFunc("GET /v1/patients/{id}/export", req(clinicRoles, s.exportPatient))
	mux.HandleFunc("GET /v1/audit", req(adminReaders, s.auditTrail))
	mux.HandleFunc("GET /v1/audit/owner-access", req(adminReaders, s.ownerAccess))
	mux.HandleFunc("GET /v1/clinic/settings", req(adminReaders, s.getClinicSettings))
	mux.HandleFunc("PUT /v1/clinic/settings", req(admins, s.putClinicSettings))
	mux.HandleFunc("GET /v1/clinic/performance-rule", req(adminReaders, s.getPerfRule))
	mux.HandleFunc("PUT /v1/clinic/performance-rule", req(admins, s.putPerfRule))
	mux.HandleFunc("POST /v1/patients/{id}/erase", req(admins, s.erasePatient))
	mux.HandleFunc("PUT /v1/staff/{id}/unblinded", req([]string{auth.RoleClinicAdmin}, s.setUnblinded))
	mux.HandleFunc("GET /v1/me/access", req(anyStaff, s.myAccess))
	mux.HandleFunc("PUT /v1/platform/owner-identity", req(platform, s.setOwnerIdentity))
}

// setUnblinded: a clinic admin marks a colleague as allowed to see study arms
// (for example the trial coordinator). Audited.
func (s *Server) setUnblinded(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		Unblinded *bool `json:"unblinded"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Unblinded == nil {
		httpx.Problem(w, r, 422, "Invalid setting", "send unblinded: true or false")
		return
	}
	id := r.PathValue("id")
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if err := accounts.SetUnblinded(r.Context(), tx, id, *in.Unblinded); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "unblinded:"+strconv.FormatBool(*in.Unblinded), "staff", id)
	})
	if err != nil {
		s.accountsFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// myAccess tells the portal what the signed-in person may see.
func (s *Server) myAccess(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var arm, names bool
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select app_may_see_arm(), app_may_see_identity()`).Scan(&arm, &names)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]bool{"study_arm": arm, "patient_names": names})
}

// setOwnerIdentity: the owner chooses to see patients' names (only after counsel
// confirms the owner may; GAP-REGISTER G-101). Audited.
func (s *Server) setOwnerIdentity(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		OwnerSeesIdentity *bool `json:"owner_sees_identity"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.OwnerSeesIdentity == nil {
		httpx.Problem(w, r, 422, "Invalid setting", "send owner_sees_identity: true or false")
		return
	}
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `update platform_settings set owner_sees_identity = $1, updated_at = now()`, *in.OwnerSeesIdentity); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, "", "owner_sees_identity:"+strconv.FormatBool(*in.OwnerSeesIdentity), "platform", "settings")
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) accountsFail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, accounts.ErrNotFound) {
		err = patients.ErrNotFound
	}
	s.fail(w, r, err)
}

func (s *Server) listClinics(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var out []accounts.Clinic
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) { out, err = accounts.ListClinics(r.Context(), tx); return })
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"clinics": nonNil(out)})
}

func (s *Server) createClinic(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in accounts.ClinicIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.Validate(); msg != "" {
		httpx.Problem(w, r, 422, "Invalid clinic", msg)
		return
	}
	var id string
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		if id, err = accounts.CreateClinic(r.Context(), tx, in); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, "", "create", "clinic", id)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (s *Server) setClinicStatus(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		Status string `json:"status"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Status != "active" && in.Status != "suspended" && in.Status != "closed" {
		httpx.Problem(w, r, 422, "Invalid status", "status is active, suspended or closed")
		return
	}
	id := r.PathValue("id")
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if err := accounts.SetClinicStatus(r.Context(), tx, id, in.Status); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, id, "status:"+in.Status, "clinic", id)
	})
	if err != nil {
		s.accountsFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listStaff(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var out []accounts.Staff
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		if out, err = accounts.ListStaff(r.Context(), tx); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "list", "staff", "*")
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"staff": nonNil(out)})
}

func (s *Server) createStaff(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in accounts.StaffIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.Validate(); msg != "" {
		httpx.Problem(w, r, 422, "Invalid staff member", msg)
		return
	}
	clinic := p.ClinicID
	if auth.IsPlatformRole(in.Role) {
		// The owner's own staff (support, billing) belong to no clinic.
		if p.Role != auth.RolePlatformAdmin {
			httpx.Problem(w, r, http.StatusForbidden, "Forbidden", "only the owner adds owner-side staff")
			return
		}
		if in.ClinicID != "" {
			httpx.Problem(w, r, 422, "Invalid staff member", "owner-side staff belong to no clinic: leave clinic_id empty")
			return
		}
		clinic = ""
	} else if p.Role == auth.RolePlatformAdmin {
		if in.ClinicID == "" {
			httpx.Problem(w, r, 422, "Invalid staff member", "clinic_id is required")
			return
		}
		clinic = in.ClinicID
	} else if in.ClinicID != "" && in.ClinicID != p.ClinicID {
		httpx.Problem(w, r, http.StatusForbidden, "Forbidden", "clinic admins add staff to their own clinic only")
		return
	}
	hash := accounts.InvitedHash
	if !in.Invite {
		var err error
		if hash, err = auth.HashSecret(in.Password); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	var id string
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		if id, err = accounts.CreateStaff(r.Context(), tx, clinic, in, hash); err != nil {
			return err
		}
		if err = patients.Audit(r.Context(), tx, p.Subject, p.Role, clinic, "create:"+in.Role, "staff", id); err != nil {
			return err
		}
		if in.Invite {
			_, err = s.queueStaffLink(r, tx, id, true)
		}
		return err
	})
	if err != nil {
		s.fail(w, r, err) // 23505 -> 409 when the email is taken
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": id, "invited": in.Invite})
}

// inviteTTL: an invitation link lasts three days; a reset link sent by an
// administrator lasts as long as one the person asks for themselves.
const inviteTTL = 72 * time.Hour

// sendStaffLink: an administrator emails a colleague a link to set their password
// (GAP G-019). An invitee whose link expired gets a fresh invitation.
func (s *Server) sendStaffLink(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	id := r.PathValue("id")
	if id == p.Subject {
		httpx.Problem(w, r, 422, "Not allowed", "change your own password under My account")
		return
	}
	var kind string
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		var pending bool
		if err = tx.QueryRow(r.Context(), `select password_hash = $2 from staff where id = $1`, id, accounts.InvitedHash).Scan(&pending); err != nil {
			return err
		}
		kind, err = s.queueStaffLink(r, tx, id, pending)
		return err
	})
	if err != nil {
		s.fail(w, r, err) // TL429 -> 429 after three links in an hour
		return
	}
	httpx.JSON(w, http.StatusAccepted, map[string]string{"status": "sent", "kind": kind})
}

// queueStaffLink makes a single-use set-password token for a staff member and
// queues the email in the caller's transaction. Only a hash of the token is stored.
func (s *Server) queueStaffLink(r *http.Request, tx pgx.Tx, staffID string, invite bool) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))
	ttl := resetTTL
	if invite {
		ttl = inviteTTL
	}
	var name, email string
	var clinic *string
	err := tx.QueryRow(r.Context(), `select name, email, clinic_id::text from staff_issue_reset($1, $2, $3)`, staffID, hash[:], ttl).
		Scan(&name, &email, &clinic)
	if err != nil {
		return "", err // no row: not found, disabled, or another clinic's
	}
	link := s.cfg.PortalURL + "/#/reset-password?token=" + token
	kind, subject, body := "password_reset", "", ""
	if invite {
		var clinicName string
		if clinic != nil {
			if err := tx.QueryRow(r.Context(), `select name from clinics where id = $1`, *clinic).Scan(&clinicName); err != nil {
				return "", err
			}
		}
		kind = "invite"
		link += "&welcome=1"
		subject, body = mail.InviteEmail(name, clinicName, link, int(inviteTTL/time.Hour))
	} else {
		subject, body = mail.AdminLinkEmail(name, link, int(resetTTL/time.Minute))
	}
	_, err = tx.Exec(r.Context(), `insert into email_outbox (clinic_id, to_addr, subject, body, kind) values ($1, $2, $3, $4, $5)`,
		clinic, email, subject, body, kind)
	return kind, err
}

func (s *Server) disableStaff(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	id := r.PathValue("id")
	if id == p.Subject {
		httpx.Problem(w, r, 422, "Not allowed", "you cannot disable your own account")
		return
	}
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if err := accounts.DisableStaff(r.Context(), tx, id); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "disable", "staff", id)
	})
	if err != nil {
		s.accountsFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// changePassword: the current password is required; other sessions end, and a
// fresh token is returned so this one carries on.
func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		Current string `json:"current_password"`
		New     string `json:"new_password"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := accounts.PasswordProblem(in.New); msg != "" {
		httpx.Problem(w, r, 422, "Invalid password", msg)
		return
	}
	hash, err := auth.HashSecret(in.New)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	wrong := false
	err = s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		old, err := accounts.OwnPasswordHash(r.Context(), tx)
		if err != nil {
			return err
		}
		if !auth.CheckSecret(old, in.Current) {
			wrong = true
			return nil
		}
		if err := accounts.ChangePassword(r.Context(), tx, hash); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "change_password", "staff", p.Subject)
	})
	if err != nil {
		s.accountsFail(w, r, err)
		return
	}
	if wrong {
		httpx.Problem(w, r, http.StatusUnauthorized, "Password not changed", "the current password is not right")
		return
	}
	tok, err := auth.Issue(s.cfg.TokenSecret, p, s.cfg.TokenTTL, s.now())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]string{"access_token": tok})
}

func (s *Server) patchPatient(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in accounts.PatientPatch
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.Validate(); msg != "" {
		httpx.Problem(w, r, 422, "Invalid change", msg)
		return
	}
	var pinHash *string
	if in.PIN != nil && auth.WeakPIN(*in.PIN) {
		httpx.Problem(w, r, 422, "Invalid change", "choose a PIN that is not one repeated digit or a simple run like 1234")
		return
	}
	if in.PIN != nil {
		h, err := auth.HashSecret(*in.PIN)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		pinHash = &h
	}
	id := r.PathValue("id")
	action := "update"
	switch {
	case in.PIN != nil:
		action = "reset_pin"
	case in.Status != nil:
		action = "status:" + *in.Status
	}
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if in.StudyArm != nil {
			if ok, err := patients.MaySeeArm(r.Context(), tx); err != nil || !ok {
				if err == nil {
					err = errBlinded
				}
				return err
			}
		}
		if err := accounts.UpdatePatient(r.Context(), tx, id, in, pinHash); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, action, "patient", id)
	})
	if err != nil {
		s.accountsFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// erasePatient: DPDP s.12 erasure of a withdrawn patient (clinic admin or owner).
func (s *Server) erasePatient(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in patients.EraseIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.Validate(); msg != "" {
		httpx.Problem(w, r, 422, "Invalid erasure", msg)
		return
	}
	id := r.PathValue("id")
	var out patients.Erased
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		if out, err = patients.Erase(r.Context(), tx, id, in.Mode); err != nil {
			return err
		}
		return patients.AuditErasure(r.Context(), tx, p.Subject, p.Role, id, strings.TrimSpace(in.Reason), out)
	})
	if errors.Is(err, patients.ErrNotWithdrawn) {
		httpx.Problem(w, r, http.StatusConflict, "Not withdrawn", "record the patient as withdrawn first; erasure is only for withdrawn patients")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.log.Info("patient erased", "request_id", httpx.RequestID(r.Context()), "mode", out.Mode)
	httpx.JSON(w, 200, out)
}

func (s *Server) signOutDevices(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	id := r.PathValue("id")
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if err := accounts.SignOutDevices(r.Context(), tx, id); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "sign_out_devices", "patient", id)
	})
	if err != nil {
		s.accountsFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ackAlert records that a clinician has followed up a safety alert, with a short note.
func (s *Server) ackAlert(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		Note string `json:"note"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if n := len([]rune(in.Note)); n < 3 || n > 300 {
		httpx.Problem(w, r, 422, "Invalid note", "say briefly what was done, 3 to 300 characters")
		return
	}
	id := r.PathValue("id")
	if _, err := strconv.ParseInt(id, 10, 64); err != nil {
		httpx.Problem(w, r, http.StatusNotFound, "Not found", "")
		return
	}
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		// Only for a patient the caller can see (need-to-know, migration 0024).
		tag, err := tx.Exec(r.Context(), `update alerts set acknowledged_by = $2::uuid, acknowledged_at = now(), ack_note = $3
			where id = $1::bigint and acknowledged_at is null and patient_id in (select id from patients)`, id, p.Subject, in.Note)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return accounts.ErrNotFound
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "acknowledge", "alert", id)
	})
	if err != nil {
		s.accountsFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// exportPatient: everything held about one patient, as a JSON file (access requests).
func (s *Server) exportPatient(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	id := r.PathValue("id")
	var out []byte
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		if out, err = patients.ExportPatient(r.Context(), tx, id); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "export", "patient", id)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="thelivu-patient-export.json"`)
	_, _ = w.Write(out)
}

// auditTrail: who read or changed what, newest first (clinic admin: own clinic).
// ?q= searches names, actions and record IDs; ?from= and ?to= are India dates;
// ?format=csv downloads up to 10,000 entries (GAP G-067). The download is audited.
func (s *Server) auditTrail(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	q := r.URL.Query()
	csvOut := q.Get("format") == "csv"
	f := patients.AuditFilter{Limit: 200, Q: q.Get("q")}
	if csvOut {
		f.Limit = 10000
	} else if v, err := strconv.Atoi(q.Get("limit")); err == nil && v >= 1 && v <= 1000 {
		f.Limit = v
	}
	if len(f.Q) > 100 {
		httpx.Problem(w, r, 422, "Invalid search", "search for at most 100 characters")
		return
	}
	if v := q.Get("before"); v != "" {
		t, err := time.Parse(time.RFC3339Nano, v)
		if err != nil {
			httpx.Problem(w, r, 422, "Invalid before", "before must be an RFC 3339 time")
			return
		}
		f.Before = &t
	}
	for _, d := range []struct {
		key string
		dst **time.Time
	}{{"from", &f.From}, {"to", &f.To}} {
		if v := q.Get(d.key); v != "" {
			t, err := time.Parse("2006-01-02", v)
			if err != nil {
				httpx.Problem(w, r, 422, "Invalid date", d.key+" is a date (YYYY-MM-DD)")
				return
			}
			*d.dst = &t
		}
	}
	var out []patients.AuditEntry
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		if out, err = patients.AuditTrail(r.Context(), tx, f); err != nil || !csvOut {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "export", "audit", strconv.Itoa(len(out)))
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !csvOut {
		httpx.JSON(w, 200, map[string]any{"entries": nonNil(out)})
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="thelivu-audit.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"When (UTC)", "Who", "Role", "Action", "Record type", "Record ID", "From address", "Browser or app", "Request ID"})
	str := func(p *string) string {
		if p == nil {
			return ""
		}
		return csvCell(*p)
	}
	for _, e := range out {
		who := e.ActorID
		if e.ActorName != nil {
			who = *e.ActorName
		}
		_ = cw.Write([]string{e.At.UTC().Format(time.RFC3339), csvCell(who), e.ActorRole, csvCell(e.Action), e.Entity, csvCell(e.EntityID),
			str(e.IP), str(e.UserAgent), str(e.RequestID)})
	}
	cw.Flush()
}

// csvCell keeps a spreadsheet from running a value as a formula.
func csvCell(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

func nonNil[T any](xs []T) []T {
	if xs == nil {
		return []T{}
	}
	return xs
}
