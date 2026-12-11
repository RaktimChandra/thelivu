// Package billing keeps each clinic's contract (fee, cycle, patient limit), issues
// numbered GST invoices and records payments (migration 0010, ADR-0014). Every
// query runs inside db.Tx: the owner manages billing, a clinic admin reads only
// their own account and invoices.
package billing

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	tlmail "github.com/RaktimChandra/thelivu/services/api/internal/mail"
)

var (
	ErrNotFound = errors.New("not found")
	// ErrNotReady explains why an invoice cannot be issued yet.
	ErrNotReady = errors.New("not ready to invoice")
)

var (
	gstinRe = regexp.MustCompile(`^[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z][1-9A-Z]Z[0-9A-Z]$`)
	stateRe = regexp.MustCompile(`^([0-9]{2})?$`)
	sacRe   = regexp.MustCompile(`^([0-9]{4,8})?$`)
)

// ---------------------------------------------------------------- owner's details

type Settings struct {
	SellerName       string `json:"seller_name"`
	SellerAddress    string `json:"seller_address"`
	SellerGSTIN      string `json:"seller_gstin"`
	SellerStateCode  string `json:"seller_state_code"`
	SACCode          string `json:"sac_code"`
	InvoicePrefix    string `json:"invoice_prefix"`
	PaymentTermsDays int    `json:"payment_terms_days"`
	PaymentNote      string `json:"payment_note"`
}

func (s Settings) Validate() string {
	switch {
	case len(s.SellerName) > 160 || len(s.SellerAddress) > 400:
		return "name is at most 160 characters and address at most 400"
	case s.SellerGSTIN != "" && !gstinRe.MatchString(s.SellerGSTIN):
		return "GSTIN must be 15 characters, e.g. 33ABCDE1234F1Z5"
	case !stateRe.MatchString(s.SellerStateCode):
		return "state code is two digits, e.g. 33 for Tamil Nadu"
	case s.SellerGSTIN != "" && s.SellerStateCode != s.SellerGSTIN[:2]:
		return "state code must match the first two digits of the GSTIN"
	case !sacRe.MatchString(s.SACCode):
		return "SAC code is 4 to 8 digits"
	case !regexp.MustCompile(`^[A-Z]{2,4}$`).MatchString(s.InvoicePrefix):
		return "invoice prefix is 2 to 4 capital letters"
	case s.PaymentTermsDays < 0 || s.PaymentTermsDays > 90:
		return "payment terms are 0 to 90 days"
	case len(s.PaymentNote) > 600:
		return "payment note is at most 600 characters"
	}
	return ""
}

func GetSettings(ctx context.Context, tx pgx.Tx) (Settings, error) {
	var s Settings
	err := tx.QueryRow(ctx, `select seller_name, seller_address, seller_gstin, seller_state_code, sac_code,
		invoice_prefix, payment_terms_days, payment_note from platform_settings`).
		Scan(&s.SellerName, &s.SellerAddress, &s.SellerGSTIN, &s.SellerStateCode, &s.SACCode, &s.InvoicePrefix, &s.PaymentTermsDays, &s.PaymentNote)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, ErrNotFound
	}
	return s, err
}

func PutSettings(ctx context.Context, tx pgx.Tx, s Settings) error {
	tag, err := tx.Exec(ctx, `update platform_settings set seller_name = $1, seller_address = $2, seller_gstin = $3,
		seller_state_code = $4, sac_code = $5, invoice_prefix = $6, payment_terms_days = $7, payment_note = $8, updated_at = now()`,
		strings.TrimSpace(s.SellerName), strings.TrimSpace(s.SellerAddress), s.SellerGSTIN, s.SellerStateCode, s.SACCode,
		s.InvoicePrefix, s.PaymentTermsDays, strings.TrimSpace(s.PaymentNote))
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// ---------------------------------------------------------------- clinic accounts

type Account struct {
	ClinicID        string  `json:"clinic_id"`
	ClinicName      string  `json:"clinic_name"`
	ClinicStatus    string  `json:"clinic_status"`
	LegalName       string  `json:"legal_name"`
	Address         string  `json:"address"`
	StateCode       string  `json:"state_code"`
	GSTIN           string  `json:"gstin"`
	BillingEmail    *string `json:"billing_email"`
	MonthlyFee      int64   `json:"monthly_fee_paise"`
	CycleMonths     int     `json:"cycle_months"`
	GSTBasisPoints  int     `json:"gst_bp"`
	PatientLimit    *int    `json:"patient_limit"`
	NextPeriodStart *string `json:"next_period_start"`
	PONumber        string  `json:"po_number"`
	Enrolled        int     `json:"enrolled"`
	Outstanding     int64   `json:"outstanding_paise"`
	Overdue         int     `json:"overdue_invoices"`
}

type AccountIn struct {
	LegalName       string  `json:"legal_name"`
	Address         string  `json:"address"`
	StateCode       string  `json:"state_code"`
	GSTIN           string  `json:"gstin"`
	BillingEmail    string  `json:"billing_email"`
	MonthlyFee      int64   `json:"monthly_fee_paise"`
	CycleMonths     int     `json:"cycle_months"`
	GSTBasisPoints  int     `json:"gst_bp"`
	PatientLimit    *int    `json:"patient_limit"`
	NextPeriodStart *string `json:"next_period_start"`
	// PONumber: the hospital's purchase order, printed on every invoice from now on
	// (GAP G-131). Hospitals' accounts teams usually refuse an invoice without it.
	PONumber string `json:"po_number"`
}

func (a AccountIn) Validate() string {
	switch {
	case len(a.LegalName) > 160 || len(a.Address) > 400:
		return "legal name is at most 160 characters and address at most 400"
	case a.GSTIN != "" && !gstinRe.MatchString(a.GSTIN):
		return "GSTIN must be 15 characters, e.g. 33ABCDE1234F1Z5"
	case !stateRe.MatchString(a.StateCode):
		return "state code is two digits, e.g. 33 for Tamil Nadu"
	case a.GSTIN != "" && a.StateCode != a.GSTIN[:2]:
		return "state code must match the first two digits of the GSTIN"
	case a.MonthlyFee < 0 || a.MonthlyFee > 100_000_000_000:
		return "monthly fee is 0 or more (in paise)"
	case a.CycleMonths != 1 && a.CycleMonths != 3 && a.CycleMonths != 6 && a.CycleMonths != 12:
		return "billing cycle is 1, 3, 6 or 12 months"
	case a.GSTBasisPoints < 0 || a.GSTBasisPoints > 2800:
		return "GST rate is 0 to 28%"
	case a.PatientLimit != nil && *a.PatientLimit < 1:
		return "patient limit is at least 1, or empty for no limit"
	case len(a.PONumber) > 60 || strings.ContainsAny(a.PONumber, "\r\n"):
		return "purchase order number is one line, at most 60 characters"
	}
	if a.BillingEmail != "" {
		if m, err := mail.ParseAddress(a.BillingEmail); err != nil || m.Address != a.BillingEmail {
			return "billing email must be a plain address"
		}
	}
	if a.NextPeriodStart != nil && *a.NextPeriodStart != "" {
		if _, err := time.Parse("2006-01-02", *a.NextPeriodStart); err != nil {
			return "next period start is YYYY-MM-DD"
		}
	}
	return ""
}

const accountCols = `b.clinic_id, c.name, c.status, b.legal_name, b.address, b.state_code, b.gstin, b.billing_email::text,
	b.monthly_fee_paise, b.cycle_months, b.gst_bp, b.patient_limit, to_char(b.next_period_start, 'YYYY-MM-DD'), b.po_number,
	(select count(*) from patients p where p.clinic_id = b.clinic_id and p.status in ('active', 'paused'))::int,
	(select coalesce(sum(x.balance_paise), 0) from invoices i join invoice_balances x on x.invoice_id = i.id
	  where i.clinic_id = b.clinic_id and i.status = 'issued')::bigint,
	(select count(*) from invoices i join invoice_balances x on x.invoice_id = i.id
	  where i.clinic_id = b.clinic_id and i.status = 'issued' and i.due_on < $1 and x.balance_paise > 0)::int`

func scanAccount(r pgx.Row) (Account, error) {
	var a Account
	err := r.Scan(&a.ClinicID, &a.ClinicName, &a.ClinicStatus, &a.LegalName, &a.Address, &a.StateCode, &a.GSTIN, &a.BillingEmail,
		&a.MonthlyFee, &a.CycleMonths, &a.GSTBasisPoints, &a.PatientLimit, &a.NextPeriodStart, &a.PONumber, &a.Enrolled, &a.Outstanding, &a.Overdue)
	return a, err
}

func ListAccounts(ctx context.Context, tx pgx.Tx, today time.Time) ([]Account, error) {
	rows, err := tx.Query(ctx, `select `+accountCols+` from billing_accounts b join clinics c on c.id = b.clinic_id order by c.name`, today)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Account, error) { return scanAccount(r) })
}

func GetAccount(ctx context.Context, tx pgx.Tx, clinicID string, today time.Time) (Account, error) {
	a, err := scanAccount(tx.QueryRow(ctx, `select `+accountCols+` from billing_accounts b join clinics c on c.id = b.clinic_id
		where b.clinic_id = $2`, today, clinicID))
	if errors.Is(err, pgx.ErrNoRows) {
		return a, ErrNotFound
	}
	return a, err
}

func PutAccount(ctx context.Context, tx pgx.Tx, clinicID string, a AccountIn) error {
	var next *string
	if a.NextPeriodStart != nil && *a.NextPeriodStart != "" {
		next = a.NextPeriodStart
		// The next period may not start on a day that is already invoiced.
		var last *string
		if err := tx.QueryRow(ctx, `select to_char(max(period_end), 'YYYY-MM-DD') from invoices
			where clinic_id = $1 and status <> 'void'`, clinicID).Scan(&last); err != nil {
			return err
		}
		if last != nil && *next <= *last {
			return fmt.Errorf("%w: days up to %s are already invoiced; the next period can start on the day after, or void that invoice first", ErrNotReady, *last)
		}
	}
	var email *string
	if a.BillingEmail != "" {
		e := strings.ToLower(a.BillingEmail)
		email = &e
	}
	tag, err := tx.Exec(ctx, `update billing_accounts set legal_name = $2, address = $3, state_code = $4, gstin = $5,
		billing_email = $6, monthly_fee_paise = $7, cycle_months = $8, gst_bp = $9, patient_limit = $10,
		next_period_start = $11::date, po_number = $12, updated_at = now() where clinic_id = $1`,
		clinicID, strings.TrimSpace(a.LegalName), strings.TrimSpace(a.Address), a.StateCode, a.GSTIN, email,
		a.MonthlyFee, a.CycleMonths, a.GSTBasisPoints, a.PatientLimit, next, strings.TrimSpace(a.PONumber))
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// ---------------------------------------------------------------- invoices

type Party struct {
	Name      string `json:"name"`
	Address   string `json:"address"`
	GSTIN     string `json:"gstin"`
	StateCode string `json:"state_code"`
}

type Invoice struct {
	ID          string `json:"id"`
	ClinicID    string `json:"clinic_id"`
	ClinicName  string `json:"clinic_name"`
	Number      string `json:"number"`
	Title       string `json:"title"` // "Tax invoice", or "Bill of supply" when the seller is not GST-registered
	PeriodStart string `json:"period_start"`
	PeriodEnd   string `json:"period_end"`
	Subtotal    int64  `json:"subtotal_paise"`
	CGST        int64  `json:"cgst_paise"`
	SGST        int64  `json:"sgst_paise"`
	IGST        int64  `json:"igst_paise"`
	Total       int64  `json:"total_paise"`
	GSTBP       int    `json:"gst_bp"`
	Seller      Party  `json:"seller"`
	Buyer       Party  `json:"buyer"`
	SACCode     string `json:"sac_code"`
	Status      string `json:"status"`
	IssuedOn    string `json:"issued_on"`
	DueOn       string `json:"due_on"`
	PaidOn      string `json:"paid_on"`
	PaymentRef  string `json:"payment_ref"`
	VoidReason  string `json:"void_reason"`
	PaymentNote string `json:"payment_note"`
	PONumber    string `json:"po_number"`
	// What has come in against the invoice (migration 0016): payments received,
	// tax the hospital deducted at source, credit notes, and what is left to pay.
	Received int64 `json:"received_paise"`
	TDS      int64 `json:"tds_paise"`
	Credited int64 `json:"credited_paise"`
	Balance  int64 `json:"balance_paise"`
	// Filled by GetInvoice only.
	Payments    []Payment    `json:"payments,omitempty"`
	CreditNotes []CreditNote `json:"credit_notes,omitempty"`
}

type Payment struct {
	ID         int64  `json:"id"`
	ReceivedOn string `json:"received_on"`
	Amount     int64  `json:"amount_paise"`
	TDS        int64  `json:"tds_paise"`
	Ref        string `json:"ref"`
	Note       string `json:"note"`
}

type CreditNote struct {
	ID       string `json:"id"`
	Number   string `json:"number"`
	IssuedOn string `json:"issued_on"`
	Subtotal int64  `json:"subtotal_paise"`
	CGST     int64  `json:"cgst_paise"`
	SGST     int64  `json:"sgst_paise"`
	IGST     int64  `json:"igst_paise"`
	Total    int64  `json:"total_paise"`
	Reason   string `json:"reason"`
}

// FinancialYear returns the Indian financial year (April to March) of d, as
// "2026-27" for the record and "2627" for the invoice number.
func FinancialYear(d time.Time) (label, short string) {
	start := d.Year()
	if d.Month() < time.April {
		start--
	}
	return fmt.Sprintf("%d-%02d", start, (start+1)%100), fmt.Sprintf("%02d%02d", start%100, (start+1)%100)
}

// Taxes splits GST on subtotal: CGST + SGST when seller and buyer are in the same
// state, IGST otherwise. Each part is rounded to the nearest paisa (half up).
func Taxes(subtotal int64, bp int, sameState bool) (cgst, sgst, igst int64) {
	if bp == 0 {
		return 0, 0, 0
	}
	if sameState {
		half := (subtotal*int64(bp) + 10000) / 20000
		return half, half, 0
	}
	return 0, 0, (subtotal*int64(bp) + 5000) / 10000
}

// AddMonths returns the date months later, clamped to the month's last day
// (31 Jan + 1 month = 28/29 Feb).
func AddMonths(d time.Time, months int) time.Time {
	first := time.Date(d.Year(), d.Month()+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1).Day()
	day := d.Day()
	if day > last {
		day = last
	}
	return time.Date(first.Year(), first.Month(), day, 0, 0, 0, 0, time.UTC)
}

// Issue creates the next invoice of a clinic: one billing cycle starting at the
// account's next period start (or today for the first invoice).
func Issue(ctx context.Context, tx pgx.Tx, clinicID string, today time.Time) (Invoice, error) {
	var inv Invoice
	set, err := GetSettings(ctx, tx)
	if err != nil {
		return inv, err
	}
	if strings.TrimSpace(set.SellerName) == "" || strings.TrimSpace(set.SellerAddress) == "" || set.SellerStateCode == "" {
		return inv, fmt.Errorf("%w: fill in your business name, address and state under Billing settings", ErrNotReady)
	}
	var b struct {
		name, legal, addr, state, gstin, status, po string
		fee                                         int64
		cycle, bp                                   int
		next                                        *time.Time
	}
	err = tx.QueryRow(ctx, `select c.name, c.status, b.legal_name, b.address, b.state_code, b.gstin, b.monthly_fee_paise,
		b.cycle_months, b.gst_bp, b.next_period_start, b.po_number from billing_accounts b join clinics c on c.id = b.clinic_id
		where b.clinic_id = $1 for update of b`, clinicID).
		Scan(&b.name, &b.status, &b.legal, &b.addr, &b.state, &b.gstin, &b.fee, &b.cycle, &b.bp, &b.next, &b.po)
	if errors.Is(err, pgx.ErrNoRows) {
		return inv, ErrNotFound
	}
	if err != nil {
		return inv, err
	}
	var overlap bool
	if err := tx.QueryRow(ctx, `select exists (select 1 from invoices where clinic_id = $1 and status <> 'void' and period_end >= $2)`,
		clinicID, start(b.next, today)).Scan(&overlap); err != nil {
		return inv, err
	}
	switch {
	case overlap:
		return inv, fmt.Errorf("%w: the next period is already invoiced; check the clinic's next period start", ErrNotReady)
	case b.fee == 0:
		return inv, fmt.Errorf("%w: set this clinic's monthly fee first", ErrNotReady)
	case strings.TrimSpace(b.legal) == "" || strings.TrimSpace(b.addr) == "" || b.state == "":
		return inv, fmt.Errorf("%w: fill in the clinic's legal name, address and state", ErrNotReady)
	}
	start := today
	if b.next != nil {
		start = b.next.UTC()
	}
	end := AddMonths(start, b.cycle).AddDate(0, 0, -1)
	subtotal := b.fee * int64(b.cycle)
	bp := b.bp
	title := "Tax invoice"
	if set.SellerGSTIN == "" {
		// A supplier not registered for GST may not charge it.
		bp, title = 0, "Bill of supply"
	}
	cgst, sgst, igst := Taxes(subtotal, bp, set.SellerStateCode == b.state)
	fy, short := FinancialYear(today)
	var seq int
	if err := tx.QueryRow(ctx, `insert into invoice_counters (fy, last) values ($1, 1)
		on conflict (fy) do update set last = invoice_counters.last + 1 returning last`, fy).Scan(&seq); err != nil {
		return inv, err
	}
	inv = Invoice{
		ClinicID: clinicID, ClinicName: b.name, Number: fmt.Sprintf("%s/%s/%05d", set.InvoicePrefix, short, seq), Title: title,
		PeriodStart: start.Format("2006-01-02"), PeriodEnd: end.Format("2006-01-02"),
		Subtotal: subtotal, CGST: cgst, SGST: sgst, IGST: igst, Total: subtotal + cgst + sgst + igst, GSTBP: bp,
		Seller:  Party{Name: set.SellerName, Address: set.SellerAddress, GSTIN: set.SellerGSTIN, StateCode: set.SellerStateCode},
		Buyer:   Party{Name: b.legal, Address: b.addr, GSTIN: b.gstin, StateCode: b.state},
		SACCode: set.SACCode, Status: "issued", IssuedOn: today.Format("2006-01-02"),
		DueOn: today.AddDate(0, 0, set.PaymentTermsDays).Format("2006-01-02"), PaymentNote: set.PaymentNote,
		PONumber: b.po,
	}
	inv.Balance = inv.Total
	err = tx.QueryRow(ctx, `insert into invoices (clinic_id, number, period_start, period_end, subtotal_paise, cgst_paise,
		sgst_paise, igst_paise, total_paise, gst_bp, seller, buyer, sac_code, issued_on, due_on, po_number)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16) returning id`,
		clinicID, inv.Number, inv.PeriodStart, inv.PeriodEnd, inv.Subtotal, cgst, sgst, igst, inv.Total, bp,
		withTitle(inv.Seller, title, set.PaymentNote), inv.Buyer, inv.SACCode, inv.IssuedOn, inv.DueOn, inv.PONumber).Scan(&inv.ID)
	if err != nil {
		return inv, err
	}
	_, err = tx.Exec(ctx, `update billing_accounts set next_period_start = $2::date + 1, updated_at = now() where clinic_id = $1`,
		clinicID, inv.PeriodEnd)
	return inv, err
}

// The seller snapshot also keeps the document title and payment instructions as
// printed, so a reprint years later matches the original.
func withTitle(p Party, title, note string) map[string]string {
	return map[string]string{"name": p.Name, "address": p.Address, "gstin": p.GSTIN, "state_code": p.StateCode,
		"title": title, "payment_note": note}
}

const invoiceCols = `i.id, i.clinic_id, c.name, i.number, i.seller->>'title', to_char(i.period_start, 'YYYY-MM-DD'),
	to_char(i.period_end, 'YYYY-MM-DD'), i.subtotal_paise, i.cgst_paise, i.sgst_paise, i.igst_paise, i.total_paise, i.gst_bp,
	i.seller->>'name', i.seller->>'address', i.seller->>'gstin', i.seller->>'state_code',
	i.buyer->>'name', i.buyer->>'address', i.buyer->>'gstin', i.buyer->>'state_code', i.sac_code, i.status,
	to_char(i.issued_on, 'YYYY-MM-DD'), to_char(i.due_on, 'YYYY-MM-DD'), coalesce(to_char(i.paid_on, 'YYYY-MM-DD'), ''),
	i.payment_ref, i.void_reason, coalesce(i.seller->>'payment_note', ''), i.po_number,
	x.received_paise, x.tds_paise, x.credited_paise, x.balance_paise`

func scanInvoice(r pgx.Row) (Invoice, error) {
	var i Invoice
	err := r.Scan(&i.ID, &i.ClinicID, &i.ClinicName, &i.Number, &i.Title, &i.PeriodStart, &i.PeriodEnd, &i.Subtotal, &i.CGST,
		&i.SGST, &i.IGST, &i.Total, &i.GSTBP, &i.Seller.Name, &i.Seller.Address, &i.Seller.GSTIN, &i.Seller.StateCode,
		&i.Buyer.Name, &i.Buyer.Address, &i.Buyer.GSTIN, &i.Buyer.StateCode, &i.SACCode, &i.Status, &i.IssuedOn, &i.DueOn,
		&i.PaidOn, &i.PaymentRef, &i.VoidReason, &i.PaymentNote, &i.PONumber, &i.Received, &i.TDS, &i.Credited, &i.Balance)
	return i, err
}

// ListInvoices: the owner sees every clinic's invoices, a clinic admin their own.
// InvoicePage is how many invoices one request returns; offset pages through older ones.
const InvoicePage = 200

func ListInvoices(ctx context.Context, tx pgx.Tx, clinicID string, offset int) ([]Invoice, int, error) {
	var total int
	if err := tx.QueryRow(ctx, `select count(*)::int from invoices i where $1 = '' or i.clinic_id = nullif($1, '')::uuid`, clinicID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := tx.Query(ctx, `select `+invoiceCols+` from invoices i join clinics c on c.id = i.clinic_id
		join invoice_balances x on x.invoice_id = i.id
		where $1 = '' or i.clinic_id = nullif($1, '')::uuid order by i.issued_on desc, i.number desc limit $2 offset $3`, clinicID, InvoicePage, offset)
	if err != nil {
		return nil, 0, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Invoice, error) { return scanInvoice(r) })
	return list, total, err
}

func GetInvoice(ctx context.Context, tx pgx.Tx, id string) (Invoice, error) {
	i, err := scanInvoice(tx.QueryRow(ctx, `select `+invoiceCols+` from invoices i join clinics c on c.id = i.clinic_id
		join invoice_balances x on x.invoice_id = i.id where i.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return i, ErrNotFound
	}
	if err != nil {
		return i, err
	}
	rows, err := tx.Query(ctx, `select id, to_char(received_on, 'YYYY-MM-DD'), amount_paise, tds_paise, ref, note
		from invoice_payments where invoice_id = $1 order by received_on, id`, id)
	if err != nil {
		return i, err
	}
	if i.Payments, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Payment, error) {
		var p Payment
		return p, r.Scan(&p.ID, &p.ReceivedOn, &p.Amount, &p.TDS, &p.Ref, &p.Note)
	}); err != nil {
		return i, err
	}
	rows, err = tx.Query(ctx, `select id, number, to_char(issued_on, 'YYYY-MM-DD'), subtotal_paise, cgst_paise, sgst_paise,
		igst_paise, total_paise, reason from credit_notes where invoice_id = $1 order by issued_on, number`, id)
	if err != nil {
		return i, err
	}
	i.CreditNotes, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (CreditNote, error) {
		var c CreditNote
		return c, r.Scan(&c.ID, &c.Number, &c.IssuedOn, &c.Subtotal, &c.CGST, &c.SGST, &c.IGST, &c.Total, &c.Reason)
	})
	return i, err
}

// PaymentIn records how an invoice was paid, or (Paid false) undoes a payment that
// bounced, or (Void) cancels an invoice issued by mistake.
type PaymentIn struct {
	Status     string `json:"status"` // paid | issued | void
	PaidOn     string `json:"paid_on"`
	PaymentRef string `json:"payment_ref"`
	VoidReason string `json:"void_reason"`
}

func (p PaymentIn) Validate(today time.Time) string {
	switch p.Status {
	case "paid":
		d, err := time.Parse("2006-01-02", p.PaidOn)
		if err != nil || d.After(today) {
			return "paid_on is a date (YYYY-MM-DD), not in the future"
		}
		if t := strings.TrimSpace(p.PaymentRef); len(t) < 3 || len(t) > 120 {
			return "payment reference (UTR, UPI or cheque number) is 3 to 120 characters"
		}
	case "issued":
	case "void":
		if t := strings.TrimSpace(p.VoidReason); len(t) < 5 || len(t) > 300 {
			return "say why the invoice is void (5 to 300 characters)"
		}
	default:
		return "status is paid, issued or void"
	}
	return ""
}

// SetPayment keeps the simple one-step actions of the Billing page: "paid" records
// the whole remaining balance as one payment; "issued" removes every payment of
// the invoice (the money bounced); "void" cancels an invoice nothing was received
// or credited against.
func SetPayment(ctx context.Context, tx pgx.Tx, id string, p PaymentIn, by string) error {
	switch p.Status {
	case "paid":
		var balance int64
		var clinic string
		err := tx.QueryRow(ctx, `select x.balance_paise, i.clinic_id::text from invoices i join invoice_balances x on x.invoice_id = i.id
			where i.id = $1 and i.status <> 'void' for update of i`, id).Scan(&balance, &clinic)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if balance > 0 {
			if _, err := tx.Exec(ctx, `insert into invoice_payments (invoice_id, clinic_id, received_on, amount_paise, ref, recorded_by)
				values ($1, $2, $3, $4, $5, $6)`, id, clinic, p.PaidOn, balance, strings.TrimSpace(p.PaymentRef), by); err != nil {
				return err
			}
		}
		return settle(ctx, tx, id)
	case "issued":
		var paid bool
		if err := tx.QueryRow(ctx, `select status = 'paid' from invoices where id = $1`, id).Scan(&paid); errors.Is(err, pgx.ErrNoRows) || (err == nil && !paid) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `delete from invoice_payments where invoice_id = $1`, id); err != nil {
			return err
		}
		return settle(ctx, tx, id)
	case "void":
		tag, err := tx.Exec(ctx, `update invoices set status = 'void', void_reason = $2 where id = $1 and status = 'issued'
			and not exists (select 1 from invoice_payments p where p.invoice_id = $1)
			and not exists (select 1 from credit_notes c where c.invoice_id = $1)`, id, strings.TrimSpace(p.VoidReason))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			var exists bool
			_ = tx.QueryRow(ctx, `select exists (select 1 from invoices where id = $1 and status = 'issued')`, id).Scan(&exists)
			if exists {
				return fmt.Errorf("%w: money was received or a credit note issued against this invoice; issue a credit note instead of voiding it", ErrNotReady)
			}
			return ErrNotFound
		}
	}
	return nil
}

func settle(ctx context.Context, tx pgx.Tx, id string) error {
	var status string
	return tx.QueryRow(ctx, `select invoice_settle($1)`, id).Scan(&status)
}

// ---------------------------------------------------------------- part payments and TDS (GAP G-122)

// ReceiptIn is one payment as it arrives: hospitals often pay in parts, and deduct
// tax at source (TDS, usually 10% of the fee under section 194J) before paying.
// Both the money received and the TDS count towards the invoice.
type ReceiptIn struct {
	ReceivedOn string `json:"received_on"`
	Amount     int64  `json:"amount_paise"`
	TDS        int64  `json:"tds_paise"`
	Ref        string `json:"ref"`
	Note       string `json:"note"`
}

func (p ReceiptIn) Validate(today time.Time) string {
	d, err := time.Parse("2006-01-02", p.ReceivedOn)
	switch {
	case err != nil || d.After(today):
		return "received_on is a date (YYYY-MM-DD), not in the future"
	case p.Amount < 0 || p.TDS < 0 || p.Amount+p.TDS <= 0:
		return "enter the amount received and/or the TDS deducted, in paise, more than 0"
	case len(strings.TrimSpace(p.Ref)) < 3 || len(p.Ref) > 120:
		return "payment reference (UTR, UPI or cheque number) is 3 to 120 characters"
	case len(p.Note) > 300:
		return "note is at most 300 characters"
	}
	return ""
}

// RecordReceipt adds a payment to an open invoice; more than the balance is refused.
func RecordReceipt(ctx context.Context, tx pgx.Tx, invoiceID string, p ReceiptIn, by string) (Invoice, error) {
	var balance int64
	var clinic, status string
	err := tx.QueryRow(ctx, `select x.balance_paise, i.clinic_id::text, i.status from invoices i join invoice_balances x on x.invoice_id = i.id
		where i.id = $1 for update of i`, invoiceID).Scan(&balance, &clinic, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Invoice{}, ErrNotFound
	}
	if err != nil {
		return Invoice{}, err
	}
	switch {
	case status == "void":
		return Invoice{}, fmt.Errorf("%w: this invoice is void", ErrNotReady)
	case p.Amount+p.TDS > balance:
		return Invoice{}, fmt.Errorf("%w: that is more than the %s still due on this invoice", ErrNotReady, Rupees(balance))
	}
	if _, err := tx.Exec(ctx, `insert into invoice_payments (invoice_id, clinic_id, received_on, amount_paise, tds_paise, ref, note, recorded_by)
		values ($1, $2, $3, $4, $5, $6, $7, $8)`, invoiceID, clinic, p.ReceivedOn, p.Amount, p.TDS, strings.TrimSpace(p.Ref),
		strings.TrimSpace(p.Note), by); err != nil {
		return Invoice{}, err
	}
	if err := settle(ctx, tx, invoiceID); err != nil {
		return Invoice{}, err
	}
	return GetInvoice(ctx, tx, invoiceID)
}

// RemoveReceipt takes back one payment recorded by mistake (or one that bounced).
// Returns the invoice it belonged to.
func RemoveReceipt(ctx context.Context, tx pgx.Tx, id int64) (string, string, error) {
	var invoice, clinic string
	err := tx.QueryRow(ctx, `delete from invoice_payments where id = $1 returning invoice_id::text, clinic_id::text`, id).Scan(&invoice, &clinic)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrNotFound
	}
	if err != nil {
		return "", "", err
	}
	return invoice, clinic, settle(ctx, tx, invoice)
}

// ---------------------------------------------------------------- credit notes (GAP G-121)

type CreditIn struct {
	Subtotal int64  `json:"subtotal_paise"` // before GST; the tax is worked out like the invoice's
	Reason   string `json:"reason"`
}

func (c CreditIn) Validate() string {
	switch {
	case c.Subtotal <= 0:
		return "the amount to credit, before GST, is more than 0 (in paise)"
	case len(strings.TrimSpace(c.Reason)) < 5 || len(c.Reason) > 300:
		return "say why (5 to 300 characters): it is printed on the credit note"
	}
	return ""
}

// IssueCreditNote reduces an invoice: its GST is split as on the invoice (CGST and
// SGST, or IGST) at the invoice's rate, and the credit notes of an invoice can never
// add up to more than the invoice. Numbered per financial year: TLVC/2627/00001.
func IssueCreditNote(ctx context.Context, tx pgx.Tx, invoiceID string, c CreditIn, today time.Time, by string) (CreditNote, error) {
	var out CreditNote
	var clinic, status string
	var total, cgst, igst, credited int64
	var bp int
	err := tx.QueryRow(ctx, `select i.clinic_id::text, i.status, i.total_paise, i.cgst_paise, i.igst_paise, i.gst_bp, x.credited_paise
		from invoices i join invoice_balances x on x.invoice_id = i.id where i.id = $1 for update of i`, invoiceID).
		Scan(&clinic, &status, &total, &cgst, &igst, &bp, &credited)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, ErrNotFound
	}
	if err != nil {
		return out, err
	}
	if status == "void" {
		return out, fmt.Errorf("%w: this invoice is void; a credit note is for an invoice that stands", ErrNotReady)
	}
	sameState := igst == 0
	cg, sg, ig := Taxes(c.Subtotal, bp, sameState)
	if bp == 0 || (cgst == 0 && igst == 0) {
		cg, sg, ig = 0, 0, 0
	}
	sum := c.Subtotal + cg + sg + ig
	if credited+sum > total {
		return out, fmt.Errorf("%w: credit notes cannot add up to more than the invoice; at most %s more can be credited", ErrNotReady, Rupees(total-credited))
	}
	set, err := GetSettings(ctx, tx)
	if err != nil {
		return out, err
	}
	fy, short := FinancialYear(today)
	var seq int
	if err := tx.QueryRow(ctx, `insert into invoice_counters (fy, last) values ($1, 1)
		on conflict (fy) do update set last = invoice_counters.last + 1 returning last`, "CN-"+fy).Scan(&seq); err != nil {
		return out, err
	}
	out = CreditNote{Number: fmt.Sprintf("%sC/%s/%05d", set.InvoicePrefix, short, seq), IssuedOn: today.Format("2006-01-02"),
		Subtotal: c.Subtotal, CGST: cg, SGST: sg, IGST: ig, Total: sum, Reason: strings.TrimSpace(c.Reason)}
	if err := tx.QueryRow(ctx, `insert into credit_notes (invoice_id, clinic_id, number, issued_on, subtotal_paise, cgst_paise,
		sgst_paise, igst_paise, total_paise, reason, created_by) values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) returning id`,
		invoiceID, clinic, out.Number, out.IssuedOn, out.Subtotal, cg, sg, ig, sum, out.Reason, by).Scan(&out.ID); err != nil {
		return out, err
	}
	return out, settle(ctx, tx, invoiceID)
}

// IssueIfDue issues the clinic's next invoice only if its period has started; two
// billing jobs running at once therefore cannot invoice the same period twice
// (the second waits for the first's row lock, then finds nothing due).
func IssueIfDue(ctx context.Context, tx pgx.Tx, clinic string, today time.Time, portal string) (Invoice, bool, error) {
	var due bool
	err := tx.QueryRow(ctx, `select next_period_start is not null and next_period_start <= $2 from billing_accounts
		where clinic_id = $1 for update`, clinic, today).Scan(&due)
	if err != nil || !due {
		return Invoice{}, false, err
	}
	inv, err := IssueAndNotify(ctx, tx, clinic, today, portal)
	return inv, err == nil, err
}

// DueClinics lists clinics whose next billing period has started, with a fee set.
func DueClinics(ctx context.Context, tx pgx.Tx, today time.Time) ([]string, error) {
	rows, err := tx.Query(ctx, `select b.clinic_id::text from billing_accounts b join clinics c on c.id = b.clinic_id
		where c.status = 'active' and b.monthly_fee_paise > 0 and b.next_period_start is not null and b.next_period_start <= $1
		order by c.name`, today)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// Rupees formats paise as Indian rupees with lakh grouping: ₹1,23,456.00.
func Rupees(paise int64) string {
	neg := paise < 0
	if neg {
		paise = -paise
	}
	whole, frac := paise/100, paise%100
	s := fmt.Sprint(whole)
	if len(s) > 3 {
		head, tail := s[:len(s)-3], s[len(s)-3:]
		var parts []string
		for len(head) > 2 {
			parts = append([]string{head[len(head)-2:]}, parts...)
			head = head[:len(head)-2]
		}
		parts = append([]string{head}, parts...)
		s = strings.Join(parts, ",") + "," + tail
	}
	out := fmt.Sprintf("₹%s.%02d", s, frac)
	if neg {
		out = "-" + out
	}
	return out
}

// IssueAndNotify issues the next invoice and queues an email to the clinic's
// billing address, if one is set. Used by the portal and by `api billing`.
func IssueAndNotify(ctx context.Context, tx pgx.Tx, clinic string, today time.Time, portal string) (Invoice, error) {
	inv, err := Issue(ctx, tx, clinic, today)
	if err != nil {
		return inv, err
	}
	var to *string
	if err := tx.QueryRow(ctx, `select billing_email::text from billing_accounts where clinic_id = $1`, clinic).Scan(&to); err != nil {
		return inv, err
	}
	if to != nil {
		subject, body := tlmail.InvoiceEmail(inv.ClinicName, inv.Number, Rupees(inv.Total), inv.DueOn, portal)
		// The worker attaches the invoice as a PDF when it sends (GAP G-123).
		if _, err := tx.Exec(ctx, `insert into email_outbox (clinic_id, to_addr, subject, body, kind, invoice_id) values ($1, $2, $3, $4, 'invoice', $5)`,
			clinic, *to, subject, body, inv.ID); err != nil {
			return inv, err
		}
	}
	return inv, nil
}

// start is the first day of the next invoice: the account's next period start, or
// today for a clinic's first invoice.
func start(next *time.Time, today time.Time) time.Time {
	if next != nil {
		return next.UTC()
	}
	return today
}

// SendReminders queues the overdue reminders due today (GAP G-124): 7, 15 and 30
// days after the due date, to the clinic's billing email, each once. Returns how
// many were queued. Run daily by the scheduler (api jobs → api billing -apply).
func SendReminders(ctx context.Context, tx pgx.Tx, today time.Time, portal string) (int, error) {
	rows, err := tx.Query(ctx, `select clinic_id::text, clinic_name, number, to_addr, balance, to_char(due_on, 'YYYY-MM-DD'), days_overdue, n, invoice_id::text
		from billing_reminders_due($1)`, today)
	if err != nil {
		return 0, err
	}
	type due struct {
		clinic, name, number, to, dueOn, id string
		balance                             int64
		late                                int
		n                                   int16
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (due, error) {
		var d due
		return d, r.Scan(&d.clinic, &d.name, &d.number, &d.to, &d.balance, &d.dueOn, &d.late, &d.n, &d.id)
	})
	if err != nil {
		return 0, err
	}
	for _, d := range list {
		subject, body := tlmail.ReminderEmail(d.name, d.number, Rupees(d.balance), d.dueOn, d.late, int(d.n), portal)
		if _, err := tx.Exec(ctx, `insert into email_outbox (clinic_id, to_addr, subject, body, kind, invoice_id) values ($1, $2, $3, $4, 'invoice', $5)`,
			d.clinic, d.to, subject, body, d.id); err != nil {
			return 0, err
		}
	}
	return len(list), nil
}
