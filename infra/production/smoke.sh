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
ENV
trap 'docker compose logs --tail=40 || true; docker compose down -v || true; rm -f .env' EXIT
docker compose up -d --build
R="--resolve api.localhost:443:127.0.0.1 --resolve portal.localhost:443:127.0.0.1"
for _ in $(seq 90); do curl -fsk $R https://api.localhost/readyz >/dev/null 2>&1 && break; sleep 2; done
curl -fsk $R https://api.localhost/healthz | grep -q '"ok"'
curl -fsk $R https://api.localhost/readyz >/dev/null
curl -fskI $R https://portal.localhost/ | tee /tmp/h.txt | grep -qi "content-security-policy"
grep -qi "strict-transport-security" /tmp/h.txt
# Unknown staff -> 401 through the proxy (database and RLS functions reachable).
code=$(curl -sk $R -o /dev/null -w '%{http_code}' https://api.localhost/v1/auth/staff/login \
  -H 'Content-Type: application/json' -d '{"email":"nobody@example.in","password":"not-a-real-password"}')
[ "$code" = 401 ] || { echo "staff login: expected 401, got $code"; exit 1; }
# Sign-in rate limit is active behind the proxy.
for _ in $(seq 12); do curl -sk $R -o /dev/null https://api.localhost/v1/auth/staff/login -H 'Content-Type: application/json' -d '{"email":"x@example.in","password":"y"}'; done
code=$(curl -sk $R -o /dev/null -w '%{http_code}' https://api.localhost/v1/auth/staff/login -H 'Content-Type: application/json' -d '{"email":"x@example.in","password":"y"}')
[ "$code" = 429 ] || { echo "rate limit: expected 429, got $code"; exit 1; }
# A backup was written.
sleep 5; ls backups/thelivu-*.dump >/dev/null
echo "PRODUCTION SMOKE PASS: HTTPS, API via proxy, headers, auth path, rate limit, backup"
