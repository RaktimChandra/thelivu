# THL-OPS-004 · Backups: encryption, off-site copies, restore, key recovery

**Who:** the owner (keeps the key) and the engineer (sets up and tests). **Why:** a backup is a full copy of every patient's data; unencrypted, a stolen backup is a data breach (DPDP Act s.8(5), GAP G-109). Encrypted with a key that is not on the server, a stolen backup is unreadable.

## 1. Make the key pair (once, on the owner's own computer, 5 minutes)

1. Install age (`brew install age`, `apt install age`, or the Windows download from age-encryption.org).
2. `age-keygen -o thelivu-backup.key` . This prints the **public key** (`age1…`).
3. Put the public key in the server's `.env`: `BACKUP_AGE_RECIPIENT=age1…`, then `docker compose up -d --build backup`.
4. Keep `thelivu-backup.key` (the **private key**) **off the server**, in two places: the owner's password manager, and a printed copy in a sealed envelope with the company's documents. Never email it or put it in the repository.
5. The next morning, check that `backups/` has a `thelivu-<time>.dump.age` file and that `watch.sh` reports nothing. Without the public key, backups are still written, unencrypted, and monitoring reports every one of them as a failure.

## 2. Copy backups off the server (weekly, automatic)

A backup on the same disk does not survive losing the VM. Copy the encrypted files to storage in India that the owner controls, for example university storage or an S3 bucket in ap-south-1 with versioning and a one-year lifecycle rule:

```bash
# host cron, Sundays 04:00: copy encrypted backups to S3 (aws cli configured with a write-only key)
0 4 * * 0 aws s3 sync /srv/thelivu/infra/production/backups s3://thelivu-backups-<name>/ --exclude '*' --include '*.age'
```

Keep the first backup of each week for a year (DPDP Rules 2025, rule 6).

## 3. Restore (the engineer, with the owner's key)

```bash
# 1. on a computer that has the private key, decrypt the chosen backup
age -d -i thelivu-backup.key thelivu-20261211T210000Z.dump.age > thelivu.dump
# 2. restore into a NEW database first, never straight over the live one
docker compose exec -T db psql -U postgres -c 'create database thelivu_restore'
docker compose exec -T db pg_restore -U postgres -d thelivu_restore < thelivu.dump
# 3. check row counts against what you expect, then (only if replacing the live data) restore into thelivu
docker compose exec -T db pg_restore -U postgres -d thelivu --clean --if-exists < thelivu.dump
# 4. delete the decrypted file
shred -u thelivu.dump
```

**Tested:** on 11 December 2026 a full dump was encrypted with a fresh key, decrypted and restored into a new database: every table's row count matched, and a different key was refused. The 10,000-patient drill (2.4 GB) restores in about 37 seconds (`docs/testing/SIMULATION-REPORT.md`).

**After a restore:** patients erased in the portal since the backup was taken come back. Re-run those erasures from the audit trail (*erase patient* entries after the backup's date). Also keep `DATA_KEY` from the old `.env`: without it, staff must set up two-factor again.

## 4. If the key is lost or exposed

- **Lost** (both copies): old backups cannot be opened. Make a new key pair (§1), put the new public key in `.env`, restart the backup service, and take a backup at once (`docker compose restart backup`). From then on backups are readable again. Record the date in the support log.
- **Exposed** (someone else may have it): treat as a possible breach (`docs/security/BREACH-RESPONSE.md`): make a new key pair, switch the server to it, and delete or re-encrypt the off-site copies made with the old key.

## 5. Point-in-time recovery (managed database)

The nightly dump can lose up to a day of training data. With a managed PostgreSQL (AWS RDS, recommended in `DEPLOYMENT.md` §1), turn on **automated backups with a 35-day retention** and **encryption at rest** when the database is created: RDS then restores to any second within that window (*Restore to point in time*), and the nightly dump stays as the independent copy (GAP G-038). On a single VM, point-in-time recovery needs continuous WAL archiving (pgBackRest or WAL-G to S3); choose a managed database instead unless the budget rules it out.

## 6. Monthly drill (15 minutes)

On the first working day of each month: restore last night's backup into `thelivu_restore` (§3 steps 1–2), compare `select count(*)` of `patients`, `trials` and `audit_log` with the live database (they should be close, the live one a little higher), then drop `thelivu_restore`. Write the date and the time it took in the support log.
