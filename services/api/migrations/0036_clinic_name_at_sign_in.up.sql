-- The portal shows staff which clinic they are signed in to. At sign-in the request
-- has no clinic yet, so row-level security hides the clinics table; this returns the
-- one clinic's name and nothing else, and only the app may call it.
create function clinic_display_name(p_clinic uuid)
returns text language sql stable security definer set search_path = public as $$
  select coalesce((select name from clinics where id = p_clinic), '')
$$;

revoke all on function clinic_display_name(uuid) from public;
grant execute on function clinic_display_name(uuid) to thelivu_app;
