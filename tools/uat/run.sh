#!/usr/bin/env bash
# System and user-acceptance test: the built portal in a real browser (Chromium,
# Playwright) against the real API and database, plus the patient's side over the
# API as the app calls it. Screenshots go to $UAT_OUT (default /tmp/thelivu-uat).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
PG="${UAT_PG:-${E2E_PG:-postgres://postgres@127.0.0.1:55432}}"
DB=thelivu_uat; API_PORT=18100; WEB_PORT=4174
export UAT_OUT="${UAT_OUT:-/tmp/thelivu-uat}"; mkdir -p "$UAT_OUT"
psql "$PG/postgres" -qtAc "drop database if exists $DB with (force)" -c "create database $DB" >/dev/null
( cd "$ROOT/services/api" && go build -o /tmp/thelivu-api-uat ./cmd/api )
THELIVU_MIGRATE_URL="$PG/$DB" /tmp/thelivu-api-uat migrate >/dev/null
psql "$PG/$DB" -q -f "$ROOT/infra/dev-seed.sql" >/dev/null
THELIVU_DATABASE_URL="postgres://thelivu_app:thelivu-app-dev@127.0.0.1:${PG##*:}/$DB" \
THELIVU_TOKEN_SECRET="uat-secret-0123456789abcdef0123456789abcdef" THELIVU_ADDR="127.0.0.1:$API_PORT" \
THELIVU_ALLOWED_ORIGINS="http://localhost:$WEB_PORT" THELIVU_AUTH_PER_MINUTE=0 \
  /tmp/thelivu-api-uat >/tmp/thelivu-uat-api.log 2>&1 &
APIPID=$!
( cd "$ROOT/apps/clinic-portal" && VITE_API_BASE="http://127.0.0.1:$API_PORT" VITE_NO_DEMO=1 npx vite build --outDir /tmp/thelivu-uat-portal --emptyOutDir >/dev/null )
( cd /tmp/thelivu-uat-portal && python3 -m http.server $WEB_PORT --bind 127.0.0.1 >/dev/null 2>&1 ) &
WEBPID=$!
trap 'kill $APIPID $WEBPID 2>/dev/null || true' EXIT
for _ in $(seq 40); do curl -fs "http://127.0.0.1:$API_PORT/readyz" >/dev/null && break; sleep 0.25; done
UAT_API="http://127.0.0.1:$API_PORT" UAT_WEB="http://localhost:$WEB_PORT" UAT_DB="$PG/$DB" python3 -P "$ROOT/tools/uat/uat.py"  # -P: no imports from the script folder; keeps the user site where pip may put Playwright
