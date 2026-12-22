#!/usr/bin/env bash
# Boots the production stack with throwaway secrets and Caddy's internal CA, then
# checks HTTPS, the API through the proxy, security headers and a staff sign-in
# path end to end. Used by CI; safe to run on any machine with Docker.
set -euo pipefail
cd "$(dirname "$0")"
cat > .env <<ENV
API_DOMAIN=api.localhost
PORTAL_DOMAIN=portal.localhost
TLS_MODE=internal
ACME_EMAIL=ci@example.invalid
DB_OWNER_PASSWORD=$(openssl rand -hex 24)
DB_APP_PASSWORD=$(openssl rand -hex 24)
TOKEN_SECRET=$(openssl rand -hex 32)
DATA_KEY=$(openssl rand -hex 32)
MAIL_MODE=off
METRICS_TOKEN=$(openssl rand -hex 32)
SECURITY_CONTACT=mailto:security@example.invalid
SECURITY_TXT_EXPIRES=2099-12-31T23:59:59Z
ENV
trap 'docker compose logs --tail=40 || true; docker compose down -v || true; rm -f .env backups/smoke.key' EXIT
# A throwaway backup key, made with the backup image's own age.
docker compose build backup
mkdir -p backups
# -T: no pseudo-terminal, which would add carriage returns that age cannot read
docker compose run --rm --no-deps -T --entrypoint age-keygen backup > backups/smoke.key 2>/dev/null
grep -q '^AGE-SECRET-KEY-' backups/smoke.key || { echo "could not make a backup key"; cat -A backups/smoke.key | sed 's/AGE-SECRET-KEY-.*/AGE-SECRET-KEY-(hidden)/'; exit 1; }
echo "BACKUP_AGE_RECIPIENT=$(grep -o 'age1[0-9a-z]*' backups/smoke.key)" >> .env
docker compose up -d --build
R="--resolve api.localhost:443:127.0.0.1 --resolve portal.localhost:443:127.0.0.1"
for _ in $(seq 90); do curl -fsk $R https://api.localhost/readyz >/dev/null 2>&1 && break; sleep 2; done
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
