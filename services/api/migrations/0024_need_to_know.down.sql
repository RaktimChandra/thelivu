drop policy patients_staff_update on patients;
create policy patients_staff_update on patients for update using (app_is_platform() or app_is_staff_of(clinic_id))
  with check (app_is_platform() or app_is_staff_of(clinic_id));
drop policy patients_staff_read on patients;
create policy patients_staff_read on patients for select using (app_is_platform() or app_is_staff_of(clinic_id));
drop function if exists clinic_set_assigned_only(uuid, boolean);
drop function if exists patient_set_assignments(uuid, uuid[]);
drop function if exists app_sees_patient(uuid, uuid, uuid);
drop table if exists patient_assignments;
alter table patients drop column if exists enrolled_by;
alter table clinics drop column if exists assigned_only;
