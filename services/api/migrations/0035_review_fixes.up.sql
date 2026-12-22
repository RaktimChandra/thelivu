-- Fixes from the database review (December 2026).

-- 1. The migration ledger belongs to the owner. 0001 granted the app every table in
--    the schema, the ledger included; the app never reads or writes it, and should
--    not be able to mark a migration as applied.
revoke all on table schema_migrations from thelivu_app;

-- 2. An index on every foreign key: deleting or erasing a parent row, and the
--    clinic filter of row-level security, then never scan a whole table.
create index if not exists consents_clinic_idx on consents (clinic_id);
create index if not exists email_outbox_clinic_idx on email_outbox (clinic_id);
create index if not exists email_outbox_invoice_idx on email_outbox (invoice_id) where invoice_id is not null;
create index if not exists legal_acceptances_clinic_idx on legal_acceptances (clinic_id);
create index if not exists legal_acceptances_document_idx on legal_acceptances (document_id);
create index if not exists module_overrides_clinic_idx on module_overrides (clinic_id);
create index if not exists patient_assignments_clinic_idx on patient_assignments (clinic_id);
create index if not exists patients_clinician_idx on patients (clinician_id) where clinician_id is not null;
create index if not exists sessions_clinic_idx on sessions (clinic_id);
create index if not exists staff_clinic_idx on staff (clinic_id) where clinic_id is not null;
