# Load test

Synthetic data only. Checks that the clinic's and the owner's screens stay fast
with a large, long-running deployment, and how many phone uploads one API
instance takes.

```bash
PG=postgres://postgres@127.0.0.1:5432
psql $PG/postgres -c "create database thelivu_load"
(cd services/api && go build -o /tmp/thelivu-api ./cmd/api)
THELIVU_MIGRATE_URL=$PG/thelivu_load /tmp/thelivu-api migrate
psql $PG/thelivu_load -f infra/dev-seed.sql
# 50 clinics x 40 patients, 60 days x 60 trials each = 7.2 million trials (about 4 minutes, 3.4 GB)
psql $PG/thelivu_load -v clinics=50 -v per=40 -v days=60 -v tpd=60 -f tools/load/seed.sql
export LOAD_SECRET=$(openssl rand -hex 32)
THELIVU_DATABASE_URL=postgres://thelivu_app:thelivu-app-dev@127.0.0.1:5432/thelivu_load \
THELIVU_TOKEN_SECRET=$LOAD_SECRET THELIVU_ADDR=127.0.0.1:18095 THELIVU_AUTH_PER_MINUTE=0 /tmp/thelivu-api &
LOAD_API=http://127.0.0.1:18095 LOAD_PG=$PG/thelivu_load python3 tools/load/load.py
```

## Result, 10 Dec 2026 (one API instance and PostgreSQL 16 on one development machine)

2,000 patients in 51 clinics, 7.2 million trials, 600,000 events.

| Path | p50 | p95 | Throughput |
|---|---|---|---|
| Owner roster, every clinic's patients | 511 ms | 601 ms | 7.6/s |
| Clinic roster, 40 patients | 55 ms | 91 ms | 172/s |
| Patient progress, 30 days | 228 ms | 311 ms | 42/s |
| Patient outcomes | 20 ms | 31 ms | 472/s |
| Patient activity timeline, 30 days | 26 ms | 42 ms | 367/s |
| Clinic alerts | 9 ms | 16 ms | 972/s |
| Phone uploads, 50-trial batches, 20 at once | 141 ms | 242 ms | 132 batches/s (6,600 trials/s) |

Before migration 0008 the owner roster did not answer within 60 s and one clinic's
roster took 0.9 s, because it aggregated every trial ever made; it now reads a daily
roll-up kept up to date as trials arrive.

What this means: a patient makes a few uploads a day, so one instance has headroom
for tens of thousands of patients; the owner's all-clinics roster grows with the
number of patients (about 2.5 s at 10,000), and should get server-side paging
before it passes that.
