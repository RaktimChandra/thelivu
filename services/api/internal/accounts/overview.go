package accounts

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// ClinicTotals is one clinic's line on the owner's dashboard. Row-level security
// limits a clinic admin to their own clinic; the owner sees every clinic.
type ClinicTotals struct {
	ClinicID     string  `json:"clinic_id"`
	Name         string  `json:"name"`
	City         string  `json:"city"`
	Status       string  `json:"status"`
	Plan         string  `json:"plan"`
	Enrolled     int     `json:"enrolled"`      // active + paused
	Active       int     `json:"active"`        // status active
	Played7d     int     `json:"played_7d"`     // active patients who played in the last 7 days
	Trials30d    int64   `json:"trials_30d"`    // scored trials in the last 30 days
	OpenAlerts   int     `json:"open_alerts"`   // not yet followed up
	Staff        int     `json:"staff"`         // enabled accounts
	LastActivity *string `json:"last_activity"` // latest trial, any patient
	MonthlyFee   int64   `json:"monthly_fee_paise"`
	PatientLimit *int    `json:"patient_limit"`
	Outstanding  int64   `json:"outstanding_paise"`
	Overdue      int     `json:"overdue_invoices"`
}

// DayTotals is one day of activity across the clinics the caller can see.
type DayTotals struct {
	Day      string `json:"day"`
	Patients int    `json:"patients"`
	Trials   int64  `json:"trials"`
}

type Overview struct {
	Clinics []ClinicTotals `json:"clinics"`
	Days    []DayTotals    `json:"days"` // the last 30 days, oldest first, zero days included
}

// GetOverview reads the dashboard from the daily roll-up (migration 0008), so it
// stays fast with millions of trials. today is a date in Asia/Kolkata.
func GetOverview(ctx context.Context, tx pgx.Tx, today time.Time) (Overview, error) {
	var o Overview
	rows, err := tx.Query(ctx, `select c.id, c.name, c.city, c.status, c.plan,
		(select count(*) from patients p where p.clinic_id = c.id and p.status in ('active', 'paused'))::int,
		(select count(*) from patients p where p.clinic_id = c.id and p.status = 'active')::int,
		(select count(distinct d.patient_id) from patient_days d join patients p on p.id = d.patient_id
		  where d.clinic_id = c.id and d.day > $1::date - 7 and p.status = 'active')::int,
		(select coalesce(sum(d.trials), 0) from patient_days d where d.clinic_id = c.id and d.day > $1::date - 30)::bigint,
		(select count(*) from alerts a where a.clinic_id = c.id and a.acknowledged_at is null)::int,
		(select count(*) from staff s where s.clinic_id = c.id and s.disabled_at is null)::int,
		(select to_char(max(d.last_at) at time zone 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') from patient_days d where d.clinic_id = c.id),
		coalesce(b.monthly_fee_paise, 0), b.patient_limit,
		(select coalesce(sum(i.total_paise), 0) from invoices i where i.clinic_id = c.id and i.status = 'issued')::bigint,
		(select count(*) from invoices i where i.clinic_id = c.id and i.status = 'issued' and i.due_on < $1::date)::int
		from clinics c left join billing_accounts b on b.clinic_id = c.id
		order by c.status <> 'active', c.name`, today)
	if err != nil {
		return o, err
	}
	o.Clinics, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (ClinicTotals, error) {
		var c ClinicTotals
		err := r.Scan(&c.ClinicID, &c.Name, &c.City, &c.Status, &c.Plan, &c.Enrolled, &c.Active, &c.Played7d, &c.Trials30d,
			&c.OpenAlerts, &c.Staff, &c.LastActivity, &c.MonthlyFee, &c.PatientLimit, &c.Outstanding, &c.Overdue)
		return c, err
	})
	if err != nil {
		return o, err
	}
	rows, err = tx.Query(ctx, `select to_char(g.day, 'YYYY-MM-DD'), count(distinct d.patient_id)::int, coalesce(sum(d.trials), 0)::bigint
		from generate_series($1::date - 29, $1::date, interval '1 day') g(day)
		left join patient_days d on d.day = g.day::date
		group by g.day order by g.day`, today)
	if err != nil {
		return o, err
	}
	o.Days, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (DayTotals, error) {
		var d DayTotals
		return d, r.Scan(&d.Day, &d.Patients, &d.Trials)
	})
	return o, err
}
