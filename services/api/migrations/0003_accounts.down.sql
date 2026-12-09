create or replace function auth_staff_lookup(p_email text)
returns table (id uuid, clinic_id uuid, role text, password_hash text, locked_until timestamptz, name text)
language sql security definer set search_path = public as $$
  select s.id, s.clinic_id, s.role, s.password_hash, s.locked_until, s.name
  from staff s left join clinics c on c.id = s.clinic_id
  where s.email = p_email and (s.clinic_id is null or c.status = 'active')
$$;
drop function if exists auth_session_ok(text, text, bigint);
drop function if exists staff_set_own_password(text);
drop function if exists staff_own_password_hash();
alter table staff    drop column if exists disabled_at;
alter table staff    drop column if exists tokens_valid_after;
alter table patients drop column if exists tokens_valid_after;
