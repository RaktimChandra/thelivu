-- Back to clinic-wide alert emails (0009, 0028).
drop function if exists outbox_alert(uuid, text, text, text);
drop function if exists outbox_alert_routine(uuid, text, text, text);
drop function if exists staff_may_see_patient(uuid, uuid);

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

revoke all on function outbox_alert(uuid, text, text), outbox_alert_routine(uuid, text, text) from public;
grant execute on function outbox_alert(uuid, text, text), outbox_alert_routine(uuid, text, text) to thelivu_app;
