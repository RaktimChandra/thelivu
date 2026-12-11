drop function if exists clinic_set_require_2fa(uuid, boolean);
drop function if exists clinic_requires_2fa(uuid);
alter table clinics drop column if exists require_2fa;
