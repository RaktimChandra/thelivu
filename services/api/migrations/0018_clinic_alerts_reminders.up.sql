-- 0018 Each clinic sets its own missed-days alert (GAP G-063), and overdue invoices
-- get reminder emails 7, 15 and 30 days after their due date (G-124).

-- ---------------------------------------------------------------- missed days per clinic
-- null = the server's THELIVU_MISSED_DAYS; 0 = off for this clinic.
alter table clinics add column missed_days int check (missed_days between 0 and 30);

-- A clinic admin sets their own clinic's value; the owner any clinic's.
create function clinic_set_missed_days(p_clinic uuid, p_days int)
returns boolean language plpgsql security definer set search_path = public as $$
declare n int;
begin
  if not (app_role() = 'platform_admin' or (app_role() = 'clinic_admin' and p_clinic = app_clinic())) then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  update clinics set missed_days = p_days where id = p_clinic;
  get diagnostics n = row_count;
  if n > 0 then
    insert into audit_log (actor_id, actor_role, clinic_id, action, entity, entity_id)
    values (current_setting('app.user_id', true), app_role(), p_clinic, 'missed_days:' || coalesce(p_days::text, 'default'), 'clinic', p_clinic::text);
  end if;
  return n > 0;
end $$;

-- Same as 0009, with each clinic's own threshold, which it now also returns (the
-- email states it).
drop function raise_missed_day_alerts(int);
create function raise_missed_day_alerts(p_days int)
returns table (clinic_id uuid, thelivu_id text, last_day date, days int)
language plpgsql security definer set search_path = public as $$
#variable_conflict use_column
declare today date := (now() at time zone 'Asia/Kolkata')::date;
begin
  perform pg_advisory_xact_lock(hashtext('raise_missed_day_alerts'));
  return query
  with due as (
    select p.id, p.clinic_id, p.thelivu_id, coalesce(c.missed_days, p_days) as days,
           (select max(d.day) from patient_days d where d.patient_id = p.id) as last_day
      from patients p join clinics c on c.id = p.clinic_id
     where p.status = 'active' and c.status = 'active' and coalesce(c.missed_days, p_days) > 0
       and (p.created_at at time zone 'Asia/Kolkata')::date <= today - coalesce(c.missed_days, p_days)
       and not exists (select 1 from alerts a where a.patient_id = p.id and a.kind = 'missed_days' and a.acknowledged_at is null)
  ), ins as (
    insert into alerts (clinic_id, patient_id, kind, context)
    select d.clinic_id, d.id, 'missed_days',
           case when d.last_day is null then 'has not played since enrolment'
                else 'last played ' || to_char(d.last_day, 'YYYY-MM-DD') end
      from due d
     where d.last_day is null or d.last_day <= today - d.days
    returning alerts.patient_id
  )
  select d.clinic_id, d.thelivu_id, d.last_day, d.days from due d join ins on ins.patient_id = d.id;
end $$;
revoke all on function raise_missed_day_alerts(int) from public;
grant execute on function raise_missed_day_alerts(int) to thelivu_app;

-- ---------------------------------------------------------------- overdue reminders
alter table invoices add column reminders_sent smallint not null default 0 check (reminders_sent between 0 and 3);

-- Invoices whose next reminder is due today: 7, 15 and 30 days after the due date,
-- each once, while something is still owed and the clinic has a billing email.
-- Marks them sent in the same statement, so a second run the same day finds nothing.
-- After downtime an invoice jumps straight to the reminder its lateness calls for:
-- one email, never three on consecutive days.
create function billing_reminders_due(p_today date)
returns table (invoice_id uuid, clinic_id uuid, clinic_name text, number text, to_addr text, balance bigint, due_on date, days_overdue int, n smallint)
language plpgsql security definer set search_path = public as $$
#variable_conflict use_column
begin
  if app_role() not in ('platform_admin', 'system') then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  perform pg_advisory_xact_lock(hashtext('billing_reminders_due'));
  return query
  with due as (
    select i.id, i.clinic_id, c.name, i.number, b.billing_email::text as addr, x.balance_paise, i.due_on,
           (p_today - i.due_on) as late, i.reminders_sent
      from invoices i
      join clinics c on c.id = i.clinic_id
      join billing_accounts b on b.clinic_id = i.clinic_id
      join invoice_balances x on x.invoice_id = i.id
     where i.status = 'issued' and x.balance_paise > 0 and b.billing_email is not null and c.status = 'active'
       and ((i.reminders_sent = 0 and p_today - i.due_on >= 7)
         or (i.reminders_sent = 1 and p_today - i.due_on >= 15)
         or (i.reminders_sent = 2 and p_today - i.due_on >= 30))
     for update of i
  ), upd as (
    update invoices i set reminders_sent = case when d.late >= 30 then 3 when d.late >= 15 then 2 else 1 end
      from due d where i.id = d.id returning i.id, i.reminders_sent
  )
  select d.id, d.clinic_id, d.name, d.number, d.addr, d.balance_paise, d.due_on, d.late, upd.reminders_sent
    from due d join upd on upd.id = d.id;
end $$;

revoke all on function clinic_set_missed_days, billing_reminders_due from public;
grant execute on function clinic_set_missed_days, billing_reminders_due to thelivu_app;
