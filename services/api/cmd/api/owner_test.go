package main

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/migrate"
	"github.com/RaktimChandra/thelivu/services/api/migrations"
	"github.com/jackc/pgx/v5"
)

func TestOwnerInputProblem(t *testing.T) {
	ok := "a long first password"
	for _, c := range []struct {
		url, email, name, pw string
		bad                  bool
	}{
		{"postgres://x", "owner@example.in", "Owner", ok, false},
		{"", "owner@example.in", "Owner", ok, true},
		{"postgres://x", "not an email", "Owner", ok, true},
		{"postgres://x", "Owner <owner@example.in>", "Owner", ok, true},
		{"postgres://x", "owner@example.in", " ", ok, true},
		{"postgres://x", "owner@example.in", "Owner", "short", true},
		{"postgres://x", "owner@example.in", "Owner", "123456789012345", true},
	} {
		if got := ownerInputProblem(c.url, c.email, c.name, c.pw) != ""; got != c.bad {
			t.Errorf("ownerInputProblem(%q, %q, %q, %q): problem=%v, want %v", c.url, c.email, c.name, c.pw, got, c.bad)
		}
	}
}

// The first owner on a fresh database: made once, signs in with the password,
// and the same email is refused the second time.
func TestIntegrationCreateOwner(t *testing.T) {
	base := os.Getenv("THELIVU_TEST_DATABASE_URL")
	if base == "" {
		t.Skip("THELIVU_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(ctx)
	// a database of its own: other packages reset the shared one in parallel
	_, _ = admin.Exec(ctx, `drop database if exists thelivu_owner_test with (force)`)
	if _, err := admin.Exec(ctx, `create database thelivu_owner_test`); err != nil {
		t.Fatal(err)
	}
	defer admin.Exec(ctx, `drop database if exists thelivu_owner_test with (force)`) //nolint:errcheck
	cfg, _ := pgx.ParseConfig(base)
	cfg.Database = "thelivu_owner_test"
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if _, err := migrate.Up(ctx, conn, migrations.FS); err != nil {
		t.Fatal(err)
	}
	id, err := createOwner(ctx, conn, "Owner@Example.in", "  The Owner ", "a long first password")
	if err != nil || id == "" {
		t.Fatalf("createOwner: %q %v", id, err)
	}
	var email, name, role, hash string
	var clinic *string
	if err := conn.QueryRow(ctx, `select email::text, name, role, password_hash, clinic_id::text from staff where id = $1`, id).
		Scan(&email, &name, &role, &hash, &clinic); err != nil {
		t.Fatal(err)
	}
	if email != "owner@example.in" || name != "The Owner" || role != "platform_admin" || clinic != nil {
		t.Errorf("stored %q %q %q clinic=%v", email, name, role, clinic)
	}
	if !auth.CheckSecret(hash, "a long first password") || strings.Contains(hash, "a long first password") {
		t.Error("the password is not stored as a hash that matches it")
	}
	if _, err := createOwner(ctx, conn, "owner@example.in", "Again", "another long password"); !errors.Is(err, errEmailTaken) {
		t.Errorf("a second owner with the same email: %v, want errEmailTaken", err)
	}

	// The only owner lost their phone: the server's operator turns two-factor off,
	// their sessions end, and it is in the audit trail with the reason.
	if _, err := conn.Exec(ctx, `update staff set totp_secret = '\x00'::bytea, totp_enabled_at = now() where id = $1`, id); err != nil {
		t.Fatal(err)
	}
	got, err := reset2FA(ctx, conn, "OWNER@example.in", "phone lost")
	if err != nil || got != id {
		t.Fatalf("reset2FA: %q %v", got, err)
	}
	var secretGone, sessionsEnded bool
	var why string
	if err := conn.QueryRow(ctx, `select totp_secret is null and totp_enabled_at is null, tokens_valid_after is not null,
		(select detail->>'why' from audit_log where action = 'reset_2fa' and entity_id = $1::text and actor_id = 'server')
		from staff where id = $1::uuid`, id).Scan(&secretGone, &sessionsEnded, &why); err != nil {
		t.Fatal(err)
	}
	if !secretGone || !sessionsEnded || why != "phone lost" {
		t.Errorf("after reset: secret gone %v, sessions ended %v, audited reason %q", secretGone, sessionsEnded, why)
	}
	if _, err := reset2FA(ctx, conn, "nobody@example.in", "phone lost"); !errors.Is(err, errNoSuchStaff) {
		t.Errorf("unknown email: %v, want errNoSuchStaff", err)
	}
	for _, c := range [][3]string{{"", "owner@example.in", "phone lost"}, {"postgres://x", "bad", "phone lost"}, {"postgres://x", "owner@example.in", ""}} {
		if reset2FAInputProblem(c[0], c[1], c[2]) == "" {
			t.Errorf("reset2FAInputProblem%v accepted", c)
		}
	}
}
