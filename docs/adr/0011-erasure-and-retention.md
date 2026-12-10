# ADR-0011 · Erasure keeps a tombstone; retention has a one-year floor

- Status: accepted · 2026-12-10
- Context: DPDP Act s.12 gives a right to erasure; the study may need de-identified data after a patient leaves; DPDP Rules rule 8(3) expects personal data and processing logs to be kept for at least a year; consent records and the audit trail are evidence.
- Decision:
  - Only a withdrawn patient can be erased, by a clinic admin or the owner. Mode `identifiers` removes name, birth year, sex, PIN and free text; mode `all` also deletes training data. Consents, acceptances and the audit trail stay.
  - The patient row stays as a tombstone named "Erased participant"; a trigger refuses any later change and sign-in treats the ID as unknown.
  - Deletes on activity tables are limited by RLS to clinic admins and the owner; consents are insert-only.
  - `api retention -days N` (N at least 365) erases patients withdrawn longer ago, through the same code and audit.
- Consequences:
  - Erased people remain in backups until those age out; the audit entry lets an operator repeat the erasure after a restore.
