drop function if exists staff_totp_enable(bigint);
drop function if exists staff_totp_state();
drop function if exists staff_totp_begin(text);
drop function if exists auth_staff_totp_used(uuid, bigint);
drop function if exists auth_staff_lookup(text);
create function auth_staff_lookup(p_email text)
returns table (id uuid, clinic_id uuid, role text, password_hash text, locked_until timestamptz, name text)
language sql security definer set search_path = public as $$
  select s.id, s.clinic_id, s.role, s.password_hash, s.locked_until, s.name
  from staff s left join clinics c on c.id = s.clinic_id
  where s.email = p_email and s.disabled_at is null and (s.clinic_id is null or c.status = 'active')
$$;
revoke all on function auth_staff_lookup from public;
grant execute on function auth_staff_lookup to thelivu_app;
alter table staff drop column if exists totp_enabled_at, drop column if exists totp_last_step,
  drop column if exists totp_pending, drop column if exists totp_secret;
