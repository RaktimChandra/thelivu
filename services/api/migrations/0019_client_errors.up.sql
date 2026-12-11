-- 0019 Error reports from patients' phones and staff browsers (GAP G-006, G-083).
--
-- Without these, an app that breaks for a patient is found only if they tell the
-- clinic. Reports carry no identity: no patient, staff member or clinic, only the
-- app version, platform, where in the app it happened and the error text, which the
-- API scrubs of anything that looks like an ID, email address or long number before
-- storing it. Identical errors are counted in one row per day.

create table client_errors (
  id          bigserial primary key,
  day         date not null default (now() at time zone 'Asia/Kolkata')::date,
  source      text not null check (source in ('app', 'portal')),
  app_version text not null default '' check (length(app_version) <= 20),
  platform    text not null default '' check (length(platform) <= 40),
  place       text not null default '' check (length(place) <= 200),
  message     text not null check (length(message) between 1 and 500),
  count       int not null default 1 check (count >= 1),
  first_at    timestamptz not null default now(),
  last_at     timestamptz not null default now(),
  unique (day, source, app_version, platform, place, message)
);
create index on client_errors (last_at desc);
alter table client_errors enable row level security;
revoke all on client_errors from thelivu_app;

-- Record a batch. Each row is capped at 1,000 a day per error and the table at
-- 2,000 new rows a day, so a broken or hostile client cannot fill the database.
create function client_errors_record(p_source text, p_version text, p_platform text, p_place text, p_message text, p_count int)
returns void language plpgsql security definer set search_path = public as $$
declare today date := (now() at time zone 'Asia/Kolkata')::date;
begin
  if (select count(*) from client_errors where day = today) >= 2000
     and not exists (select 1 from client_errors where day = today and source = p_source and app_version = p_version
                     and platform = p_platform and place = p_place and message = p_message) then
    return;
  end if;
  insert into client_errors (source, app_version, platform, place, message, count)
  values (p_source, p_version, p_platform, p_place, p_message, least(greatest(p_count, 1), 1000))
  on conflict (day, source, app_version, platform, place, message)
  do update set count = least(client_errors.count + least(greatest(excluded.count, 1), 1000), 1000000), last_at = now();
  delete from client_errors where day < today - 180;
end $$;

-- The owner's view: errors of the last p_days, most recent first.
create function client_errors_list(p_days int)
returns table (source text, app_version text, platform text, place text, message text, count bigint, first_at timestamptz, last_at timestamptz)
language sql security definer set search_path = public as $$
  select source, app_version, platform, place, message, sum(count)::bigint, min(first_at), max(last_at)
    from client_errors
   where app_role() = 'platform_admin' and day > (now() at time zone 'Asia/Kolkata')::date - least(greatest(p_days, 1), 90)
   group by source, app_version, platform, place, message
   order by max(last_at) desc limit 300
$$;

revoke all on function client_errors_record, client_errors_list from public;
grant execute on function client_errors_record, client_errors_list to thelivu_app;

-- Monitoring sees how many error reports arrived in the last 24 hours.
create function client_errors_24h() returns bigint language sql security definer set search_path = public as $$
  select coalesce(sum(count), 0)::bigint from client_errors where last_at > now() - interval '24 hours'
$$;
revoke all on function client_errors_24h from public;
grant execute on function client_errors_24h to thelivu_app;
