package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
)

// runJobs is the scheduler for the platform's own timed work (GAP G-065, G-114),
// so nothing depends on the host's cron:
//
//	billing    every day at 02:30 India time, and once at start-up (catches up after
//	           downtime; issuing is idempotent). On when THELIVU_BILLING_AUTO=1.
//	retention  on the 1st of each month at 03:00, and at start-up, when
//	           THELIVU_RETENTION_DAYS is set (at least 365) and THELIVU_MIGRATE_URL is given.
//
// Each run is recorded in job_runs; /metrics shows when each last succeeded.
func runJobs(log *slog.Logger) int {
	ist, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		ist = time.FixedZone("IST", 5*3600+1800)
	}
	billingOn := os.Getenv("THELIVU_BILLING_AUTO") == "1"
	days, _ := strconv.Atoi(os.Getenv("THELIVU_RETENTION_DAYS"))
	mode := os.Getenv("THELIVU_RETENTION_MODE")
	if mode == "" {
		mode = "identifiers"
	}
	retentionOn := days >= 365 && os.Getenv("THELIVU_MIGRATE_URL") != ""
	if os.Getenv("THELIVU_RETENTION_DAYS") != "" && !retentionOn {
		log.Error("jobs", "err", "THELIVU_RETENTION_DAYS needs at least 365 and THELIVU_MIGRATE_URL; retention stays off")
	}
	if !billingOn && !retentionOn {
		log.Warn("jobs", "msg", "nothing to schedule: set THELIVU_BILLING_AUTO=1 and/or THELIVU_RETENTION_DAYS")
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	run := func(job string, fn func() int) {
		start := time.Now()
		code := fn()
		record(log, job, code == 0, "exit "+strconv.Itoa(code), start)
	}
	billing := func() { run("billing", func() int { return runBilling(log, []string{"-apply"}) }) }
	retention := func() {
		run("retention", func() int { return runRetention(log, []string{"-days", strconv.Itoa(days), "-mode", mode, "-apply"}) })
	}
	if billingOn {
		billing()
	}
	if retentionOn {
		retention()
	}
	for {
		next := NextRun(time.Now().In(ist))
		log.Info("jobs", "next", next.Format(time.RFC3339))
		select {
		case <-ctx.Done():
			return 0
		case <-time.After(time.Until(next)):
		}
		now := time.Now().In(ist)
		if billingOn {
			billing()
		}
		if retentionOn && now.Day() == 1 {
			retention()
		}
	}
}

// NextRun is the next 02:30 in the given location after t.
func NextRun(t time.Time) time.Time {
	n := time.Date(t.Year(), t.Month(), t.Day(), 2, 30, 0, 0, t.Location())
	if !n.After(t) {
		n = n.AddDate(0, 0, 1)
	}
	return n
}

// record writes the run to job_runs through the API's own role, as the scheduler.
func record(log *slog.Logger, job string, ok bool, detail string, start time.Time) {
	url := os.Getenv("THELIVU_DATABASE_URL")
	if url == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		log.Error("jobs record", "err", err)
		return
	}
	defer conn.Close(ctx)
	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `select set_config('app.role', 'system', true)`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `select job_run_finish($1, $2, $3, $4)`, job, ok, detail, start)
		return err
	})
	if err != nil {
		log.Error("jobs record", "err", err)
	}
}
