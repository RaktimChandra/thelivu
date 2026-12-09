-- 0007 Data protection: erasure, retention support, and tighter delete rights.
--
--  * A withdrawn patient can be erased by a clinic admin or the platform owner
--    (DPDP Act 2023 s.12). "identifiers" removes everything that names the person
--    and keeps de-identified training data the study must retain; "all" also
--    deletes the training data. Consent and acceptance records and the audit log
--    are kept as evidence. Erasure is final: an erased patient cannot be edited,
--    reactivated or signed in.
--  * status_changed_at lets a retention job find patients withdrawn long ago.
--  * Until now any staff member's RLS allowed DELETE on activity tables (the API
--    never used it). Deletes are now limited to the clinic admin and the owner, and
--    consents become insert-only.

alter table patients drop constraint patients_status_check;
alter table patients add constraint patients_status_check check (status in ('active', 'paused', 'withdrawn', 'erased'));
alter table patients add column status_changed_at timestamptz not null default now();
alter table patients add column erased_at timestamptz;
alter table patients add column erase_mode text check (erase_mode in ('identifiers', 'all'));

create function patients_guard() returns trigger language plpgsql as $$
begin
  if old.status = 'erased' then
    raise exception 'patient % was erased and cannot be changed', old.id using errcode = '55000';
  end if;
  if new.status is distinct from old.status then
    new.status_changed_at := now();
  end if;
  return new;
end $$;
create trigger patients_guard before update on patients for each row execute function patients_guard();

-- Deletes: clinic admin of the clinic or the owner. module_overrides keeps its
-- policy (clinicians clear an override by deleting it).
do $$
declare t text;
begin
  foreach t in array array['sessions', 'trials', 'alerts', 'app_events'] loop
    execute format($f$
      drop policy %1$s_staff on %1$s;
      create policy %1$s_staff_read on %1$s for select using (app_is_platform() or app_is_staff_of(clinic_id));
      create policy %1$s_staff_insert on %1$s for insert with check (app_is_platform() or app_is_staff_of(clinic_id));
      create policy %1$s_staff_update on %1$s for update using (app_is_platform() or app_is_staff_of(clinic_id))
        with check (app_is_platform() or app_is_staff_of(clinic_id));
      create policy %1$s_admin_delete on %1$s for delete
        using (app_is_platform() or (app_role() = 'clinic_admin' and clinic_id = app_clinic()));
    $f$, t);
  end loop;
end $$;

drop policy consents_staff on consents;
create policy consents_staff_read on consents for select using (app_is_platform() or app_is_staff_of(clinic_id));
create policy consents_staff_insert on consents for insert with check (app_is_platform() or app_is_staff_of(clinic_id));

drop policy patients_staff on patients;
create policy patients_staff_read on patients for select using (app_is_platform() or app_is_staff_of(clinic_id));
create policy patients_staff_insert on patients for insert with check (app_is_platform() or app_is_staff_of(clinic_id));
create policy patients_staff_update on patients for update using (app_is_platform() or app_is_staff_of(clinic_id))
  with check (app_is_platform() or app_is_staff_of(clinic_id));
-- No delete policy on patients: an erased patient stays as a tombstone row so that
-- consent records and the audit log keep pointing at something.

-- An erased patient's ID behaves like an ID that never existed at sign-in: no
-- lockout counter to update (the row is frozen) and nothing to probe.
create or replace function auth_patient_lookup(p_thelivu_id text)
returns table (id uuid, clinic_id uuid, pin_hash text, locked_until timestamptz, status text, language text, display_name text)
language sql security definer set search_path = public as $$
  select p.id, p.clinic_id, p.pin_hash, p.locked_until, p.status, p.language, p.display_name
  from patients p join clinics c on c.id = p.clinic_id
  where p.thelivu_id = p_thelivu_id and c.status = 'active' and p.status <> 'erased'
$$;
