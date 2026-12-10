drop function if exists auth_patient_app_version(uuid, text);
alter table patients drop column if exists app_version;
alter table app_events drop column if exists clock_skew_s;
alter table trials drop column if exists clock_skew_s;
