-- 0028 A daily digest instead of one email per alert (GAP G-064).
--
-- A staff member can choose to get the routine alerts (stopped playing, results
-- dropped) as one email each morning at 8 IST instead of one by one. "I'm not
-- feeling well" is never held back: it always goes out at once, whatever the
-- choice, because it may need a call the same day. The digest names only Thelivu
-- IDs, like every alert email, and only patients the person may see (need-to-know).

alter table staff add column alert_digest boolean not null default false;
alter table staff add column last_digest_on date;

create function staff_set_own_digest(p_on boolean)
returns boolean language plpgsql security definer set search_path = public as $$
declare n int;
begin
  update staff set alert_digest = p_on
   where id = nullif(current_setting('app.user_id', true), '')::uuid
     and role = current_setting('app.role', true) and disabled_at is null;
  get diagnostics n = row_count;
  return n = 1;
end $$;

-- Routine alerts: like outbox_alert, but not to those who chose the digest.
create function outbox_alert_routine(p_clinic uuid, p_subject text, p_body text)
returns int language plpgsql security definer set search_path = public as $$
declare n int;
begin
  if app_role() <> 'system' then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  insert into email_outbox (clinic_id, to_addr, subject, body, kind)
  select p_clinic, s.email, p_subject, p_body, 'alert'
    from staff s join clinics c on c.id = s.clinic_id
   where s.clinic_id = p_clinic and s.notify_alerts and not s.alert_digest and s.disabled_at is null and c.status = 'active';
  get diagnostics n = row_count;
  return n;
end $$;

-- Each digest due now (from 08:00 IST, once a day): the person's address and the
-- open routine alerts of the last day for patients they may see. Marks them sent.
create function alert_digests_due(p_now timestamptz default now())
returns table (staff_id uuid, to_addr text, clinic_id uuid, items text[])
language plpgsql security definer set search_path = public as $$
#variable_conflict use_column
declare today date := (p_now at time zone 'Asia/Kolkata')::date;
begin
  if app_role() <> 'system' then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  if extract(hour from p_now at time zone 'Asia/Kolkata') < 8 then
    return;
  end if;
  return query
  with due as (
    update staff s set last_digest_on = today
     where s.alert_digest and s.notify_alerts and s.disabled_at is null and s.clinic_id is not null
       and (s.last_digest_on is null or s.last_digest_on < today)
    returning s.id, s.email::text, s.clinic_id, s.role
  )
  select d.id, d.email, d.clinic_id,
         array(select p.thelivu_id || ': ' || case a.kind when 'missed_days' then 'stopped playing' else 'results dropped' end
                 from alerts a join patients p on p.id = a.patient_id join clinics c on c.id = p.clinic_id
                where a.clinic_id = d.clinic_id and a.acknowledged_at is null and a.kind in ('missed_days', 'performance_drop')
                  and a.created_at > p_now - interval '24 hours'
                  and (d.role = 'clinic_admin' or not c.assigned_only or p.enrolled_by = d.id
                       or exists (select 1 from patient_assignments pa where pa.patient_id = p.id and pa.staff_id = d.id))
                order by a.created_at)
    from due d;
end $$;

revoke all on function staff_set_own_digest(boolean), outbox_alert_routine(uuid, text, text), alert_digests_due(timestamptz) from public;
grant execute on function staff_set_own_digest(boolean), outbox_alert_routine(uuid, text, text), alert_digests_due(timestamptz) to thelivu_app;
