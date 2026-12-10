drop function if exists patient_pseudonym(uuid);
drop function if exists app_may_see_identity();
drop function if exists app_may_see_arm();
alter table patients drop constraint if exists patients_minor_guardian;
alter table patients drop column if exists minor_at_enrolment;
alter table patients drop column if exists guardian_relation;
alter table patients drop column if exists guardian_name;
alter table platform_settings drop column if exists owner_sees_identity;
alter table staff drop column if exists unblinded;
