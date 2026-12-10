-- 0017 Operations: a record of the scheduled jobs (billing, retention, backups) and
-- one narrow function the monitoring endpoint reads (GAP G-046, G-047, G-065).

create table job_runs (
  id           bigserial primary key,
  job          text not null check (job in ('billing', 'retention', 'backup')),
  started_at   timestamptz not null default now(),
  finished_at  timestamptz,
  ok           boolean,
  detail       text not null default '' check (length(detail) <= 500)
);
create index on job_runs (job, started_at desc);
alter table job_runs enable row level security;
revoke all on job_runs from thelivu_app;

-- Called by the scheduler (`api jobs`) and the backup container.
-- The API's own role may record a run only as the scheduler (app.role = system);
-- the backup container connects as the database owner.
create function job_run_finish(p_job text, p_ok boolean, p_detail text, p_started timestamptz)
returns void language plpgsql security definer set search_path = public as $$
begin
  if session_user = 'thelivu_app' and app_role() <> 'system' then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  insert into job_runs (job, started_at, finished_at, ok, detail) values (p_job, p_started, now(), p_ok, left(coalesce(p_detail, ''), 500));
  delete from job_runs where started_at < now() - interval '400 days';
end $$;

-- Numbers for monitoring: no personal data, only counts, sizes and times.
create function ops_status()
returns table (outbox_queued int, outbox_failed int, alerts_open int, alerts_escalated int, db_bytes bigint,
               last_billing timestamptz, last_retention timestamptz, last_backup timestamptz, failed_jobs_24h int)
language sql security definer set search_path = public as $$
  select (select count(*)::int from email_outbox where sent_at is null and attempts < 8),
         (select count(*)::int from email_outbox where sent_at is null and attempts >= 8 and created_at > now() - interval '7 days'),
         (select count(*)::int from alerts where acknowledged_at is null),
         (select count(*)::int from alerts where acknowledged_at is null and escalation_level > 0),
         pg_database_size(current_database()),
         (select max(finished_at) from job_runs where job = 'billing' and ok),
         (select max(finished_at) from job_runs where job = 'retention' and ok),
         (select max(finished_at) from job_runs where job = 'backup' and ok),
         (select count(*)::int from job_runs where not ok and finished_at > now() - interval '24 hours')
$$;
revoke all on function job_run_finish, ops_status from public;
grant execute on function job_run_finish, ops_status to thelivu_app;
