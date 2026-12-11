package server

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
)

// Suspicious sign-in patterns (GAP G-108, migration 0027): 30 failed sign-ins from
// one address within an hour is a security event, logged once and shown to the
// owner. A clinic's shared Wi-Fi with a few forgotten PINs stays well below it.
const failureThreshold = 30

func (s *Server) noteFailure(r *http.Request, kind, account string) {
	if s.db == nil || s.db.Pool == nil {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 300*time.Millisecond)
	defer cancel()
	ip := httpx.ClientAddr(r, s.cfg.TrustProxy)
	var crossed bool
	if err := s.db.Pool.QueryRow(ctx, `select security_failure($1, $2, $3, $4)`, kind, ip, account, failureThreshold).Scan(&crossed); err != nil {
		s.log.Warn("security event not recorded", "err", err)
		return
	}
	if crossed {
		s.log.Warn("security event: many failed sign-ins from one address", "kind", kind, "ip", ip, "threshold", failureThreshold)
	}
}

func (s *Server) listSecurityEvents(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	days := 30
	if n, err := strconv.Atoi(r.URL.Query().Get("days")); err == nil && n >= 1 && n <= 90 {
		days = n
	}
	type ev struct {
		Kind     string    `json:"kind"`
		IP       string    `json:"ip"`
		Failures int       `json:"failures"`
		Accounts int       `json:"accounts"`
		FirstAt  time.Time `json:"first_at"`
		LastAt   time.Time `json:"last_at"`
	}
	var out []ev
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select kind, ip, failures, accounts, first_at, last_at from security_events_list($1)`, days)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (ev, error) {
			var e ev
			return e, r.Scan(&e.Kind, &e.IP, &e.Failures, &e.Accounts, &e.FirstAt, &e.LastAt)
		})
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"days": days, "threshold_per_hour": failureThreshold, "events": nonNil(out)})
}

// dataQuality: the data-quality report (GAP G-068, migration 0030) for the clinic
// admin (own clinic) or the owner (every clinic).
func (s *Server) dataQuality(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	days := 30
	if n, err := strconv.Atoi(r.URL.Query().Get("days")); err == nil && n >= 1 && n <= 90 {
		days = n
	}
	type row struct {
		ClinicID   string `json:"clinic_id"`
		ClinicName string `json:"clinic_name"`
		Day        string `json:"day"`
		Trials     int64  `json:"trials"`
		Fast       int64  `json:"fast"`
		Skewed     int64  `json:"clock_corrected"`
		Overlaps   int64  `json:"overlapping_sessions"`
		Bursts     int64  `json:"patients_over_600"`
	}
	var out []row
	err := s.db.Tx(r.Context(), p, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select clinic_id::text, clinic_name, to_char(day, 'YYYY-MM-DD'), trials, fast, skewed, overlapping, bursts from data_quality($1)`, days)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
			var x row
			return x, r.Scan(&x.ClinicID, &x.ClinicName, &x.Day, &x.Trials, &x.Fast, &x.Skewed, &x.Overlaps, &x.Bursts)
		})
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"days": days, "days_with_findings": nonNil(out)})
}
