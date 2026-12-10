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

The API writes one JSON line per request (method, path, status, time; never bodies) to standard output. On one VM, Docker keeps them; for the one-year retention DPDP Rules 2025 expect (rule 6), send them to the cloud provider's log service (AWS CloudWatch Logs: the `awslogs` Docker log driver, 365-day retention) (GAP G-048).
