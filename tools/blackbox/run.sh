#!/usr/bin/env bash
# Black-box security and authorisation test of the API over HTTP only.
#   1. fresh database, embedded migrations, dev seed (one clinic, a clinician, the owner)
#   2. start the API with production-like settings (rate limit on, CORS limited)
#   3. tools/blackbox/blackbox.py: every route x every role, cross-clinic access,
#      token tampering, injection, malformed and oversized input, headers, CORS,
#      rate limiting
# Needs: PostgreSQL superuser URL in BB_PG (default below), Go, Python 3.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
PG="${BB_PG:-${E2E_PG:-postgres://postgres@127.0.0.1:55432}}"
DB=thelivu_blackbox
PORT="${BB_PORT:-18090}"
psql "$PG/postgres" -qtAc "drop database if exists $DB with (force)" -c "create database $DB" >/dev/null
( cd "$ROOT/services/api" && go build -o /tmp/thelivu-api-bb ./cmd/api )
THELIVU_MIGRATE_URL="$PG/$DB" /tmp/thelivu-api-bb migrate >/dev/null
psql "$PG/$DB" -q -f "$ROOT/infra/dev-seed.sql" >/dev/null
export BB_SECRET="blackbox-secret-0123456789abcdef0123456789abcdef"
THELIVU_DATABASE_URL="postgres://thelivu_app:thelivu-app-dev@127.0.0.1:${PG##*:}/$DB" \
THELIVU_TOKEN_SECRET="$BB_SECRET" THELIVU_ADDR="127.0.0.1:$PORT" THELIVU_ENV=staging \
THELIVU_ALLOWED_ORIGINS="https://portal.example.in" THELIVU_AUTH_PER_MINUTE=10 \
THELIVU_DATA_KEY="blackbox-datakey-0123456789abcdef0123456789abcdef" \
  /tmp/thelivu-api-bb >/tmp/thelivu-blackbox-api.log 2>&1 &
APIPID=$!
trap 'kill $APIPID 2>/dev/null || true' EXIT
for _ in $(seq 40); do curl -fs "http://127.0.0.1:$PORT/readyz" >/dev/null && break; sleep 0.25; done
BB_API="http://127.0.0.1:$PORT" python3 -I "$ROOT/tools/blackbox/blackbox.py"
