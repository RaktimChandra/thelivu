-- 0008 Daily roll-up per patient, kept up to date as trials arrive.
--
-- The roster showed, for each patient, last activity, days active in the last 7
-- days and today's trials by aggregating every trial the patient ever made. With
-- months of history that took seconds per clinic and over a minute for the owner's
-- view of all clinics (load test, 2,000 patients, 7.2 million trials). The roster
-- now reads this table: one small row per patient per day.

create table patient_days (
  patient_id  uuid not null references patients(id),
  clinic_id   uuid not null references clinics(id),
  day         date not null,                  -- Asia/Kolkata
  trials      int not null default 0,         -- scored, non-practice trials
  last_at     timestamptz not null,
  primary key (patient_id, day)
);
create index on patient_days (clinic_id, day);

alter table patient_days enable row level security;
create policy patient_days_staff_read on patient_days for select using (app_is_platform() or app_is_staff_of(clinic_id));
create policy patient_days_self_read on patient_days for select using (app_role() = 'patient' and patient_id = app_patient());
create policy patient_days_admin_delete on patient_days for delete
  using (app_is_platform() or (app_role() = 'clinic_admin' and clinic_id = app_clinic()));
grant select, delete on patient_days to thelivu_app;

-- Statement-level trigger: one upsert per (patient, day) per uploaded batch. It runs
-- as the table owner, because the patient who uploads may not write this table.
create function patient_days_from_trials() returns trigger
language plpgsql security definer set search_path = public as $$
begin
  insert into patient_days as d (patient_id, clinic_id, day, trials, last_at)
  select patient_id, clinic_id, (recorded_at at time zone 'Asia/Kolkata')::date,
         count(*) filter (where not practice), max(recorded_at)
  from new_trials group by 1, 2, 3
  on conflict (patient_id, day) do update
    set trials = d.trials + excluded.trials, last_at = greatest(d.last_at, excluded.last_at);
  return null;
end $$;
create trigger trials_patient_days after insert on trials
  referencing new table as new_trials for each statement execute function patient_days_from_trials();

-- Backfill from existing trials.
insert into patient_days (patient_id, clinic_id, day, trials, last_at)
select patient_id, clinic_id, (recorded_at at time zone 'Asia/Kolkata')::date, count(*) filter (where not practice), max(recorded_at)
from trials group by 1, 2, 3;
