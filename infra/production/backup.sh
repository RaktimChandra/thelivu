#!/bin/sh
# Thelivu nightly backup (runs in the backup container; see backup.Dockerfile).
#   - pg_dump in custom format, piped straight into age when BACKUP_AGE_RECIPIENT is
#     set, so no unencrypted copy is ever written;
#   - keeps KEEP_DAYS days in /backups;
#   - records the result in job_runs, so /metrics and watch.sh notice a failed or
#     unencrypted backup.
# Restore: docs/operations/BACKUPS.md.
set -u
: "${KEEP_DAYS:=14}"
record() { # ok detail
  psql -h db -U postgres -d thelivu -qtAc "select job_run_finish('backup', $1, '$2', now())" >/dev/null 2>&1 || true
}
while true; do
  stamp=$(date -u +%Y%m%dT%H%M%SZ)
  if [ -n "${BACKUP_AGE_RECIPIENT:-}" ]; then
    f=/backups/thelivu-$stamp.dump.age
    if pg_dump -h db -U postgres -d thelivu -Fc | age -r "$BACKUP_AGE_RECIPIENT" -o "$f.part" && [ -s "$f.part" ]; then
      mv "$f.part" "$f"; echo "backup $f"; record true "$(basename "$f")"
    else
      rm -f "$f.part"; echo "backup FAILED" >&2; record false "pg_dump or age failed"
    fi
  else
    f=/backups/thelivu-$stamp.dump
    if pg_dump -h db -U postgres -d thelivu -Fc -f "$f.part"; then
      mv "$f.part" "$f"; echo "backup $f (NOT ENCRYPTED: set BACKUP_AGE_RECIPIENT)"
      record false "written but not encrypted: set BACKUP_AGE_RECIPIENT"
    else
      rm -f "$f.part"; echo "backup FAILED" >&2; record false "pg_dump failed"
    fi
  fi
  find /backups -name 'thelivu-*.dump*' -mtime +"$KEEP_DAYS" -delete
  sleep 86400
done
