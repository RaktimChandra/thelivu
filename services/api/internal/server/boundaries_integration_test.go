package server

// Midnight and year-end in India time (GAP G-196): training either side of
// midnight IST counts on two different days, even though both are the same UTC
// day; invoices issued either side of midnight on 31 March fall in two financial
// years and two number series; a billing period that starts on 31 January ends on
// the last day of February.
//
//   THELIVU_TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/postgres go test ./internal/server -run IntegrationBoundaries -v

import (
	"context"
	"io"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RaktimChandra/thelivu/services/api/internal/auth"
	"github.com/RaktimChandra/thelivu/services/api/internal/billing"
	"github.com/RaktimChandra/thelivu/services/api/internal/config"
	"github.com/RaktimChandra/thelivu/services/api/internal/db"
)

func TestIntegrationBoundaries(t *testing.T) {
	ownerURL := os.Getenv("THELIVU_TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("THELIVU_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	owner, err := pgx.Connect(ctx, ownerURL)
	must(t, err)
	defer owner.Close(ctx)
	resetSchema(t, ctx, owner)
	var clinic, pid string
	must(t, owner.QueryRow(ctx, `insert into clinics (name, city) values ('SRM MCH&RC', 'Chennai') returning id`).Scan(&clinic))
	pin, _ := auth.HashSecret("2468")
	must(t, owner.QueryRow(ctx, `insert into patients (clinic_id, thelivu_id, display_name, pin_hash) values ($1, 'SRM-0003-MN', 'Night Owl', $2) returning id`,
		clinic, pin).Scan(&pid))

	t.Run("training either side of midnight IST is two days", func(t *testing.T) {
		// 18:29 and 18:31 UTC on 10 December are 23:59 on the 10th and 00:01 on the 11th in India.
		for i, at := range []string{"2026-12-10T18:29:00Z", "2026-12-10T18:31:00Z"} {
			must(t, noErr(owner.Exec(ctx, `insert into trials (event_id, clinic_id, patient_id, session_id, module_id, module_version, theme_id,
				level, idx, practice, outcome, correct, rt_ms, t_onset_ms, stimulus, response, recorded_at, schema_version)
				values ($1, $2, $3, gen_random_uuid(), 'd1_catch_your_bus', '1.0.0', 'city', 1, $4, false, 'correct', true, 900, 100, '{}', '{}', $5, '1.0')`,
				"9a1c2a4e-9b7d-4c1a-8e2f-1a2b3c4d5e6"+string(rune('0'+i)), clinic, pid, i, at)))
		}
		rows, _ := owner.Query(ctx, `select to_char(day, 'YYYY-MM-DD') from patient_days where patient_id = $1 order by day`, pid)
		days, _ := pgx.CollectRows(rows, pgx.RowTo[string])
		if strings.Join(days, ",") != "2026-12-10,2026-12-11" {
			t.Fatal("days follow India time, not UTC", days)
		}
	})

	t.Run("invoices either side of midnight on 31 March", func(t *testing.T) {
		u, _ := url.Parse(ownerURL)
		u.User = url.UserPassword("thelivu_app", "app-test-pw")
		pool, err := pgxpool.New(ctx, u.String())
		must(t, err)
		defer pool.Close()
		srv := New(config.Config{TokenSecret: []byte("integration-secret-integration-secret"), TokenTTL: time.Hour, PatientTTL: time.Hour,
			PortalURL: "https://portal.thelivu.test"}, &db.DB{Pool: pool}, slog.New(slog.NewTextHandler(io.Discard, nil)))
		must(t, noErr(owner.Exec(ctx, `update platform_settings set seller_name = 'Thelivu Health', seller_address = 'Chennai', seller_gstin = '33ABCDE1234F1Z5',
			seller_state_code = '33', invoice_prefix = 'TLV'`)))
		must(t, noErr(owner.Exec(ctx, `update billing_accounts set legal_name = 'SRM', address = 'Kattankulathur', state_code = '33',
			monthly_fee_paise = 1000000, cycle_months = 1, next_period_start = '2027-03-01' where clinic_id = $1`, clinic)))
		var rootID string
		must(t, owner.QueryRow(ctx, `insert into staff (email, name, role, password_hash) values ('root@thelivu.test', 'Owner', 'platform_admin', 'x') returning id`).Scan(&rootID))
		issue := func(at string) billing.Invoice {
			now, _ := time.Parse(time.RFC3339, at)
			srv.now = func() time.Time { return now }
			var inv billing.Invoice
			err := srv.db.Tx(ctx, auth.Principal{Subject: rootID, Role: auth.RolePlatformAdmin}, func(tx pgx.Tx) (err error) {
				inv, err = billing.Issue(ctx, tx, clinic, srv.today())
				return
			})
			must(t, err)
			return inv
		}
		// 23:50 IST on 31 March 2027 is 18:20 UTC; 00:10 IST on 1 April is 18:40 UTC the same UTC day.
		march := issue("2027-03-31T18:20:00Z")
		april := issue("2027-03-31T18:40:00Z")
		if march.Number != "TLV/2627/00001" || march.IssuedOn != "2027-03-31" {
			t.Fatal("still financial year 2026-27 in India", march.Number, march.IssuedOn)
		}
		if april.Number != "TLV/2728/00001" || april.IssuedOn != "2027-04-01" {
			t.Fatal("a new financial year and a new series after midnight IST", april.Number, april.IssuedOn)
		}
		if march.PeriodStart != "2027-03-01" || march.PeriodEnd != "2027-03-31" || april.PeriodStart != "2027-04-01" || april.PeriodEnd != "2027-04-30" {
			t.Fatal("consecutive monthly periods", march.PeriodStart, march.PeriodEnd, april.PeriodStart, april.PeriodEnd)
		}
	})

	t.Run("a month that starts on the 31st", func(t *testing.T) {
		start := time.Date(2027, 1, 31, 0, 0, 0, 0, time.UTC)
		if got := billing.AddMonths(start, 1).AddDate(0, 0, -1).Format("2006-01-02"); got != "2027-02-27" {
			t.Fatal("31 Jan + 1 month is 28 Feb, so the period ends on 27 Feb", got)
		}
		if got := billing.AddMonths(time.Date(2028, 1, 31, 0, 0, 0, 0, time.UTC), 1).Format("2006-01-02"); got != "2028-02-29" {
			t.Fatal("leap year", got)
		}
	})
}
