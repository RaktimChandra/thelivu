# THL-OPS-001 · Deployment and hosting

| | |
|---|---|
| Status | Ready to deploy; production stack verified in CI on every push (`production-stack` job) |
| Applies to | API 2.4.0, migrations 0001–0005, clinic portal, patient app 0.3.1 |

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

On the server (Ubuntu 24.04 with Docker installed):

1. Point two DNS names at the server: `api.<your-domain>` and `portal.<your-domain>`.
2. Copy the repository (or just `infra/`, `services/api/` and `apps/clinic-portal/`) to the server.
3. `cd infra/production && cp .env.example .env`
4. Fill in `.env`: the two domains, `ACME_EMAIL`, and four secrets, each made with `openssl rand -hex 32`. Keep a copy of the secrets in a password manager; `DATA_KEY` in particular must survive with the backups, or everyone's two-factor has to be reset.
5. `docker compose up -d --build`
6. Check: `curl https://api.<your-domain>/readyz` returns `{"status":"ok"}`, and the portal opens at `https://portal.<your-domain>`.
7. Create the first platform admin (the only manual SQL step):
   ```bash
   docker compose exec db psql -U postgres -d thelivu -c \
     "insert into staff (email, name, role, password_hash) values ('you@srmist.edu.in', 'Your Name', 'platform_admin', crypt('A long first password', gen_salt('bf', 12)));"
   ```
   Then sign in to the portal. Admins must turn on two-factor sign-in first (the portal opens *My account* and shows a QR code for Google or Microsoft Authenticator). Change that first password, add the clinic under *Clinics*, and add its first clinic admin under *Staff*.
8. Build the patient app with the clinic address (§5) and install it on the study phones.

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

The demo APK has no address, so it runs as an offline demo where any ID containing `DEMO` works.

## 6. Backups and restore

The `backup` service writes `infra/production/backups/thelivu-<time>.dump` daily and keeps 14 days. **Copy these off the server** (for example to university storage) at least weekly; a backup on the same disk does not survive losing the VM.

Restore into a fresh database:

```bash
docker compose exec -T db pg_restore -U postgres -d thelivu --clean --if-exists < backups/thelivu-YYYYMMDDTHHMMSSZ.dump
```

Test a restore once a month.

## 7. Scaling

- The API is stateless: `docker compose up -d --scale api=3` and Caddy load-balances across them.
- Each API instance keeps up to 20 database connections. A small PostgreSQL handles hundreds of clinics' daily training traffic (each patient uploads a few hundred rows a day in batches).
- The sign-in rate limit is per API instance; with several instances also rate-limit at the load balancer.
- When one VM is not enough: run the API image on a container service (ECS, Cloud Run, Azure Container Apps) behind the provider's load balancer, with managed PostgreSQL. The image and environment variables are the same.

## 8. Monitoring

- `/healthz` (process up) and `/readyz` (database reachable) for uptime checks; a free external monitor is enough to start.
- The API logs one JSON line per request (method, path, status, duration, request ID); no request bodies or tokens are logged. Ship them to the provider's log service.
- Watch for: 5xx responses, `readyz` failures, disk space for backups, and certificate renewal (automatic in Caddy).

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

## 10. What "blockchain" would and would not add

The question came up. The audit trail is append-only for the application (no update or delete permission) and every access is recorded. A blockchain would add tamper-evidence against the database administrator, at the cost of complexity, and it conflicts with the right to erasure under DPDP. If tamper-evidence is ever required, the proportionate step is to hash-chain the audit rows and periodically publish the latest hash (for example in the study's records); no blockchain is needed.
