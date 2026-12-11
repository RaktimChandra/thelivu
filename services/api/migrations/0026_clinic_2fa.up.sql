-- 0026 Two-factor sign-in for every staff member of a clinic, not only its
-- administrators (GAP G-107). A clinic admin (or the owner) switches it on; it
-- applies from each person's next sign-in. The service-wide equivalent is
-- THELIVU_REQUIRE_STAFF_2FA=1.

alter table clinics add column require_2fa boolean not null default false;

-- Read at sign-in, before anyone is signed in (security definer: no caller yet).
create function clinic_requires_2fa(p_clinic uuid)
returns boolean language sql stable security definer set search_path = public as $$
  select coalesce((select require_2fa from clinics where id = p_clinic), false)
$$;

create function clinic_set_require_2fa(p_clinic uuid, p_on boolean)
returns boolean language plpgsql security definer set search_path = public as $$
declare n int;
begin
  if not (app_role() = 'platform_admin' or (app_role() = 'clinic_admin' and p_clinic = app_clinic())) then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  update clinics set require_2fa = p_on where id = p_clinic;
  get diagnostics n = row_count;
  if n > 0 then
    insert into audit_log (actor_id, actor_role, clinic_id, action, entity, entity_id)
    values (current_setting('app.user_id', true), app_role(), p_clinic, 'require_2fa:' || p_on::text, 'clinic', p_clinic::text);
  end if;
  return n > 0;
end $$;

revoke all on function clinic_requires_2fa(uuid), clinic_set_require_2fa(uuid, boolean) from public;
grant execute on function clinic_requires_2fa(uuid), clinic_set_require_2fa(uuid, boolean) to thelivu_app;
