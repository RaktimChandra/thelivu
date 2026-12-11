-- 0024 Need-to-know access (GAP G-075): a clinic can choose that each clinician
-- sees only the patients assigned to them (and those they enrolled), instead of
-- every patient of the clinic. Clinic administrators always see every patient of
-- their clinic; the owner sees as before. Off by default: nothing changes for a
-- clinic until its administrator switches it on.
--
-- Enforced in the database on the patients table: every list and page that joins
-- patients (roster, alerts, activity, progress) hides the others, and direct
-- requests for an unassigned patient answer 404 as for another clinic's patient.

alter table clinics add column assigned_only boolean not null default false;

-- Who enrolled the patient (staff id), so a clinician still sees a patient they
-- have just enrolled when their clinic restricts access.
alter table patients add column enrolled_by uuid default nullif(current_setting('app.user_id', true), '')::uuid;

create table patient_assignments (
  patient_id  uuid not null references patients(id) on delete cascade,
  staff_id    uuid not null references staff(id) on delete cascade,
  clinic_id   uuid not null references clinics(id),
  assigned_by uuid,
  assigned_at timestamptz not null default now(),
  primary key (patient_id, staff_id)
);
create index on patient_assignments (staff_id);
alter table patient_assignments enable row level security;
create policy assignments_read on patient_assignments for select using (app_is_platform() or app_is_staff_of(clinic_id));
revoke all on patient_assignments from thelivu_app;
grant select on patient_assignments to thelivu_app;

-- Whether the signed-in staff member may see this patient (security definer: it
-- reads the clinic switch and the assignments whatever the caller's own rights).
create function app_sees_patient(p_clinic uuid, p_patient uuid, p_enrolled_by uuid)
returns boolean language sql stable security definer set search_path = public as $$
  select case
    when app_role() = 'platform_admin' then true
    when app_role() = 'clinic_admin' then p_clinic = app_clinic()
    when app_role() = 'clinician' then p_clinic = app_clinic() and (
         not coalesce((select assigned_only from clinics where id = p_clinic), false)
      or p_enrolled_by = nullif(current_setting('app.user_id', true), '')::uuid
      or exists (select 1 from patient_assignments a
                  where a.patient_id = p_patient and a.staff_id = nullif(current_setting('app.user_id', true), '')::uuid))
    else false end
$$;

drop policy patients_staff_read on patients;
create policy patients_staff_read on patients for select
  using (app_is_platform() or (app_is_staff_of(clinic_id) and app_sees_patient(clinic_id, id, enrolled_by)));
drop policy patients_staff_update on patients;
create policy patients_staff_update on patients for update
  using (app_is_platform() or (app_is_staff_of(clinic_id) and app_sees_patient(clinic_id, id, enrolled_by)))
  with check (app_is_platform() or app_is_staff_of(clinic_id));

-- A clinic admin (or the owner) sets who looks after a patient; replaces the list.
create function patient_set_assignments(p_patient uuid, p_staff uuid[])
returns boolean language plpgsql security definer set search_path = public as $$
declare c uuid;
begin
  select clinic_id into c from patients where id = p_patient;
  -- Another clinic's patient is "not found", exactly as when it does not exist.
  if c is null or not (app_role() = 'platform_admin' or (app_role() = 'clinic_admin' and c = app_clinic())) then
    return false;
  end if;
  if exists (select 1 from unnest(p_staff) s where not exists (
       select 1 from staff st where st.id = s and st.clinic_id = c and st.role = 'clinician' and st.disabled_at is null)) then
    raise exception 'only active clinicians of the patient''s clinic can be assigned' using errcode = '22023';
  end if;
  delete from patient_assignments where patient_id = p_patient and staff_id <> all(p_staff);
  insert into patient_assignments (patient_id, staff_id, clinic_id, assigned_by)
  select p_patient, s, c, nullif(current_setting('app.user_id', true), '')::uuid from unnest(p_staff) s
  on conflict do nothing;
  insert into audit_log (actor_id, actor_role, clinic_id, action, entity, entity_id)
  values (current_setting('app.user_id', true), app_role(), c, 'assign:' || coalesce(array_length(p_staff, 1), 0), 'patient', p_patient::text);
  return true;
end $$;

create function clinic_set_assigned_only(p_clinic uuid, p_on boolean)
returns boolean language plpgsql security definer set search_path = public as $$
declare n int;
begin
  if not (app_role() = 'platform_admin' or (app_role() = 'clinic_admin' and p_clinic = app_clinic())) then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  update clinics set assigned_only = p_on where id = p_clinic;
  get diagnostics n = row_count;
  if n > 0 then
    insert into audit_log (actor_id, actor_role, clinic_id, action, entity, entity_id)
    values (current_setting('app.user_id', true), app_role(), p_clinic, 'assigned_only:' || p_on::text, 'clinic', p_clinic::text);
  end if;
  return n > 0;
end $$;

revoke all on function app_sees_patient(uuid, uuid, uuid), patient_set_assignments(uuid, uuid[]), clinic_set_assigned_only(uuid, boolean) from public;
grant execute on function app_sees_patient(uuid, uuid, uuid), patient_set_assignments(uuid, uuid[]), clinic_set_assigned_only(uuid, boolean) to thelivu_app;
