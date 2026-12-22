#!/usr/bin/env bash
# Thelivu watch: run from the host's cron every 5 minutes (GAP G-047). It checks
# that the service is up and healthy and tells a person when it is not, through a
# webhook (ntfy.sh, Slack, Google Chat, Microsoft Teams...) and/or email.
#
#   */5 * * * * /srv/thelivu/infra/production/watch.sh >> /var/log/thelivu-watch.log 2>&1
#
# Settings come from .env next to this script: API_DOMAIN, METRICS_TOKEN, and
# ALERT_WEBHOOK (a URL that accepts a POST with a text body) and/or ALERT_EMAIL
# (needs a working `mail` command on the host). It reports each problem once an
# hour at most, and says when it is fixed.
set -uo pipefail
cd "$(dirname "$0")" || exit 1
set -a; . ./.env; set +a
STATE=${WATCH_STATE:-/var/tmp/thelivu-watch}
mkdir -p "$STATE"
problems=()

# 1. Is the API up? (through Caddy, as clinics reach it)
if ! curl -fsS --max-time 10 "https://${API_DOMAIN}/readyz" >/dev/null; then
  problems+=("API not ready: https://${API_DOMAIN}/readyz does not answer 200 (database down, or the API or web container stopped)")
fi

# 2. Monitoring numbers.
if [ -n "${METRICS_TOKEN:-}" ]; then
  m=$(curl -fsS --max-time 10 -H "Authorization: Bearer ${METRICS_TOKEN}" "https://${API_DOMAIN}/metrics" || true)
  val() { echo "$m" | awk -v k="$1" '$1 == k { print $2; exit }'; }
  if [ -z "$m" ]; then
    problems+=("metrics not readable (check METRICS_TOKEN)")
  else
    now=$(date +%s)
    backup=$(val 'thelivu_job_last_success_timestamp_seconds{job="backup"}')
    if [ -z "$backup" ] || [ $((now - ${backup%.*})) -gt $((26 * 3600)) ]; then
      problems+=("no successful encrypted backup in the last 26 hours")
    fi
    failed_jobs=$(val thelivu_jobs_failed_24h); [ "${failed_jobs:-0}" -gt 0 ] && problems+=("$failed_jobs scheduled job run(s) failed in 24 hours (billing, retention or backup): docker compose logs jobs backup")
    mail_failed=$(val 'thelivu_outbox_emails{state="failed_7d"}'); [ "${mail_failed:-0}" -gt 0 ] && problems+=("$mail_failed email(s) not delivered: portal > Email delivery")
    mail_wait=$(val 'thelivu_outbox_emails{state="waiting"}'); [ "${mail_wait:-0}" -gt 50 ] && problems+=("$mail_wait emails waiting to be sent: is the mail relay working?")
    esc=$(val thelivu_alerts_open_escalated); [ "${esc:-0}" -gt 0 ] && problems+=("$esc safety alert(s) open past the escalation time: portal > Overview")
    sec=$(val thelivu_security_events_24h); [ "${sec:-0}" -gt 0 ] && problems+=("$sec burst(s) of failed sign-ins from one address in 24 hours (someone trying PINs or passwords?): portal > App errors > Sign-in attempts")
    cerr=$(val thelivu_client_errors_24h); [ "${cerr:-0}" -gt 100 ] && problems+=("$cerr app or browser errors reported in 24 hours: portal > App errors")
    db=$(val thelivu_db_up); [ "${db:-0}" != 1 ] && problems+=("API cannot read the database")
    s5=$(val 'thelivu_http_requests_total{class="5xx"}'); last5=$(cat "$STATE/5xx" 2>/dev/null || echo 0); echo "${s5:-0}" > "$STATE/5xx"
    [ "${s5:-0}" -gt $((last5 + 20)) ] && problems+=("$(( s5 - last5 )) server errors (5xx) in 5 minutes: docker compose logs api")
  fi
fi

# 3. Disk space for the database and backups.
use=$(df -P . | awk 'NR == 2 { gsub("%", "", $5); print $5 }')
[ "${use:-0}" -ge 80 ] && problems+=("disk ${use}% full (database and backups need room)")

# 4. Certificate expiry (Caddy renews automatically; this catches a renewal that keeps failing).
end=$(echo | openssl s_client -servername "${API_DOMAIN}" -connect "${API_DOMAIN}:443" 2>/dev/null | openssl x509 -noout -enddate 2>/dev/null | cut -d= -f2)
if [ -n "$end" ] && [ $(( $(date -d "$end" +%s) - $(date +%s) )) -lt $((10 * 86400)) ]; then
  problems+=("TLS certificate for ${API_DOMAIN} expires on $end and has not been renewed")
fi

notify() {
  local text="$1"
  [ -n "${ALERT_WEBHOOK:-}" ] && curl -fsS --max-time 10 -H "Content-Type: text/plain; charset=utf-8" -d "$text" "$ALERT_WEBHOOK" >/dev/null
  [ -n "${ALERT_EMAIL:-}" ] && command -v mail >/dev/null && echo "$text" | mail -s "Thelivu: $(echo "$text" | head -1 | cut -c1-80)" "$ALERT_EMAIL"
  echo "$(date -Is) $text"
}

if [ ${#problems[@]} -eq 0 ]; then
  if [ -f "$STATE/down" ]; then rm -f "$STATE/down"; notify "Thelivu ($API_DOMAIN): all checks pass again."; fi
  exit 0
fi
text="Thelivu ($API_DOMAIN) needs attention:"
for p in "${problems[@]}"; do text+=$'\n- '"$p"; done
last=$(stat -c %Y "$STATE/down" 2>/dev/null || echo 0)
if [ "$(cat "$STATE/down" 2>/dev/null)" != "$text" ] || [ $(( $(date +%s) - last )) -ge 3600 ]; then
  printf '%s' "$text" > "$STATE/down"
  notify "$text"
fi
exit 1
