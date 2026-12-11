-- 0027 Suspicious sign-in patterns (GAP G-108). The sign-in rate limit slows one
-- address down; this notices the pattern behind it: many failed sign-ins from one
-- address within an hour, across different patients or staff (someone trying PINs
-- or passwords), which a per-account lock-out alone does not show.
-- One row per address and kind per hour; the owner sees them on the App errors
-- page, and monitoring raises "needs attention" (thelivu_security_events_24h).

create table security_events (
  id        bigserial primary key,
  kind      text not null check (kind in ('patient_pin_failures', 'staff_password_failures')),
  ip        text not null,
  failures  int not null,
  accounts  int not null default 0,
  first_at  timestamptz not null default now(),
  last_at   timestamptz not null default now(),
  hour      timestamptz not null default date_trunc('hour', now()),
  unique (kind, ip, hour)
);
create index on security_events (last_at desc);
alter table security_events enable row level security;
revoke all on security_events from thelivu_app;

-- Records one failed sign-in from p_ip for account p_account (hashed by the caller
-- or the ID itself; only counted, never stored). Returns true when the address
-- has just crossed p_threshold failures this hour, so the API can log it once.
create table security_failures (
  ip      text not null,
  hour    timestamptz not null,
  account text not null,
  n       int not null default 1,
  primary key (ip, hour, account)
);
alter table security_failures enable row level security;
revoke all on security_failures from thelivu_app;

create function security_failure(p_kind text, p_ip text, p_account text, p_threshold int)
returns boolean language plpgsql security definer set search_path = public as $$
declare h timestamptz := date_trunc('hour', now()); total int; accts int; crossed boolean;
begin
  insert into security_failures (ip, hour, account) values (left(p_ip, 64), h, left(md5(p_account), 32))
  on conflict (ip, hour, account) do update set n = security_failures.n + 1;
  select sum(n), count(*) into total, accts from security_failures where ip = left(p_ip, 64) and hour = h;
  if total < p_threshold then
    if random() < 0.01 then delete from security_failures where hour < now() - interval '2 hours'; end if;
    return false;
  end if;
  insert into security_events (kind, ip, failures, accounts) values (p_kind, left(p_ip, 64), total, accts)
  on conflict (kind, ip, hour) do update set failures = excluded.failures, accounts = excluded.accounts, last_at = now()
  returning (xmax = 0) into crossed;
  delete from security_events where last_at < now() - interval '400 days';
  return crossed;
end $$;

create function security_events_list(p_days int)
returns table (kind text, ip text, failures int, accounts int, first_at timestamptz, last_at timestamptz)
language sql stable security definer set search_path = public as $$
  select kind, ip, failures, accounts, first_at, last_at from security_events
   where app_role() = 'platform_admin' and last_at > now() - make_interval(days => least(greatest(p_days, 1), 90))
   order by last_at desc limit 200
$$;

create function security_events_24h() returns bigint language sql stable security definer set search_path = public as $$
  select count(*) from security_events where last_at > now() - interval '24 hours'
$$;

revoke all on function security_failure(text, text, text, int), security_events_list(int), security_events_24h() from public;
grant execute on function security_failure(text, text, text, int), security_events_list(int), security_events_24h() to thelivu_app;
