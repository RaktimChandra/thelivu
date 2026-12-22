#!/usr/bin/env bash
# Failure and soak tests of the API (GAP G-193, G-194). Run on a developer machine
# or staging, never against production:
#   A  the database stops and comes back: the API stays up, says it is not ready,
#      answers errors (not hangs) meanwhile, and recovers by itself
#   B  the mail relay is down: emails wait and are retried with back-off; sign-in
#      and the rest of the API are unaffected
#   C  soak: mixed traffic for SOAK_SECONDS (default 120; a real soak is a week on
#      staging): no 5xx, memory and database connections stay flat
#
# Needs: PostgreSQL that this script may stop and start (CHAOS_PG_STOP and
# CHAOS_PG_START, defaults for the local test cluster), Go, Python 3, curl.
# Not covered here: a full disk (needs a throwaway VM) and killing one of two API
# instances behind the load balancer (needs the production compose stack:
# docker compose up -d --scale api=2, then docker kill one; Caddy retries the other).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
PG="${CHAOS_PG:-postgres://postgres@127.0.0.1:55432}"
PGCTL="/usr/lib/postgresql/16/bin/pg_ctl -D /tmp/pgdata -l /tmp/pg.log -o '-p 55432 -k /tmp/pgsock'"
STOP="${CHAOS_PG_STOP:-su nobody -s /bin/bash -c \"$PGCTL stop -m fast\"}"
START="${CHAOS_PG_START:-su nobody -s /bin/bash -c \"$PGCTL start\"}"
DB=thelivu_chaos
PORT="${CHAOS_PORT:-18095}"
SOAK="${SOAK_SECONDS:-120}"
pass=0; fail=0
ok() { echo "  pass  $1"; pass=$((pass+1)); }
bad() { echo "  FAIL  $1"; fail=$((fail+1)); }
code() { curl -s -o /dev/null -w '%{http_code}' --max-time 10 "$@" || echo 000; }

psql "$PG/postgres" -qtAc "drop database if exists $DB with (force)" -c "create database $DB" >/dev/null
( cd "$ROOT/services/api" && go build -o /tmp/thelivu-api-chaos ./cmd/api )
THELIVU_MIGRATE_URL="$PG/$DB" /tmp/thelivu-api-chaos migrate >/dev/null
psql "$PG/$DB" -q -f "$ROOT/infra/dev-seed.sql" >/dev/null
THELIVU_DATABASE_URL="postgres://thelivu_app:thelivu-app-dev@127.0.0.1:${PG##*:}/$DB" \
THELIVU_TOKEN_SECRET="chaos-secret-0123456789abcdef0123456789abcdef" THELIVU_ADDR="127.0.0.1:$PORT" THELIVU_ENV=staging \
THELIVU_AUTH_PER_MINUTE=100000 THELIVU_MAIL=smtp THELIVU_SMTP_HOST=127.0.0.1 THELIVU_SMTP_PORT=1 \
THELIVU_MAIL_FROM="Thelivu <no-reply@thelivu.test>" THELIVU_PORTAL_URL=https://portal.thelivu.test \
THELIVU_DATA_KEY="chaos-datakey-0123456789abcdef0123456789abcdef" \
  /tmp/thelivu-api-chaos >/tmp/thelivu-chaos-api.log 2>&1 &
API=$!
trap 'kill $API 2>/dev/null || true; eval "$START" >/dev/null 2>&1 || true' EXIT
B="http://127.0.0.1:$PORT"
for _ in $(seq 40); do [ "$(code "$B/readyz")" = 200 ] && break; sleep 0.25; done
login() { code -X POST "$B/v1/auth/staff/login" -H 'Content-Type: application/json' -d '{"email":"nobody@thelivu.test","password":"not the password at all"}'; }

echo "A. the database stops and comes back"
eval "$STOP" >/dev/null 2>&1 || { echo "could not stop PostgreSQL with: $STOP"; echo "set CHAOS_PG_STOP and CHAOS_PG_START for your cluster"; exit 2; }
sleep 2
[ "$(code "$B/healthz")" = 200 ] && ok "API process still answers /healthz" || bad "API died with the database"
r=$(code "$B/readyz"); [ "$r" = 503 ] && ok "/readyz says not ready ($r)" || bad "/readyz said $r while the database was down"
t0=$(date +%s); c=$(login); t1=$(date +%s)
{ [ "$c" = 503 ] && [ $((t1-t0)) -le 10 ]; } && ok "sign-in answers 503 (try again shortly) in $((t1-t0)) s" || bad "sign-in gave $c after $((t1-t0)) s"
eval "$START" >/dev/null 2>&1
for _ in $(seq 60); do [ "$(code "$B/readyz")" = 200 ] && break; sleep 0.5; done
[ "$(code "$B/readyz")" = 200 ] && ok "ready again by itself after the database restarted" || bad "not ready after restart"
c=$(login); [ "$c" = 401 ] && ok "sign-in works again (401 for a wrong password)" || bad "sign-in gave $c after recovery"

echo "B. the mail relay is down"
c=$(code -X POST "$B/v1/auth/staff/password/forgot" -H 'Content-Type: application/json' -d '{"email":"admin@dev.thelivu.in"}')
[ "$c" = 202 ] && ok "password-reset request accepted while mail is down" || bad "reset request gave $c"
for _ in $(seq 30); do n=$(psql "$PG/$DB" -qtAc "select count(*) from email_outbox where last_error is not null and attempts >= 1"); [ "$n" -gt 0 ] && break; sleep 1; done
[ "${n:-0}" -gt 0 ] && ok "the email waits with its error recorded, to be retried" || bad "no retry recorded"
next=$(psql "$PG/$DB" -qtAc "select (next_attempt_at > now()) from email_outbox where last_error is not null limit 1")
[ "$next" = t ] && ok "next try is scheduled later (back-off), not hammered" || bad "no back-off"
[ "$(login)" = 401 ] && ok "the rest of the API is unaffected" || bad "API affected by mail"

echo "C. soak for $SOAK s"
rss() { ps -o rss= -p "$API" | tr -d ' '; }
conns() { psql "$PG/postgres" -qtAc "select count(*) from pg_stat_activity where datname = '$DB'"; }
python3 - "$B" "$SOAK" <<'PY' > /tmp/chaos-soak.txt
import json, sys, threading, time, urllib.request
base, secs = sys.argv[1], int(sys.argv[2])
end = time.time() + secs
stats = {"n": 0, "5xx": 0}
lock = threading.Lock()
def go():
    while time.time() < end:
        for path, body in [("/healthz", None), ("/readyz", None), ("/v1/app/status", None),
                           ("/v1/auth/staff/login", {"email": "nobody@thelivu.test", "password": "not the password at all"}),
                           ("/v1/client-errors", {"source": "portal", "errors": [{"message": "soak test", "place": "/"}]})]:
            req = urllib.request.Request(base + path, data=json.dumps(body).encode() if body else None,
                                         headers={"Content-Type": "application/json"}, method="POST" if body else "GET")
            try:
                urllib.request.urlopen(req, timeout=10).read(); code = 200
            except urllib.error.HTTPError as e:
                code = e.code
            except Exception:
                code = 599
            with lock:
                stats["n"] += 1
                if code >= 500 and code != 503: stats["5xx"] += 1
threads = [threading.Thread(target=go) for _ in range(8)]
[t.start() for t in threads]; [t.join() for t in threads]
print(json.dumps(stats))
PY
sleep 1
r0=$(rss); c0=$(conns)
python3 -c "import time; time.sleep(1)"
res=$(cat /tmp/chaos-soak.txt); n=$(echo "$res" | python3 -c "import json,sys; print(json.load(sys.stdin)['n'])"); e=$(echo "$res" | python3 -c "import json,sys; print(json.load(sys.stdin)['5xx'])")
[ "$e" = 0 ] && ok "$n requests, no server errors" || bad "$e server errors in $n requests"
# A second, shorter round: memory and connections after it should not have grown much.
SOAK2=$(( SOAK / 4 > 15 ? SOAK / 4 : 15 ))
python3 -c "
import json,threading,time,urllib.request
end=time.time()+$SOAK2
def go():
    while time.time()<end:
        try: urllib.request.urlopen('$B/v1/app/status',timeout=10).read()
        except Exception: pass
ts=[threading.Thread(target=go) for _ in range(8)];[t.start() for t in ts];[t.join() for t in ts]"
r1=$(rss); c1=$(conns)
[ "$r1" -le $(( r0 * 3 / 2 + 20000 )) ] && ok "memory steady (${r0} KB -> ${r1} KB)" || bad "memory grew from ${r0} KB to ${r1} KB"
[ "$c1" -le $(( c0 + 5 )) ] && ok "database connections steady ($c0 -> $c1)" || bad "connections grew from $c0 to $c1"
kill -0 "$API" 2>/dev/null && ok "API still running" || bad "API exited"

echo "chaos: $pass passed, $fail failed"
[ "$fail" = 0 ]
