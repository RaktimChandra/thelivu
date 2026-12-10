package server

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
)

// Email health (GAP G-057, G-058): the owner sees emails that are stuck or were
// given up, can send one again, and manages the list of addresses that bounced or
// complained. Amazon SES reports bounces and complaints to /v1/mail/events through
// an SNS topic; those addresses are not mailed again.

func (s *Server) mailRoutes(mux *http.ServeMux, req func([]string, http.HandlerFunc) http.HandlerFunc) {
	platform := []string{auth.RolePlatformAdmin}
	mux.HandleFunc("GET /v1/platform/mail", req(platform, s.mailStatus))
	mux.HandleFunc("POST /v1/platform/mail/{id}/retry", req(platform, s.mailRetry))
	mux.HandleFunc("POST /v1/platform/mail/suppressions", req(platform, s.mailSuppress))
	mux.HandleFunc("POST /v1/platform/mail/suppressions/remove", req(platform, s.mailUnsuppress))
	mux.HandleFunc("POST /v1/mail/events", s.mailEvents)
}

type mailHealth struct {
	Queued       int        `json:"queued"`
	Retrying     int        `json:"retrying"`
	Failed       int        `json:"failed"`
	Suppressed   int        `json:"suppressed"`
	OldestQueued *time.Time `json:"oldest_queued"`
}

type mailProblem struct {
	ID         int64     `json:"id"`
	To         string    `json:"to"`
	Kind       string    `json:"kind"`
	CreatedAt  time.Time `json:"created_at"`
	Attempts   int       `json:"attempts"`
	LastError  string    `json:"last_error"`
	Suppressed *string   `json:"suppressed"`
}

type mailSuppression struct {
	Email     string    `json:"email"`
	Reason    string    `json:"reason"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Server) mailStatus(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var h mailHealth
	var problems []mailProblem
	var supp []mailSuppression
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `select queued, retrying, failed, suppressed, oldest_queued from mail_health()`).
			Scan(&h.Queued, &h.Retrying, &h.Failed, &h.Suppressed, &h.OldestQueued); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `select id, to_addr, kind, created_at, attempts, last_error, suppressed from mail_problems(100)`)
		if err != nil {
			return err
		}
		if problems, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (mailProblem, error) {
			var m mailProblem
			return m, r.Scan(&m.ID, &m.To, &m.Kind, &m.CreatedAt, &m.Attempts, &m.LastError, &m.Suppressed)
		}); err != nil {
			return err
		}
		rows, err = tx.Query(r.Context(), `select addr, reason, detail, created_at from mail_suppression_list(200)`)
		if err != nil {
			return err
		}
		supp, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (mailSuppression, error) {
			var m mailSuppression
			return m, r.Scan(&m.Email, &m.Reason, &m.Detail, &m.CreatedAt)
		})
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"health": h, "problems": nonNil(problems), "suppressions": nonNil(supp)})
}

func (s *Server) mailRetry(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpx.Problem(w, r, http.StatusNotFound, "Not found", "")
		return
	}
	var ok bool
	err = s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select mail_retry($1)`, id).Scan(&ok)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !ok {
		httpx.Problem(w, r, http.StatusConflict, "Not sent again",
			"only unsent emails to addresses that are not blocked can be sent again; for a set-password link, send a new link from the Staff page")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func plainAddress(v string) (string, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	a, err := mail.ParseAddress(v)
	return v, err == nil && a.Address == v && len(v) <= 200
}

func (s *Server) mailSuppress(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		Email  string `json:"email"`
		Detail string `json:"detail"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	addr, ok := plainAddress(in.Email)
	if !ok {
		httpx.Problem(w, r, 422, "Invalid email", "give one plain address, e.g. name@clinic.org")
		return
	}
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `select mail_suppress($1, 'manual', $2)`, addr, in.Detail)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) mailUnsuppress(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		Email string `json:"email"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	addr, _ := plainAddress(in.Email)
	var ok bool
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select mail_unsuppress($1)`, addr).Scan(&ok)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !ok {
		httpx.Problem(w, r, http.StatusNotFound, "Not found", "that address is not on the blocked list")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// mailEvents receives Amazon SES bounce and complaint notifications through SNS.
// The subscription URL carries a long secret (?token=…); without it, or with the
// feature off, the endpoint answers 404. A subscription confirmation is logged
// for the operator to open once (docs/operations/EMAIL.md); the API itself never
// fetches a URL taken from a request.
func (s *Server) mailEvents(w http.ResponseWriter, r *http.Request) {
	want := s.cfg.MailEventsToken
	got := r.URL.Query().Get("token")
	if want == "" || subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
		httpx.Problem(w, r, http.StatusNotFound, "Not found", "")
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256<<10))
	if err != nil {
		httpx.Problem(w, r, http.StatusRequestEntityTooLarge, "Body too large", "")
		return
	}
	var env struct {
		Type         string `json:"Type"`
		Message      string `json:"Message"`
		SubscribeURL string `json:"SubscribeURL"`
		TopicArn     string `json:"TopicArn"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		httpx.Problem(w, r, http.StatusBadRequest, "Invalid JSON", "")
		return
	}
	switch env.Type {
	case "SubscriptionConfirmation":
		s.log.Warn("SNS subscription waiting for confirmation: open SubscribeURL once in a browser", "topic", env.TopicArn, "subscribe_url", env.SubscribeURL)
		w.WriteHeader(http.StatusNoContent)
		return
	case "Notification":
	default:
		w.WriteHeader(http.StatusNoContent)
		return
	}
	addrs, reason, detail := sesEvent(env.Message)
	if len(addrs) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	err = s.db.Tx(r.Context(), db.System, func(tx pgx.Tx) error {
		for _, a := range addrs {
			if _, err := tx.Exec(r.Context(), `select mail_suppress($1, $2, $3)`, a, reason, detail); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.log.Info("email addresses suppressed", "reason", reason, "count", len(addrs))
	w.WriteHeader(http.StatusNoContent)
}

// sesEvent reads an SES notification. Permanent bounces and complaints block the
// address; transient bounces (mailbox full, out of office) do not.
func sesEvent(message string) (addrs []string, reason, detail string) {
	var m struct {
		NotificationType string `json:"notificationType"`
		EventType        string `json:"eventType"`
		Bounce           struct {
			BounceType        string `json:"bounceType"`
			BounceSubType     string `json:"bounceSubType"`
			BouncedRecipients []struct {
				EmailAddress   string `json:"emailAddress"`
				DiagnosticCode string `json:"diagnosticCode"`
			} `json:"bouncedRecipients"`
		} `json:"bounce"`
		Complaint struct {
			ComplainedRecipients []struct {
				EmailAddress string `json:"emailAddress"`
			} `json:"complainedRecipients"`
			FeedbackType string `json:"complaintFeedbackType"`
		} `json:"complaint"`
	}
	if json.Unmarshal([]byte(message), &m) != nil {
		return nil, "", ""
	}
	kind := m.NotificationType
	if kind == "" {
		kind = m.EventType
	}
	add := func(v string) {
		if a, ok := plainAddress(v); ok && len(addrs) < 50 {
			addrs = append(addrs, a)
		}
	}
	switch kind {
	case "Bounce":
		if m.Bounce.BounceType != "Permanent" {
			return nil, "", ""
		}
		for _, b := range m.Bounce.BouncedRecipients {
			add(b.EmailAddress)
			if detail == "" {
				detail = b.DiagnosticCode
			}
		}
		if detail == "" {
			detail = "permanent bounce: " + m.Bounce.BounceSubType
		}
		return addrs, "bounce", detail
	case "Complaint":
		for _, c := range m.Complaint.ComplainedRecipients {
			add(c.EmailAddress)
		}
		return addrs, "complaint", "marked as spam " + m.Complaint.FeedbackType
	}
	return nil, "", ""
}
