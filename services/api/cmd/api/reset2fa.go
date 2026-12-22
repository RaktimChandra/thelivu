package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// runReset2FA turns off two-factor sign-in for one staff account from the server
// itself, for when nobody in the portal can: the only owner lost their phone.
// Whoever runs the server already holds the database, so this gives no new power;
// it is recorded in the audit trail and ends the person's sessions:
//
//	docker compose run --rm -T migrate reset-2fa --email owner@example.in --why "phone lost"
//
// The person sets two-factor up again at their next sign-in. Exit codes: 0 done,
// 1 failed, 2 bad input or no such active account.
func runReset2FA(log *slog.Logger, args []string) int {
	fs := flag.NewFlagSet("reset-2fa", flag.ContinueOnError)
	email := fs.String("email", "", "the staff member's sign-in email")
	why := fs.String("why", "", "the reason, kept in the audit trail (for example: phone lost)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	url := os.Getenv("THELIVU_MIGRATE_URL")
	if p := reset2FAInputProblem(url, *email, *why); p != "" {
		log.Error("reset-2fa", "err", p)
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		log.Error("reset-2fa", "err", err)
		return 1
	}
	defer conn.Close(ctx)
	id, err := reset2FA(ctx, conn, *email, *why)
	if errors.Is(err, errNoSuchStaff) {
		log.Error("reset-2fa", "err", err)
		return 2
	}
	if err != nil {
		log.Error("reset-2fa", "err", err)
		return 1
	}
	log.Info("reset-2fa", "id", id, "email", strings.ToLower(*email), "next", "they sign in with their password and set up two-factor again")
	return 0
}

var errNoSuchStaff = errors.New("no active staff account has this email")

func reset2FAInputProblem(url, email, why string) string {
	switch {
	case url == "":
		return "needs THELIVU_MIGRATE_URL (the database owner's address; set in the migrate service)"
	case len(strings.TrimSpace(why)) < 3:
		return "--why is required (for example: --why \"phone lost\"); it is kept in the audit trail"
	}
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email {
		return "--email must be a plain email address, like you@example.in"
	}
	return ""
}

func reset2FA(ctx context.Context, conn *pgx.Conn, email, why string) (string, error) {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // a no-op after commit
	var id string
	var clinic *string
	err = tx.QueryRow(ctx, `update staff set totp_secret = null, totp_pending = null, totp_enabled_at = null,
		tokens_valid_after = date_trunc('second', now())
		where email = $1 and disabled_at is null returning id::text, clinic_id::text`, strings.ToLower(email)).Scan(&id, &clinic)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errNoSuchStaff
	}
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `insert into audit_log (actor_id, actor_role, clinic_id, action, entity, entity_id, detail)
		values ('server', 'server_operator', $1::uuid, 'reset_2fa', 'staff', $2, jsonb_build_object('why', $3::text, 'via', 'reset-2fa command'))`,
		clinic, id, strings.TrimSpace(why)); err != nil {
		return "", err
	}
	return id, tx.Commit(ctx)
}
