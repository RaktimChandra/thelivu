package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/RaktimChandra/thelivu/services/api/internal/accounts"
	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/jackc/pgx/v5"
)

// runCreateOwner makes the first platform admin (the service owner) on a new
// server, replacing the hand-written SQL insert of the deployment guide:
//
//	docker compose run --rm -T migrate create-owner --email you@example.in --name "Your Name" < password.txt
//
// The password is read from standard input (never an argument, so it is not in
// the shell history or the process list) and must meet the portal's own rules.
// It refuses when the email is taken. Exit codes: 0 made, 1 failed, 2 bad input.
func runCreateOwner(log *slog.Logger, args []string) int {
	fs := flag.NewFlagSet("create-owner", flag.ContinueOnError)
	email := fs.String("email", "", "the owner's email address (their sign-in)")
	name := fs.String("name", "", "the owner's name, as staff will see it")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	url := os.Getenv("THELIVU_MIGRATE_URL")
	pw, _ := bufio.NewReader(os.Stdin).ReadString('\n') // up to the first line end; empty if none
	pw = strings.TrimRight(pw, "\r\n")
	problem := ownerInputProblem(url, *email, *name, pw)
	if problem != "" {
		log.Error("create-owner", "err", problem)
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		log.Error("create-owner", "err", err)
		return 1
	}
	defer conn.Close(ctx)
	id, err := createOwner(ctx, conn, *email, *name, pw)
	if err != nil {
		log.Error("create-owner", "err", err)
		return 1
	}
	log.Info("create-owner", "id", id, "email", strings.ToLower(*email),
		"next", "sign in to the portal; it asks you to turn on two-step sign-in")
	return 0
}

// ownerInputProblem checks the input before touching the database ("" = fine).
func ownerInputProblem(url, email, name, pw string) string {
	switch {
	case url == "":
		return "needs THELIVU_MIGRATE_URL (the database owner's address; set in the migrate service)"
	case strings.TrimSpace(name) == "" || len([]rune(name)) > 120:
		return "--name is required (at most 120 characters)"
	}
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email {
		return "--email must be a plain email address, like you@example.in"
	}
	if p := accounts.PasswordProblemFor(pw, email, name); p != "" {
		return "the password read from standard input: " + p
	}
	return ""
}

var errEmailTaken = errors.New("a staff account with this email already exists")

func createOwner(ctx context.Context, conn *pgx.Conn, email, name, pw string) (string, error) {
	hash, err := auth.HashSecret(pw)
	if err != nil {
		return "", err
	}
	var id string
	err = conn.QueryRow(ctx, `insert into staff (clinic_id, email, name, role, password_hash)
		values (null, $1, $2, 'platform_admin', $3)
		on conflict (email) do nothing returning id::text`, strings.ToLower(email), strings.TrimSpace(name), hash).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errEmailTaken
	}
	if err != nil {
		return "", fmt.Errorf("create the owner: %w", err)
	}
	return id, nil
}
