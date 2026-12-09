-- 0006 Legal documents, acceptances, and fuller consent records.
--
-- The platform owner drafts and publishes versioned documents (patient notice in
-- en/ta/hi, clinic agreement, data processing agreement, staff terms, study consent
-- template). Clinics and staff accept the current version in the portal; patients
-- acknowledge the notice and make their optional choices in the app. Acceptances are
-- append-only evidence: who, which version, when, and the choices made.

create table legal_documents (
  id           uuid primary key default gen_random_uuid(),
  kind         text not null check (kind in ('patient_notice', 'clinic_agreement', 'data_processing_agreement', 'staff_terms', 'study_consent')),
  language     text not null default 'en' check (language in ('en', 'ta', 'hi')),
  version      text not null check (version ~ '^[A-Za-z0-9._-]{1,32}$'),
  title        text not null check (char_length(title) between 3 and 200),
  body         text not null check (char_length(body) between 20 and 100000),
  status       text not null default 'draft' check (status in ('draft', 'published', 'retired')),
  created_by   uuid,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  published_at timestamptz,
  unique (kind, language, version)
);
-- At most one published version per kind and language.
create unique index legal_one_published on legal_documents (kind, language) where status = 'published';

create table legal_acceptances (
  id           bigserial primary key,
  document_id  uuid not null references legal_documents(id),
  kind         text not null,
  version      text not null,
  language     text not null,
  party        text not null check (party in ('patient', 'staff', 'clinic')),
  party_id     uuid not null,
  clinic_id    uuid references clinics(id),
  accepted_by  uuid not null,
  accepted_at  timestamptz not null default now(),
  choices      jsonb not null default '{}'
);
create index on legal_acceptances (party, party_id, kind, accepted_at desc);

alter table legal_documents   enable row level security;
alter table legal_acceptances enable row level security;

create policy legal_docs_read on legal_documents for select
  using (app_is_platform() or (status = 'published' and app_role() in ('clinic_admin', 'clinician', 'patient')));
create policy legal_docs_write on legal_documents for all
  using (app_is_platform()) with check (app_is_platform());

create policy legal_acc_read on legal_acceptances for select
  using (app_is_platform() or app_is_staff_of(clinic_id)
         or (app_role() = 'patient' and party = 'patient' and party_id = app_patient()));
create policy legal_acc_insert on legal_acceptances for insert with check (
  accepted_by = nullif(current_setting('app.user_id', true), '')::uuid and (
    (party = 'patient' and app_role() = 'patient' and party_id = app_patient() and clinic_id = app_clinic())
    or (party = 'staff' and app_role() in ('clinic_admin', 'clinician') and party_id = accepted_by and clinic_id = app_clinic())
    or (party = 'clinic' and app_role() = 'clinic_admin' and party_id = app_clinic() and clinic_id = app_clinic())));

grant select, insert, update on legal_documents to thelivu_app;
grant select, insert on legal_acceptances to thelivu_app;
grant usage on sequence legal_acceptances_id_seq to thelivu_app;

-- Consent: who gave it, any witness, and where it was recorded.
alter table consents add column given_by text not null default 'participant' check (given_by in ('participant', 'representative'));
alter table consents add column representative text check (char_length(representative) <= 120);
alter table consents add column witness text check (char_length(witness) <= 120);
alter table consents add column method text not null default 'portal' check (method in ('portal', 'app'));

-- Patients may record their own optional choices in the app (never 'care', which the
-- clinic records from the signed form).
create policy consents_self_write on consents for insert with check (
  app_role() = 'patient' and patient_id = app_patient() and clinic_id = app_clinic()
  and method = 'app' and purpose <> 'care' and given_by = 'participant');
