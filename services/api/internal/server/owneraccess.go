package server

import (
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
)

// ownerAccess lists every time the service owner opened a patient's record
// (GAP G-102, "break-glass" review). A clinic administrator sees the owner's
// looks at their own clinic's patients; the owner sees their own, so both sides
// know the same list exists. Patients are named only as far as the reader may see
// names (owner: pseudonyms unless counsel has allowed names).
func (s *Server) ownerAccess(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	days := 30
	if v, err := strconv.Atoi(r.URL.Query().Get("days")); err == nil && v >= 1 && v <= 365 {
		days = v
	}
	type row struct {
		At      time.Time `json:"at"`
		Owner   string    `json:"owner"`
		Action  string    `json:"action"`
		What    string    `json:"what"`
		Patient string    `json:"patient"`
		Clinic  string    `json:"clinic"`
	}
	var out []row
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			select a.at, coalesce(s.name, a.actor_id), a.action, a.entity,
			       coalesce(case when app_may_see_identity() then pt.display_name || ' (' || pt.thelivu_id || ')' else 'Patient ' || patient_pseudonym(pt.id) end, a.entity_id),
			       coalesce(c.name, '')
			  from audit_log a
			  left join staff s on s.id::text = a.actor_id
			  left join patients pt on a.entity_id ~ '^[0-9a-f-]{36}$' and pt.id = a.entity_id::uuid
			  left join clinics c on c.id = a.clinic_id
			 where a.actor_role = 'platform_admin' and a.entity like 'patient%' and a.entity_id <> '*'
			   and a.at > now() - make_interval(days => $1)
			 order by a.at desc limit 500`, days)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
			var x row
			return x, r.Scan(&x.At, &x.Owner, &x.Action, &x.What, &x.Patient, &x.Clinic)
		})
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"days": days, "access": nonNil(out)})
}
