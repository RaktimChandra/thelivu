package billing

import (
	"strings"
	"testing"
	"time"
)

func TestReportFormats(t *testing.T) {
	if rs(123456) != "1234.56" || rs(-5) != "-0.05" || rs(0) != "0.00" {
		t.Fatal(rs(123456), rs(-5))
	}
	csv := string(RegisterCSV([]RegisterRow{{Kind: "credit_note", Number: "TLVC/2627/00001", ClinicName: "=HYPERLINK(\"x\")", BuyerName: "+cmd", Taxable: 100000}}))
	if !strings.Contains(csv, "Credit note,TLVC/2627/00001") || strings.Contains(csv, ",=HYPERLINK") || !strings.Contains(csv, `"'=HYPERLINK(""x"")"`) || !strings.Contains(csv, ",'+cmd,") {
		t.Fatal("a spreadsheet must never run a clinic's name as a formula", csv)
	}
	if !strings.HasPrefix(string(MonthlyCSV(nil)), "Month,Clinic,") {
		t.Fatal("header row even when empty")
	}
}

func TestReportRange(t *testing.T) {
	if _, _, msg := ReportRange("2026-04-01", "2027-03-31"); msg != "" {
		t.Fatal(msg)
	}
	for _, c := range [][2]string{{"2026-04-01", "2026-03-01"}, {"x", "2026-01-01"}, {"2020-01-01", "2026-01-01"}} {
		if _, _, msg := ReportRange(c[0], c[1]); msg == "" {
			t.Fatal("refused", c)
		}
	}
}

func TestReceiptAndCreditRules(t *testing.T) {
	today := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	ok := ReceiptIn{ReceivedOn: "2026-12-10", Amount: 500000, TDS: 100000, Ref: "UTR 1"}
	if msg := ok.Validate(today); msg != "" {
		t.Fatal(msg)
	}
	onlyTDS := ReceiptIn{ReceivedOn: "2026-12-10", TDS: 100000, Ref: "Form 16A"}
	if msg := onlyTDS.Validate(today); msg != "" {
		t.Fatal("a TDS certificate alone is a valid entry", msg)
	}
	for _, bad := range []ReceiptIn{{ReceivedOn: "2026-12-12", Amount: 1, Ref: "abc"}, {ReceivedOn: "2026-12-10", Ref: "abc"},
		{ReceivedOn: "2026-12-10", Amount: -1, TDS: 5, Ref: "abc"}, {ReceivedOn: "2026-12-10", Amount: 1, Ref: "x"}} {
		if bad.Validate(today) == "" {
			t.Fatal("refused", bad)
		}
	}
	if (CreditIn{Subtotal: 100, Reason: "late"}).Validate() == "" || (CreditIn{Subtotal: 0, Reason: "a good reason"}).Validate() == "" {
		t.Fatal("credit notes need an amount and a reason")
	}
}
