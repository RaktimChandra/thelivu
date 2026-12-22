#!/usr/bin/env bash
# Deploys the production stack with setup.sh in test mode (throwaway secrets,
# Caddy's internal CA), then checks the first owner account, HTTPS, the API
# through the proxy, security headers, sign-in, rate limit, encrypted backups,
# metrics and the scheduler. Used by CI; safe to run on any machine with Docker.
set -euo pipefail
cd "$(dirname "$0")"
PWFILE=""
trap 'docker compose logs --tail=40 || true; docker compose down -v || true; rm -f .env backups/smoke.key "$PWFILE"' EXIT
# The first deployment exactly as on a real server (setup.sh), in test mode: local
# names, Caddy's own certificates, no email, the backup key kept for the restore check.
PWFILE=$(mktemp)
echo "smoke owner password $(openssl rand -hex 4)" > "$PWFILE"
rm -f .env
THELIVU_VERSION=local SETUP_TEST=1 OWNER_EMAIL=owner@example.invalid OWNER_NAME="Smoke Owner" OWNER_PASSWORD_FILE="$PWFILE" ./setup.sh
R="--resolve api.localhost:443:127.0.0.1 --resolve portal.localhost:443:127.0.0.1"
# setup.sh is safe to run again: keeps .env, the owner and the key.
SETUP_TEST=1 ./setup.sh | grep "An owner account already exists" >/dev/null || { echo "setup.sh did not recognise its own owner on a second run"; exit 1; }
# The owner setup.sh made signs in through the proxy (two-step set-up follows in the portal).
body=$(jq -n --arg e owner@example.invalid --arg p "$(cat "$PWFILE")" '{email: $e, password: $p}')
curl -fsk $R https://api.localhost/v1/auth/staff/login -H 'Content-Type: application/json' -d "$body" | grep '"access_token"' >/dev/null \
  || { echo "the owner made by setup.sh cannot sign in"; exit 1; }
curl -fsk $R https://api.localhost/healthz | grep '"ok"' >/dev/null
curl -fsk $R https://api.localhost/readyz >/dev/null
curl -fskI $R https://portal.localhost/ | tee /tmp/h.txt | grep -i "content-security-policy" >/dev/null
grep -qi "strict-transport-security" /tmp/h.txt
# RFC 9116 security contact on both domains.
curl -fsk $R https://portal.localhost/.well-known/security.txt | grep '^Contact: mailto:security@example.invalid' >/dev/null
curl -fsk $R https://api.localhost/.well-known/security.txt | grep '^Expires: 2099-12-31' >/dev/null
# Unknown staff -> 401 through the proxy (database and RLS functions reachable).
code=$(curl -sk $R -o /dev/null -w '%{http_code}' https://api.localhost/v1/auth/staff/login \
  -H 'Content-Type: application/json' -d '{"email":"nobody@example.in","password":"not-a-real-password"}')
[ "$code" = 401 ] || { echo "staff login: expected 401, got $code"; exit 1; }
# Sign-in rate limit is active behind the proxy.
for _ in $(seq 12); do curl -sk $R -o /dev/null https://api.localhost/v1/auth/staff/login -H 'Content-Type: application/json' -d '{"email":"x@example.in","password":"y"}'; done
code=$(curl -sk $R -o /dev/null -w '%{http_code}' https://api.localhost/v1/auth/staff/login -H 'Content-Type: application/json' -d '{"email":"x@example.in","password":"y"}')
[ "$code" = 429 ] || { echo "rate limit: expected 429, got $code"; exit 1; }
# A backup was written, encrypted, and opens with the key into a valid database dump.
for _ in $(seq 30); do ls backups/thelivu-*.dump.age >/dev/null 2>&1 && break; sleep 2; done
f=$(ls backups/thelivu-*.dump.age | head -1)
head -c 21 "$f" | grep "age-encryption.org/v1" >/dev/null || { echo "backup is not encrypted"; exit 1; }
listing=$(docker compose run --rm --no-deps -T --entrypoint sh backup -c "age -d -i /backups/smoke.key /backups/$(basename "$f") | pg_restore --list" 2>&1)
echo "$listing" | grep "TABLE public patients" >/dev/null \
  || { echo "backup does not decrypt to a database dump:"; echo "$listing" | head -20; exit 1; }
# Monitoring answers only with the token, and sees the backup; the scheduler is running.
token=$(grep '^METRICS_TOKEN=' .env | cut -d= -f2)
code=$(curl -sk $R -o /dev/null -w '%{http_code}' https://api.localhost/metrics)
[ "$code" = 404 ] || { echo "metrics without token: expected 404, got $code"; exit 1; }
curl -fsk $R -H "Authorization: Bearer $token" https://api.localhost/metrics | grep '^thelivu_db_up 1' >/dev/null || { echo "metrics: database not up"; exit 1; }
curl -fsk $R -H "Authorization: Bearer $token" https://api.localhost/metrics | grep -E 'job="backup"} [1-9]' >/dev/null || { echo "metrics: backup not recorded"; exit 1; }
docker compose ps jobs --format '{{.State}}' | grep running >/dev/null || { echo "jobs service not running"; exit 1; }
echo "PRODUCTION SMOKE PASS: HTTPS, API via proxy, headers, auth path, rate limit, encrypted backup that restores, metrics, scheduler"
