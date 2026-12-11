package server

import (
	"context"
	"crypto/subtle"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/db"
	"github.com/RaktimChandra/thelivu/services/api/internal/httpx"
)

// metrics serves monitoring numbers in the Prometheus text format (GAP G-046):
// requests, latency, database connections, the email queue, open and escalated
// alerts, database size, and when billing, retention and backups last succeeded.
// No personal data. Needs "Authorization: Bearer <THELIVU_METRICS_TOKEN>"; with
// no token configured the endpoint does not exist.
func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	want := s.cfg.MetricsToken
	got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if want == "" || subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
		httpx.Problem(w, r, http.StatusNotFound, "Not found", "")
		return
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# TYPE thelivu_build_info gauge\nthelivu_build_info{api_version=%q,min_app_version=%q} 1\n", APIVersion, s.cfg.MinAppVersion)
	s.met.Write(w)
	st := s.db.Pool.Stat()
	fmt.Fprintf(w, "# TYPE thelivu_db_connections gauge\nthelivu_db_connections{state=\"in_use\"} %d\nthelivu_db_connections{state=\"idle\"} %d\nthelivu_db_connections{state=\"max\"} %d\n",
		st.AcquiredConns(), st.IdleConns(), st.MaxConns())
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	var queued, failed, open, escalated, failedJobs int
	var clientErrs, secEvents int64
	var size int64
	var billing, retention, backup *time.Time
	err := s.db.Tx(ctx, db.System, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select outbox_queued, outbox_failed, alerts_open, alerts_escalated, db_bytes, last_billing, last_retention,
			last_backup, failed_jobs_24h, client_errors_24h(), security_events_24h() from ops_status()`).Scan(&queued, &failed, &open, &escalated, &size, &billing, &retention, &backup, &failedJobs, &clientErrs, &secEvents)
	})
	up := 1
	if err != nil {
		up = 0
		s.log.Error("metrics", "err", err)
	}
	fmt.Fprintf(w, "# TYPE thelivu_db_up gauge\nthelivu_db_up %d\n", up)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "# TYPE thelivu_outbox_emails gauge\nthelivu_outbox_emails{state=\"waiting\"} %d\nthelivu_outbox_emails{state=\"failed_7d\"} %d\n", queued, failed)
	fmt.Fprintf(w, "# TYPE thelivu_alerts_open gauge\nthelivu_alerts_open %d\nthelivu_alerts_open_escalated %d\n", open, escalated)
	fmt.Fprintf(w, "# TYPE thelivu_db_size_bytes gauge\nthelivu_db_size_bytes %d\n", size)
	fmt.Fprintf(w, "# TYPE thelivu_jobs_failed_24h gauge\nthelivu_jobs_failed_24h %d\n", failedJobs)
	fmt.Fprintf(w, "# TYPE thelivu_client_errors_24h gauge\nthelivu_client_errors_24h %d\n", clientErrs)
	fmt.Fprintf(w, "# TYPE thelivu_security_events_24h gauge\nthelivu_security_events_24h %d\n", secEvents)
	fmt.Fprintln(w, "# HELP thelivu_job_last_success_timestamp_seconds When each scheduled job last succeeded (0: never).")
	fmt.Fprintln(w, "# TYPE thelivu_job_last_success_timestamp_seconds gauge")
	for _, j := range []struct {
		name string
		at   *time.Time
	}{{"billing", billing}, {"retention", retention}, {"backup", backup}} {
		var ts int64
		if j.at != nil {
			ts = j.at.Unix()
		}
		fmt.Fprintf(w, "thelivu_job_last_success_timestamp_seconds{job=%q} %d\n", j.name, ts)
	}
}
