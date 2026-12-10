-- 0009 Email: an outbox, staff password reset by email, alert emails to clinics,
-- and alerts for patients who stop playing.
--
-- Emails are written to email_outbox in the same transaction as the change that
-- causes them and a background worker sends them (ADR-0013). A request never waits
-- on a mail server, a failed send is retried, and nothing is lost if the API
-- restarts. The API role can add to the outbox but cannot read it; the worker uses
-- the two narrow functions below.

create table email_outbox (
  id               bigserial primary key,
  clinic_id        uuid references clinics(id),
  to_addr          citext not null,
  subject          text not null check (length(subject) <= 200 and subject !~ '[\r\n]'),
  body             text not null,
  kind             text not null check (kind in ('password_reset', 'alert', 'invoice')),
  created_at       timestamptz not null default now(),
  attempts         int not null default 0,
  next_attempt_at  timestamptz not null default now(),
  sent_at          timestamptz,
  last_error       text
);
create index on email_outbox (next_attempt_at) where sent_at is null;

alter table email_outbox enable row level security;
create policy email_outbox_insert on email_outbox for insert with check (app_role() <> 'none');
revoke all on email_outbox from thelivu_app;
grant insert on email_outbox to thelivu_app;
grant usage on sequence email_outbox_id_seq to thelivu_app;

-- Claim up to p_limit due emails. Each claim pushes the next attempt back (1, 2, 4
-- ... 60 minutes), so a crash mid-send retries later and two API instances never
-- send the same email (skip locked). After 8 attempts an email is left for an
-- operator to look at (docs/operations/SUPPORT.md).
create function outbox_claim(p_limit int)
returns table (id bigint, to_addr text, subject text, body text)
language sql security definer set search_path = public as $$
  update email_outbox o
     set attempts = o.attempts + 1,
         next_attempt_at = now() + make_interval(mins => least(60, power(2, o.attempts)::int))
   where o.id in (select e.id from email_outbox e
                   where e.sent_at is null and e.next_attempt_at <= now() and e.attempts < 8
                   order by e.id limit p_limit for update skip locked)
  returning o.id, o.to_addr::text, o.subject, o.body
$$;

-- Record the result. A sent password-reset email has its body (the link) wiped.
create function outbox_result(p_id bigint, p_error text)
returns void language sql security definer set search_path = public as $$
  update email_outbox
     set sent_at = case when p_error is null then now() end,
         last_error = left(p_error, 500),
         body = case when p_error is null and kind = 'password_reset' then '' else body end
   where id = p_id
$$;

-- Sent emails are kept 30 days for support questions ("did the reset email go?").
create function outbox_prune()
returns int language sql security definer set search_path = public as $$
  with gone as (delete from email_outbox where sent_at < now() - interval '30 days' returning 1)
  select count(*)::int from gone
$$;

-- ---------------------------------------------------------------- password reset
-- Only a SHA-256 of the token is stored: a copy of the database cannot be used to
-- reset anyone's password. Tokens are single-use and short-lived.
create table password_resets (
  token_hash  bytea primary key,
  staff_id    uuid not null references staff(id),
  created_at  timestamptz not null default now(),
  expires_at  timestamptz not null,
  used_at     timestamptz
);
create index on password_resets (staff_id, created_at);
alter table password_resets enable row level security;
revoke all on password_resets from thelivu_app;

-- Start a reset. Returns the person's name and clinic when a reset was created;
-- nothing for an unknown, disabled or suspended account, or after 3 requests in an
-- hour (so the form cannot be used to flood someone's inbox).
create function auth_staff_reset_request(p_email text, p_hash bytea, p_ttl interval)
returns table (name text, clinic_id uuid)
language plpgsql security definer set search_path = public as $$
#variable_conflict use_column
declare s record;
begin
  select st.id, st.name, st.clinic_id into s
    from staff st left join clinics c on c.id = st.clinic_id
   where st.email = p_email and st.disabled_at is null and (st.clinic_id is null or c.status = 'active');
  if not found then return; end if;
  if (select count(*) from password_resets r where r.staff_id = s.id and r.created_at > now() - interval '1 hour') >= 3 then
    return;
  end if;
  insert into password_resets (token_hash, staff_id, expires_at) values (p_hash, s.id, now() + p_ttl);
  insert into audit_log (actor_id, actor_role, clinic_id, action, entity, entity_id)
  values (s.id::text, 'system', s.clinic_id, 'password_reset_requested', 'staff', s.id::text);
  name := s.name; clinic_id := s.clinic_id;
  return next;
end $$;

-- Finish a reset: the token must be unused and unexpired. Sets the new password,
-- ends every existing sign-in, clears a lockout, and spends every other open reset
-- token of the same person. Two-factor stays on.
create function auth_staff_reset_complete(p_hash bytea, p_password_hash text)
returns boolean language plpgsql security definer set search_path = public as $$
declare sid uuid; cid uuid; r text;
begin
  update password_resets set used_at = now()
   where token_hash = p_hash and used_at is null and expires_at > now()
  returning staff_id into sid;
  if sid is null then return false; end if;
  -- Tokens carry whole seconds: ending sign-ins from the next second also ends one
  -- issued earlier in this same second.
  update staff set password_hash = p_password_hash, tokens_valid_after = date_trunc('second', now()) + interval '1 second',
                   failed_logins = 0, locked_until = null
   where id = sid and disabled_at is null
  returning clinic_id, role into cid, r;
  if not found then return false; end if;
  update password_resets set used_at = now() where staff_id = sid and used_at is null;
  insert into audit_log (actor_id, actor_role, clinic_id, action, entity, entity_id)
  values (sid::text, r, cid, 'password_reset', 'staff', sid::text);
  return true;
end $$;

-- ---------------------------------------------------------------- alert emails
-- Each clinic admin and clinician chooses whether alerts reach their inbox.
alter table staff add column notify_alerts boolean not null default true;

create function staff_set_own_notify(p_alerts boolean)
returns boolean language plpgsql security definer set search_path = public as $$
declare n int;
begin
  update staff set notify_alerts = p_alerts
   where id = nullif(current_setting('app.user_id', true), '')::uuid
     and role = current_setting('app.role', true) and disabled_at is null;
  get diagnostics n = row_count;
  return n = 1;
end $$;

-- Queue an alert email to every opted-in staff member of a clinic. Called inside the
-- transaction that raised the alert; a patient may only reach their own clinic.
create function outbox_alert(p_clinic uuid, p_subject text, p_body text)
returns int language plpgsql security definer set search_path = public as $$
declare n int;
begin
  if app_role() = 'patient' and p_clinic is distinct from app_clinic() then
    raise exception 'not your clinic' using errcode = '42501';
  end if;
  insert into email_outbox (clinic_id, to_addr, subject, body, kind)
  select p_clinic, s.email, p_subject, p_body, 'alert'
    from staff s join clinics c on c.id = s.clinic_id
   where s.clinic_id = p_clinic and s.notify_alerts and s.disabled_at is null and c.status = 'active';
  get diagnostics n = row_count;
  return n;
end $$;

-- ---------------------------------------------------------------- missed-days alerts
-- The schema has always had a 'missed_days' alert kind; this raises it. An active
-- patient enrolled at least p_days ago who has not played for p_days days (Asia/
-- Kolkata) gets one alert, and no second one while that alert is unacknowledged.
-- Returns one row per new alert so the caller can email the clinic.
create function raise_missed_day_alerts(p_days int)
returns table (clinic_id uuid, thelivu_id text, last_day date)
language plpgsql security definer set search_path = public as $$
#variable_conflict use_column
declare today date := (now() at time zone 'Asia/Kolkata')::date;
begin
  -- Every API instance runs this hourly; one at a time, so no patient gets two alerts.
  perform pg_advisory_xact_lock(hashtext('raise_missed_day_alerts'));
  return query
  with due as (
    select p.id, p.clinic_id, p.thelivu_id, (select max(d.day) from patient_days d where d.patient_id = p.id) as last_day
      from patients p join clinics c on c.id = p.clinic_id
     where p.status = 'active' and c.status = 'active'
       and (p.created_at at time zone 'Asia/Kolkata')::date <= today - p_days
       and not exists (select 1 from alerts a where a.patient_id = p.id and a.kind = 'missed_days' and a.acknowledged_at is null)
  ), ins as (
    insert into alerts (clinic_id, patient_id, kind, context)
    select d.clinic_id, d.id, 'missed_days',
           case when d.last_day is null then 'has not played since enrolment'
                else 'last played ' || to_char(d.last_day, 'YYYY-MM-DD') end
      from due d
     where d.last_day is null or d.last_day <= today - p_days
    returning alerts.patient_id
  )
  select d.clinic_id, d.thelivu_id, d.last_day from due d join ins on ins.patient_id = d.id;
end $$;

revoke all on function outbox_claim, outbox_result, outbox_prune, auth_staff_reset_request,
  auth_staff_reset_complete, staff_set_own_notify, outbox_alert, raise_missed_day_alerts from public;
grant execute on function outbox_claim, outbox_result, outbox_prune, auth_staff_reset_request,
  auth_staff_reset_complete, staff_set_own_notify, outbox_alert, raise_missed_day_alerts to thelivu_app;
