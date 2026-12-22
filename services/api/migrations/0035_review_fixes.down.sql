drop index if exists consents_clinic_idx, email_outbox_clinic_idx, email_outbox_invoice_idx, legal_acceptances_clinic_idx,
  legal_acceptances_document_idx, module_overrides_clinic_idx, patient_assignments_clinic_idx, patients_clinician_idx,
  sessions_clinic_idx, staff_clinic_idx;
grant select, insert, update, delete on table schema_migrations to thelivu_app;
