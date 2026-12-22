#!/usr/bin/env bash
# Thelivu · first deployment on a new server, in one command.
#
# On a fresh Ubuntu 24.04 server (AWS Mumbai or any provider), after the two DNS
# names point at it:
#
#   git clone https://github.com/RaktimChandra/thelivu.git /srv/thelivu
#   sudo /srv/thelivu/infra/production/setup.sh
#
# It asks for the domains, the operator's email, the email relay and the owner's
# account, then: installs Docker if missing, writes .env with fresh secrets
# (chmod 600), makes the backup key, checks DNS, builds and starts everything,
# waits until the API is ready over HTTPS, creates the first owner account, and
# installs the 5-minute watch. Running it again is safe: it keeps an existing
# .env and owner, and only rebuilds and restarts.
#
# Any answer can be given as an environment variable instead of typed:
#   API_DOMAIN PORTAL_DOMAIN ACME_EMAIL OWNER_EMAIL OWNER_NAME OWNER_PASSWORD_FILE
#   SMTP_HOST SMTP_PORT SMTP_USER SMTP_PASSWORD MAIL_FROM MAIL_MODE ALERT_WEBHOOK
#   TLS_MODE SECURITY_CONTACT SECURITY_TXT_EXPIRES BACKUP_KEY_FILE THELIVU_VERSION
# SETUP_TEST=1 (CI): local test domains, Caddy's own certificates, no DNS check,
# no cron, no Docker install. See docs/operations/DEPLOYMENT.md §3.
set -euo pipefail
cd "$(dirname "$0")"
umask 077   # .env, the backup key and any temporary file: readable by root only
HERE=$(pwd)
TEST=${SETUP_TEST:-0}
say() { printf '\n== %s\n' "$*"; }
die() { printf '\nSTOPPED: %s\n' "$*" >&2; exit 1; }
ask() { # ask VAR "question" [default] [secret]: keeps a value already in the environment
  local var=$1 q=$2 def=${3:-} secret=${4:-} val=${!1:-}
  if [ -z "$val" ]; then
    [ -t 0 ] || die "$var is not set and there is no terminal to ask on"
    if [ -n "$secret" ]; then read -rsp "$q: " val; echo; else read -rp "$q${def:+ [$def]}: " val; fi
    val=${val:-$def}
  fi
  printf -v "$var" '%s' "$val"
}
setenv() { # setenv KEY VALUE: replace or add KEY=VALUE in .env
  local k=$1 v=$2
  if grep -q "^$k=" .env; then
    # rewritten in place (not moved over), so .env keeps its owner-only permissions
    awk -v k="$k" -v v="$v" 'BEGIN { FS = OFS = "=" } $1 == k { print k "=" v; next } { print }' .env > .env.tmp
    cat .env.tmp > .env && rm -f .env.tmp
  else
    echo "$k=$v" >> .env
  fi
}
getenv() { grep "^$1=" .env | head -1 | cut -d= -f2- || true; }

# ---------------------------------------------------------------- 1. the machine
if [ "$TEST" != 1 ]; then
  [ "$(id -u)" = 0 ] || die "run with sudo (it installs Docker and a cron job)"
  grep -qi ubuntu /etc/os-release || echo "note: written for Ubuntu 24.04; carrying on"
  if ! command -v docker >/dev/null || ! docker compose version >/dev/null 2>&1; then
    say "Installing Docker"
    apt-get update -qq && apt-get install -y -qq docker.io docker-compose-v2 openssl curl >/dev/null
    systemctl enable --now docker
  fi
fi
docker compose version >/dev/null 2>&1 || die "Docker Compose is not available"
command -v openssl >/dev/null || die "openssl is needed to make the secrets"

# ---------------------------------------------------------------- 2. settings
if [ "$TEST" = 1 ]; then
  : "${API_DOMAIN:=api.localhost}" "${PORTAL_DOMAIN:=portal.localhost}" "${ACME_EMAIL:=ci@example.invalid}"
  : "${TLS_MODE:=internal}" "${MAIL_MODE:=off}" "${BACKUP_KEY_FILE:=$HERE/backups/smoke.key}"
  : "${SECURITY_CONTACT:=mailto:security@example.invalid}" "${SECURITY_TXT_EXPIRES:=2099-12-31T23:59:59Z}"
fi
if [ -f .env ]; then
  say "Keeping the existing .env (delete it only if you mean to start again: it holds the secrets)"
else
  say "Settings"
  ask API_DOMAIN "Address of the API (for example api.thelivu.in)"
  ask PORTAL_DOMAIN "Address of the clinic portal (for example portal.thelivu.in)"
  ask ACME_EMAIL "Email for certificate notices (Let's Encrypt)"
  base=${PORTAL_DOMAIN#*.}
  if [ "${MAIL_MODE:-}" != off ]; then
    ask SMTP_HOST "Email relay host (Amazon SES Mumbai: email-smtp.ap-south-1.amazonaws.com)"
    ask SMTP_PORT "Email relay port" 587
    ask SMTP_USER "Email relay user name"
    ask SMTP_PASSWORD "Email relay password" "" secret
    ask MAIL_FROM "Sender of the emails" "Thelivu <no-reply@$base>"
  fi
  cp .env.example .env
  chmod 600 .env
  setenv API_DOMAIN "$API_DOMAIN"
  setenv PORTAL_DOMAIN "$PORTAL_DOMAIN"
  setenv ACME_EMAIL "$ACME_EMAIL"
  setenv TLS_MODE "${TLS_MODE:-}"
  for k in DB_OWNER_PASSWORD DB_APP_PASSWORD TOKEN_SECRET DATA_KEY METRICS_TOKEN MAIL_EVENTS_TOKEN; do
    setenv "$k" "$(openssl rand -hex 32)"
  done
  for k in SMTP_HOST SMTP_PORT SMTP_USER SMTP_PASSWORD MAIL_FROM MAIL_MODE ALERT_WEBHOOK; do
    [ -n "${!k:-}" ] && setenv "$k" "${!k}"
  done
  setenv SECURITY_CONTACT "${SECURITY_CONTACT:-mailto:security@$base}"
  setenv SECURITY_TXT_EXPIRES "${SECURITY_TXT_EXPIRES:-$(date -u -d '+1 year' +%Y-%m-%dT23:59:59Z)}"
  setenv THELIVU_VERSION "${THELIVU_VERSION:-$(git -C "$HERE" describe --tags --always 2>/dev/null || echo local)}"
  echo "Wrote $HERE/.env (only root can read it). Copy its secrets into the team's password manager now."
fi
API_DOMAIN=$(getenv API_DOMAIN); PORTAL_DOMAIN=$(getenv PORTAL_DOMAIN)

# ---------------------------------------------------------------- 3. backup key
if [ -z "$(getenv BACKUP_AGE_RECIPIENT)" ]; then
  say "Making the backup encryption key"
  key=${BACKUP_KEY_FILE:-/root/thelivu-backup.key}
  mkdir -p "$(dirname "$key")" backups
  docker compose build backup >/dev/null
  # -T: no pseudo-terminal, which would add carriage returns that age cannot read
  docker compose run --rm --no-deps -T --entrypoint age-keygen backup > "$key" 2>/dev/null
  chmod 600 "$key"
  grep -q '^AGE-SECRET-KEY-' "$key" || die "could not make the backup key"
  setenv BACKUP_AGE_RECIPIENT "$(grep -o 'age1[0-9a-z]*' "$key")"
  echo "Backup key: $key. Move it OFF this server (password manager and a printed copy):"
  echo "without it no backup can be opened; with it on the server, a stolen server opens them."
fi

# ---------------------------------------------------------------- 4. DNS
if [ "$TEST" != 1 ]; then
  say "Checking that both addresses point here"
  for d in "$API_DOMAIN" "$PORTAL_DOMAIN"; do
    getent ahosts "$d" >/dev/null || die "$d does not resolve yet. Add an A record for it pointing at this server, wait a few minutes, and run this again."
  done
fi

# ---------------------------------------------------------------- 5. start
say "Building and starting (the first time takes a few minutes)"
docker compose up -d --build
R=(); K=()
if [ "$TEST" = 1 ]; then R=(--resolve "$API_DOMAIN:443:127.0.0.1" --resolve "$PORTAL_DOMAIN:443:127.0.0.1"); K=(-k); fi
ready=0
for _ in $(seq 120); do
  if curl -fsS "${K[@]}" "${R[@]}" --max-time 5 "https://$API_DOMAIN/readyz" >/dev/null 2>&1; then ready=1; break; fi
  sleep 3
done
[ "$ready" = 1 ] || die "https://$API_DOMAIN/readyz did not answer within 6 minutes. See: docker compose logs --tail=50 web api"
echo "The API is ready at https://$API_DOMAIN and the portal at https://$PORTAL_DOMAIN"

# ---------------------------------------------------------------- 6. the owner
owners=$(docker compose exec -T db psql -U postgres -d thelivu -tAc "select count(*) from staff where role = 'platform_admin'")
if [ "${owners//[[:space:]]/}" = 0 ]; then
  say "The first owner account (the service owner, who adds clinics)"
  ask OWNER_EMAIL "Owner's email (their sign-in)"
  ask OWNER_NAME "Owner's name"
  pw="" pw2=""
  if [ -n "${OWNER_PASSWORD_FILE:-}" ]; then
    pw=$(head -1 "$OWNER_PASSWORD_FILE")
  else
    ask pw "First password (12+ characters; changed at first sign-in)" "" secret
    ask pw2 "The same password again" "" secret
    [ "$pw" = "$pw2" ] || die "the two passwords differ; run this again"
  fi
  printf '%s\n' "$pw" | docker compose run --rm --no-deps -T migrate create-owner --email "$OWNER_EMAIL" --name "$OWNER_NAME" \
    || die "the owner account was not made (see the message above); run this again"
  unset pw pw2
else
  echo "An owner account already exists; not adding another."
fi

# ---------------------------------------------------------------- 7. watch
if [ "$TEST" != 1 ]; then
  echo "*/5 * * * * root $HERE/watch.sh >> /var/log/thelivu-watch.log 2>&1" > /etc/cron.d/thelivu-watch
  chmod 644 /etc/cron.d/thelivu-watch
  [ -n "$(getenv ALERT_WEBHOOK)$(getenv ALERT_EMAIL)" ] || echo "note: set ALERT_WEBHOOK in .env so the 5-minute watch can tell someone when the service is down"
fi

say "Done"
cat <<DONE
Portal:  https://$PORTAL_DOMAIN   (sign in as the owner; you will be asked to turn on two-step sign-in)
API:     https://$API_DOMAIN      (the patient app's server address; build the study APK with it, DEPLOYMENT.md §5)
Secrets: $HERE/.env               (copy to the password manager; DATA_KEY must survive with the backups)
Next:    the email relay's sender check (DEPLOYMENT.md §6c), publish the documents (§6a), a restore drill (§6f).
DONE
