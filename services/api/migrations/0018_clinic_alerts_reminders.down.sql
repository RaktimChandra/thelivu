drop function if exists billing_reminders_due(date);
alter table invoices drop column if exists reminders_sent;
drop function if exists clinic_set_missed_days(uuid, int);
drop function if exists raise_missed_day_alerts(int);
create function raise_missed_day_alerts(p_days int)
returns table (clinic_id uuid, thelivu_id text, last_day date)
language plpgsql security definer set search_path = public as $$
#variable_conflict use_column
declare today date := (now() at time zone 'Asia/Kolkata')::date;
begin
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
revoke all on function raise_missed_day_alerts(int) from public;
grant execute on function raise_missed_day_alerts(int) to thelivu_app;
alter table clinics drop column if exists missed_days;
