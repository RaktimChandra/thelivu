package server

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
	"github.com/RaktimChandra/thelivu/services/api/internal/patients"
)

// Need-to-know access (GAP G-075, migration 0024). A clinic admin switches on
// "clinicians see only their assigned patients" and chooses, per patient, which
// clinicians look after them. The database enforces it.

func (s *Server) needToKnowRoutes(mux *http.ServeMux, req func([]string, http.HandlerFunc) http.HandlerFunc) {
	admins := []string{auth.RolePlatformAdmin, auth.RoleClinicAdmin}
	mux.HandleFunc("GET /v1/clinic/access", req(admins, s.getClinicAccess))
	mux.HandleFunc("PUT /v1/clinic/access", req(admins, s.putClinicAccess))
	mux.HandleFunc("GET /v1/patients/{id}/assignments", req(staffRoles, s.getAssignments))
	mux.HandleFunc("PUT /v1/patients/{id}/assignments", req(admins, s.putAssignments))
}

func (s *Server) getClinicAccess(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	clinic, ok := s.clinicFor(w, r, p)
	if !ok {
		return
	}
	var on, mfa bool
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select assigned_only, require_2fa from clinics where id = $1`, clinic).Scan(&on, &mfa)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"clinic_id": clinic, "assigned_only": on, "require_2fa": mfa || s.cfg.RequireStaff2FA,
		"require_2fa_service_wide": s.cfg.RequireStaff2FA})
}

func (s *Server) putClinicAccess(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	clinic, ok := s.clinicFor(w, r, p)
	if !ok {
		return
	}
	var in struct {
		AssignedOnly *bool `json:"assigned_only"`
		Require2FA   *bool `json:"require_2fa"` // GAP G-107: every staff member of the clinic signs in with a code
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if in.AssignedOnly == nil && in.Require2FA == nil {
		httpx.Problem(w, r, 422, "Invalid setting", "send assigned_only and/or require_2fa, each true or false")
		return
	}
	found := true
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if in.AssignedOnly != nil {
			if err := tx.QueryRow(r.Context(), `select clinic_set_assigned_only($1, $2)`, clinic, *in.AssignedOnly).Scan(&found); err != nil || !found {
				return err
			}
		}
		if in.Require2FA != nil {
			return tx.QueryRow(r.Context(), `select clinic_set_require_2fa($1, $2)`, clinic, *in.Require2FA).Scan(&found)
		}
		return nil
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

type careStaff struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Assigned bool   `json:"assigned"`
}

// getAssignments: the clinic's clinicians and whether each looks after this patient.
func (s *Server) getAssignments(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	id := r.PathValue("id")
	if !uuidRe.MatchString(id) {
		httpx.Problem(w, r, http.StatusNotFound, "Not found", "")
		return
	}
	var out []careStaff
	var on bool
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var clinic string
		if err := tx.QueryRow(r.Context(), `select p.clinic_id::text, c.assigned_only from patients p join clinics c on c.id = p.clinic_id where p.id = $1`, id).Scan(&clinic, &on); err != nil {
			return err // not visible: 404
		}
		rows, err := tx.Query(r.Context(), `select s.id::text, s.name, exists (select 1 from patient_assignments a where a.patient_id = $1 and a.staff_id = s.id)
			from staff s where s.clinic_id = $2 and s.role = 'clinician' and s.disabled_at is null order by s.name`, id, clinic)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (careStaff, error) {
			var c careStaff
			return c, r.Scan(&c.ID, &c.Name, &c.Assigned)
		})
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"assigned_only": on, "clinicians": nonNil(out)})
}

func (s *Server) putAssignments(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	id := r.PathValue("id")
	var in struct {
		StaffIDs []string `json:"staff_ids"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if !uuidRe.MatchString(id) || len(in.StaffIDs) > 50 {
		httpx.Problem(w, r, 422, "Invalid assignment", "staff_ids lists at most 50 clinician IDs")
		return
	}
	for _, sid := range in.StaffIDs {
		if !uuidRe.MatchString(sid) {
			httpx.Problem(w, r, 422, "Invalid assignment", "staff_ids are staff IDs")
			return
		}
	}
	var found bool
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select patient_set_assignments($1, $2::uuid[])`, id, in.StaffIDs).Scan(&found)
	})
	var pg *pgconn.PgError
	switch {
	case errors.As(err, &pg) && pg.Code == "22023":
		httpx.Problem(w, r, 422, "Invalid assignment", "only active clinicians of the patient's clinic can be assigned")
		return
	case err != nil:
		s.fail(w, r, err)
		return
	case !found:
		s.fail(w, r, patients.ErrNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// movePatient: the owner moves a patient and their records to another clinic
// (GAP G-086, migration 0025).
func (s *Server) movePatient(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	id := r.PathValue("id")
	var in struct {
		ClinicID string `json:"clinic_id"`
		Reason   string `json:"reason"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if !uuidRe.MatchString(id) || !uuidRe.MatchString(in.ClinicID) || len(in.Reason) > 300 {
		httpx.Problem(w, r, 422, "Invalid move", "clinic_id is a clinic ID; reason at most 300 characters")
		return
	}
	var moved bool
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select patient_move($1, $2, $3)`, id, in.ClinicID, in.Reason).Scan(&moved)
	})
	var pg *pgconn.PgError
	switch {
	case errors.As(err, &pg) && pg.Code == "22023":
		httpx.Problem(w, r, 422, "Invalid move", pg.Message)
		return
	case err != nil:
		s.fail(w, r, err)
		return
	case !moved:
		httpx.Problem(w, r, http.StatusNotFound, "Not found", "no such patient, or the clinic is not active")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
