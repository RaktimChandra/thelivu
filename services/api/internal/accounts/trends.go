package accounts

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// MonthTrend is one calendar month (Asia/Kolkata) of the service's growth (G-088).
// Revenue fields are zero for anyone row-level security keeps away from invoices
// (support staff), so one query serves every owner-side role.
type MonthTrend struct {
	Month            string `json:"month"`             // YYYY-MM
	Clinics          int    `json:"clinics"`           // clinics on the service by the end of the month
	Enrolled         int    `json:"enrolled"`          // patients enrolled in the month
	Patients         int    `json:"patients"`          // patients enrolled by the end of the month, not erased
	Active           int    `json:"active"`            // patients who trained on at least one day
	Retained         int    `json:"retained"`          // of last month's active patients, active again this month
	LastMonthActive  int    `json:"last_month_active"` // the base for retention
	Withdrawn        int    `json:"withdrawn"`         // patients who withdrew in the month
	InvoicedPaise    int64  `json:"invoiced_paise"`    // invoices issued in the month (not void), with GST
	CollectedPaise   int64  `json:"collected_paise"`   // receipts in the month, TDS included
	CollectedClinics int    `json:"collected_clinics"` // clinics that paid something in the month
}

// Trends returns the last `months` months, oldest first, ending with the month of today.
func Trends(ctx context.Context, tx pgx.Tx, today time.Time, months int) ([]MonthTrend, error) {
	if months < 1 || months > 36 {
		months = 12
	}
	rows, err := tx.Query(ctx, `
		with m as (
		  select gs::date as start, (gs + interval '1 month')::date as next
		    from generate_series(date_trunc('month', $1::date) - make_interval(months => $2 - 1), date_trunc('month', $1::date), interval '1 month') gs
		), act as (
		  select distinct patient_id, date_trunc('month', day)::date as month from patient_days
		   where day >= (select min(start) from m) - interval '1 month'
		)
		select to_char(m.start, 'YYYY-MM'),
		  (select count(*) from clinics c where (c.created_at at time zone 'Asia/Kolkata')::date < m.next),
		  (select count(*) from patients p where (p.created_at at time zone 'Asia/Kolkata')::date >= m.start and (p.created_at at time zone 'Asia/Kolkata')::date < m.next),
		  (select count(*) from patients p where (p.created_at at time zone 'Asia/Kolkata')::date < m.next and p.status <> 'erased'),
		  (select count(*) from act a where a.month = m.start),
		  (select count(*) from act a where a.month = m.start and exists (select 1 from act b where b.patient_id = a.patient_id and b.month = (m.start - interval '1 month')::date)),
		  (select count(*) from act a where a.month = (m.start - interval '1 month')::date),
		  (select count(*) from patients p where p.status = 'withdrawn' and (p.status_changed_at at time zone 'Asia/Kolkata')::date >= m.start and (p.status_changed_at at time zone 'Asia/Kolkata')::date < m.next),
		  (select coalesce(sum(i.total_paise), 0) from invoices i where i.status <> 'void' and i.issued_on >= m.start and i.issued_on < m.next),
		  (select coalesce(sum(r.amount_paise + r.tds_paise), 0) from invoice_payments r where r.received_on >= m.start and r.received_on < m.next),
		  (select count(distinct r.clinic_id) from invoice_payments r where r.received_on >= m.start and r.received_on < m.next)
		from m order by m.start`, today.Format("2006-01-02"), months)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (MonthTrend, error) {
		var t MonthTrend
		err := r.Scan(&t.Month, &t.Clinics, &t.Enrolled, &t.Patients, &t.Active, &t.Retained, &t.LastMonthActive,
			&t.Withdrawn, &t.InvoicedPaise, &t.CollectedPaise, &t.CollectedClinics)
		return t, err
	})
}
