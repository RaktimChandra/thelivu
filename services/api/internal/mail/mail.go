// Package mail sends the emails queued in the database outbox (migration 0009,
// ADR-0013). Handlers never talk to a mail server: they add a row to email_outbox
// in their own transaction, and Worker sends it, retrying with back-off.
package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Message is one plain-text email, with files attached if any.
type Message struct {
	To, Subject, Body string
	Attachments       []Attachment
}

// Attachment is a file sent with an email (an invoice PDF).
type Attachment struct {
	Name, Type string
	Data       []byte
}

// Sender delivers one message or returns why it could not.
type Sender interface {
	Send(ctx context.Context, m Message) error
}

// SMTP sends through a mail relay (Amazon SES, Zoho, Google Workspace, ...).
// Port 465 uses TLS from the first byte; any other port must offer STARTTLS,
// because the password and the email must never cross the network in clear text.
type SMTP struct {
	Host, User, Pass, From string
	Port                   int
}

func (s SMTP) Send(ctx context.Context, m Message) error {
	raw, err := Compose(s.From, m, time.Now())
	if err != nil {
		return err
	}
	addr := net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	dialer := &net.Dialer{Timeout: 20 * time.Second}
	var conn net.Conn
	if s.Port == 465 {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: s.Host, MinVersion: tls.VersionTLS12})
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return err
	}
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	} else {
		_ = conn.SetDeadline(time.Now().Add(60 * time.Second))
	}
	c, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if s.Port != 465 {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("mail server does not offer STARTTLS; refusing to send in clear text")
		}
		if err := c.StartTLS(&tls.Config{ServerName: s.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	if s.User != "" {
		if err := c.Auth(smtp.PlainAuth("", s.User, s.Pass, s.Host)); err != nil {
			return err
		}
	}
	from, _ := mail.ParseAddress(s.From)
	if err := c.Mail(from.Address); err != nil {
		return err
	}
	if err := c.Rcpt(m.To); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(raw); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// Compose builds the RFC 5322 message: UTF-8 subject and quoted-printable body, so
// Tamil and Hindi names survive any relay. It refuses header injection.
func Compose(from string, m Message, now time.Time) ([]byte, error) {
	f, err := mail.ParseAddress(from)
	if err != nil {
		return nil, fmt.Errorf("from address: %w", err)
	}
	to, err := mail.ParseAddress(m.To)
	if err != nil || to.Address != m.To {
		return nil, fmt.Errorf("recipient %q is not a plain address", m.To)
	}
	if strings.ContainsAny(m.Subject, "\r\n") {
		return nil, errors.New("subject contains a line break")
	}
	id := make([]byte, 12)
	_, _ = rand.Read(id)
	domain := f.Address[strings.LastIndexByte(f.Address, '@')+1:]
	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\n", f.String())
	fmt.Fprintf(&b, "To: %s\r\n", to.Address)
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", m.Subject))
	fmt.Fprintf(&b, "Date: %s\r\n", now.UTC().Format(time.RFC1123Z))
	fmt.Fprintf(&b, "Message-ID: <%s@%s>\r\n", hex.EncodeToString(id), domain)
	b.WriteString("MIME-Version: 1.0\r\n")
	boundary := ""
	if len(m.Attachments) > 0 {
		bb := make([]byte, 16)
		_, _ = rand.Read(bb)
		boundary = "thelivu-" + hex.EncodeToString(bb)
		fmt.Fprintf(&b, "Content-Type: multipart/mixed; boundary=\"%s\"\r\n\r\n--%s\r\n", boundary, boundary)
	}
	b.WriteString("Content-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
	qp := quotedprintable.NewWriter(&b)
	if _, err := qp.Write([]byte(strings.ReplaceAll(m.Body, "\n", "\r\n"))); err != nil {
		return nil, err
	}
	if err := qp.Close(); err != nil {
		return nil, err
	}
	for _, a := range m.Attachments {
		if strings.ContainsAny(a.Name+a.Type, "\r\n\"") {
			return nil, errors.New("attachment name or type contains a line break or quote")
		}
		fmt.Fprintf(&b, "\r\n--%s\r\nContent-Type: %s; name=\"%s\"\r\nContent-Disposition: attachment; filename=\"%s\"\r\nContent-Transfer-Encoding: base64\r\n\r\n",
			boundary, a.Type, a.Name, a.Name)
		enc := base64.StdEncoding.EncodeToString(a.Data)
		for len(enc) > 76 {
			b.WriteString(enc[:76] + "\r\n")
			enc = enc[76:]
		}
		b.WriteString(enc + "\r\n")
	}
	if boundary != "" {
		fmt.Fprintf(&b, "--%s--\r\n", boundary)
	}
	return b.Bytes(), nil
}

// Log is for development: it prints the whole email, links included, so a
// developer can follow a reset link without a mail server. Never used in prod.
type Log struct{ L *slog.Logger }

func (l Log) Send(_ context.Context, m Message) error {
	l.L.Info("email (dev, not sent)", "to", m.To, "subject", m.Subject, "body", m.Body)
	return nil
}

// Off drops emails on purpose (THELIVU_MAIL=off). It logs only the subject, never
// the body, because the body may hold a password-reset link.
type Off struct{ L *slog.Logger }

func (o Off) Send(_ context.Context, m Message) error {
	o.L.Warn("email not sent: THELIVU_MAIL=off", "subject", m.Subject)
	return nil
}

// Worker drains the outbox and runs the hourly missed-days check.
type Worker struct {
	Pool interface {
		Begin(context.Context) (pgx.Tx, error)
	}
	Sender     Sender
	Log        *slog.Logger
	Every      time.Duration // how often to look for queued emails
	MissedDays int           // raise a missed_days alert after this many days without play (0 = off)
	// EscalateHours: an alert open this long goes to the clinic's administrators,
	// twice as long to the owner (0 = off).
	EscalateHours int
	PortalURL     string
	// InvoicePDF draws an invoice for attaching to its email (GAP G-123); nil sends
	// invoice emails without the file.
	InvoicePDF func(ctx context.Context, invoiceID string) (Attachment, error)
}

func (w *Worker) Run(ctx context.Context) {
	tick := time.NewTicker(w.Every)
	defer tick.Stop()
	var lastHourly time.Time
	for {
		if time.Since(lastHourly) >= time.Hour {
			lastHourly = time.Now()
			w.hourly(ctx)
		}
		for {
			n, err := w.SendDue(ctx, 20)
			if err != nil {
				w.Log.Error("outbox", "err", err)
				break
			}
			if n < 20 {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// SendDue sends up to limit due emails and returns how many it claimed.
func (w *Worker) SendDue(ctx context.Context, limit int) (int, error) {
	type job struct {
		id                int64
		to, subject, body string
		invoice           *string
	}
	var jobs []job
	if err := w.tx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id, to_addr, subject, body, invoice_id::text from outbox_claim($1)`, limit)
		if err != nil {
			return err
		}
		jobs, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (job, error) {
			var j job
			return j, r.Scan(&j.id, &j.to, &j.subject, &j.body, &j.invoice)
		})
		return err
	}); err != nil {
		return 0, err
	}
	for _, j := range jobs {
		m := Message{To: j.to, Subject: j.subject, Body: j.body}
		var err error
		if j.invoice != nil && w.InvoicePDF != nil {
			var a Attachment
			if a, err = w.InvoicePDF(ctx, *j.invoice); err == nil {
				m.Attachments = []Attachment{a}
			} else {
				err = fmt.Errorf("drawing the invoice PDF: %w", err)
			}
		}
		if err == nil {
			sctx, cancel := context.WithTimeout(ctx, 60*time.Second)
			err = w.Sender.Send(sctx, m)
			cancel()
		}
		var msg *string
		if err != nil {
			s := err.Error()
			msg = &s
			w.Log.Warn("email send failed; will retry", "outbox_id", j.id, "err", err)
		}
		if err := w.tx(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `select outbox_result($1, $2)`, j.id, msg)
			return err
		}); err != nil {
			return len(jobs), err
		}
	}
	return len(jobs), nil
}

func (w *Worker) hourly(ctx context.Context) {
	if err := w.tx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `select outbox_prune()`)
		return err
	}); err != nil {
		w.Log.Error("outbox prune", "err", err)
	}
	// Runs even when the server default is 0 (off): a clinic may have set its own.
	{
		n, err := RaiseMissedDays(ctx, w.Pool, w.MissedDays, w.PortalURL)
		if err != nil {
			w.Log.Error("missed-days alerts", "err", err)
		} else if n > 0 {
			w.Log.Info("missed-days alerts raised", "count", n)
		}
	}
	// Morning digest of routine alerts for those who chose it (GAP G-064).
	{
		n, err := SendDigests(ctx, w.Pool, w.PortalURL)
		if err != nil {
			w.Log.Error("alert digests", "err", err)
		} else if n > 0 {
			w.Log.Info("alert digests queued", "count", n)
		}
	}
	// Off for every clinic until it sets a rule (GAP G-062).
	{
		n, err := RaisePerformanceDrops(ctx, w.Pool, w.PortalURL)
		if err != nil {
			w.Log.Error("performance-drop alerts", "err", err)
		} else if n > 0 {
			w.Log.Info("performance-drop alerts raised", "count", n)
		}
	}
	if w.EscalateHours > 0 {
		n, err := EscalateAlerts(ctx, w.Pool, w.EscalateHours, w.PortalURL)
		if err != nil {
			w.Log.Error("alert escalation", "err", err)
		} else if n > 0 {
			w.Log.Info("alerts escalated", "count", n)
		}
	}
}

// EscalateAlerts moves alerts nobody has followed up one step up (clinic admins,
// then the owner) and queues the emails, in one transaction.
func EscalateAlerts(ctx context.Context, pool interface {
	Begin(context.Context) (pgx.Tx, error)
}, hours int, portal string) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `select set_config('app.role', 'system', true)`); err != nil {
		return 0, err
	}
	rows, err := tx.Query(ctx, `select level, clinic_id::text, clinic_name, kind, patient_label, hours_open from escalate_alerts($1)`, hours)
	if err != nil {
		return 0, err
	}
	type hit struct {
		level                     int
		clinic, name, kind, label string
		open                      int
	}
	hits, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (hit, error) {
		var h hit
		var lvl int16
		err := r.Scan(&lvl, &h.clinic, &h.name, &h.kind, &h.label, &h.open)
		h.level = int(lvl)
		return h, err
	})
	if err != nil {
		return 0, err
	}
	for _, h := range hits {
		subject, body := EscalationEmail(h.level, h.name, h.kind, h.label, h.open, portal)
		if _, err := tx.Exec(ctx, `select outbox_escalation($1, $2, $3, $4)`, h.clinic, h.level, subject, body); err != nil {
			return 0, err
		}
	}
	return len(hits), tx.Commit(ctx)
}

// RaiseMissedDays raises missed_days alerts and queues one email per alert to the
// clinic's opted-in staff, in one transaction.
func RaiseMissedDays(ctx context.Context, pool interface {
	Begin(context.Context) (pgx.Tx, error)
}, days int, portal string) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `select set_config('app.role', 'system', true)`); err != nil {
		return 0, err
	}
	rows, err := tx.Query(ctx, `select clinic_id::text, thelivu_id, coalesce(to_char(last_day, 'YYYY-MM-DD'), ''), days from raise_missed_day_alerts($1)`, days)
	if err != nil {
		return 0, err
	}
	type hit struct {
		clinic, tid, last string
		days              int
	}
	hits, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (hit, error) {
		var h hit
		return h, r.Scan(&h.clinic, &h.tid, &h.last, &h.days)
	})
	if err != nil {
		return 0, err
	}
	for _, h := range hits {
		subject, body := MissedDaysEmail(h.tid, h.last, h.days, portal)
		// Routine: not to those who chose the morning digest (migration 0028).
		if _, err := tx.Exec(ctx, `select outbox_alert_routine($1, $2, $3, $4)`, h.clinic, h.tid, subject, body); err != nil {
			return 0, err
		}
	}
	return len(hits), tx.Commit(ctx)
}

// SendDigests queues each morning digest that is due (from 08:00 IST, once a day).
// A person with nothing new that day gets no email.
func SendDigests(ctx context.Context, pool interface {
	Begin(context.Context) (pgx.Tx, error)
}, portal string) (int, error) {
	return SendDigestsAt(ctx, pool, portal, time.Now())
}

// SendDigestsAt is SendDigests as if it were now (tests).
func SendDigestsAt(ctx context.Context, pool interface {
	Begin(context.Context) (pgx.Tx, error)
}, portal string, now time.Time) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `select set_config('app.role', 'system', true)`); err != nil {
		return 0, err
	}
	rows, err := tx.Query(ctx, `select to_addr, clinic_id::text, items from alert_digests_due($1)`, now)
	if err != nil {
		return 0, err
	}
	type due struct {
		to, clinic string
		items      []string
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (due, error) {
		var d due
		return d, r.Scan(&d.to, &d.clinic, &d.items)
	})
	if err != nil {
		return 0, err
	}
	n := 0
	for _, d := range list {
		if len(d.items) == 0 {
			continue
		}
		subject, body := DigestEmail(d.items, portal)
		if _, err := tx.Exec(ctx, `insert into email_outbox (clinic_id, to_addr, subject, body, kind) values ($1, $2, $3, $4, 'alert')`, d.clinic, d.to, subject, body); err != nil {
			return 0, err
		}
		n++
	}
	return n, tx.Commit(ctx)
}

// RaisePerformanceDrops raises performance_drop alerts under each clinic's rule
// and queues one email per alert to the clinic's opted-in staff, in one transaction.
func RaisePerformanceDrops(ctx context.Context, pool interface {
	Begin(context.Context) (pgx.Tx, error)
}, portal string) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `select set_config('app.role', 'system', true)`); err != nil {
		return 0, err
	}
	rows, err := tx.Query(ctx, `select clinic_id::text, thelivu_id from raise_performance_drop_alerts()`)
	if err != nil {
		return 0, err
	}
	type hit struct{ clinic, tid string }
	hits, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (hit, error) {
		var h hit
		return h, r.Scan(&h.clinic, &h.tid)
	})
	if err != nil {
		return 0, err
	}
	for _, h := range hits {
		subject, body := PerformanceDropEmail(h.tid, portal)
		if _, err := tx.Exec(ctx, `select outbox_alert_routine($1, $2, $3, $4)`, h.clinic, h.tid, subject, body); err != nil {
			return 0, err
		}
	}
	return len(hits), tx.Commit(ctx)
}

func (w *Worker) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := w.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `select set_config('app.role', 'system', true)`); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
