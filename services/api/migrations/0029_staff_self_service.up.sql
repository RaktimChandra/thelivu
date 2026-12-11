-- 0029 Staff look after their own account (GAP G-095, G-118): change their own name
-- and email address (with their password), see their recent sign-ins (when, from
-- which address and browser), and sign out everywhere if a device was lost.

create table staff_signins (
  id         bigserial primary key,
  staff_id   uuid not null references staff(id) on delete cascade,
  at         timestamptz not null default now(),
  ip         text,
  user_agent text,
  two_factor boolean not null default false
);
create index on staff_signins (staff_id, at desc);
alter table staff_signins enable row level security;
revoke all on staff_signins from thelivu_app;

-- Called at each successful sign-in; keeps the last 20 per person.
create function staff_signin_record(p_staff uuid, p_ip text, p_ua text, p_mfa boolean)
returns void language plpgsql security definer set search_path = public as $$
begin
  insert into staff_signins (staff_id, ip, user_agent, two_factor) values (p_staff, left(p_ip, 64), left(p_ua, 200), p_mfa);
  delete from staff_signins where staff_id = p_staff and id not in (
    select id from staff_signins where staff_id = p_staff order by at desc limit 20);
end $$;

create function staff_own_signins()
returns table (at timestamptz, ip text, user_agent text, two_factor boolean)
language sql stable security definer set search_path = public as $$
  select at, ip, user_agent, two_factor from staff_signins
   where staff_id = nullif(current_setting('app.user_id', true), '')::uuid order by at desc
$$;

-- Ends every session of the caller, this one included.
create function staff_sign_out_everywhere()
returns boolean language plpgsql security definer set search_path = public as $$
declare n int;
begin
  update staff set tokens_valid_after = date_trunc('second', now()) + interval '1 second'
   where id = nullif(current_setting('app.user_id', true), '')::uuid and role = current_setting('app.role', true);
  get diagnostics n = row_count;
  return n = 1;
end $$;

-- Own name and email. The email must not belong to another account (23505).
create function staff_set_own_profile(p_name text, p_email text)
returns boolean language plpgsql security definer set search_path = public as $$
declare n int;
begin
  if length(trim(p_name)) < 2 or length(p_name) > 120 then
    raise exception 'name is 2 to 120 characters' using errcode = '22023';
  end if;
  update staff set name = trim(p_name), email = lower(trim(p_email))
   where id = nullif(current_setting('app.user_id', true), '')::uuid and role = current_setting('app.role', true) and disabled_at is null;
  get diagnostics n = row_count;
  return n = 1;
end $$;

revoke all on function staff_signin_record(uuid, text, text, boolean), staff_own_signins(), staff_sign_out_everywhere(), staff_set_own_profile(text, text) from public;
grant execute on function staff_signin_record(uuid, text, text, boolean), staff_own_signins(), staff_sign_out_everywhere(), staff_set_own_profile(text, text) to thelivu_app;
