package server

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/RaktimChandra/thelivu/services/api/internal/accounts"
	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
	"github.com/RaktimChandra/thelivu/services/api/internal/patients"
	"github.com/RaktimChandra/thelivu/services/api/internal/reqinfo"
)

// Staff look after their own account (GAP G-095, G-118, migration 0029).

func (s *Server) selfServiceRoutes(mux *http.ServeMux, req func([]string, http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("PUT /v1/me/profile", req(staffRoles, s.putOwnProfile))
	mux.HandleFunc("GET /v1/me/sign-ins", req(staffRoles, s.ownSignIns))
	mux.HandleFunc("POST /v1/me/sign-out-everywhere", req(staffRoles, s.signOutEverywhere))
}

// recordSignIn notes a successful staff sign-in for the person's own list.
func (s *Server) recordSignIn(r *http.Request, staffID string, mfa bool) {
	ri := reqinfo.From(r.Context())
	if _, err := s.db.Pool.Exec(r.Context(), `select staff_signin_record($1, $2, $3, $4)`, staffID, ri.IP, ri.UserAgent, mfa); err != nil {
		s.log.Warn("sign-in not recorded", "err", err)
	}
}

func (s *Server) putOwnProfile(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"current_password"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email || len(email) > 200 {
		httpx.Problem(w, r, 422, "Invalid profile", "email must be a plain address")
		return
	}
	if n := len(strings.TrimSpace(in.Name)); n < 2 || n > 120 {
		httpx.Problem(w, r, 422, "Invalid profile", "name is 2 to 120 characters")
		return
	}
	wrong := false
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		hash, err := accounts.OwnPasswordHash(r.Context(), tx)
		if err != nil {
			return err
		}
		if !auth.CheckSecret(hash, in.Password) {
			wrong = true
			return nil
		}
		var ok bool
		if err := tx.QueryRow(r.Context(), `select staff_set_own_profile($1, $2)`, in.Name, email).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return patients.ErrNotFound
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "update_own_profile", "staff", p.Subject)
	})
	var pg *pgconn.PgError
	switch {
	case errors.As(err, &pg) && pg.Code == "23505":
		httpx.Problem(w, r, http.StatusConflict, "Email in use", "another account already uses that email address")
	case err != nil:
		s.accountsFail(w, r, err)
	case wrong:
		httpx.Problem(w, r, http.StatusUnauthorized, "Not changed", "the current password is not right")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *Server) ownSignIns(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	type signIn struct {
		At        time.Time `json:"at"`
		IP        *string   `json:"ip"`
		UserAgent *string   `json:"user_agent"`
		TwoFactor bool      `json:"two_factor"`
	}
	var out []signIn
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select at, ip, user_agent, two_factor from staff_own_signins()`)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (signIn, error) {
			var x signIn
			return x, r.Scan(&x.At, &x.IP, &x.UserAgent, &x.TwoFactor)
		})
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"sign_ins": nonNil(out)})
}

func (s *Server) signOutEverywhere(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var ok bool
		if err := tx.QueryRow(r.Context(), `select staff_sign_out_everywhere()`).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return patients.ErrNotFound
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "sign_out_everywhere", "staff", p.Subject)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
