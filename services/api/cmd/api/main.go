// Command api is the Thelivu backend (see docs/architecture/ARCHITECTURE.md).
//
//	api            serve HTTP (THELIVU_DATABASE_URL: the application role)
//	api migrate    apply pending migrations (THELIVU_MIGRATE_URL: the schema owner), then exit
//	api healthcheck  exit 0 if this container's /readyz answers (for distroless images, no curl)
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/config"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
	"github.com/RaktimChandra/thelivu/services/api/internal/migrate"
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
