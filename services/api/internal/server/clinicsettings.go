package server

import (
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
)

// Clinic settings a clinic sets for itself (GAP G-063): after how many days
// without training a patient raises a "missed days" alert. null = the service's
// default (THELIVU_MISSED_DAYS), 0 = off for this clinic. A clinic admin reads and
// sets their own clinic; the owner any clinic, with ?clinic=<id>.

type clinicSettings struct {
	ClinicID          string `json:"clinic_id"`
	MissedDays        *int   `json:"missed_days"`
	DefaultMissedDays int    `json:"default_missed_days"`
}

func (s *Server) clinicFor(w http.ResponseWriter, r *http.Request, p auth.Principal) (string, bool) {
	if p.Role == auth.RolePlatformAdmin {
		c := r.URL.Query().Get("clinic")
		if c == "" {
			httpx.Problem(w, r, 422, "Which clinic?", "add ?clinic=<clinic id>")
			return "", false
		}
		return c, true
	}
	if c := r.URL.Query().Get("clinic"); c != "" && c != p.ClinicID {
		httpx.Problem(w, r, http.StatusForbidden, "Forbidden", "a clinic administrator sets their own clinic only")
		return "", false
	}
	return p.ClinicID, true
}

func (s *Server) getClinicSettings(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	clinic, ok := s.clinicFor(w, r, p)
	if !ok {
		return
	}
	out := clinicSettings{ClinicID: clinic, DefaultMissedDays: s.cfg.MissedDays}
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select missed_days from clinics where id = $1`, clinic).Scan(&out.MissedDays)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, out)
}

func (s *Server) putClinicSettings(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	clinic, ok := s.clinicFor(w, r, p)
	if !ok {
		return
	}
	var in struct {
		MissedDays *int `json:"missed_days"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.MissedDays != nil && (*in.MissedDays < 0 || *in.MissedDays > 30) {
		httpx.Problem(w, r, 422, "Invalid setting", "missed_days is 0 (off) to 30, or null for the service's default")
		return
	}
	var found bool
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select clinic_set_missed_days($1, $2)`, clinic, in.MissedDays).Scan(&found)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !found {
		httpx.Problem(w, r, http.StatusNotFound, "Not found", "")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
