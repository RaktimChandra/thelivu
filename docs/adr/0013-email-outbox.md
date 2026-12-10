# ADR-0013 · Emails go through a database outbox

- Status: accepted · 2026-12-10
- Context: Password resets, safety alerts and invoices need email. Sending from inside a request ties the request to a mail server's speed and failures, and an alert raised while the relay is down would be lost.
- Decision:
  - A handler writes the email to `email_outbox` in the same transaction as the change that causes it (the alert, the reset, the invoice). If the change rolls back, no email exists.
  - A worker inside each API instance claims due rows with `for update skip locked`, sends them over SMTP with TLS, and records the result. A failure is retried 8 times, 1 to 60 minutes apart; then an operator looks (SUPPORT.md).
  - The API role may insert into the outbox but cannot read it; the worker uses two narrow `security definer` functions.
  - Emails carry no health details: a patient is named by their Thelivu ID only. A sent reset email's link is wiped; sent rows are deleted after 30 days.
  - Production refuses to start without an SMTP relay unless email is switched off on purpose (`THELIVU_MAIL=off`).
- Consequences: no new service to run; emails survive restarts; several API instances never double-send. Delivery is "at least once": a crash between sending and recording can send one email twice, which is harmless for these messages. SMS is not included: Indian commercial SMS needs DLT registration of the sender and every template (docs/GAP-REGISTER.md).
