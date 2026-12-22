# THL-OPS-003 · Support playbook

| | |
|---|---|
| For | Whoever answers clinics' questions (first line) and the engineer behind them (second line) |
| Status | Release 0.4.0 · 10 December 2026 |

## 1. How clinics reach support

- **One email address** (for example support@your-domain) that two people read, and **one phone number** for urgent problems during clinic hours. Print both on the clinic agreement and the patient guide.
- **Hours:** Monday to Saturday, 9:00–18:00 IST to start. Write the hours and the response times below into the clinic agreement; do not promise more than the team can keep.
- **Patients** go to their clinic first, never to Thelivu directly: the clinic knows the patient, and the patient's health is the clinic's responsibility.
- Keep a **support list** (a shared spreadsheet is enough at first): date, clinic, who, problem, severity, what was done, closed on.

## 2. Severity and response

| Level | Examples | First reply | Fix or workaround |
|---|---|---|---|
| **S1 · Safety or data** | Alerts not reaching anyone; a clinic sees another clinic's patient; suspected data leak; the server is down during clinic hours | 30 minutes, phone | Same day. Data incidents follow `docs/security/BREACH-RESPONSE.md` (CERT-In: 6 hours) |
| **S2 · Clinic blocked** | Nobody at a clinic can sign in; the app will not upload for many patients | 2 working hours | Next working day |
| **S3 · One person blocked** | Forgotten password or PIN, lost phone, one patient cannot sign in | Same working day | Same working day |
| **S4 · Question or request** | How do I…, a report they would like, a new feature | 2 working days | Logged for the release plan |

## 3. Common questions, with the answer

| Problem | Answer |
|---|---|
| Staff member forgot their password | Sign-in page → **Forgot your password?** The link arrives within a minute and works for 30 minutes. If it does not arrive: check the spam folder, then the engineer checks the outbox (§4). There is no way yet for an admin to set someone else's password; that is a known gap (GAP-REGISTER G-019). |
| Staff member lost their authenticator phone | Clinic admin (or owner): **Staff → Reset two-factor** for that person; they set it up again at next sign-in. |
| The owner lost their authenticator phone | Another owner account: **Staff → Reset two-factor**. If there is no other owner account, the engineer on the server runs `docker compose run --rm -T migrate reset-2fa --email owner@example.in --why "phone lost"` (recorded in the audit trail as the server operator, with the reason; the owner's sessions end and they set two-factor up again at next sign-in). Keep a second owner account so this is never needed. |
| Patient forgot the PIN | Clinic: patient page → **Account**, type a new PIN, **Reset PIN**. The new PIN also unlocks a locked account. |
| Patient's phone lost or shared | Clinic: patient page → **Sign out all devices**, then a new PIN. Unsent answers on the lost phone are lost; everything already uploaded is safe. |
| Patient says the app does not save | The app saves on the phone and uploads when online. Ask them to open the app once on Wi-Fi or mobile data. Check the patient's **Activity** timeline for today's sessions. |
| "I can't enrol a patient" with "Patient limit reached" | The clinic is at its plan's limit. Withdraw patients who have finished, or the owner raises the limit on **Billing → Edit**. |
| Clinic asks for a patient's data | Patient page → **Download all data** (JSON). That answers a patient's access request. |
| Patient wants their data deleted | Withdraw the patient, then a clinic admin uses **Erase** on the patient page. Explain that de-identified study data may be kept if the consent allowed it. |
| Invoice question | Owner: **Billing**. An invoice nothing was paid against can be voided with a reason and a new one issued. Once money came in, correct it with a **credit note** on the invoice page. Invoices are never edited. |
| Hospital paid less because of TDS | Record the payment with the amount received **and** the TDS deducted; both count. Ask for the TDS certificate (Form 16A) each quarter for the income-tax return. |
| Hospital says it never got the invoice or reminder | Owner: **Email delivery**: is the billing email blocked or failing? Fix the address under Billing → Edit, unblock it, **Send again**. |
| New staff member's invitation expired | Clinic admin: **Staff → Resend invite** (valid 3 days). |
| Staff member cannot sign in and "Forgot password" email does not come | Owner: **Email delivery**: their address may be blocked after a bounce. Correct or unblock it, then the clinic admin uses **Send password link**. |
| Patient's app says "Please update Thelivu" | The server's minimum version was raised. Help them update from the Play Store (or install the new APK). Their training is kept on the phone and sent after the update. |
| A patient's training shows on the wrong day | The phone's clock was wrong when it played, then corrected later. From app 0.3.4 the server corrects a wrong clock at upload; the shift is stored with each row (`clock_skew_s`). |
| Clinic wants fewer or more "stopped playing" alerts | Clinic admin: **Safety alerts** → "Alert us when a patient has not trained for…". |

## 4. Runbook for the engineer (second line)

Commands assume the production host (`cd /srv/thelivu/infra/production`) and `psql` as the database owner: `docker compose exec db psql -U postgres thelivu`.

**Emails are not arriving**
```sql
-- what is waiting, failing or given up (8 attempts)
select id, kind, to_addr, attempts, last_error, created_at from email_outbox
 where sent_at is null order by id desc limit 20;
```
- `last_error` says why (wrong password, relay refused, address rejected). Fix the setting in `.env`, `docker compose up -d api`.
- To retry rows that gave up: `update email_outbox set attempts = 0, next_attempt_at = now() where sent_at is null and attempts >= 8;`
- If the relay is fine but email lands in spam: check SPF, DKIM and DMARC records for the sending domain.

**Alerts: is anyone following up?** Owner: **Overview → Needs attention** lists alerts not followed up. Engineer:
```sql
select c.name, count(*), min(a.created_at) from alerts a join clinics c on c.id = a.clinic_id
 where a.acknowledged_at is null group by 1 order by 3;
```

**A clinic says the portal is slow:** check `docker compose logs api --since 1h | grep '"status":5'` for errors, `/readyz`, and the database's CPU in the provider console. The patient list loads 2,000 patients at once and searches on the server beyond that.

**Missed-days alerts look wrong:** they are raised hourly for active patients enrolled at least `MISSED_DAYS` days ago who have not trained for that many days (India time), one open alert per patient. Set `MISSED_DAYS=0` to stop them.

**After any S1 or S2:** write five lines in the support list: what happened, when it started and ended, who was affected, the cause, and what stops it happening again.

## 5. Weekly support review (30 minutes, owner and engineer)

1. Open S1–S3 items: anything older than its target?
2. The five most common questions: can the product or the guides remove one of them?
3. **Overview:** clinics with low engagement or alerts waiting, and who calls them.
4. Requests: what goes into the next release.
