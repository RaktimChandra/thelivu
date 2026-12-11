package server

import (
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
	"github.com/RaktimChandra/thelivu/services/api/internal/patients"
	"github.com/RaktimChandra/thelivu/services/api/internal/reports"
)

// monthlyReport: one clinic's month for the clinic head (GAP G-074, G-089), as JSON
// or, with ?format=pdf, as a one-page PDF. Clinic admin: own clinic; owner:
// ?clinic=. Audited.
func (s *Server) monthlyReport(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	clinic, ok := s.clinicFor(w, r, p)
	if !ok {
		return
	}
	month, err := time.Parse("2006-01", r.URL.Query().Get("month"))
	if err != nil || month.After(s.now()) || month.Year() < 2024 {
		httpx.Problem(w, r, 422, "Invalid month", "month is YYYY-MM, not in the future")
		return
	}
	var raw []byte
	err = s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `select clinic_month_report($1, $2)`, clinic, month).Scan(&raw); err != nil {
			return err
		}
		return patients.Audit(r.Context(), tx, p.Subject, p.Role, clinic, "report:monthly:"+month.Format("2006-01"), "clinic", clinic)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	m, err := reports.Parse(raw)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if m.Clinic == "" {
		s.fail(w, r, patients.ErrNotFound)
		return
	}
	if r.URL.Query().Get("format") == "pdf" {
		name := "Thelivu-monthly-" + strings.Map(func(c rune) rune {
			if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
				return c
			}
			return '-'
		}, m.Clinic) + "-" + m.Month + ".pdf"
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
		_, _ = w.Write(m.PDF())
		return
	}
	httpx.JSON(w, 200, m)
}

// patientResearchExports: the research exports that already held this patient's
// pseudonymised data, and who received them (GAP G-115), for a withdrawal of
// consent to be passed on.
func (s *Server) patientResearchExports(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	id := r.PathValue("id")
	if !uuidRe.MatchString(id) {
		httpx.Problem(w, r, http.StatusNotFound, "Not found", "")
		return
	}
	type ex struct {
		ID        int64     `json:"id"`
		At        time.Time `json:"at"`
		Purpose   string    `json:"purpose"`
		Recipient string    `json:"recipient"`
	}
	var out []ex
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		var visible bool
		if err := tx.QueryRow(r.Context(), `select exists (select 1 from patients where id = $1)`, id).Scan(&visible); err != nil {
			return err
		}
		if !visible {
			return patients.ErrNotFound
		}
		rows, err := tx.Query(r.Context(), `select id, at, purpose, recipient from patient_research_exports($1)`, id)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (ex, error) {
			var x ex
			return x, r.Scan(&x.ID, &x.At, &x.Purpose, &x.Recipient)
		})
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"exports": nonNil(out)})
}
