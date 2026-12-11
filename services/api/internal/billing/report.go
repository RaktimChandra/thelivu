package billing

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Revenue reports (GAP G-132). Two views of the same documents, for the owner and
// the accountant: a month-by-month summary per clinic, and a register of every
// invoice and credit note with the buyer's GSTIN and the tax split, which is what
// a GST return (GSTR-1) and the books need. A clinic admin sees their own clinic.

type MonthRow struct {
	Month      string `json:"month"` // 2026-12
	ClinicID   string `json:"clinic_id"`
	ClinicName string `json:"clinic_name"`
	Invoiced   int64  `json:"invoiced_paise"` // invoice totals, tax included, by issue date
	Taxable    int64  `json:"taxable_paise"`  // invoice subtotals less credit-note subtotals
	GST        int64  `json:"gst_paise"`      // invoice GST less credit-note GST
	Credited   int64  `json:"credited_paise"` // credit-note totals, by issue date
	Received   int64  `json:"received_paise"` // money received, by date received
	TDS        int64  `json:"tds_paise"`      // tax deducted at source, by date of the payment
}

type RegisterRow struct {
	Kind       string `json:"kind"` // invoice | credit_note
	Number     string `json:"number"`
	Date       string `json:"date"`
	Against    string `json:"against"` // a credit note's invoice number
	Status     string `json:"status"`
	ClinicName string `json:"clinic_name"`
	BuyerName  string `json:"buyer_name"`
	BuyerGSTIN string `json:"buyer_gstin"`
	BuyerState string `json:"buyer_state_code"`
	PONumber   string `json:"po_number"`
	Taxable    int64  `json:"taxable_paise"`
	CGST       int64  `json:"cgst_paise"`
	SGST       int64  `json:"sgst_paise"`
	IGST       int64  `json:"igst_paise"`
	Total      int64  `json:"total_paise"`
	Balance    int64  `json:"balance_paise"` // invoices only
}

// ReportRange reads from and to (YYYY-MM-DD, inclusive); at most two years.
func ReportRange(from, to string) (time.Time, time.Time, string) {
	f, err1 := time.Parse("2006-01-02", from)
	t, err2 := time.Parse("2006-01-02", to)
	switch {
	case err1 != nil || err2 != nil:
		return f, t, "from and to are dates (YYYY-MM-DD)"
	case t.Before(f):
		return f, t, "to is on or after from"
	case t.Sub(f) > 731*24*time.Hour:
		return f, t, "a report covers at most two years"
	}
	return f, t, ""
}

func Monthly(ctx context.Context, tx pgx.Tx, from, to time.Time) ([]MonthRow, error) {
	rows, err := tx.Query(ctx, `
	with docs as (
	  select i.clinic_id, to_char(i.issued_on, 'YYYY-MM') m, i.total_paise inv, i.subtotal_paise tax_base,
	         i.cgst_paise + i.sgst_paise + i.igst_paise gst, 0::bigint cred, 0::bigint rec, 0::bigint tds
	    from invoices i where i.status <> 'void' and i.issued_on between $1 and $2
	  union all
	  select c.clinic_id, to_char(c.issued_on, 'YYYY-MM'), 0, -c.subtotal_paise, -(c.cgst_paise + c.sgst_paise + c.igst_paise), c.total_paise, 0, 0
	    from credit_notes c where c.issued_on between $1 and $2
	  union all
	  select p.clinic_id, to_char(p.received_on, 'YYYY-MM'), 0, 0, 0, 0, p.amount_paise, p.tds_paise
	    from invoice_payments p where p.received_on between $1 and $2
	)
	select d.m, d.clinic_id::text, c.name, sum(inv)::bigint, sum(tax_base)::bigint, sum(gst)::bigint, sum(cred)::bigint,
	       sum(rec)::bigint, sum(tds)::bigint
	  from docs d join clinics c on c.id = d.clinic_id
	 group by d.m, d.clinic_id, c.name order by d.m, c.name`, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (MonthRow, error) {
		var m MonthRow
		return m, r.Scan(&m.Month, &m.ClinicID, &m.ClinicName, &m.Invoiced, &m.Taxable, &m.GST, &m.Credited, &m.Received, &m.TDS)
	})
}

func Register(ctx context.Context, tx pgx.Tx, from, to time.Time) ([]RegisterRow, error) {
	rows, err := tx.Query(ctx, `
	select 'invoice', i.number, to_char(i.issued_on, 'YYYY-MM-DD'), '', i.status, c.name, i.buyer->>'name', i.buyer->>'gstin',
	       i.buyer->>'state_code', i.po_number, i.subtotal_paise, i.cgst_paise, i.sgst_paise, i.igst_paise, i.total_paise, x.balance_paise,
	       i.issued_on d
	  from invoices i join clinics c on c.id = i.clinic_id join invoice_balances x on x.invoice_id = i.id
	 where i.issued_on between $1 and $2
	union all
	select 'credit_note', n.number, to_char(n.issued_on, 'YYYY-MM-DD'), i.number, 'issued', c.name, i.buyer->>'name', i.buyer->>'gstin',
	       i.buyer->>'state_code', i.po_number, n.subtotal_paise, n.cgst_paise, n.sgst_paise, n.igst_paise, n.total_paise, 0, n.issued_on
	  from credit_notes n join invoices i on i.id = n.invoice_id join clinics c on c.id = n.clinic_id
	 where n.issued_on between $1 and $2
	order by 17, 2`, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (RegisterRow, error) {
		var g RegisterRow
		var d time.Time
		return g, r.Scan(&g.Kind, &g.Number, &g.Date, &g.Against, &g.Status, &g.ClinicName, &g.BuyerName, &g.BuyerGSTIN,
			&g.BuyerState, &g.PONumber, &g.Taxable, &g.CGST, &g.SGST, &g.IGST, &g.Total, &g.Balance, &d)
	})
}

// rs formats paise as plain rupees for spreadsheets: 1234.50 (no symbol, no grouping).
func rs(p int64) string {
	sign := ""
	if p < 0 {
		sign, p = "-", -p
	}
	return fmt.Sprintf("%s%d.%02d", sign, p/100, p%100)
}

// cell keeps a spreadsheet from running a value as a formula (CSV injection).
func cell(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

func MonthlyCSV(rows []MonthRow) []byte {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"Month", "Clinic", "Invoiced (incl. GST)", "Taxable value (net of credit notes)", "GST (net of credit notes)",
		"Credit notes", "Received", "TDS deducted"})
	for _, m := range rows {
		_ = w.Write([]string{m.Month, cell(m.ClinicName), rs(m.Invoiced), rs(m.Taxable), rs(m.GST), rs(m.Credited), rs(m.Received), rs(m.TDS)})
	}
	w.Flush()
	return b.Bytes()
}

func RegisterCSV(rows []RegisterRow) []byte {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"Document", "Number", "Date", "Against invoice", "Status", "Clinic", "Buyer", "Buyer GSTIN", "Place of supply (state code)",
		"PO number", "Taxable value", "CGST", "SGST", "IGST", "Total", "Balance due"})
	for _, g := range rows {
		kind := "Invoice"
		if g.Kind == "credit_note" {
			kind = "Credit note"
		}
		_ = w.Write([]string{kind, g.Number, g.Date, g.Against, g.Status, cell(g.ClinicName), cell(g.BuyerName), g.BuyerGSTIN, g.BuyerState,
			cell(g.PONumber), rs(g.Taxable), rs(g.CGST), rs(g.SGST), rs(g.IGST), rs(g.Total), rs(g.Balance)})
	}
	w.Flush()
	return b.Bytes()
}

// AccountingCSV is the register in the column layout Zoho Books imports for
// invoices and credit notes (GAP G-127); Tally Prime and most Indian accounting
// software import the same columns through their CSV/Excel import. One line per
// document (Thelivu invoices have one line each), SAC code and GST split kept.
// Void invoices are left out: they never carried tax.
func AccountingCSV(rows []RegisterRow, sac string, gstPct func(RegisterRow) string) []byte {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"Document Type", "Invoice Number", "Invoice Date", "Reference Invoice", "Customer Name", "GST Treatment", "GST Identification Number (GSTIN)",
		"Place of Supply", "PurchaseOrder", "Item Name", "SAC", "Quantity", "Item Price", "Item Tax %", "CGST", "SGST", "IGST", "Total", "Currency Code"})
	for _, g := range rows {
		if g.Kind == "invoice" && g.Status == "void" {
			continue
		}
		doc, item := "Invoice", "Thelivu clinic subscription"
		if g.Kind == "credit_note" {
			doc, item = "Credit Note", "Thelivu clinic subscription (credit)"
		}
		treatment := "business_none"
		if g.BuyerGSTIN != "" {
			treatment = "business_gst"
		}
		_ = w.Write([]string{doc, g.Number, g.Date, g.Against, cell(g.BuyerName), treatment, g.BuyerGSTIN, g.BuyerState, cell(g.PONumber),
			item, sac, "1", rs(g.Taxable), gstPct(g), rs(g.CGST), rs(g.SGST), rs(g.IGST), rs(g.Total), "INR"})
	}
	w.Flush()
	return b.Bytes()
}
