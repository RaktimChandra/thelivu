-- 0002 · API v2 for the client's 1 Dec 2026 spec (ADR-0008, ADR-0009).
--  * SDK 1.1 trial fields: scored, n, n_correct.
--  * app_events: everything the client asks to track apart from trials — block
--    results and adaptation decisions, strategy answers, daily-life transfer logs,
--    hints, readiness checks, break offers. Same tenancy and RLS model as trials.
--  * research_pseudonyms: stable random pseudonyms for de-identified exports.

alter table trials
  add column scored    boolean not null default true,
  add column n         int     not null default 1 check (n between 1 and 100),
  add column n_correct int     not null default 1 check (n_correct between 0 and 100);
comment on column trials.stair_success is
  'SDK 1.1: correct AND within the soft time goal (the speed criterion, used second; ADR-0008)';

create table app_events (
  event_id        uuid primary key,
  clinic_id       uuid not null references clinics(id),
  patient_id      uuid not null references patients(id),
  session_id      uuid,
  type            text not null check (type in ('block', 'strategy_response', 'transfer_log', 'hint', 'readiness', 'break_offer', 'session')),
  module_id       text check (module_id is null or module_id ~ '^(d[1-7]|x)_[a-z0-9_]{2,40}$'),
  data            jsonb not null default '{}',
  recorded_at     timestamptz not null,
  received_at     timestamptz not null default now(),
  schema_version  text not null
);
create index on app_events (patient_id, type, recorded_at desc);
create index on app_events (patient_id, module_id, type, recorded_at desc);
create index on app_events (clinic_id, recorded_at desc);

alter table app_events enable row level security;
create policy app_events_staff on app_events for all
  using (app_is_platform() or app_is_staff_of(clinic_id))
  with check (app_is_platform() or app_is_staff_of(clinic_id));
create policy app_events_self_read on app_events for select
  using (app_role() = 'patient' and patient_id = app_patient());
create policy app_events_self_write on app_events for insert
  with check (app_role() = 'patient' and patient_id = app_patient() and clinic_id = app_clinic());

-- De-identified research export (platform admin only, consent-gated in the API).
create table research_pseudonyms (
  patient_id  uuid primary key references patients(id),
  pseudonym   text not null unique default ('P-' || upper(substr(md5(gen_random_uuid()::text), 1, 10))),
  created_at  timestamptz not null default now()
);
alter table research_pseudonyms enable row level security;
create policy research_pseudonyms_platform on research_pseudonyms for all
  using (app_is_platform()) with check (app_is_platform());

grant select, insert, update, delete on app_events, research_pseudonyms to thelivu_app;
