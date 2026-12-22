package server

import (
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/accounts"
	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
	"github.com/RaktimChandra/thelivu/services/api/internal/patients"
)

// isAdmin: roles that must use two-step sign-in under THELIVU_REQUIRE_ADMIN_2FA. All
// of the owner's staff count: each of them can reach every clinic.
func isAdmin(role string) bool {
	return auth.IsPlatformRole(role) || role == auth.RoleClinicAdmin
}

// mustUse2FA: admins under THELIVU_REQUIRE_ADMIN_2FA, everyone under
// THELIVU_REQUIRE_STAFF_2FA, and staff of a clinic that requires it (in the token).
func (s *Server) mustUse2FA(p auth.Principal) bool {
	if p.Role == auth.RolePatient {
		return false
	}
	return p.MFARequired || s.cfg.RequireStaff2FA || (s.cfg.RequireAdmin2FA && isAdmin(p.Role))
}

// twoFactorGate: someone who must use two-factor but signed in without an
// authenticator code can only set one up (and change their password) until they do.
func (s *Server) twoFactorGate(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, _ := auth.From(r.Context())
		if s.mustUse2FA(p) && !p.MFA &&
			!strings.HasPrefix(r.URL.Path, "/v1/auth/staff/2fa") && r.URL.Path != "/v1/auth/staff/password" {
			httpx.JSON(w, http.StatusForbidden, map[string]any{"type": "about:blank", "title": "Two-factor sign-in required", "status": 403,
				"code": "two_factor_required", "detail": "set up two-factor sign-in under My account, then sign in again"})
			return
		}
		h(w, r)
	}
}

func (s *Server) twoFactorRoutes(mux *http.ServeMux, req func([]string, http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("GET /v1/auth/staff/2fa", req(anyStaff, s.twoFactorStatus))
	mux.HandleFunc("POST /v1/auth/staff/2fa/setup", req(anyStaff, s.twoFactorSetup))
	mux.HandleFunc("POST /v1/auth/staff/2fa/confirm", req(anyStaff, s.twoFactorConfirm))
	mux.HandleFunc("POST /v1/staff/{id}/reset-2fa", req([]string{auth.RolePlatformAdmin, auth.RoleClinicAdmin}, s.twoFactorReset))
}

func (s *Server) twoFactorStatus(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var enabled bool
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var pending *string
		var last int64
		var email string
		return tx.QueryRow(r.Context(), `select pending, enabled, last_step, email from staff_totp_state()`).Scan(&pending, &enabled, &last, &email)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"enabled": enabled, "required": s.mustUse2FA(p), "this_session": p.MFA})
}

// twoFactorSetup creates a new secret (not active until confirmed with a code).
func (s *Server) twoFactorSetup(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	secret, err := auth.NewTOTPSecret()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	sealed, err := s.box.Seal(secret)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var email string
	var enabled bool
	err = s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var pending *string
		var last int64
		if err := tx.QueryRow(r.Context(), `select pending, enabled, last_step, email from staff_totp_state()`).Scan(&pending, &enabled, &last, &email); err != nil {
			return err
		}
		if enabled {
			return nil
		}
		var ok bool
		if err := tx.QueryRow(r.Context(), `select staff_totp_begin($1)`, sealed).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return accounts.ErrNotFound
		}
		return nil
	})
	if err != nil {
		s.accountsFail(w, r, err)
		return
	}
	if enabled {
		httpx.Problem(w, r, http.StatusConflict, "Already on", "two-factor sign-in is already on; ask an admin to reset it to move to a new phone")
		return
	}
	httpx.JSON(w, 200, map[string]string{"secret": secret, "otpauth_uri": auth.TOTPURI(secret, email)})
}

// twoFactorConfirm turns two-factor on once the person proves their app shows the
// right code, and returns a token that counts as a two-factor sign-in.
func (s *Server) twoFactorConfirm(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	var in struct {
		Code string `json:"code"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	wrong := false
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var pending *string
		var enabled bool
		var last int64
		var email string
		if err := tx.QueryRow(r.Context(), `select pending, enabled, last_step, email from staff_totp_state()`).Scan(&pending, &enabled, &last, &email); err != nil {
			return err
		}
		if pending == nil {
			wrong = true
			return nil
		}
		secret, _, err := s.box.OpenAny(*pending)
		if err != nil {
			return err
		}
		step, ok := auth.CheckTOTP(secret, in.Code, s.now(), 0)
		if !ok {
			wrong = true
			return nil
		}
		var done bool
		if err := tx.QueryRow(r.Context(), `select staff_totp_enable($1)`, step).Scan(&done); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "enable_2fa", "staff", p.Subject)
	})
	if err != nil {
		s.accountsFail(w, r, err)
		return
	}
	if wrong {
		httpx.Problem(w, r, 422, "Code not accepted", "start set-up first, then enter the 6-digit code your app shows now")
		return
	}
	p.MFA = true
	tok, err := auth.Issue(s.cfg.TokenSecret, p, s.cfg.TokenTTL, s.now())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]string{"access_token": tok})
}

// twoFactorReset: an admin turns another person's two-factor off (lost phone); the
// person sets it up again at next sign-in. Their sessions end.
func (s *Server) twoFactorReset(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	id := r.PathValue("id")
	if id == p.Subject {
		httpx.Problem(w, r, 422, "Not allowed", "another admin must reset your two-factor sign-in")
		return
	}
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `update staff set totp_secret = null, totp_pending = null, totp_enabled_at = null,
			tokens_valid_after = date_trunc('second', now()) where id = $1 and disabled_at is null`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return accounts.ErrNotFound
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, p.ClinicID, "reset_2fa", "staff", id)
	})
	if err != nil {
		s.accountsFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
