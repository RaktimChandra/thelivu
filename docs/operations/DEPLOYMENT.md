# THL-OPS-001 · Deployment and hosting

| | |
|---|---|
| Status | Ready to deploy; production stack verified in CI on every push (`production-stack` job) |
| Applies to | API 2.8.0, migrations 0001–0010, clinic portal, patient app 0.3.2 (release 0.4.0) |

## 1. What runs where

```
 Patient phone (Android app, offline-first)          Clinic browser (portal)
            │  HTTPS                                          │  HTTPS
            ▼                                                 ▼
 ┌─────────────────────── one VM or container host (India region) ───────────────────────┐
 │  web: Caddy  ── automatic Let's Encrypt certificates, HSTS, CSP, compression         │
 │     ├─ portal.<domain>  → static clinic portal                                        │
 │     └─ api.<domain>     → api:8080 (one or more stateless API containers)             │
 │  migrate (one-shot): schema migrations + application-role password                    │
 │  db: PostgreSQL 16 (or a managed PostgreSQL; recommended for real participant data)   │
 │  backup: nightly pg_dump, kept 14 days                                                │
 └───────────────────────────────────────────────────────────────────────────────────────┘
```

Everything is in `infra/production/`: `docker-compose.yml`, `Caddyfile`, `web.Dockerfile`, `.env.example` and `smoke.sh`.

## 2. Choosing a host

Participant data should stay in India (DPDP Rules allow transfers with conditions, but the study team and ethics committee will expect local storage). Any of these work with the same files:

| Option | Monthly cost (indicative) | Notes |
|---|---|---|
| One VM (2 vCPU, 4 GB) in Mumbai/Hyderabad on AWS, Azure, GCP or an Indian provider, PostgreSQL in Docker | ₹1,500–3,500 | Simplest. You run OS updates and keep the backups off the VM. |
| VM for web + API, **managed PostgreSQL** (AWS RDS / Azure Database / Cloud SQL, India region) | ₹5,000–10,000 | Recommended for the study: automatic backups, point-in-time restore, encryption at rest. |
| SRM's own servers | Institutional | Needs a public HTTPS endpoint for the phones, or VPN-only use inside the campus. |

These are **paid services**. Billing must be set up by you or the university; prices change, so check the provider's calculator before committing. A domain name (about ₹800–1,500 a year) is also needed.

## 3. First deployment, step by step

You need: a server running Ubuntu 24.04 (2 vCPU, 4 GB RAM is enough for the pilot), two DNS names, and the email relay's user name and password (Amazon SES: §6c). Then:

1. **Point the names at the server.** At the domain registrar, add two `A` records: `api.<your-domain>` and `portal.<your-domain>`, both to the server's public IP address. Open ports 80 and 443 in the cloud firewall (security group); keep 22 open only to your own IP.
2. **Copy the code to the server:**
   ```bash
   sudo git clone https://github.com/RaktimChandra/thelivu.git /srv/thelivu
   ```
3. **Run the set-up:**
   ```bash
   sudo /srv/thelivu/infra/production/setup.sh
   ```
   It asks for the two addresses, an email for certificate notices, the email relay, and the owner's name, email and first password. Then, by itself, it:
   - installs Docker if it is missing;
   - writes `.env` with fresh secrets, readable by root only;
   - makes the backup encryption key;
   - checks that both addresses reach this server;
   - builds and starts everything and waits until `https://api.<your-domain>/readyz` answers;
   - creates the owner account with the `create-owner` command (the password is read from standard input, never written in a command or a file);
   - installs the 5-minute watch.

   The first run takes about 5–10 minutes. Running it again is safe: it keeps the secrets and the owner, and only rebuilds and restarts.
4. **Straight after, on your own computer:**
   - Copy the secrets from `/srv/thelivu/infra/production/.env` into the team's password manager. `DATA_KEY` in particular must survive with the backups, or everyone's two-step sign-in has to be reset.
   - Move the backup key (`/root/thelivu-backup.key`) off the server, into the password manager and a printed copy.
5. **Sign in** at `https://portal.<your-domain>` as the owner. The portal asks you to turn on two-step sign-in (Google or Microsoft Authenticator) and to change the first password. Then add the clinic under *Clinics* and its first clinic admin under *Staff*.
6. **Build the patient app** with the server's address (§5) and install it on the study phones.

The same steps are tested on every change: CI runs `infra/production/smoke.sh`, which deploys with `setup.sh` in test mode (local names, Caddy's own certificates), checks that the owner it made can sign in, and then checks HTTPS, headers, the rate limit, an encrypted backup that restores, metrics and the scheduler.

To add another owner-side admin later, use the portal (*Staff*). The command is only for the first account, or if every owner account is lost:
```bash
cd /srv/thelivu/infra/production
docker compose run --rm -T migrate create-owner --email you@example.in --name "Your Name"   # then type the password and press Enter
```

## 4. Updating

```bash
git pull
cd infra/production && docker compose up -d --build
```

`migrate` runs first and applies only new migrations (an advisory lock makes concurrent runs safe); the API starts after it succeeds. Each migration has a matching `.down.sql` for emergency rollback.

## 5. The patient app and the server address

The app works fully offline. It talks to a server only when it has a clinic address:

- **Per build:** set `thelivu/api_base` in `apps/patient-app/project.godot` to `https://api.<your-domain>` before exporting the APK. Every phone with that APK uses the server.
- **Per phone:** clinic staff can type the address in *Settings → Clinic connection* at enrolment (HTTPS only in release builds).

The demo APK has no address, so it runs as an offline demo where any ID works. A build with an address sends every ID to the server; an ID containing `DEMO` signs in on the phone only if the build sets `thelivu/allow_demo_ids` (off by default).

## 6. Backups and restore

The `backup` service dumps the database every night, **encrypts it with your age public key before it touches the disk**, keeps `BACKUP_KEEP_DAYS` (14) days in `infra/production/backups/`, and records each run so monitoring notices a missed or unencrypted backup. Setting up the key, copying backups off the server, restoring, and what to do if the key is lost: **`docs/operations/BACKUPS.md`**. Test a restore once a month.

**How long to keep backups and logs.** DPDP Rules 2025 (rule 6) expect logs and data backups to be kept for at least one year to investigate breaches. Keep the off-server copies for a year (for example the first backup of each week), and keep the API's request logs in the provider's log service for a year. A patient erased in the portal stays in older backups until those age out; the erasure itself is in the audit trail, so a restore can be followed by repeating it. Say this in the clinic agreement's data section if counsel asks.

## 6a. Before the first clinic uses it: publish the documents

1. Sign in to the portal as the platform admin and open **Notices & agreements**.
2. For each of *Clinic subscription agreement*, *Data processing agreement*, *Staff terms of use* and the three *Patient privacy notice* languages: choose **New draft from template**, then **Edit**, replace every highlighted `{{BLANK}}` with your real value, **Save draft**, then **Publish**. Publishing refuses while a blank remains.
3. Clinic staff are asked to accept the agreements the next time they use the portal; patients see the notice the next time the app syncs. *Acceptances* shows who accepted what and when.
4. Print the *Study consent form* only after the ethics committee has approved its final text.

## 6b. Retention (once the study decides a period)

The API image has a retention command. It only lists unless `-apply` is given, and refuses periods under 365 days.

```bash
# what would be erased (patients withdrawn more than 3 years ago)
docker compose run --rm migrate retention -days 1095
# erase their identifiers, keep de-identified study data
docker compose run --rm migrate retention -days 1095 -apply
```

To run it every month without the host's cron, set `RETENTION_DAYS=1095` (and `RETENTION_MODE`) in `.env` and restart: `docker compose up -d jobs`. The `jobs` service runs it on the 1st of each month at 03:00 India time and records the result.

## 6c. Email (before the first clinic)

The API sends three kinds of email: password-reset links, safety-alert emails to clinic staff who keep them switched on, and invoice notices. They queue in the database and a background worker in the API sends them, retrying for about four hours (1, 2, 4 … 60 minutes apart).

1. **What:** an SMTP relay that sends from your own domain. **Why:** reset and alert emails must arrive, and not in spam. **How (Amazon SES, Mumbai):** in the SES console verify the domain (it gives DNS records: three DKIM CNAMEs; add an SPF include and a DMARC record at the same time), ask AWS to move the account out of the sandbox (one form, about a day), then create SMTP credentials. **When:** a week before the pilot.
2. Put the values in `.env`: `SMTP_HOST=email-smtp.ap-south-1.amazonaws.com`, `SMTP_PORT=587`, `SMTP_USER`, `SMTP_PASSWORD`, `MAIL_FROM="Thelivu <no-reply@your-domain>"`. Restart: `docker compose up -d api`.
3. **Check:** on the portal's sign-in page use "Forgot your password?" with your own staff email. The link arrives within a minute and works once.

The API refuses to start in production without email settings, so nobody runs a clinic believing alerts are emailed when they are not. To run without email on purpose set `MAIL_MODE=off`: then alerts are only in the portal and staff passwords are reset by an admin.

Emails never contain health details: a patient is named only by their Thelivu ID, and the reader is sent to the portal. A sent reset email's link is wiped from the database.

**If emails stop:** see `docs/operations/SUPPORT.md`, "Emails are not arriving".

## 6d. Billing (when the first clinic pays)

1. In the portal, **Billing → Your business details**: legal name, address, state, GSTIN (if registered), SAC code (your accountant gives it), how to pay. Without a GSTIN, documents are issued as a *bill of supply* with no GST.
2. For each clinic, **Edit**: legal name and address for the invoice, state, the clinic's GSTIN if it has one, billing email, monthly fee, how often you bill, patient limit.
3. **Issue invoice** issues one billing period and emails the clinic's billing address. Record payments as they arrive (UTR, UPI or cheque number).
4. To issue invoices automatically when each period starts, set `BILLING_AUTO=1` in `.env` and run `docker compose up -d jobs`. The `jobs` service issues what is due every day at 02:30 India time (and once when it starts, to catch up after downtime), emails each invoice, and records the run. To see what is due without issuing: `docker compose run --rm api billing`.
5. Hospitals usually need their **purchase-order number** on the invoice (clinic → Edit → PO number), pay in parts, and deduct **TDS** (usually 10%) before paying. Record each payment on the invoice with the amount received and the TDS; the invoice is settled when they add up. To correct an issued invoice, issue a **credit note** from the invoice page. **Revenue report** at the bottom of Billing: month-by-month figures, and an invoice register (CSV) for your accountant and the GST return.

A clinic whose details are incomplete is skipped and named in the log; the others are still invoiced. A clinic whose details are incomplete is skipped and named in the log; the others are still invoiced.

Invoice numbers run without gaps within each Indian financial year (`TLV/2627/00001`). An issued invoice can never be edited or deleted, by anyone, including someone with direct database access: a mistake is **voided** with a reason and a new invoice issued. Show your accountant one invoice before the first real one goes out.

## 6d-2. Monitoring and alerts (before the first clinic)

1. Put a long random `METRICS_TOKEN` in `.env` (`openssl rand -hex 32`) and restart the API. `https://API_DOMAIN/metrics` then gives request counts and timings, database connections, the email queue, open and escalated alerts, database size, and when billing, retention and the backup last succeeded (no personal data).
2. Install the free **ntfy** app on the owner's phone, subscribe to a long random topic, and put `ALERT_WEBHOOK=https://ntfy.sh/<that-topic>` in `.env` (Slack, Teams or Google Chat webhooks work too; `ALERT_EMAIL` if the host can send mail).
3. Add `watch.sh` to the host's cron: `*/5 * * * * /srv/thelivu/infra/production/watch.sh >> /var/log/thelivu-watch.log 2>&1`. It messages when the API is down, the backup is late or unencrypted, a job failed, emails are failing, an alert is past escalation, the disk is 80% full or the certificate is not renewing, and again when all is well. Details: `docs/operations/MONITORING.md`.

## 6e. Cloud cost alerts (the day the account is opened)

**What:** a monthly budget with email alerts. **Why:** a misconfigured resource or an attack can run up a bill in days (GAP G-186). **How (AWS):** Billing and Cost Management → Budgets → Create budget → Cost budget, monthly, amount = the expected hosting cost plus 30% (for the pilot about ₹10,000) → alerts at 80% of actual and 100% of forecast → two email addresses (owner and engineer). Also turn on Cost Anomaly Detection with an email subscription. **When:** before the first server is started.

## 6f. Restore drill (before the pilot, then every 3 months)

`tools/sim/run.sh` ends with a timed drill on the 10,000-patient simulation database: dump, restore into a new database, compare row counts, and confirm row-level security still hides everything from the API role without a clinic. Results: `docs/testing/SIMULATION-REPORT.md`. On the real host, repeat the same steps against a copy of last night's backup (§5), never against the live database, and write the times in the support list (GAP G-039).

## 7. Scaling

- The API is stateless: `docker compose up -d --scale api=3` and Caddy load-balances across them.
- Each API instance keeps up to 20 database connections. A small PostgreSQL handles hundreds of clinics' daily training traffic (each patient uploads a few hundred rows a day in batches).
- The sign-in rate limit is per API instance; with several instances also rate-limit at the load balancer.
- When one VM is not enough: run the API image on a container service (ECS, Cloud Run, Azure Container Apps) behind the provider's load balancer, with managed PostgreSQL. The image and environment variables are the same.

## 8. Monitoring

- `/healthz` (process up) and `/readyz` (database reachable) for uptime checks; a free external monitor is enough to start.
- The API logs one JSON line per request (method, path, status, duration, request ID); no request bodies or tokens are logged. Ship them to the provider's log service.
- Watch for: 5xx responses, `readyz` failures, disk space for backups, and certificate renewal (automatic in Caddy).
- Make sure an alert reaches a person: the breach procedure (docs/security/BREACH-RESPONSE.md) has a 6-hour CERT-In clock.

## 9. Environment reference

| Variable | Used by | Meaning |
|---|---|---|
| `THELIVU_DATABASE_URL` | api | Connection as `thelivu_app` (cannot bypass row-level security) |
| `THELIVU_MIGRATE_URL` | migrate | Connection as the schema owner |
| `THELIVU_APP_DB_PASSWORD` | migrate | Sets the `thelivu_app` password (≥ 16 characters) |
| `THELIVU_TOKEN_SECRET` | api | Token signing key, ≥ 32 bytes |
| `THELIVU_ALLOWED_ORIGINS` | api | Portal origins allowed by CORS |
| `THELIVU_TRUST_PROXY` | api | `1` behind Caddy/load balancer (client address from the last `X-Forwarded-For` hop) |
| `THELIVU_AUTH_PER_MINUTE` | api | Sign-in attempts per address per minute (default 10) |
| `THELIVU_TOKEN_TTL` / `THELIVU_PATIENT_TOKEN_TTL` | api | Default 8 h staff / 720 h patients |
| `THELIVU_REQUIRE_ADMIN_2FA` | api | `1`: clinic and platform admins must sign in with an authenticator code (production default) |
| `THELIVU_DATA_KEY` | api | Key for secrets at rest (two-factor); defaults to the token secret if unset |
| `THELIVU_PORTAL_URL` | api | The portal's `https://` address, used in email links (required in prod) |
| `THELIVU_SMTP_HOST` / `_PORT` / `_USER` / `_PASSWORD` | api | SMTP relay; port 465 uses TLS from the start, any other port must offer STARTTLS |
| `THELIVU_MAIL_FROM` | api | Sender, e.g. `Thelivu <no-reply@thelivu.in>` |
| `THELIVU_MAIL` | api | `smtp` (default when a host is set), `log` (development: prints emails, refused in prod) or `off` |
| `THELIVU_MISSED_DAYS` | api | Raise a "missed days" alert after this many days without training (default 3, `0` = off) |

## 10. What "blockchain" would and would not add

The question came up. The audit trail is append-only for the application (no update or delete permission) and every access is recorded. A blockchain would add tamper-evidence against the database administrator, at the cost of complexity, and it conflicts with the right to erasure under DPDP. If tamper-evidence is ever required, the proportionate step is to hash-chain the audit rows and periodically publish the latest hash (for example in the study's records); no blockchain is needed.
