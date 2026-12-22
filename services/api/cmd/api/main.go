// Command api is the Thelivu backend (see docs/architecture/ARCHITECTURE.md).
//
//	api            serve HTTP (THELIVU_DATABASE_URL: the application role)
//	api migrate    apply pending migrations (THELIVU_MIGRATE_URL: the schema owner), then exit
//	api healthcheck  exit 0 if this container's /readyz answers (for distroless images, no curl)
//	api retention -days N [-mode identifiers|all] [-apply]
//	               list (or, with -apply, erase) patients withdrawn more than N days ago
//	               (THELIVU_MIGRATE_URL; run on a schedule once the study sets its retention period)
//	api billing [-apply]
//	               list (or, with -apply, issue) the invoices due today, and queue their emails
//	               and the overdue reminders (7, 15 and 30 days after the due date)
//	               (THELIVU_DATABASE_URL, THELIVU_PORTAL_URL; run daily, see docs/operations/DEPLOYMENT.md)
//	api jobs       the scheduler: billing daily, retention monthly (see jobs.go); runs until stopped
//
// While serving, the API also sends queued emails and raises missed-days alerts
// (internal/mail.Worker).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/billing"
	"github.com/RaktimChandra/thelivu/services/api/internal/config"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
	"github.com/RaktimChandra/thelivu/services/api/internal/mail"
	"github.com/RaktimChandra/thelivu/services/api/internal/migrate"
	"github.com/RaktimChandra/thelivu/services/api/internal/patients"
	"github.com/RaktimChandra/thelivu/services/api/internal/server"
	"github.com/RaktimChandra/thelivu/services/api/migrations"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		os.Exit(runMigrate(log))
	}
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	if len(os.Args) > 1 && os.Args[1] == "retention" {
		os.Exit(runRetention(log, os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "billing" {
		os.Exit(runBilling(log, os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "rotate-data-key" {
		os.Exit(runRotateDataKey(log))
	}
	if len(os.Args) > 1 && os.Args[1] == "create-owner" {
		os.Exit(runCreateOwner(log, os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "reset-2fa" {
		os.Exit(runReset2FA(log, os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "jobs" {
		os.Exit(runJobs(log))
	}
	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "err", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	database, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("database", "err", err)
		os.Exit(1)
	}
	defer database.Pool.Close()
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(cfg, database, log).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	var sender mail.Sender
	switch cfg.Mail {
	case "smtp":
		sender = mail.SMTP{Host: cfg.SMTPHost, Port: cfg.SMTPPort, User: cfg.SMTPUser, Pass: cfg.SMTPPass, From: cfg.MailFrom}
	case "off":
		sender = mail.Off{L: log}
	default:
		sender = mail.Log{L: log}
	}
	worker := &mail.Worker{Pool: database.Pool, Sender: sender, Log: log, Every: 5 * time.Second,
		MissedDays: cfg.MissedDays, EscalateHours: cfg.EscalateHours, PortalURL: cfg.PortalURL,
		InvoicePDF: billing.MailAttachment(database.Pool)}
	go worker.Run(ctx)
	go func() {
		log.Info("listening", "addr", cfg.Addr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("serve", "err", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
	log.Info("stopped")
}

func runMigrate(log *slog.Logger) int {
	url := os.Getenv("THELIVU_MIGRATE_URL")
	if url == "" {
		log.Error("migrate", "err", "THELIVU_MIGRATE_URL is required (schema owner, not the app role)")
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		log.Error("migrate", "err", err)
		return 1
	}
	defer conn.Close(ctx)
	applied, err := migrate.Up(ctx, conn, migrations.FS)
	if err != nil {
		log.Error("migrate", "applied", applied, "err", err)
		return 1
	}
	log.Info("migrate", "applied", applied)
	// Production: set the application role's password from the secret store, so it
	// never appears in a migration or the repository.
	if pw := os.Getenv("THELIVU_APP_DB_PASSWORD"); pw != "" {
		if len(pw) < 16 {
			log.Error("migrate", "err", "THELIVU_APP_DB_PASSWORD must be at least 16 characters")
			return 2
		}
		var stmt string
		if err := conn.QueryRow(ctx, `select format('alter role thelivu_app login password %L', $1::text)`, pw).Scan(&stmt); err != nil {
			log.Error("migrate", "err", err)
			return 1
		}
		if _, err := conn.Exec(ctx, stmt); err != nil {
			log.Error("migrate", "err", err)
			return 1
		}
		log.Info("migrate", "app_role_password", "set")
	}
	return 0
}

func healthcheck() int {
	addr := os.Getenv("THELIVU_ADDR")
	if addr == "" || addr[0] == ':' {
		addr = "127.0.0.1" + addr
		if addr == "127.0.0.1" {
			addr = "127.0.0.1:8080"
		}
	}
	c := http.Client{Timeout: 3 * time.Second}
	res, err := c.Get("http://" + addr + "/readyz")
	if err != nil {
		return 1
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return 1
	}
	return 0
}

// runRetention erases patients withdrawn more than -days ago. Without -apply it
// only lists them. It runs as the schema owner with the platform role set, so
// the erasure follows the same code path and audit as the portal's.
func runRetention(log *slog.Logger, args []string) int {
	fs := flag.NewFlagSet("retention", flag.ContinueOnError)
	days := fs.Int("days", 0, "erase patients withdrawn more than this many days ago (required)")
	mode := fs.String("mode", "identifiers", "identifiers (keep de-identified study data) or all")
	apply := fs.Bool("apply", false, "erase; without it the command only lists")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	// DPDP Rules 2025, rule 8(3): personal data and its processing logs are kept for at
	// least one year. Erasure a patient asks for is done in the portal, not here.
	if *days < 365 || (*mode != "identifiers" && *mode != "all") {
		log.Error("retention", "err", "-days must be at least 365 (DPDP Rules rule 8(3)) and -mode identifiers or all")
		return 2
	}
	url := os.Getenv("THELIVU_MIGRATE_URL")
	if url == "" {
		log.Error("retention", "err", "THELIVU_MIGRATE_URL is required")
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		log.Error("retention", "err", err)
		return 1
	}
	defer conn.Close(ctx)
	cutoff := time.Now().AddDate(0, 0, -*days)
	erased := 0
	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `select set_config('app.role', 'platform_admin', true), set_config('app.user_id', '', true)`); err != nil {
			return err
		}
		ids, err := patients.WithdrawnBefore(ctx, tx, cutoff)
		if err != nil {
			return err
		}
		log.Info("retention", "withdrawn_before", cutoff.Format(time.DateOnly), "patients", len(ids), "apply", *apply)
		if !*apply {
			return nil
		}
		for _, id := range ids {
			out, err := patients.Erase(ctx, tx, id, *mode)
			if err != nil {
				return err
			}
			reason := fmt.Sprintf("retention: withdrawn more than %d days", *days)
			if err := patients.AuditErasure(ctx, tx, "retention-job", "system", id, reason, out); err != nil {
				return err
			}
			erased++
		}
		return nil
	})
	if err != nil {
		log.Error("retention", "err", err)
		return 1
	}
	log.Info("retention done", "erased", erased)
	return 0
}

func runBilling(log *slog.Logger, args []string) int {
	fs := flag.NewFlagSet("billing", flag.ContinueOnError)
	apply := fs.Bool("apply", false, "issue the invoices; without it the command only lists clinics that are due")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	url, portal := os.Getenv("THELIVU_DATABASE_URL"), os.Getenv("THELIVU_PORTAL_URL")
	if url == "" || portal == "" {
		log.Error("billing", "err", "THELIVU_DATABASE_URL and THELIVU_PORTAL_URL are required")
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		log.Error("billing", "err", err)
		return 1
	}
	defer conn.Close(ctx)
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		loc = time.FixedZone("IST", 5*3600+1800)
	}
	y, m, d := time.Now().In(loc).Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	issued := 0
	// One transaction per clinic: one clinic's missing details do not stop the others.
	var due []string
	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `select set_config('app.role', 'platform_admin', true)`); err != nil {
			return err
		}
		due, err = billing.DueClinics(ctx, tx, today)
		return err
	})
	if err != nil {
		log.Error("billing", "err", err)
		return 1
	}
	log.Info("billing", "date", today.Format(time.DateOnly), "clinics_due", len(due), "apply", *apply)
	failed := 0
	for _, clinic := range due {
		if !*apply {
			log.Info("due", "clinic_id", clinic)
			continue
		}
		issuedNow := false
		err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `select set_config('app.role', 'platform_admin', true)`); err != nil {
				return err
			}
			var inv billing.Invoice
			var err error
			inv, issuedNow, err = billing.IssueIfDue(ctx, tx, clinic, today, portal)
			if err != nil || !issuedNow {
				return err
			}
			if err := patients.Audit(ctx, tx, "billing-job", "system", clinic, "issue:"+inv.Number, "invoice", inv.ID); err != nil {
				return err
			}
			log.Info("issued", "clinic_id", clinic, "invoice", inv.Number, "total", billing.Rupees(inv.Total))
			return nil
		})
		if err != nil {
			failed++
			log.Error("billing", "clinic_id", clinic, "err", err)
			continue
		}
		if issuedNow {
			issued++
		}
	}
	// Overdue reminders (7, 15, 30 days after the due date), only with -apply.
	reminded := 0
	if *apply {
		err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) (err error) {
			if _, err := tx.Exec(ctx, `select set_config('app.role', 'system', true)`); err != nil {
				return err
			}
			reminded, err = billing.SendReminders(ctx, tx, today, portal)
			return err
		})
		if err != nil {
			failed++
			log.Error("billing reminders", "err", err)
		}
	}
	log.Info("billing done", "issued", issued, "reminders", reminded, "failed", failed)
	if failed > 0 {
		return 1
	}
	return 0
}
