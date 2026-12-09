create or replace function auth_patient_lookup(p_thelivu_id text)
returns table (id uuid, clinic_id uuid, pin_hash text, locked_until timestamptz, status text, language text, display_name text)
language sql security definer set search_path = public as $$
  select p.id, p.clinic_id, p.pin_hash, p.locked_until, p.status, p.language, p.display_name
  from patients p join clinics c on c.id = p.clinic_id
  where p.thelivu_id = p_thelivu_id and c.status = 'active'
$$;
drop policy patients_staff_read on patients;
drop policy patients_staff_insert on patients;
drop policy patients_staff_update on patients;
create policy patients_staff on patients for all
  using (app_is_platform() or app_is_staff_of(clinic_id))
  with check (app_is_platform() or app_is_staff_of(clinic_id));
drop policy consents_staff_read on consents;
drop policy consents_staff_insert on consents;
create policy consents_staff on consents for all
  using (app_is_platform() or app_is_staff_of(clinic_id))
  with check (app_is_platform() or app_is_staff_of(clinic_id));
do $$
declare t text;
begin
  foreach t in array array['sessions', 'trials', 'alerts', 'app_events'] loop
    execute format($f$
      drop policy %1$s_staff_read on %1$s;
      drop policy %1$s_staff_insert on %1$s;
      drop policy %1$s_staff_update on %1$s;
      drop policy %1$s_admin_delete on %1$s;
      create policy %1$s_staff on %1$s for all
        using (app_is_platform() or app_is_staff_of(clinic_id))
        with check (app_is_platform() or app_is_staff_of(clinic_id));
    $f$, t);
  end loop;
end $$;
drop trigger patients_guard on patients;
drop function patients_guard();
alter table patients drop column erase_mode;
alter table patients drop column erased_at;
alter table patients drop column status_changed_at;
update patients set status = 'withdrawn' where status = 'erased';
alter table patients drop constraint patients_status_check;
alter table patients add constraint patients_status_check check (status in ('active', 'paused', 'withdrawn'));
