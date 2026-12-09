// Package migrate applies the embedded SQL migrations in order, once each.
//
// Migrations run with the database owner's credentials (THELIVU_MIGRATE_URL), never
// the application role: the app role cannot change the schema. Each file runs in
// its own transaction under a session advisory lock, so two deploys starting at
// once cannot apply the same migration twice.
package migrate

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
)

const lockKey = 7_4655_6976 // "thelivu" in a fixed, arbitrary int64

// Pending returns the up-migration versions not yet applied, in order.
func Pending(ctx context.Context, conn *pgx.Conn, files fs.FS) ([]string, error) {
	all, err := versions(files)
	if err != nil {
		return nil, err
	}
	if _, err := conn.Exec(ctx, `create table if not exists schema_migrations (version text primary key, applied_at timestamptz not null default now())`); err != nil {
		return nil, err
	}
	done := map[string]bool{}
	rows, err := conn.Query(ctx, `select version from schema_migrations`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		done[v] = true
	}
	rows.Close()
	var out []string
	for _, v := range all {
		if !done[v] {
			out = append(out, v)
		}
	}
	return out, nil
}

// Up applies every pending migration and returns the versions applied.
func Up(ctx context.Context, conn *pgx.Conn, files fs.FS) ([]string, error) {
	if _, err := conn.Exec(ctx, `select pg_advisory_lock($1)`, lockKey); err != nil {
		return nil, err
	}
	defer conn.Exec(ctx, `select pg_advisory_unlock($1)`, lockKey) //nolint:errcheck
	pending, err := Pending(ctx, conn, files)
	if err != nil {
		return nil, err
	}
	var applied []string
	for _, v := range pending {
		sql, err := fs.ReadFile(files, v+".up.sql")
		if err != nil {
			return applied, err
		}
		tx, err := conn.Begin(ctx)
		if err != nil {
			return applied, err
		}
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			_ = tx.Rollback(ctx)
			return applied, fmt.Errorf("migration %s: %w", v, err)
		}
		if _, err := tx.Exec(ctx, `insert into schema_migrations (version) values ($1)`, v); err != nil {
			_ = tx.Rollback(ctx)
			return applied, err
		}
		if err := tx.Commit(ctx); err != nil {
			return applied, err
		}
		applied = append(applied, v)
	}
	return applied, nil
}

func versions(files fs.FS) ([]string, error) {
	names, err := fs.Glob(files, "*.up.sql")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, n := range names {
		out = append(out, strings.TrimSuffix(n, ".up.sql"))
	}
	sort.Strings(out)
	return out, nil
}
