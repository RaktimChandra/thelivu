-- Billing staff never see patients (row-level security), but they need to know how
-- many patients count against the plan. This gives the number and nothing else, to
-- the owner's team for any clinic and to a clinic's own staff for their clinic.
create function clinic_billable_patients(p_clinic uuid)
returns integer language plpgsql stable security definer set search_path = public as $$
begin
  if not (app_role() like 'platform\_%' or p_clinic = app_clinic()) then
    return 0;
  end if;
  return (select count(*) from patients where clinic_id = p_clinic and status in ('active', 'paused'))::int;
end
$$;

revoke all on function clinic_billable_patients(uuid) from public;
grant execute on function clinic_billable_patients(uuid) to thelivu_app;
