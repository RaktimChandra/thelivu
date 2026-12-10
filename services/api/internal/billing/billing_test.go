package billing

import (
	"testing"
	"time"
)

func day(s string) time.Time { d, _ := time.Parse("2006-01-02", s); return d }

func TestFinancialYear(t *testing.T) {
	for in, want := range map[string]string{"2026-12-10": "2627", "2027-03-31": "2627", "2027-04-01": "2728", "2099-06-01": "9900"} {
		if _, got := FinancialYear(day(in)); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
	if label, _ := FinancialYear(day("2026-12-10")); label != "2026-27" {
		t.Error(label)
	}
}

func TestTaxes(t *testing.T) {
	if c, s, i := Taxes(1500000, 1800, true); c != 135000 || s != 135000 || i != 0 {
		t.Errorf("intra-state: %d %d %d", c, s, i)
	}
	if c, s, i := Taxes(1500000, 1800, false); c != 0 || s != 0 || i != 270000 {
		t.Errorf("inter-state: %d %d %d", c, s, i)
	}
	// 9% of 333 paise is 29.97: half-up to 30 each.
	if c, s, _ := Taxes(333, 1800, true); c != 30 || s != 30 {
		t.Errorf("rounding: %d %d", c, s)
	}
	if c, s, i := Taxes(999, 0, true); c+s+i != 0 {
		t.Error("no GST at 0%")
	}
}

func TestAddMonths(t *testing.T) {
	for _, c := range [][3]any{{"2026-01-31", 1, "2026-02-28"}, {"2028-01-31", 1, "2028-02-29"}, {"2026-11-15", 3, "2027-02-15"}, {"2026-12-01", 12, "2027-12-01"}} {
		if got := AddMonths(day(c[0].(string)), c[1].(int)).Format("2006-01-02"); got != c[2] {
			t.Errorf("%v: %s", c, got)
		}
	}
}

func TestRupees(t *testing.T) {
	for in, want := range map[int64]string{0: "₹0.00", 5: "₹0.05", 100000: "₹1,000.00", 177000000: "₹17,70,000.00", 12345678901: "₹12,34,56,789.01", -250: "-₹2.50"} {
		if got := Rupees(in); got != want {
			t.Errorf("%d: %s, want %s", in, got, want)
		}
	}
}

func TestValidate(t *testing.T) {
	ok := Settings{SellerName: "X", SellerGSTIN: "33ABCDE1234F1Z5", SellerStateCode: "33", InvoicePrefix: "TLV", PaymentTermsDays: 15}
	if msg := ok.Validate(); msg != "" {
		t.Fatal(msg)
	}
	for _, bad := range []func(*Settings){
		func(s *Settings) { s.SellerGSTIN = "33ABCDE1234F1Z" },
		func(s *Settings) { s.SellerStateCode = "29" },
		func(s *Settings) { s.InvoicePrefix = "tl" },
		func(s *Settings) { s.SACCode = "12" },
		func(s *Settings) { s.PaymentTermsDays = 120 },
	} {
		s := ok
		bad(&s)
		if s.Validate() == "" {
			t.Errorf("accepted %+v", s)
		}
	}
	a := AccountIn{CycleMonths: 1, GSTBasisPoints: 1800, BillingEmail: "a@b.in"}
	if msg := a.Validate(); msg != "" {
		t.Fatal(msg)
	}
	for _, bad := range []AccountIn{{CycleMonths: 2}, {CycleMonths: 1, GSTBasisPoints: 3000}, {CycleMonths: 1, BillingEmail: "Name <a@b.in>"},
		{CycleMonths: 1, MonthlyFee: -1}, {CycleMonths: 1, PatientLimit: new(int)}} {
		if bad.Validate() == "" {
			t.Errorf("accepted %+v", bad)
		}
	}
	today := day("2026-12-10")
	for _, p := range []PaymentIn{{Status: "paid", PaidOn: "2026-12-11", PaymentRef: "UTR1"}, {Status: "paid", PaidOn: "2026-12-01"},
		{Status: "void"}, {Status: "refunded"}} {
		if p.Validate(today) == "" {
			t.Errorf("accepted %+v", p)
		}
	}
}
