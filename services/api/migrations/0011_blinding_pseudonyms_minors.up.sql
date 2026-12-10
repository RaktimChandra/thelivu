-- 0011 Study blinding, the owner's pseudonymous view, and patients under 18.
--
-- Blinding (GAP G-077): in a randomised study, people who assess patients must not
-- know which arm a patient is in. The arm is now shown only to staff a clinic admin
-- has marked "unblinded" (for example the trial coordinator) and to the owner's
-- research export. Everyone else sees no arm, and cannot set one.
--
-- Owner's view (GAP G-101): under the DPDP Act the clinic is most likely the data
-- fiduciary for its patients and the owner its processor, who should see the
-- minimum. By default the owner sees patients by Thelivu ID only, never by name.
-- The owner can turn names on (audited) once counsel has confirmed it is allowed.
--
-- Under 18 (GAP G-103): the DPDP Act requires verifiable consent of a parent or
-- lawful guardian for a child's data. A patient under 18 on the day of enrolment
-- can only be enrolled with the guardian's name and relationship, and the
-- enrolling staff member's confirmation that the guardian consented.

alter table staff add column unblinded boolean not null default false;
alter table platform_settings add column owner_sees_identity boolean not null default false;
alter table patients add column guardian_name text check (guardian_name is null or length(guardian_name) between 2 and 120);
alter table patients add column guardian_relation text check (guardian_relation is null or length(guardian_relation) between 2 and 60);
alter table patients add column minor_at_enrolment boolean not null default false;
alter table patients add constraint patients_minor_guardian
  check (not minor_at_enrolment or (guardian_name is not null and guardian_relation is not null)) not valid;

-- May the caller see study arms?
create function app_may_see_arm() returns boolean
language sql stable security definer set search_path = public as $$
  select case
    when app_role() = 'platform_admin' then true
    when app_role() in ('clinic_admin', 'clinician') then coalesce(
      (select s.unblinded from staff s where s.id = nullif(current_setting('app.user_id', true), '')::uuid and s.disabled_at is null), false)
    else false
  end
$$;

-- May the caller see patients' names? Clinic staff: yes (their own patients, under
-- row-level security). The owner: only if switched on. Patients: their own.
create function app_may_see_identity() returns boolean
language sql stable security definer set search_path = public as $$
  select case
    when app_role() in ('clinic_admin', 'clinician', 'patient') then true
    when app_role() = 'platform_admin' then coalesce((select owner_sees_identity from platform_settings), false)
    else false
  end
$$;

-- The owner's pseudonym for a patient. The Thelivu ID cannot serve: it is built
-- from the first letters of the name and the day and month of birth, so patients
-- can remember it. This one is derived from the internal ID and reveals nothing.
create function patient_pseudonym(p_id uuid) returns text
language sql immutable as $$ select 'P-' || upper(left(md5(p_id::text), 8)) $$;

-- A clinic admin marks a staff member of their own clinic as unblinded (or not).
-- Row-level security already limits clinic admins to their own clinic's staff.

revoke all on function app_may_see_arm, app_may_see_identity from public;
grant execute on function app_may_see_arm, app_may_see_identity, patient_pseudonym to thelivu_app;
