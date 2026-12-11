package server

// Integration test for migration 0016: purchase-order numbers, part payments with
// TDS, credit notes, and the revenue report.
//
//   THELIVU_TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/postgres go test ./internal/server -run IntegrationBillingReceipts -v

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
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
	"github.com/RaktimChandra/thelivu/services/api/internal/mail"
)

func TestIntegrationBillingReceipts(t *testing.T) {
	ownerURL := os.Getenv("THELIVU_TEST_DATABASE_URL")
	if ownerURL == "" {
		t.Skip("THELIVU_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	owner, err := pgx.Connect(ctx, ownerURL)
	must(t, err)
	defer owner.Close(ctx)
	resetSchema(t, ctx, owner)
	pw, _ := auth.HashSecret("correct horse battery")
	var clinicA, clinicB string
	must(t, owner.QueryRow(ctx, `insert into clinics (name, city) values ('SRM MCH&RC', 'Chennai') returning id`).Scan(&clinicA))
	must(t, owner.QueryRow(ctx, `insert into clinics (name, city) values ('Other Clinic', 'Bengaluru') returning id`).Scan(&clinicB))
	for _, s := range [][3]any{{clinicA, "a@srm.test", "clinic_admin"}, {clinicB, "b@other.test", "clinic_admin"}, {nil, "root@thelivu.test", "platform_admin"}} {
		must(t, noErr(owner.Exec(ctx, `insert into staff (clinic_id, email, name, role, password_hash) values ($1,$2,'Dr. Test Person',$3,$4)`, s[0], s[1], s[2], pw)))
	}
	u, _ := url.Parse(ownerURL)
	u.User = url.UserPassword("thelivu_app", "app-test-pw")
	pool, err := pgxpool.New(ctx, u.String())
	must(t, err)
	defer pool.Close()
	srv := New(config.Config{TokenSecret: []byte("integration-secret-integration-secret"), TokenTTL: time.Hour, PatientTTL: time.Hour,
		PortalURL: "https://portal.thelivu.test"}, &db.DB{Pool: pool}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	raw := func(method, path, token string, body any) (int, []byte, http.Header) {
		var rd io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, ts.URL+path, rd)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		must(t, err)
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, b, res.Header
	}
	call := func(method, path, token string, body any) (int, map[string]any) {
		code, b, _ := raw(method, path, token, body)
		out := map[string]any{}
		_ = json.Unmarshal(b, &out)
		return code, out
	}
	tokenOf := func(email string) string {
		code, out := call("POST", "/v1/auth/staff/login", "", map[string]string{"email": email, "password": "correct horse battery"})
		if code != 200 {
			t.Fatalf("login %s: %d", email, code)
		}
		return out["access_token"].(string)
	}
	root, admA, admB := tokenOf("root@thelivu.test"), tokenOf("a@srm.test"), tokenOf("b@other.test")
	num := func(m map[string]any, k string) int64 { return int64(m[k].(float64)) }

	if code, _ := call("PUT", "/v1/billing/settings", root, map[string]any{"seller_name": "Thelivu Health", "seller_address": "Chennai",
		"seller_gstin": "33ABCDE1234F1Z5", "seller_state_code": "33", "sac_code": "998314", "invoice_prefix": "TLV", "payment_terms_days": 15}); code != 204 {
		t.Fatal("settings", code)
	}
	acct := map[string]any{"legal_name": "SRM Medical College Hospital", "address": "Kattankulathur", "state_code": "33",
		"monthly_fee_paise": 1000000, "cycle_months": 1, "gst_bp": 1800, "po_number": "PO/SRM/2026/118"}
	if code, _ := call("PUT", "/v1/billing/accounts/"+clinicA, root, acct); code != 204 {
		t.Fatal("account", code)
	}
	acct["po_number"] = "line one\nline two"
	if code, _ := call("PUT", "/v1/billing/accounts/"+clinicA, root, acct); code != 422 {
		t.Fatal("a PO number is one line", code)
	}
	code, inv := call("POST", "/v1/billing/accounts/"+clinicA+"/invoices", root, nil)
	if code != 201 || inv["po_number"] != "PO/SRM/2026/118" || num(inv, "total_paise") != 1180000 || num(inv, "balance_paise") != 1180000 {
		t.Fatal("the PO number is printed on the invoice", code, inv)
	}
	id := inv["id"].(string)
	if _, err := owner.Exec(ctx, `update invoices set po_number = 'changed' where id = $1`, id); err == nil {
		t.Fatal("the PO number of an issued invoice is frozen")
	}
	today := time.Now().In(time.FixedZone("IST", 19800)).Format("2006-01-02")

	t.Run("part payments with TDS", func(t *testing.T) {
		// The hospital deducts 10% TDS on the fee (₹1,000) and pays ₹5,000 now.
		code, out := call("POST", "/v1/billing/invoices/"+id+"/receipts", root, map[string]any{"received_on": today, "amount_paise": 500000,
			"tds_paise": 100000, "ref": "UTR SBIN0001234", "note": "first part"})
		if code != 201 || out["status"] != "issued" || num(out, "received_paise") != 500000 || num(out, "tds_paise") != 100000 || num(out, "balance_paise") != 580000 {
			t.Fatal(code, out)
		}
		if code, _ := call("POST", "/v1/billing/invoices/"+id+"/receipts", admA, map[string]any{"received_on": today, "amount_paise": 1, "ref": "abc"}); code != 403 {
			t.Fatal("only the owner records payments", code)
		}
		if code, out := call("POST", "/v1/billing/invoices/"+id+"/receipts", root, map[string]any{"received_on": today, "amount_paise": 600000, "ref": "UTR 2"}); code != 409 ||
			!strings.Contains(out["detail"].(string), "₹5,800.00") {
			t.Fatal("more than the balance is refused, and the balance is named", code, out)
		}
		if code, out := call("PUT", "/v1/billing/invoices/"+id+"/payment", root, map[string]any{"status": "void", "void_reason": "issued by mistake"}); code != 409 {
			t.Fatal("an invoice with money received is not voided: a credit note is needed", code, out)
		}
		code, out = call("GET", "/v1/billing/invoices/"+id, admA, nil)
		if code != 200 || len(out["payments"].([]any)) != 1 {
			t.Fatal("the clinic sees its own payments", code, out)
		}
		if code, _ := call("GET", "/v1/billing/invoices/"+id, admB, nil); code != 404 {
			t.Fatal("not another clinic's", code)
		}
	})

	t.Run("credit notes", func(t *testing.T) {
		// Two days of the month were not delivered: credit ₹1,000 plus GST.
		code, cn := call("POST", "/v1/billing/invoices/"+id+"/credit-notes", root, map[string]any{"subtotal_paise": 100000, "reason": "2 days of service not delivered (server outage)"})
		if code != 201 || !strings.HasPrefix(cn["number"].(string), "TLVC/") || num(cn, "cgst_paise") != 9000 || num(cn, "sgst_paise") != 9000 ||
			num(cn, "igst_paise") != 0 || num(cn, "total_paise") != 118000 {
			t.Fatal("same-state invoice: CGST + SGST at the invoice's rate", code, cn)
		}
		if len(cn["number"].(string)) > 16 {
			t.Fatal("GST numbers are at most 16 characters", cn["number"])
		}
		if code, out := call("POST", "/v1/billing/invoices/"+id+"/credit-notes", root, map[string]any{"subtotal_paise": 1000000, "reason": "too much"}); code != 409 {
			t.Fatal("credit notes cannot exceed the invoice", code, out)
		}
		if _, err := owner.Exec(ctx, `delete from credit_notes`); err == nil {
			t.Fatal("credit notes are never deleted")
		}
		_, out := call("GET", "/v1/billing/invoices/"+id, root, nil)
		if num(out, "credited_paise") != 118000 || num(out, "balance_paise") != 462000 || out["status"] != "issued" {
			t.Fatal(out)
		}
		// The rest arrives: settled.
		code, out = call("POST", "/v1/billing/invoices/"+id+"/receipts", root, map[string]any{"received_on": today, "amount_paise": 462000, "ref": "UTR SBIN0005678"})
		if code != 201 || out["status"] != "paid" || num(out, "balance_paise") != 0 || out["paid_on"] != today || !strings.Contains(out["payment_ref"].(string), "SBIN0005678") {
			t.Fatal("settled by payments, TDS and the credit note", code, out)
		}
		pays := out["payments"].([]any)
		last := int64(pays[len(pays)-1].(map[string]any)["id"].(float64))
		if code, _ := call("POST", "/v1/billing/receipts/"+itoa(last)+"/remove", root, map[string]any{"reason": "x"}); code != 422 {
			t.Fatal("a reason is required", code)
		}
		if code, _ := call("POST", "/v1/billing/receipts/"+itoa(last)+"/remove", root, map[string]any{"reason": "cheque bounced"}); code != 204 {
			t.Fatal(code)
		}
		_, out = call("GET", "/v1/billing/invoices/"+id, root, nil)
		if out["status"] != "issued" || num(out, "balance_paise") != 462000 {
			t.Fatal("removing a payment reopens the invoice", out)
		}
		_, ov := call("GET", "/v1/overview", root, nil)
		for _, c := range ov["clinics"].([]any) {
			if m := c.(map[string]any); m["clinic_id"] == clinicA && num(m, "outstanding_paise") != 462000 {
				t.Fatal("the overview shows what is still due, not the invoice total", m["outstanding_paise"])
			}
		}
		// The one-step "paid" button records the balance as one payment.
		if code, _ := call("PUT", "/v1/billing/invoices/"+id+"/payment", root, map[string]any{"status": "paid", "paid_on": today, "payment_ref": "UTR final"}); code != 204 {
			t.Fatal(code)
		}
		_, out = call("GET", "/v1/billing/invoices/"+id, root, nil)
		if out["status"] != "paid" || num(out, "balance_paise") != 0 || num(out, "received_paise") != 962000 {
			t.Fatal(out)
		}
	})

	t.Run("revenue report", func(t *testing.T) {
		from := time.Now().AddDate(0, -1, 0).Format("2006-01-02")
		to := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
		code, out := call("GET", "/v1/billing/report?from="+from+"&to="+to, root, nil)
		months := out["months"].([]any)
		if code != 200 || len(months) != 1 {
			t.Fatal(code, out)
		}
		m := months[0].(map[string]any)
		if num(m, "invoiced_paise") != 1180000 || num(m, "taxable_paise") != 900000 || num(m, "gst_paise") != 162000 ||
			num(m, "credited_paise") != 118000 || num(m, "received_paise") != 962000 || num(m, "tds_paise") != 100000 {
			t.Fatal("net of the credit note; received and TDS by payment date", m)
		}
		code, body, h := raw("GET", "/v1/billing/report?kind=register&format=csv&from="+from+"&to="+to, root, nil)
		csv := string(body)
		if code != 200 || !strings.HasPrefix(h.Get("Content-Type"), "text/csv") || !strings.Contains(h.Get("Content-Disposition"), "thelivu-register-") ||
			!strings.Contains(csv, "Credit note,TLVC/") || !strings.Contains(csv, "PO/SRM/2026/118") || !strings.Contains(csv, ",10000.00,900.00,900.00,0.00,11800.00,") {
			t.Fatal(code, h, csv)
		}
		if code, out := call("GET", "/v1/billing/report?from="+from+"&to="+to, admB, nil); code != 200 || len(out["months"].([]any)) != 0 {
			t.Fatal("a clinic admin's report holds only their clinic", code, out)
		}
		if code, _ := call("GET", "/v1/billing/report?from=2020-01-01&to=2026-01-01", root, nil); code != 422 {
			t.Fatal("at most two years", code)
		}
	})

	t.Run("payments recorded before 0.4.3 carry over", func(t *testing.T) {
		var n int
		must(t, owner.QueryRow(ctx, `select count(*) from invoice_payments where recorded_by = 'migration'`).Scan(&n))
		if n != 0 {
			t.Fatal("a fresh database has none", n)
		}
		// Take the database back to 0.4.2 (the paid invoice keeps its single payment
		// reference), then upgrade again: the payment becomes a payment row.
		down, _ := os.ReadFile("../../migrations/0016_billing_receipts.down.sql")
		up, _ := os.ReadFile("../../migrations/0016_billing_receipts.up.sql")
		must(t, noErr(owner.Exec(ctx, string(down))))
		must(t, noErr(owner.Exec(ctx, `update invoices set payment_ref = 'NEFT 0042' where id = $1`, id)))
		must(t, noErr(owner.Exec(ctx, string(up))))
		var amount int64
		var ref string
		must(t, owner.QueryRow(ctx, `select amount_paise, ref from invoice_payments where invoice_id = $1 and recorded_by = 'migration'`, id).Scan(&amount, &ref))
		if amount != 1180000 || ref != "NEFT 0042" {
			t.Fatal("the whole amount, with its reference", amount, ref)
		}
		_, out := call("GET", "/v1/billing/invoices/"+id, root, nil)
		if out["status"] != "paid" || num(out, "balance_paise") != 0 {
			t.Fatal(out)
		}
	})

	t.Run("invoice as a PDF: download and email attachment (G-123)", func(t *testing.T) {
		code, b, _ := raw("GET", "/v1/billing/invoices/"+id+"/pdf", admA, nil)
		if code != 200 || !bytes.HasPrefix(b, []byte("%PDF-1.4")) || !bytes.Contains(b, []byte("("+inv["number"].(string)+") Tj")) {
			t.Fatal("the clinic downloads its invoice", code, len(b))
		}
		if code, _, _ := raw("GET", "/v1/billing/invoices/"+id+"/pdf", admB, nil); code != 404 {
			t.Fatal("not another clinic's", code)
		}
		acct["po_number"], acct["billing_email"], acct["next_period_start"] = "PO/SRM/2026/118", "accounts@srm.test", "2030-01-01"
		if code, _ := call("PUT", "/v1/billing/accounts/"+clinicA, root, acct); code != 204 {
			t.Fatal("account", code)
		}
		code, inv2 := call("POST", "/v1/billing/accounts/"+clinicA+"/invoices", root, nil)
		if code != 201 {
			t.Fatal(code, inv2)
		}
		var queued string
		must(t, owner.QueryRow(ctx, `select invoice_id::text from email_outbox where kind = 'invoice' and to_addr = 'accounts@srm.test' order by id desc limit 1`).Scan(&queued))
		if queued != inv2["id"] {
			t.Fatal("the email names its invoice", queued)
		}
		sent := &captureSender{}
		w := &mail.Worker{Pool: pool, Sender: sent, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), InvoicePDF: billing.MailAttachment(pool)}
		if _, err := w.SendDue(ctx, 50); err != nil {
			t.Fatal(err)
		}
		var got *mail.Message
		for i := range sent.msgs {
			if sent.msgs[i].To == "accounts@srm.test" {
				got = &sent.msgs[i]
			}
		}
		if got == nil || len(got.Attachments) != 1 || !bytes.HasPrefix(got.Attachments[0].Data, []byte("%PDF")) ||
			got.Attachments[0].Name != billing.PDFName(inv2["number"].(string)) {
			t.Fatal("the invoice email carries the PDF", got, len(sent.msgs))
		}
	})

	t.Run("accounting export for Zoho Books or Tally (G-127)", func(t *testing.T) {
		from, to := time.Now().AddDate(-1, 0, 0).Format("2006-01-02"), time.Now().AddDate(0, 0, 1).Format("2006-01-02")
		code, b, _ := raw("GET", "/v1/billing/report?kind=register&format=accounting&from="+from+"&to="+to, root, nil)
		text := string(b)
		if code != 200 || !strings.HasPrefix(text, "Document Type,Invoice Number,Invoice Date") || !strings.Contains(text, "Thelivu clinic subscription,998314,1,") || !strings.Contains(text, ",18,") {
			t.Fatal(code, text)
		}
	})
}

type captureSender struct{ msgs []mail.Message }

func (c *captureSender) Send(_ context.Context, m mail.Message) error {
	c.msgs = append(c.msgs, m)
	return nil
}
