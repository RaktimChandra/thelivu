-- 0003 Accounts: revocable sessions, staff deactivation, clinic onboarding.
--
-- Tokens are signed and stateless, so on its own a token stays valid until it
-- expires (8 h staff, 30 days patient). From this migration every request also
-- checks the account: a token issued before tokens_valid_after, or for a patient
-- who is not active, or for a disabled staff member, or for a clinic that is not
-- active, is refused. A clinic can therefore cut off a lost phone at once.

alter table patients add column tokens_valid_after timestamptz;
alter table staff    add column tokens_valid_after timestamptz;
alter table staff    add column disabled_at timestamptz;

-- Called by the API at the start of every authenticated transaction.
create or replace function auth_session_ok(p_role text, p_sub text, p_iat bigint)
returns boolean language sql stable security definer set search_path = public as $$
  select case
    when p_role = 'patient' then exists (
      select 1 from patients p join clinics c on c.id = p.clinic_id
      where p.id = p_sub::uuid and p.status = 'active' and c.status = 'active'
        and (p.tokens_valid_after is null or to_timestamp(p_iat) >= p.tokens_valid_after))
    when p_role in ('platform_admin', 'clinic_admin', 'clinician') then exists (
      select 1 from staff s left join clinics c on c.id = s.clinic_id
      where s.id = p_sub::uuid and s.role = p_role and s.disabled_at is null
        and (s.clinic_id is null or c.status = 'active')
        and (s.tokens_valid_after is null or to_timestamp(p_iat) >= s.tokens_valid_after))
    else false
  end
$$;

-- Disabled staff cannot sign in.
create or replace function auth_staff_lookup(p_email text)
returns table (id uuid, clinic_id uuid, role text, password_hash text, locked_until timestamptz, name text)
language sql security definer set search_path = public as $$
  select s.id, s.clinic_id, s.role, s.password_hash, s.locked_until, s.name
  from staff s left join clinics c on c.id = s.clinic_id
  where s.email = p_email and s.disabled_at is null and (s.clinic_id is null or c.status = 'active')
$$;

-- Staff change their own password. Clinicians cannot update staff rows under RLS
-- (only admins can), so this narrow function updates just the caller's own row.
create or replace function staff_set_own_password(p_hash text)
returns boolean language plpgsql security definer set search_path = public as $$
declare n int;
begin
  update staff set password_hash = p_hash, tokens_valid_after = date_trunc('second', now()),
                   failed_logins = 0, locked_until = null
  where id = nullif(current_setting('app.user_id', true), '')::uuid
    and role = current_setting('app.role', true) and disabled_at is null;
  get diagnostics n = row_count;
  return n = 1;
end $$;

-- Staff read their own password hash to confirm the current password.
create or replace function staff_own_password_hash()
returns text language sql stable security definer set search_path = public as $$
  select password_hash from staff
  where id = nullif(current_setting('app.user_id', true), '')::uuid
    and role = current_setting('app.role', true) and disabled_at is null
$$;

revoke all on function auth_session_ok, staff_set_own_password, staff_own_password_hash from public;
grant execute on function auth_session_ok, staff_set_own_password, staff_own_password_hash to thelivu_app;
