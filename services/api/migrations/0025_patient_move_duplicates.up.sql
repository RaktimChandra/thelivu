-- 0025 Moving a patient to another clinic (GAP G-086) and spotting duplicate
-- enrolments (G-087).

-- The owner moves a patient, with everything recorded about them, to another
-- clinic: when a patient changes hospital, or was enrolled at the wrong one. Their
-- care team is cleared (the new clinic assigns its own), their phone is signed out
-- (its token names the old clinic; they sign in again with the same Thelivu ID and
-- PIN), and both clinics' audit trails record the move.
create function patient_move(p_patient uuid, p_clinic uuid, p_reason text)
returns boolean language plpgsql security definer set search_path = public as $$
declare old uuid;
begin
  if app_role() <> 'platform_admin' then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  if length(trim(coalesce(p_reason, ''))) < 5 then
    raise exception 'give the reason for the move' using errcode = '22023';
  end if;
  select clinic_id into old from patients where id = p_patient for update;
  if old is null or not exists (select 1 from clinics where id = p_clinic and status = 'active') then
    return false;
  end if;
  if old = p_clinic then
    raise exception 'the patient is already at that clinic' using errcode = '22023';
  end if;
  update trials set clinic_id = p_clinic where patient_id = p_patient;
  update sessions set clinic_id = p_clinic where patient_id = p_patient;
  update app_events set clinic_id = p_clinic where patient_id = p_patient;
  update alerts set clinic_id = p_clinic where patient_id = p_patient;
  update consents set clinic_id = p_clinic where patient_id = p_patient;
  update module_overrides set clinic_id = p_clinic where patient_id = p_patient;
  update patient_days set clinic_id = p_clinic where patient_id = p_patient;
  delete from patient_assignments where patient_id = p_patient;
  update patients set clinic_id = p_clinic, enrolled_by = null, tokens_valid_after = now() where id = p_patient;
  insert into audit_log (actor_id, actor_role, clinic_id, action, entity, entity_id, detail)
  values (current_setting('app.user_id', true), app_role(), old, 'move_out', 'patient', p_patient::text, jsonb_build_object('to', p_clinic, 'reason', left(p_reason, 300))),
         (current_setting('app.user_id', true), app_role(), p_clinic, 'move_in', 'patient', p_patient::text, jsonb_build_object('from', old, 'reason', left(p_reason, 300)));
  return true;
end $$;

-- Patients of the caller's clinic with the same name (ignoring case, spaces and
-- dots) and birth year: probably the same person enrolled twice. Row-level
-- security applies (security invoker): only patients the caller can see.
create function patients_like(p_name text, p_birth_year int)
returns table (id uuid, thelivu_id text, display_name text, status text, enrolled_at timestamptz)
language sql stable security invoker set search_path = public as $$
  select p.id, p.thelivu_id, p.display_name, p.status, p.created_at from patients p
   where p.birth_year = p_birth_year and p.status <> 'erased'
     and regexp_replace(lower(p.display_name), '[\s.]', '', 'g') = regexp_replace(lower(p_name), '[\s.]', '', 'g')
   order by p.created_at limit 5
$$;

revoke all on function patient_move(uuid, uuid, text), patients_like(text, int) from public;
grant execute on function patient_move(uuid, uuid, text), patients_like(text, int) to thelivu_app;
