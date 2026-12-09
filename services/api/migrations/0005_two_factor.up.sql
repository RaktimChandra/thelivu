-- 0005 Two-factor sign-in for staff (authenticator app, RFC 6238).
-- Secrets are encrypted by the API before they reach the database (AES-256-GCM).

alter table staff add column totp_secret     text;        -- sealed; null = two-factor off
alter table staff add column totp_pending    text;        -- sealed; set during set-up until confirmed
alter table staff add column totp_last_step  bigint not null default 0;  -- replay protection
alter table staff add column totp_enabled_at timestamptz;

-- Sign-in lookup now also returns the sealed secret and the last used step.
drop function if exists auth_staff_lookup(text);
create function auth_staff_lookup(p_email text)
returns table (id uuid, clinic_id uuid, role text, password_hash text, locked_until timestamptz, name text,
               totp_secret text, totp_last_step bigint)
language sql security definer set search_path = public as $$
  select s.id, s.clinic_id, s.role, s.password_hash, s.locked_until, s.name, s.totp_secret, s.totp_last_step
  from staff s left join clinics c on c.id = s.clinic_id
  where s.email = p_email and s.disabled_at is null and (s.clinic_id is null or c.status = 'active')
$$;

-- A code was used at sign-in: remember its step so it cannot be used again.
create function auth_staff_totp_used(p_id uuid, p_step bigint)
returns void language sql security definer set search_path = public as $$
  update staff set totp_last_step = greatest(totp_last_step, p_step) where id = p_id
$$;

-- Self-service, own row only (clinicians cannot update staff rows under RLS).
create function staff_totp_begin(p_sealed text)
returns boolean language plpgsql security definer set search_path = public as $$
declare n int;
begin
  update staff set totp_pending = p_sealed
  where id = nullif(current_setting('app.user_id', true), '')::uuid
    and role = current_setting('app.role', true) and disabled_at is null;
  get diagnostics n = row_count;
  return n = 1;
end $$;

create function staff_totp_state()
returns table (pending text, enabled boolean, last_step bigint, email text)
language sql stable security definer set search_path = public as $$
  select totp_pending, totp_secret is not null, totp_last_step, email::text from staff
  where id = nullif(current_setting('app.user_id', true), '')::uuid
    and role = current_setting('app.role', true) and disabled_at is null
$$;

create function staff_totp_enable(p_step bigint)
returns boolean language plpgsql security definer set search_path = public as $$
declare n int;
begin
  update staff set totp_secret = totp_pending, totp_pending = null, totp_last_step = p_step, totp_enabled_at = now()
  where id = nullif(current_setting('app.user_id', true), '')::uuid
    and role = current_setting('app.role', true) and disabled_at is null and totp_pending is not null;
  get diagnostics n = row_count;
  return n = 1;
end $$;

revoke all on function auth_staff_lookup, auth_staff_totp_used, staff_totp_begin, staff_totp_state, staff_totp_enable from public;
grant execute on function auth_staff_lookup, auth_staff_totp_used, staff_totp_begin, staff_totp_state, staff_totp_enable to thelivu_app;
