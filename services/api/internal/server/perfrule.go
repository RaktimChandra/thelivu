package server

import (
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
)

// The performance-drop rule (GAP G-062): off until the study team defines it,
// then set as numbers per clinic (migration 0020 says exactly what they mean).
// A clinic admin reads and sets their own clinic's rule; the owner any clinic's,
// with ?clinic=<id>.

type PerfRule struct {
	Enabled      bool    `json:"enabled"`
	Metric       string  `json:"metric"`
	RecentDays   int     `json:"recent_days"`
	BaselineDays int     `json:"baseline_days"`
	MinTrials    int     `json:"min_trials"`
	DropPct      int     `json:"drop_pct"`
	LevelDrop    float64 `json:"level_drop"`
	MinModules   int     `json:"min_modules"`
}

// DefaultPerfRule is what the portal offers before a clinic saves anything. It is
// a starting point to edit, not a clinical recommendation, and it is off.
var DefaultPerfRule = PerfRule{Enabled: false, Metric: "either", RecentDays: 7, BaselineDays: 28, MinTrials: 40,
	DropPct: 20, LevelDrop: 1, MinModules: 1}

// Problem returns what is wrong with the rule, or "".
func (r PerfRule) Problem() string {
	switch {
	case r.Metric != "accuracy" && r.Metric != "level" && r.Metric != "either":
		return "metric is accuracy, level or either"
	case r.RecentDays < 3 || r.RecentDays > 30:
		return "recent_days is 3 to 30"
	case r.BaselineDays < 7 || r.BaselineDays > 90:
		return "baseline_days is 7 to 90"
	case r.BaselineDays < r.RecentDays:
		return "baseline_days must be at least recent_days"
	case r.MinTrials < 10 || r.MinTrials > 500:
		return "min_trials is 10 to 500"
	case r.DropPct < 5 || r.DropPct > 80:
		return "drop_pct is 5 to 80"
	case r.LevelDrop < 0.5 || r.LevelDrop > 10:
		return "level_drop is 0.5 to 10"
	case r.MinModules < 1 || r.MinModules > 10:
		return "min_modules is 1 to 10"
	}
	return ""
}

func (s *Server) getPerfRule(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	clinic, ok := s.clinicFor(w, r, p)
	if !ok {
		return
	}
	var raw []byte
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select perf_rule from clinics where id = $1`, clinic).Scan(&raw)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	rule, saved := DefaultPerfRule, false
	if len(raw) > 0 {
		saved = json.Unmarshal(raw, &rule) == nil
	}
	httpx.JSON(w, 200, map[string]any{"clinic_id": clinic, "rule": rule, "saved": saved, "default": DefaultPerfRule})
}

func (s *Server) putPerfRule(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	clinic, ok := s.clinicFor(w, r, p)
	if !ok {
		return
	}
	var in PerfRule
	if !httpx.Decode(w, r, &in) {
		return
	}
	if msg := in.Problem(); msg != "" {
		httpx.Problem(w, r, 422, "Invalid rule", msg)
		return
	}
	raw, _ := json.Marshal(in)
	var found bool
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `select clinic_set_perf_rule($1, $2::jsonb)`, clinic, string(raw)).Scan(&found)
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
