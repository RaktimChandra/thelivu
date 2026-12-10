package server

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/accounts"
	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/billing"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
	"github.com/RaktimChandra/thelivu/services/api/internal/mail"
	"github.com/RaktimChandra/thelivu/services/api/internal/patients"
)

// Launch features: password reset by email, alert email preference, the owner's
// totals dashboard, and billing (migrations 0009 and 0010).

const resetTTL = 30 * time.Minute

var kolkata = func() *time.Location {
	if l, err := time.LoadLocation("Asia/Kolkata"); err == nil {
		return l
	}
	return time.FixedZone("IST", 5*3600+1800)
}()

// today is the calendar date in India, as a UTC midnight time.
func (s *Server) today() time.Time {
	y, m, d := s.now().In(kolkata).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Server) launchRoutes(mux *http.ServeMux, req func([]string, http.HandlerFunc) http.HandlerFunc) {
	platform := []string{auth.RolePlatformAdmin}
	admins := []string{auth.RolePlatformAdmin, auth.RoleClinicAdmin}
	mux.HandleFunc("POST /v1/auth/staff/password/forgot", s.forgotPassword)
	mux.HandleFunc("POST /v1/auth/staff/password/reset", s.resetPassword)
	mux.HandleFunc("GET /v1/me/notifications", req(clinicRoles, s.getNotifications))
	mux.HandleFunc("PUT /v1/me/notifications", req(clinicRoles, s.putNotifications))
	mux.HandleFunc("GET /v1/overview", req(admins, s.overview))
	mux.HandleFunc("GET /v1/billing/settings", req(admins, s.billingSettings))
	mux.HandleFunc("PUT /v1/billing/settings", req(platform, s.putBillingSettings))
	mux.HandleFunc("GET /v1/billing/accounts", req(admins, s.billingAccounts))
	mux.HandleFunc("PUT /v1/billing/accounts/{clinic}", req(platform, s.putBillingAccount))
	mux.HandleFunc("POST /v1/billing/accounts/{clinic}/invoices", req(platform, s.issueInvoice))
	mux.HandleFunc("GET /v1/billing/invoices", req(admins, s.listInvoices))
	mux.HandleFunc("GET /v1/billing/invoices/{id}", req(admins, s.getInvoice))
	mux.HandleFunc("PUT /v1/billing/invoices/{id}/payment", req(platform, s.setInvoicePayment))
}

// ---------------------------------------------------------------- password reset

// forgotPassword always answers 202 with the same body, whether or not the
// address belongs to anyone, so the form cannot be used to find staff emails.
func (s *Server) forgotPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if len(email) < 3 || len(email) > 200 || !strings.Contains(email, "@") {
		httpx.Problem(w, r, 422, "Invalid email", "enter the email address you sign in with")
		return
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		s.fail(w, r, err)
		return
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))
	err := s.db.Tx(r.Context(), db.System, func(tx pgx.Tx) error {
		var name string
		var clinic *string
		err := tx.QueryRow(r.Context(), `select name, clinic_id::text from auth_staff_reset_request($1, $2, $3)`,
			email, hash[:], resetTTL).Scan(&name, &clinic)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		// The token travels in the URL fragment (the portal uses hash routes), which browsers never send to a
		// server, so it cannot end up in the portal host's access logs.
		subject, body := mail.ResetEmail(name, s.cfg.PortalURL+"/#/reset-password?token="+token, int(resetTTL/time.Minute))
		_, err = tx.Exec(r.Context(), `insert into email_outbox (clinic_id, to_addr, subject, body, kind) values ($1, $2, $3, $4, 'password_reset')`,
			clinic, email, subject, body)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusAccepted, map[string]string{"status": "if that address has an account, a reset link is on its way"})
}

func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := accounts.PasswordProblem(in.Password); msg != "" {
		httpx.Problem(w, r, 422, "Weak password", msg)
		return
	}
	if len(in.Token) != 43 {
		httpx.Problem(w, r, http.StatusBadRequest, "Link not valid", "this reset link is incomplete, used or expired; ask for a new one")
		return
	}
	hash := sha256.Sum256([]byte(in.Token))
	pw, err := auth.HashSecret(in.Password)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var ok bool
	err = s.db.Tx(r.Context(), db.System, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select auth_staff_reset_complete($1, $2)`, hash[:], pw).Scan(&ok)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !ok {
		httpx.Problem(w, r, http.StatusBadRequest, "Link not valid", "this reset link is incomplete, used or expired; ask for a new one")
		return
	}
	// Sign-ins are ended from the start of the next whole second (tokens carry
	// whole seconds). Answer only once that second has begun, so a sign-in made
	// right after the reset is never mistaken for an old one (found by UAT-14).
	now := time.Now()
	time.Sleep(now.Truncate(time.Second).Add(time.Second + 250*time.Millisecond).Sub(now))
	w.WriteHeader(http.StatusNoContent)
}

// ---------------------------------------------------------------- alert emails

func (s *Server) getNotifications(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var on bool
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select notify_alerts from staff where id = $1`, p.Subject).Scan(&on)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]bool{"alerts": on})
}

func (s *Server) putNotifications(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		Alerts *bool `json:"alerts"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Alerts == nil {
		httpx.Problem(w, r, 422, "Invalid setting", "send alerts: true or false")
		return
	}
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var ok bool
		if err := tx.QueryRow(r.Context(), `select staff_set_own_notify($1)`, *in.Alerts).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return patients.ErrNotFound
		}
		action := "notify_alerts:off"
		if *in.Alerts {
			action = "notify_alerts:on"
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, action, "staff", p.Subject)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var safeContext = regexp.MustCompile(`[^a-z0-9_ -]`)

// queueAlertEmail is called in the transaction that inserted a patient's alert.
func queueAlertEmail(r *http.Request, tx pgx.Tx, p auth.Principal, context, portal string) error {
	var tid string
	if err := tx.QueryRow(r.Context(), `select thelivu_id from patients where id = $1`, p.PatientID).Scan(&tid); err != nil {
		return err
	}
	// The context comes from the patient's device: keep only a short plain label.
	c := safeContext.ReplaceAllString(strings.ToLower(context), "")
	if len(c) > 40 {
		c = c[:40]
	}
	subject, body := mail.AlertEmail(tid, c, portal)
	_, err := tx.Exec(r.Context(), `select outbox_alert($1, $2, $3)`, p.ClinicID, subject, body)
	return err
}

// ---------------------------------------------------------------- overview

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var out accounts.Overview
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) { out, err = accounts.GetOverview(r.Context(), tx, s.today()); return })
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out.Clinics = nonNil(out.Clinics)
	httpx.JSON(w, 200, out)
}

// ---------------------------------------------------------------- billing

func (s *Server) billingFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, billing.ErrNotReady):
		httpx.Problem(w, r, http.StatusConflict, "Not ready to invoice", strings.TrimPrefix(err.Error(), billing.ErrNotReady.Error()+": "))
	case errors.Is(err, billing.ErrNotFound):
		s.fail(w, r, patients.ErrNotFound)
	default:
		s.fail(w, r, err)
	}
}

func (s *Server) billingSettings(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var out billing.Settings
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) { out, err = billing.GetSettings(r.Context(), tx); return })
	if err != nil {
		s.billingFail(w, r, err)
		return
	}
	httpx.JSON(w, 200, out)
}

func (s *Server) putBillingSettings(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in billing.Settings
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.Validate(); msg != "" {
		httpx.Problem(w, r, 422, "Invalid billing settings", msg)
		return
	}
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if err := billing.PutSettings(r.Context(), tx, in); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, "", "update", "billing_settings", "platform")
	})
	if err != nil {
		s.billingFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) billingAccounts(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var out []billing.Account
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) { out, err = billing.ListAccounts(r.Context(), tx, s.today()); return })
	if err != nil {
		s.billingFail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"accounts": nonNil(out)})
}

func (s *Server) putBillingAccount(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in billing.AccountIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.Validate(); msg != "" {
		httpx.Problem(w, r, 422, "Invalid billing account", msg)
		return
	}
	clinic := r.PathValue("clinic")
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if err := billing.PutAccount(r.Context(), tx, clinic, in); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, clinic, "update", "billing_account", clinic)
	})
	if err != nil {
		s.billingFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) issueInvoice(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	clinic := r.PathValue("clinic")
	var inv billing.Invoice
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		if inv, err = billing.IssueAndNotify(r.Context(), tx, clinic, s.today(), s.cfg.PortalURL); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, clinic, "issue:"+inv.Number, "invoice", inv.ID)
	})
	if err != nil {
		s.billingFail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, inv)
}

func (s *Server) listInvoices(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	clinic := r.URL.Query().Get("clinic")
	var out []billing.Invoice
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) { out, err = billing.ListInvoices(r.Context(), tx, clinic); return })
	if err != nil {
		s.billingFail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"invoices": nonNil(out)})
}

func (s *Server) getInvoice(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var out billing.Invoice
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) { out, err = billing.GetInvoice(r.Context(), tx, r.PathValue("id")); return })
	if err != nil {
		s.billingFail(w, r, err)
		return
	}
	httpx.JSON(w, 200, out)
}

func (s *Server) setInvoicePayment(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in billing.PaymentIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.Validate(s.today()); msg != "" {
		httpx.Problem(w, r, 422, "Invalid payment", msg)
		return
	}
	id := r.PathValue("id")
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if err := billing.SetPayment(r.Context(), tx, id, in); err != nil {
			return err
		}
		var clinic string
		if err := tx.QueryRow(r.Context(), `select clinic_id::text from invoices where id = $1`, id).Scan(&clinic); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, clinic, "payment:"+in.Status, "invoice", id)
	})
	if err != nil {
		s.billingFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
