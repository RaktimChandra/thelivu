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
	// Grouped once per table rather than per clinic: the simulation (10 hospitals,
	// 10,000 patients, 5 million answers) found per-clinic sub-queries took about a
	// second. Row-level security still limits a clinic admin to their own clinic.
	rows, err := tx.Query(ctx, `with t as (select $1::date d),
		pc as (select clinic_id, count(*) filter (where status in ('active', 'paused')) enrolled,
		              count(*) filter (where status = 'active') active from patients group by clinic_id),
		rd as (select d.clinic_id, count(distinct d.patient_id) filter (where d.day > t.d - 7 and p.status = 'active') played7,
		              sum(d.trials) trials30
		       from patient_days d join patients p on p.id = d.patient_id cross join t where d.day > t.d - 30 group by d.clinic_id),
		al as (select clinic_id, count(*) n from alerts where acknowledged_at is null group by clinic_id),
		st as (select clinic_id, count(*) n from staff where disabled_at is null and clinic_id is not null group by clinic_id),
		inv as (select i.clinic_id, sum(x.balance_paise) filter (where i.status = 'issued') outstanding,
		               count(*) filter (where i.status = 'issued' and x.balance_paise > 0 and i.due_on < (select d from t)) overdue
		          from invoices i join invoice_balances x on x.invoice_id = i.id group by i.clinic_id)
		select c.id, c.name, c.city, c.status, c.plan, coalesce(pc.enrolled, 0)::int, coalesce(pc.active, 0)::int,
		       coalesce(rd.played7, 0)::int, coalesce(rd.trials30, 0)::bigint, coalesce(al.n, 0)::int, coalesce(st.n, 0)::int,
		       (select to_char(max(d.last_at) at time zone 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') from patient_days d
		         where d.clinic_id = c.id and d.day = (select max(d2.day) from patient_days d2 where d2.clinic_id = c.id)),
		       coalesce(b.monthly_fee_paise, 0), b.patient_limit, coalesce(inv.outstanding, 0)::bigint, coalesce(inv.overdue, 0)::int
		from clinics c left join billing_accounts b on b.clinic_id = c.id left join pc on pc.clinic_id = c.id
		left join rd on rd.clinic_id = c.id left join al on al.clinic_id = c.id left join st on st.clinic_id = c.id
		left join inv on inv.clinic_id = c.id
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
	rows, err = tx.Query(ctx, `with agg as (select day, count(*)::int patients, sum(trials)::bigint trials from patient_days
		                where day > $1::date - 30 and day <= $1::date group by day)
		select to_char(g.day, 'YYYY-MM-DD'), coalesce(agg.patients, 0), coalesce(agg.trials, 0)
		from generate_series($1::date - 29, $1::date, interval '1 day') g(day) left join agg on agg.day = g.day::date
		order by g.day`, today)
	if err != nil {
		return o, err
	}
	o.Days, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (DayTotals, error) {
		var d DayTotals
		return d, r.Scan(&d.Day, &d.Patients, &d.Trials)
	})
	return o, err
}
