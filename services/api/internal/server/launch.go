package server

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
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
	mux.HandleFunc("GET /v1/billing/invoices/{id}/pdf", req(admins, s.getInvoicePDF))
	mux.HandleFunc("PUT /v1/billing/invoices/{id}/payment", req(platform, s.setInvoicePayment))
	mux.HandleFunc("POST /v1/billing/invoices/{id}/receipts", req(platform, s.recordReceipt))
	mux.HandleFunc("POST /v1/billing/receipts/{id}/remove", req(platform, s.removeReceipt))
	mux.HandleFunc("POST /v1/billing/invoices/{id}/credit-notes", req(platform, s.issueCreditNote))
	mux.HandleFunc("GET /v1/billing/report", req(admins, s.billingReport))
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
	var on, digest bool
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select notify_alerts, alert_digest from staff where id = $1`, p.Subject).Scan(&on, &digest)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]bool{"alerts": on, "digest": digest})
}

func (s *Server) putNotifications(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		Alerts *bool `json:"alerts"`
		Digest *bool `json:"digest"` // routine alerts as one email each morning (GAP G-064)
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.Alerts == nil && in.Digest == nil {
		httpx.Problem(w, r, 422, "Invalid setting", "send alerts and/or digest, each true or false")
		return
	}
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var ok bool
		if in.Alerts != nil {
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
			if err := patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, action, "staff", p.Subject); err != nil {
				return err
			}
		}
		if in.Digest != nil {
			if err := tx.QueryRow(r.Context(), `select staff_set_own_digest($1)`, *in.Digest).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return patients.ErrNotFound
			}
			return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, fmt.Sprintf("alert_digest:%t", *in.Digest), "staff", p.Subject)
		}
		return nil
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
	_, err := tx.Exec(r.Context(), `select outbox_alert($1, $2, $3, $4)`, p.ClinicID, tid, subject, body)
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
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if r.URL.Query().Get("offset") == "" {
		offset, err = 0, nil
	}
	if err != nil || offset < 0 {
		httpx.Problem(w, r, 422, "Invalid query", "offset is 0 or more")
		return
	}
	var out []billing.Invoice
	var total int
	err = s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		out, total, err = billing.ListInvoices(r.Context(), tx, clinic, offset)
		return
	})
	if err != nil {
		s.billingFail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"invoices": nonNil(out), "total": total, "page_size": billing.InvoicePage})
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

// getInvoicePDF downloads the invoice, with its credit notes, as a PDF (GAP G-123).
func (s *Server) getInvoicePDF(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var out billing.Invoice
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) { out, err = billing.GetInvoice(r.Context(), tx, r.PathValue("id")); return })
	if err != nil {
		s.billingFail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+billing.PDFName(out.Number)+`"`)
	_, _ = w.Write(billing.InvoicePDF(out))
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
		if err := billing.SetPayment(r.Context(), tx, id, in, p.Subject); err != nil {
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

// recordReceipt: a payment as it arrives, in part and with TDS (GAP G-122).
func (s *Server) recordReceipt(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in billing.ReceiptIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.Validate(s.today()); msg != "" {
		httpx.Problem(w, r, 422, "Invalid payment", msg)
		return
	}
	id := r.PathValue("id")
	var out billing.Invoice
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		if out, err = billing.RecordReceipt(r.Context(), tx, id, in, p.Subject); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, out.ClinicID, "receipt", "invoice", id)
	})
	if err != nil {
		s.billingFail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, out)
}

func (s *Server) removeReceipt(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		Reason string `json:"reason"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if n := len(strings.TrimSpace(in.Reason)); n < 5 || n > 300 {
		httpx.Problem(w, r, 422, "Invalid reason", "say why the payment is removed (5 to 300 characters), e.g. cheque bounced")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpx.Problem(w, r, http.StatusNotFound, "Not found", "")
		return
	}
	err = s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		invoice, clinic, err := billing.RemoveReceipt(r.Context(), tx, id)
		if err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, clinic, "receipt_removed:"+strings.TrimSpace(in.Reason), "invoice", invoice)
	})
	if err != nil {
		s.billingFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// issueCreditNote reduces an invoice (GAP G-121).
func (s *Server) issueCreditNote(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in billing.CreditIn
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.Validate(); msg != "" {
		httpx.Problem(w, r, 422, "Invalid credit note", msg)
		return
	}
	id := r.PathValue("id")
	var out billing.CreditNote
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		if out, err = billing.IssueCreditNote(r.Context(), tx, id, in, s.today(), p.Subject); err != nil {
			return err
		}
		var clinic string
		if err = tx.QueryRow(r.Context(), `select clinic_id::text from invoices where id = $1`, id).Scan(&clinic); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, clinic, "credit_note:"+out.Number, "invoice", id)
	})
	if err != nil {
		s.billingFail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, out)
}

// billingReport: ?from=YYYY-MM-DD&to=YYYY-MM-DD&kind=monthly|register&format=json|csv (GAP G-132).
func (s *Server) billingReport(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	q := r.URL.Query()
	from, to, msg := billing.ReportRange(q.Get("from"), q.Get("to"))
	if msg != "" {
		httpx.Problem(w, r, 422, "Invalid period", msg)
		return
	}
	kind := q.Get("kind")
	if kind == "" {
		kind = "monthly"
	}
	if kind != "monthly" && kind != "register" {
		httpx.Problem(w, r, 422, "Invalid report", "kind is monthly or register")
		return
	}
	var monthly []billing.MonthRow
	var register []billing.RegisterRow
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) (err error) {
		if kind == "monthly" {
			monthly, err = billing.Monthly(r.Context(), tx, from, to)
		} else {
			register, err = billing.Register(r.Context(), tx, from, to)
		}
		if err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "report:"+kind, "billing", from.Format("2006-01-02")+".."+to.Format("2006-01-02"))
	})
	if err != nil {
		s.billingFail(w, r, err)
		return
	}
	if q.Get("format") == "accounting" && kind == "register" {
		// For the accountant: Zoho Books / Tally import layout (GAP G-127).
		var sac string
		_ = s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
			return tx.QueryRow(r.Context(), `select sac_code from platform_settings`).Scan(&sac)
		})
		pct := func(g billing.RegisterRow) string {
			if g.Taxable == 0 {
				return "0"
			}
			return fmt.Sprintf("%.0f", float64(g.CGST+g.SGST+g.IGST)*100/float64(g.Taxable))
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="thelivu-accounting-%s-to-%s.csv"`, from.Format("2006-01-02"), to.Format("2006-01-02")))
		_, _ = w.Write(billing.AccountingCSV(register, sac, pct))
		return
	}
	if q.Get("format") == "csv" {
		body := billing.MonthlyCSV(monthly)
		if kind == "register" {
			body = billing.RegisterCSV(register)
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="thelivu-%s-%s-to-%s.csv"`, kind, from.Format("2006-01-02"), to.Format("2006-01-02")))
		_, _ = w.Write(body)
		return
	}
	if kind == "register" {
		httpx.JSON(w, 200, map[string]any{"register": nonNil(register)})
		return
	}
	httpx.JSON(w, 200, map[string]any{"months": nonNil(monthly)})
}
