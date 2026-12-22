-- Alert emails follow need-to-know (G-075). Before this, every opted-in staff member
-- of the clinic was emailed about every alert, even when the clinic shows each
-- clinician only the patients assigned to them. Now an alert email goes to the clinic
-- administrators and to the clinicians who may see that patient: the same rule as
-- app_sees_patient() (0024), worked out for each recipient instead of the caller.

-- Who may see one patient: the clinic's administrators always; clinicians when the
-- clinic does not limit access, when they enrolled the patient, or when assigned.
create function staff_may_see_patient(p_staff uuid, p_patient uuid)
returns boolean language sql stable security definer set search_path = public as $$
  select exists (
    select 1 from staff s join patients p on p.clinic_id = s.clinic_id join clinics c on c.id = p.clinic_id
     where s.id = p_staff and p.id = p_patient
       and (s.role = 'clinic_admin' or not c.assigned_only or p.enrolled_by = s.id
            or exists (select 1 from patient_assignments a where a.patient_id = p.id and a.staff_id = s.id)))
$$;

drop function outbox_alert(uuid, text, text);
drop function outbox_alert_routine(uuid, text, text);

-- Urgent alerts ("not feeling well"): at once, to everyone who may see the patient.
create function outbox_alert(p_clinic uuid, p_thelivu_id text, p_subject text, p_body text)
returns int language plpgsql security definer set search_path = public as $$
declare n int; pid uuid;
begin
  if app_role() = 'patient' and p_clinic is distinct from app_clinic() then
    raise exception 'not your clinic' using errcode = '42501';
  end if;
  select id into pid from patients where clinic_id = p_clinic and thelivu_id = p_thelivu_id;
  if pid is null then
    raise exception 'no such patient in this clinic' using errcode = '42501';
  end if;
  insert into email_outbox (clinic_id, to_addr, subject, body, kind)
  select p_clinic, s.email, p_subject, p_body, 'alert'
    from staff s join clinics c on c.id = s.clinic_id
   where s.clinic_id = p_clinic and s.notify_alerts and s.disabled_at is null and c.status = 'active'
     and staff_may_see_patient(s.id, pid);
  get diagnostics n = row_count;
  return n;
end $$;

-- Routine alerts (missed days, results dropped): the same people, except those who
-- chose the morning digest (0028), which already applies this rule.
create function outbox_alert_routine(p_clinic uuid, p_thelivu_id text, p_subject text, p_body text)
returns int language plpgsql security definer set search_path = public as $$
declare n int; pid uuid;
begin
  if app_role() <> 'system' then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  select id into pid from patients where clinic_id = p_clinic and thelivu_id = p_thelivu_id;
  if pid is null then
    raise exception 'no such patient in this clinic' using errcode = '42501';
  end if;
  insert into email_outbox (clinic_id, to_addr, subject, body, kind)
  select p_clinic, s.email, p_subject, p_body, 'alert'
    from staff s join clinics c on c.id = s.clinic_id
   where s.clinic_id = p_clinic and s.notify_alerts and not s.alert_digest and s.disabled_at is null
     and c.status = 'active' and staff_may_see_patient(s.id, pid);
  get diagnostics n = row_count;
  return n;
end $$;

revoke all on function staff_may_see_patient(uuid, uuid), outbox_alert(uuid, text, text, text),
  outbox_alert_routine(uuid, text, text, text) from public;
grant execute on function outbox_alert(uuid, text, text, text), outbox_alert_routine(uuid, text, text, text) to thelivu_app;
