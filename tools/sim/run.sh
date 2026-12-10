#!/usr/bin/env bash
# Simulation: 10 hospitals, 10,000 patients, 50 rounds x 50 checks, then a timed
# backup-and-restore drill on the resulting database. Synthetic data only.
#   tools/sim/run.sh [rounds] [patients-per-round]
# Needs: PostgreSQL superuser URL in SIM_PG (default below), Go, pg_dump/pg_restore.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
PG="${SIM_PG:-postgres://postgres@127.0.0.1:55432}"
DB=thelivu_sim; PORT=18200; OUT="${SIM_OUT:-/tmp/thelivu-sim}"; mkdir -p "$OUT"
ROUNDS="${1:-50}"; PER="${2:-600}"
export THELIVU_TOKEN_SECRET="sim-secret-0123456789abcdef0123456789abcdef"
psql "$PG/postgres" -qtAc "drop database if exists $DB with (force)" -c "create database $DB" >/dev/null
( cd "$ROOT/services/api" && go build -o /tmp/thelivu-api-sim ./cmd/api && go build -o /tmp/thelivu-simbin ./cmd/sim )
THELIVU_MIGRATE_URL="$PG/$DB" /tmp/thelivu-api-sim migrate >/dev/null
psql "$PG/$DB" -qc "alter role thelivu_app password 'thelivu-app-sim'"
export THELIVU_SIM_DB="$PG/$DB" THELIVU_SIM_APP_DB="postgres://thelivu_app:thelivu-app-sim@127.0.0.1:${PG##*:}/$DB"
echo "== seed"; time /tmp/thelivu-simbin seed | tee "$OUT/seed.txt"
THELIVU_DATABASE_URL="$THELIVU_SIM_APP_DB" THELIVU_ADDR="127.0.0.1:$PORT" THELIVU_ENV=staging \
THELIVU_ALLOWED_ORIGINS="https://portal.sim.test" THELIVU_AUTH_PER_MINUTE=0 THELIVU_MAIL=log \
THELIVU_PORTAL_URL="https://portal.sim.test" THELIVU_MISSED_DAYS=3 \
  /tmp/thelivu-api-sim >"$OUT/api.log" 2>&1 &
APIPID=$!
trap 'kill $APIPID 2>/dev/null || true' EXIT
for _ in $(seq 40); do curl -fs "http://127.0.0.1:$PORT/readyz" >/dev/null && break; sleep 0.25; done
echo "== run $ROUNDS rounds"
/tmp/thelivu-simbin run -api "http://127.0.0.1:$PORT" -rounds "$ROUNDS" -patients "$PER" -out "$OUT" -apibin /tmp/thelivu-api-sim -apipid $APIPID | tee "$OUT/rounds.txt"
kill $APIPID; trap - EXIT

echo "== restore drill"
psql "$PG/$DB" -qtAc "select 'patients ' || count(*) from patients union all select 'trials ' || count(*) from trials union all select 'patient_days ' || count(*) from patient_days union all select 'audit ' || count(*) from audit_log union all select 'invoices ' || count(*) from invoices" > "$OUT/counts-before.txt"
t0=$(date +%s); pg_dump -Fc -Z6 "$PG/$DB" -f "$OUT/backup.dump"; t1=$(date +%s)
psql "$PG/postgres" -qtAc "drop database if exists thelivu_restore with (force)" -c "create database thelivu_restore" >/dev/null
pg_restore -d "$PG/thelivu_restore" -j 2 "$OUT/backup.dump"; t2=$(date +%s)
psql "$PG/thelivu_restore" -qtAc "select 'patients ' || count(*) from patients union all select 'trials ' || count(*) from trials union all select 'patient_days ' || count(*) from patient_days union all select 'audit ' || count(*) from audit_log union all select 'invoices ' || count(*) from invoices" > "$OUT/counts-after.txt"
# Row-level security still holds in the copy: as the API role with no clinic set, nothing is visible.
RLS=$(psql "postgres://thelivu_app:thelivu-app-sim@127.0.0.1:${PG##*:}/thelivu_restore" -qtAc "select count(*) from patients")
SIZE=$(du -h "$OUT/backup.dump" | cut -f1); DBSIZE=$(psql "$PG/$DB" -qtAc "select pg_size_pretty(pg_database_size('$DB'))")
{ echo "database: $DBSIZE; backup file: $SIZE"; echo "backup: $((t1-t0)) s; restore: $((t2-t1)) s"
  echo "counts equal: $(cmp -s "$OUT/counts-before.txt" "$OUT/counts-after.txt" && echo yes || echo NO)"
  echo "API role sees $RLS patients in the restored copy without a clinic (must be 0)"; } | tee "$OUT/restore.txt"
