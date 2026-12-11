package main

import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
)

// runRotateDataKey seals every two-factor secret again with the new data key
// (GAP G-043). It reads each value with THELIVU_DATA_KEY or, failing that,
// THELIVU_DATA_KEY_PREVIOUS, and writes it back sealed with THELIVU_DATA_KEY, in
// one transaction as the database owner (THELIVU_MIGRATE_URL). Running it twice
// is harmless. Afterwards THELIVU_DATA_KEY_PREVIOUS can be removed.
// Steps: docs/operations/KEY-ROTATION.md.
func runRotateDataKey(log *slog.Logger) int {
	url := os.Getenv("THELIVU_MIGRATE_URL")
	cur, prev := os.Getenv("THELIVU_DATA_KEY"), os.Getenv("THELIVU_DATA_KEY_PREVIOUS")
	if url == "" || len(cur) < 32 || len(prev) < 32 || cur == prev {
		log.Error("rotate-data-key", "err", "needs THELIVU_MIGRATE_URL, and THELIVU_DATA_KEY (new) and THELIVU_DATA_KEY_PREVIOUS (old), each 32+ characters and different")
		return 2
	}
	box, err := auth.NewSecretBox([]byte(cur))
	if err != nil {
		log.Error("rotate-data-key", "err", err)
		return 1
	}
	if box.Previous, err = auth.NewSecretBox([]byte(prev)); err != nil {
		log.Error("rotate-data-key", "err", err)
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		log.Error("rotate-data-key", "err", err)
		return 1
	}
	defer conn.Close(ctx)
	resealed, already, damaged := 0, 0, 0
	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		type row struct {
			id              string
			secret, pending *string
		}
		rows, err := tx.Query(ctx, `select id::text, totp_secret, totp_pending from staff
			where totp_secret is not null or totp_pending is not null for update`)
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
			var x row
			return x, r.Scan(&x.id, &x.secret, &x.pending)
		})
		if err != nil {
			return err
		}
		reseal := func(v *string) (*string, bool, error) {
			if v == nil {
				return nil, false, nil
			}
			plain, rotated, err := box.OpenAny(*v)
			if err != nil {
				damaged++
				return v, false, nil // leave it; the person resets two-factor
			}
			if !rotated {
				return v, false, nil
			}
			s, err := box.Seal(plain)
			return &s, true, err
		}
		for _, x := range list {
			s, c1, err := reseal(x.secret)
			if err != nil {
				return err
			}
			p, c2, err := reseal(x.pending)
			if err != nil {
				return err
			}
			if !c1 && !c2 {
				already++
				continue
			}
			if _, err := tx.Exec(ctx, `update staff set totp_secret = $2, totp_pending = $3 where id = $1`, x.id, s, p); err != nil {
				return err
			}
			resealed++
		}
		_, err = tx.Exec(ctx, `insert into audit_log (actor_id, actor_role, action, entity, entity_id)
			values ('system', 'system', 'rotate_data_key:' || $1, 'platform', 'data_key')`, strconv.Itoa(resealed))
		return err
	})
	if err != nil {
		log.Error("rotate-data-key", "err", err)
		return 1
	}
	log.Info("rotate-data-key", "resealed", resealed, "already_new_key", already, "unreadable", damaged)
	if damaged > 0 {
		log.Warn("rotate-data-key: some two-factor secrets could not be read with either key; those staff must set up two-factor again (an admin resets it)")
	}
	return 0
}
