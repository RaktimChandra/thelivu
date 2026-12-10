# Nightly database backups, encrypted with age (https://age-encryption.org) before
# they touch the disk (GAP G-109). Only the public key is on the server; the private
# key is kept offline by the owner (docs/operations/BACKUPS.md). Runs as root, as the
# stock postgres image does, so it can write to the host's ./backups directory.
FROM postgres:16-alpine
RUN apk add --no-cache age
COPY backup.sh /usr/local/bin/thelivu-backup
RUN chmod 0755 /usr/local/bin/thelivu-backup
ENTRYPOINT ["/usr/local/bin/thelivu-backup"]
