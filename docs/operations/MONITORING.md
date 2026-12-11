# THL-OPS-005 · Monitoring and alerts

**What:** two layers. `GET /metrics` on the API gives numbers (no personal data); `infra/production/watch.sh`, run by the host's cron every 5 minutes, reads them and messages a person when something needs attention, and again when it is fixed (GAP G-046, G-047).

## What is watched, and what to do

| Message | Likely cause | First step |
|---|---|---|
| API not ready | database stopped, API or web container down | `docker compose ps`, then `docker compose logs --tail=100 api db web` |
| No successful encrypted backup in 26 hours | backup container stopped, disk full, `BACKUP_AGE_RECIPIENT` missing | `docker compose logs backup`; `BACKUPS.md` |
| Scheduled job failed | a clinic's billing details incomplete, database down | `docker compose logs jobs` (it names the clinic) |
| Emails not delivered | relay credentials changed, address bounced | portal → Email delivery; `SUPPORT.md` "Emails are not arriving" |
| Many emails waiting | relay down or rate-limited | check the SMTP provider's status page |
| Safety alert open past escalation | nobody at the clinic followed it up | portal → Overview; call the clinic's administrator |
| Server errors (5xx) | a bug or the database overloaded | `docker compose logs api`, search for `"level":"ERROR"` |
| Disk 80% full | backups or database growth | move old backups off the server; grow the disk |
| Certificate not renewing | DNS changed, port 80 blocked | `docker compose logs web` |

## The numbers (`/metrics`)

Requests by status class and their duration (no paths, so no patient IDs); database connections in use and idle; emails waiting and failed; open and escalated alerts; database size; when billing, retention and the backup last succeeded; failed job runs in 24 hours; the API version and the lowest app version served. The endpoint answers only with `Authorization: Bearer <METRICS_TOKEN>`; without a token configured it does not exist. A Prometheus or Grafana Cloud agent can read it as is when the service grows (GAP G-049).

## Logs

The API writes one JSON line per request (method, path, status, time, request ID; never bodies) to standard output. The request ID is also stored on every audit entry, so an audit entry leads to its log line and back.

**On the server (default):** Docker keeps each container's log, rotated at 20 MB × 10 files per service, so logs cannot fill the disk. Read them with `docker compose logs api --since 1h` (terminal on the server, in `infra/production`). This keeps days to weeks, not a year.

**For a year, searchable (GAP G-048):** DPDP Rules 2025 (rule 6) expect logs of access to personal data to be kept for a year. Send every container's log to AWS CloudWatch Logs with the override file:

1. In AWS (once): create the log group and set its retention to 400 days (commands at the top of `infra/production/docker-compose.cloudwatch.yml`), and allow the server's instance role to write to it.
2. On the server: `docker compose -f docker-compose.yml -f docker-compose.cloudwatch.yml up -d`.
3. Check: AWS console → CloudWatch → Log groups → thelivu-prod shows a stream per container within a minute.

Cost for a pilot: well under ₹100 a month. The audit trail itself (who looked at which patient) stays in the database and its backups for as long as the database keeps it; the logs add the technical detail.
