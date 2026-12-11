package billing

import (
	"bytes"
	"os"
	"testing"
)

func sampleInvoice() Invoice {
	return Invoice{Number: "TLV/2026-27/0007", Title: "Tax invoice", PeriodStart: "2026-12-01", PeriodEnd: "2027-02-28",
		Subtotal: 4500000, CGST: 405000, SGST: 405000, Total: 5310000, GSTBP: 1800, SACCode: "998314", Status: "issued",
		IssuedOn: "2026-12-01", DueOn: "2026-12-16", PONumber: "PO/SRM/2026/118",
		Seller:      Party{Name: "Thelivu Health LLP", Address: "12 Example Road\nChennai 600001", GSTIN: "33ABCDE1234F1Z5", StateCode: "33"},
		Buyer:       Party{Name: "SRM MCH&RC — Psychiatry (சென்னை)", Address: "Kattankulathur, Chengalpattu 603203", GSTIN: "33AAATS1234A1Z2", StateCode: "33"},
		PaymentNote: "NEFT to account 0000000000 (IFSC EXMP0000001). Quote the invoice number.",
		Received:    2000000, TDS: 90000, Credited: 0, Balance: 3220000,
		CreditNotes: []CreditNote{{Number: "TLVC/2026-27/0001", IssuedOn: "2026-12-20", Subtotal: 100000, CGST: 9000, SGST: 9000, Total: 118000, Reason: "Five days without service (outage)"}},
	}
}

func TestInvoicePDF(t *testing.T) {
	b := InvoicePDF(sampleInvoice())
	for _, want := range []string{"(Tax invoice) Tj", "(TLV/2026-27/0007) Tj", "(Rs. 53,100.00) Tj", "(CGST 9%) Tj", "(Still due) Tj",
		"(Your PO no. PO/SRM/2026/118) Tj", "(Credit note) Tj", "/Count 2", "(Thelivu clinic subscription, 2026-12-01 to 2027-02-28 \\(3 months\\)) Tj"} {
		if !bytes.Contains(b, []byte(want)) {
			t.Errorf("missing %s", want)
		}
	}
	if p := os.Getenv("THELIVU_PDF_OUT"); p != "" {
		_ = os.WriteFile(p, b, 0o644)
	}
}

func TestAccountingCSV(t *testing.T) {
	rows := []RegisterRow{
		{Kind: "invoice", Number: "TLV/2627/00001", Date: "2026-12-01", Status: "issued", BuyerName: "SRM Hospital", BuyerGSTIN: "33AAATS1234A1Z2", BuyerState: "33", Taxable: 1000000, CGST: 90000, SGST: 90000, Total: 1180000},
		{Kind: "invoice", Number: "TLV/2627/00002", Date: "2026-12-02", Status: "void", Taxable: 1000000},
		{Kind: "credit_note", Number: "TLVC/2627/00001", Date: "2026-12-05", Against: "TLV/2627/00001", BuyerName: "=cmd", BuyerState: "29", Taxable: 100000, IGST: 18000, Total: 118000},
	}
	out := string(AccountingCSV(rows, "998314", func(g RegisterRow) string { return "18" }))
	want := []string{
		"Invoice,TLV/2627/00001,2026-12-01,,SRM Hospital,business_gst,33AAATS1234A1Z2,33,,Thelivu clinic subscription,998314,1,10000.00,18,900.00,900.00,0.00,11800.00,INR",
		"Credit Note,TLVC/2627/00001,2026-12-05,TLV/2627/00001,'=cmd,business_none,,29,,Thelivu clinic subscription (credit),998314,1,1000.00,18,0.00,0.00,180.00,1180.00,INR",
	}
	for _, w := range want {
		if !bytes.Contains([]byte(out), []byte(w)) {
			t.Errorf("missing line %s\n%s", w, out)
		}
	}
	if bytes.Contains([]byte(out), []byte("00002")) {
		t.Error("void invoices are left out")
	}
}
