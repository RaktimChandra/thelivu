-- 0014 Staff invitations and admin-sent reset links (GAP G-097, G-019), last
-- sign-in for access reviews (G-099), escalation of safety alerts nobody has
-- followed up (G-061), and email health: bounces and complaints stop further
-- sends, and the owner sees failing emails (G-057, G-058).

-- ---------------------------------------------------------------- staff
alter table staff add column last_sign_in_at timestamptz;
alter table staff add column invited_at timestamptz;

-- A successful sign-in (password and, when on, the authenticator code) is recorded.
create or replace function auth_staff_result(p_id uuid, p_ok boolean)
returns void language plpgsql security definer set search_path = public as $$
begin
  if p_ok then
    update staff set failed_logins = 0, locked_until = null, last_sign_in_at = now() where id = p_id;
  else
    update staff set failed_logins = failed_logins + 1,
      locked_until = case when failed_logins + 1 >= 5 then now() + interval '15 minutes' else locked_until end
    where id = p_id;
  end if;
end $$;

alter table email_outbox drop constraint email_outbox_kind_check;
alter table email_outbox add constraint email_outbox_kind_check
  check (kind in ('password_reset', 'invite', 'alert', 'escalation', 'invoice'));

-- An admin sends a set-password link to a colleague: a new invitee, or someone
-- who cannot use "Forgot password" (for example their mailbox rules hide it, or
-- they ask in person). A clinic admin may do this for their own clinic's staff
-- only; the owner for anyone. The person chooses the password; the admin never
-- sees it. Same limit as the public form: 3 links an hour per person.
create function staff_issue_reset(p_staff uuid, p_hash bytea, p_ttl interval)
returns table (name text, email text, clinic_id uuid)
language plpgsql security definer set search_path = public as $$
#variable_conflict use_column
declare s record;
begin
  if app_role() not in ('platform_admin', 'clinic_admin') then
    raise exception 'only administrators send set-password links' using errcode = '42501';
  end if;
  select st.id, st.name, st.email::text as email, st.clinic_id, st.role into s
    from staff st left join clinics c on c.id = st.clinic_id
   where st.id = p_staff and st.disabled_at is null and (st.clinic_id is null or c.status = 'active');
  if not found or (app_role() = 'clinic_admin' and (s.clinic_id is distinct from app_clinic() or s.role = 'platform_admin')) then
    return;
  end if;
  if (select count(*) from password_resets r where r.staff_id = s.id and r.created_at > now() - interval '1 hour') >= 3 then
    raise exception 'three links were sent in the last hour; try again later' using errcode = 'TL429';
  end if;
  insert into password_resets (token_hash, staff_id, expires_at) values (p_hash, s.id, now() + p_ttl);
  insert into audit_log (actor_id, actor_role, clinic_id, action, entity, entity_id)
  values (current_setting('app.user_id', true), app_role(), s.clinic_id, 'password_link_sent', 'staff', s.id::text);
  name := s.name; email := s.email; clinic_id := s.clinic_id;
  return next;
end $$;

-- The set-password link of an invitation is spent like a reset link, and its
-- body is wiped once sent.
create or replace function outbox_result(p_id bigint, p_error text)
returns void language sql security definer set search_path = public as $$
  update email_outbox
     set sent_at = case when p_error is null then now() end,
         last_error = left(p_error, 500),
         body = case when p_error is null and kind in ('password_reset', 'invite') then '' else body end
   where id = p_id
$$;

-- ---------------------------------------------------------------- email health
-- An address that bounced hard or complained is not sent to again until the owner
-- clears it (Amazon SES suspends senders that keep mailing such addresses).
create table email_suppressions (
  addr        citext primary key,
  reason      text not null check (reason in ('bounce', 'complaint', 'manual')),
  detail      text not null default '' check (length(detail) <= 500),
  created_at  timestamptz not null default now()
);
alter table email_suppressions enable row level security;
revoke all on email_suppressions from thelivu_app;

create function mail_suppress(p_addr text, p_reason text, p_detail text)
returns void language plpgsql security definer set search_path = public as $$
begin
  if app_role() not in ('system', 'platform_admin') then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  insert into email_suppressions (addr, reason, detail) values (lower(trim(p_addr)), p_reason, left(coalesce(p_detail, ''), 500))
  on conflict (addr) do update set reason = excluded.reason, detail = excluded.detail, created_at = now();
  insert into audit_log (actor_id, actor_role, action, entity, entity_id)
  values (coalesce(nullif(current_setting('app.user_id', true), ''), 'mail'), app_role(), 'suppress:' || p_reason, 'email', lower(trim(p_addr)));
end $$;

create function mail_unsuppress(p_addr text)
returns boolean language plpgsql security definer set search_path = public as $$
declare n int;
begin
  if app_role() <> 'platform_admin' then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  delete from email_suppressions where addr = lower(trim(p_addr));
  get diagnostics n = row_count;
  if n > 0 then
    insert into audit_log (actor_id, actor_role, action, entity, entity_id)
    values (current_setting('app.user_id', true), app_role(), 'unsuppress', 'email', lower(trim(p_addr)));
  end if;
  return n > 0;
end $$;

-- Claim due emails as before; an email to a suppressed address is set aside
-- (attempts = 8, so it is never claimed) with the reason, instead of being sent.
create or replace function outbox_claim(p_limit int)
returns table (id bigint, to_addr text, subject text, body text)
language plpgsql security definer set search_path = public as $$
begin
  update email_outbox o
     set attempts = 8, last_error = 'not sent: address suppressed (' || s.reason || ')'
    from email_suppressions s
   where o.sent_at is null and o.attempts < 8 and o.to_addr = s.addr;
  return query
  update email_outbox o
     set attempts = o.attempts + 1,
         next_attempt_at = now() + make_interval(mins => least(60, power(2, o.attempts)::int))
   where o.id in (select e.id from email_outbox e
                   where e.sent_at is null and e.next_attempt_at <= now() and e.attempts < 8
                   order by e.id limit p_limit for update skip locked)
  returning o.id, o.to_addr::text, o.subject, o.body;
end $$;

-- What the owner sees: queued, retrying and given-up emails, and suppressions.
create function mail_health()
returns table (queued int, retrying int, failed int, suppressed int, oldest_queued timestamptz)
language sql security definer set search_path = public as $$
  select (select count(*)::int from email_outbox where sent_at is null and attempts < 8 and last_error is null),
         (select count(*)::int from email_outbox where sent_at is null and attempts < 8 and last_error is not null),
         (select count(*)::int from email_outbox where sent_at is null and attempts >= 8 and created_at > now() - interval '30 days'),
         (select count(*)::int from email_suppressions),
         (select min(created_at) from email_outbox where sent_at is null and attempts < 8)
   where app_role() = 'platform_admin'
$$;

-- The given-up and retrying emails, newest first. The body is never returned (it
-- may hold a set-password link).
create function mail_problems(p_limit int)
returns table (id bigint, to_addr text, kind text, created_at timestamptz, attempts int, last_error text, suppressed text)
language sql security definer set search_path = public as $$
  select o.id, o.to_addr::text, o.kind, o.created_at, o.attempts, coalesce(o.last_error, ''), s.reason
    from email_outbox o left join email_suppressions s on s.addr = o.to_addr
   where app_role() = 'platform_admin' and o.sent_at is null and o.last_error is not null
     and o.created_at > now() - interval '30 days'
   order by o.id desc limit least(greatest(p_limit, 1), 200)
$$;

-- Send a given-up email again (after fixing the address, the relay or a suppression).
-- Set-password links are not resent: they may have expired; send a new one instead.
create function mail_retry(p_id bigint)
returns boolean language plpgsql security definer set search_path = public as $$
declare n int;
begin
  if app_role() <> 'platform_admin' then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  update email_outbox set attempts = 0, next_attempt_at = now(), last_error = null
   where id = p_id and sent_at is null and kind not in ('password_reset', 'invite')
     and not exists (select 1 from email_suppressions s where s.addr = email_outbox.to_addr);
  get diagnostics n = row_count;
  if n > 0 then
    insert into audit_log (actor_id, actor_role, action, entity, entity_id)
    values (current_setting('app.user_id', true), app_role(), 'retry', 'email', p_id::text);
  end if;
  return n > 0;
end $$;

-- ---------------------------------------------------------------- alert escalation
-- An alert that nobody has followed up within p_hours goes to the clinic's
-- administrators (level 1, whatever their email setting); after twice that, to the
-- owner (level 2), who sees the patient's pseudonym only. Each step happens once.
alter table alerts add column escalation_level smallint not null default 0 check (escalation_level between 0 and 2);
alter table alerts add column escalated_at timestamptz;
create index alerts_open_escalation on alerts (created_at) where acknowledged_at is null and escalation_level < 2;

create function escalate_alerts(p_hours int)
returns table (alert_id bigint, level smallint, clinic_id uuid, clinic_name text, kind text, patient_label text, hours_open int)
language plpgsql security definer set search_path = public as $$
#variable_conflict use_column
begin
  if app_role() <> 'system' then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  perform pg_advisory_xact_lock(hashtext('escalate_alerts'));
  return query
  with due as (
    select a.id, a.clinic_id, a.kind, a.patient_id, a.created_at,
           case when a.escalation_level = 0 then 1 else 2 end::smallint as next_level
      from alerts a join clinics c on c.id = a.clinic_id
     where a.acknowledged_at is null and c.status = 'active' and p_hours > 0
       and ((a.escalation_level = 0 and a.created_at <= now() - make_interval(hours => p_hours))
         or (a.escalation_level = 1 and a.created_at <= now() - make_interval(hours => 2 * p_hours)))
     order by a.id
     limit 500
  ), upd as (
    update alerts a set escalation_level = d.next_level, escalated_at = now()
      from due d where a.id = d.id
    returning a.id
  ), aud as (
    insert into audit_log (actor_id, actor_role, clinic_id, action, entity, entity_id)
    select 'system', 'system', d.clinic_id, 'escalated:' || d.next_level, 'alert', d.id::text from due d
    returning 1
  )
  select d.id, d.next_level, d.clinic_id, c.name, d.kind,
         case when d.next_level = 1 then p.thelivu_id else patient_pseudonym(p.id) end,
         (extract(epoch from now() - d.created_at) / 3600)::int
    from due d join upd on upd.id = d.id join clinics c on c.id = d.clinic_id join patients p on p.id = d.patient_id;
end $$;

-- Queue one escalation email: level 1 to the clinic's active administrators,
-- level 2 to every active owner account.
create function outbox_escalation(p_clinic uuid, p_level int, p_subject text, p_body text)
returns int language plpgsql security definer set search_path = public as $$
declare n int;
begin
  if app_role() <> 'system' then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  insert into email_outbox (clinic_id, to_addr, subject, body, kind)
  select p_clinic, s.email, p_subject, p_body, 'escalation'
    from staff s
   where s.disabled_at is null
     and ((p_level = 1 and s.clinic_id = p_clinic and s.role = 'clinic_admin')
       or (p_level = 2 and s.role = 'platform_admin'));
  get diagnostics n = row_count;
  return n;
end $$;

revoke all on function staff_issue_reset, mail_suppress, mail_unsuppress, mail_health, mail_problems, mail_retry,
  escalate_alerts, outbox_escalation from public;
grant execute on function staff_issue_reset, mail_suppress, mail_unsuppress, mail_health, mail_problems, mail_retry,
  escalate_alerts, outbox_escalation to thelivu_app;

create function mail_suppression_list(p_limit int)
returns table (addr text, reason text, detail text, created_at timestamptz)
language sql security definer set search_path = public as $$
  select s.addr::text, s.reason, s.detail, s.created_at from email_suppressions s
   where app_role() = 'platform_admin' order by s.created_at desc limit least(greatest(p_limit, 1), 500)
$$;
revoke all on function mail_suppression_list from public;
grant execute on function mail_suppression_list to thelivu_app;
