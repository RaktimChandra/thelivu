-- Four more staff roles (G-076, G-100, G-135).
--
--   platform_admin    the owner: everything (unchanged)
--   platform_support  the owner's support staff: reads what the owner reads, except
--                     billing; changes nothing
--   platform_billing  the owner's accounts staff: clinics' names, plans, invoices,
--                     payments and credit notes; never patient data
--   clinic_admin      unchanged
--   clinician         unchanged
--   clinic_viewer     read-only (supervisor, auditor, monitor): sees the clinic's
--                     patients and audit trail; changes nothing
--   clinic_billing    a clinic's accounts staff: their clinic's invoices only; never
--                     patient data
--
-- "Changes nothing" is enforced twice: the API routes do not admit the read-only
-- roles to any writing request, and a trigger on every clinical and billing table
-- refuses a change made under a read-only role (deny_read_only_change).

alter table staff drop constraint staff_role_check;
alter table staff add constraint staff_role_check check (role in
  ('platform_admin', 'platform_support', 'platform_billing', 'clinic_admin', 'clinician', 'clinic_viewer', 'clinic_billing'));
-- Owner roles have no clinic; clinic roles have one.
alter table staff drop constraint staff_check;
alter table staff add constraint staff_check check ((role like 'platform\_%') = (clinic_id is null));

-- ---------------------------------------------------------------- central helpers
-- Staff who may read a clinic's clinical data. The billing roles may not.
create or replace function app_is_staff_of(c uuid) returns boolean language sql stable as
  $$ select app_role() in ('clinic_admin', 'clinician', 'clinic_viewer') and c = app_clinic() $$;

-- The owner's side with access to clinical data: the owner, and support (read-only).
create or replace function app_is_platform() returns boolean language sql stable as
  $$ select app_role() in ('platform_admin', 'platform_support') $$;

create function app_is_read_only() returns boolean language sql stable as
  $$ select app_role() in ('platform_support', 'clinic_viewer') $$;

-- Who may read a clinic's invoices: the owner and the owner's billing staff for all
-- clinics; a clinic's administrator and billing staff for their own clinic.
create function app_sees_billing(c uuid) returns boolean language sql stable as
  $$ select app_role() in ('platform_admin', 'platform_billing')
         or (app_role() in ('clinic_admin', 'clinic_billing') and c = app_clinic()) $$;

-- Who may change billing: the owner and the owner's billing staff.
create function app_writes_billing() returns boolean language sql stable as
  $$ select app_role() in ('platform_admin', 'platform_billing') $$;

-- ---------------------------------------------------------------- read-only, enforced
create function deny_read_only_change() returns trigger language plpgsql as $$
begin
  if app_is_read_only() then
    raise exception 'read-only role: % on % refused', tg_op, tg_table_name using errcode = '42501';
  end if;
  return null;
end $$;

do $$
declare t text;
begin
  foreach t in array array['alerts', 'app_events', 'billing_accounts', 'clinics', 'consents', 'credit_notes',
      'email_suppressions', 'invoice_counters', 'invoice_payments', 'invoices', 'legal_documents', 'module_overrides',
      'patient_assignments', 'patient_days', 'patients', 'platform_settings', 'research_export_people',
      'research_exports', 'research_pseudonyms', 'sessions', 'trials'] loop
    execute format('create trigger %I before insert or update or delete on %I for each statement execute function deny_read_only_change()',
                   t || '_read_only', t);
  end loop;
end $$;

-- Staff rows: a read-only person may change only their own row (password, two-step
-- sign-in, name), never anyone else's, and may not add or remove anyone.
create function deny_read_only_staff_change() returns trigger language plpgsql as $$
begin
  if app_is_read_only() and (tg_op <> 'UPDATE' or old.id is distinct from nullif(current_setting('app.user_id', true), '')::uuid
                             or new.role is distinct from old.role or new.clinic_id is distinct from old.clinic_id) then
    raise exception 'read-only role: % on staff refused', tg_op using errcode = '42501';
  end if;
  return case tg_op when 'DELETE' then old else new end;
end $$;
create trigger staff_read_only before insert or update or delete on staff
  for each row execute function deny_read_only_staff_change();

-- Everyone may read their own staff row (the billing roles are not "staff of" their
-- clinic for clinical data, but still need their own account).
create policy staff_self_read on staff for select
  using (id = nullif(current_setting('app.user_id', true), '')::uuid);

-- ---------------------------------------------------------------- billing tables
drop policy billing_accounts_read on billing_accounts;
drop policy billing_accounts_write on billing_accounts;
drop policy invoice_counters_owner on invoice_counters;
drop policy invoices_read on invoices;
drop policy invoices_insert on invoices;
drop policy invoices_update on invoices;
drop policy invoice_payments_read on invoice_payments;
drop policy invoice_payments_write on invoice_payments;
drop policy credit_notes_read on credit_notes;
drop policy credit_notes_insert on credit_notes;
create policy billing_accounts_read on billing_accounts for select using (app_sees_billing(clinic_id));
create policy billing_accounts_write on billing_accounts for all using (app_writes_billing()) with check (app_writes_billing());
create policy invoice_counters_owner on invoice_counters for all using (app_writes_billing()) with check (app_writes_billing());
create policy invoices_read on invoices for select using (app_sees_billing(clinic_id));
create policy invoices_insert on invoices for insert with check (app_writes_billing());
create policy invoices_update on invoices for update using (app_writes_billing()) with check (app_writes_billing());
create policy invoice_payments_read on invoice_payments for select using (app_sees_billing(clinic_id));
create policy invoice_payments_write on invoice_payments for all using (app_writes_billing()) with check (app_writes_billing());
create policy credit_notes_read on credit_notes for select using (app_sees_billing(clinic_id));
create policy credit_notes_insert on credit_notes for insert with check (app_writes_billing());

-- The owner's billing staff read every clinic's name and plan (for invoices) and may
-- change a clinic's billing details; the clinics_admin policy still guards the rest
-- through the API.
create policy clinics_billing_read on clinics for select using (app_role() = 'platform_billing');
create policy clinics_billing_write on clinics for update using (app_role() = 'platform_billing') with check (app_role() = 'platform_billing');

drop policy platform_settings_read on platform_settings;
create policy platform_settings_read on platform_settings for select
  using (app_role() in ('platform_admin', 'platform_support', 'platform_billing', 'clinic_admin', 'clinic_billing'));
drop policy platform_settings_write on platform_settings;
create policy platform_settings_write on platform_settings for update
  using (app_role() = 'platform_admin') with check (app_role() = 'platform_admin');

-- ---------------------------------------------------------------- audit trail
-- A clinic's read-only viewer is often its auditor: they may read its audit trail.
drop policy audit_read on audit_log;
create policy audit_read on audit_log for select
  using (app_is_platform() or (app_role() in ('clinic_admin', 'clinic_viewer') and clinic_id = app_clinic()));

-- ---------------------------------------------------------------- legal documents
-- Every staff member accepts the staff terms before using the portal.
drop policy legal_docs_read on legal_documents;
create policy legal_docs_read on legal_documents for select
  using (app_is_platform() or app_role() = 'platform_billing'
         or (status = 'published' and app_role() in ('clinic_admin', 'clinician', 'clinic_viewer', 'clinic_billing', 'patient')));
drop policy legal_acc_insert on legal_acceptances;
create policy legal_acc_insert on legal_acceptances for insert with check (
  accepted_by = nullif(current_setting('app.user_id', true), '')::uuid and (
    (party = 'patient' and app_role() = 'patient' and party_id = app_patient() and clinic_id = app_clinic())
    or (party = 'staff' and app_role() in ('clinic_admin', 'clinician', 'clinic_viewer', 'clinic_billing') and party_id = accepted_by and clinic_id = app_clinic())
    or (party = 'clinic' and app_role() = 'clinic_admin' and party_id = app_clinic() and clinic_id = app_clinic())));
drop policy legal_acc_read on legal_acceptances;
create policy legal_acc_read on legal_acceptances for select
  using (app_is_platform() or app_is_staff_of(clinic_id)
         or (party = 'staff' and party_id = nullif(current_setting('app.user_id', true), '')::uuid)
         or (app_role() = 'patient' and party = 'patient' and party_id = app_patient()));

-- ---------------------------------------------------------------- role-listing functions
create or replace function auth_session_ok(p_role text, p_sub text, p_iat bigint)
returns boolean language sql stable security definer set search_path = public as $$
  select case
    when p_role = 'patient' then exists (
      select 1 from patients p join clinics c on c.id = p.clinic_id
      where p.id = p_sub::uuid and p.status = 'active' and c.status = 'active'
        and (p.tokens_valid_after is null or to_timestamp(p_iat) >= p.tokens_valid_after))
    when p_role in ('platform_admin', 'platform_support', 'platform_billing', 'clinic_admin', 'clinician', 'clinic_viewer', 'clinic_billing') then exists (
      select 1 from staff s left join clinics c on c.id = s.clinic_id
      where s.id = p_sub::uuid and s.role = p_role and s.disabled_at is null
        and (s.clinic_id is null or c.status = 'active')
        and (s.tokens_valid_after is null or to_timestamp(p_iat) >= s.tokens_valid_after))
    else false
  end
$$;

-- Study arms: the owner, and clinic staff who are unblinded. Support staff: never.
create or replace function app_may_see_arm() returns boolean
language sql stable security definer set search_path = public as $$
  select case
    when app_role() = 'platform_admin' then true
    when app_role() in ('clinic_admin', 'clinician', 'clinic_viewer') then coalesce(
      (select s.unblinded from staff s where s.id = nullif(current_setting('app.user_id', true), '')::uuid and s.disabled_at is null), false)
    else false
  end
$$;

-- Names: clinic staff with clinical access; the owner and support only if switched on.
create or replace function app_may_see_identity() returns boolean
language sql stable security definer set search_path = public as $$
  select case
    when app_role() in ('clinic_admin', 'clinician', 'clinic_viewer', 'patient') then true
    when app_role() in ('platform_admin', 'platform_support') then coalesce((select owner_sees_identity from platform_settings), false)
    else false
  end
$$;

-- Need-to-know (0024): a viewer sees the whole clinic, like its administrator.
create or replace function app_sees_patient(p_clinic uuid, p_patient uuid, p_enrolled_by uuid)
returns boolean language sql stable security definer set search_path = public as $$
  select case
    when app_role() in ('platform_admin', 'platform_support') then true
    when app_role() in ('clinic_admin', 'clinic_viewer') then p_clinic = app_clinic()
    when app_role() = 'clinician' then p_clinic = app_clinic() and (
         not coalesce((select assigned_only from clinics where id = p_clinic), false)
      or p_enrolled_by = nullif(current_setting('app.user_id', true), '')::uuid
      or exists (select 1 from patient_assignments a
                  where a.patient_id = p_patient and a.staff_id = nullif(current_setting('app.user_id', true), '')::uuid))
    else false end
$$;

create or replace function patient_research_exports(p_patient uuid)
returns table (id bigint, at timestamptz, purpose text, recipient text)
language sql stable security definer set search_path = public as $$
  select e.id, e.at, e.purpose, e.recipient
    from research_exports e join research_export_people x on x.export_id = e.id
    join research_pseudonyms r on r.pseudonym = x.pseudonym
    join patients p on p.id = r.patient_id
   where r.patient_id = p_patient and (app_role() in ('platform_admin', 'platform_support')
         or (app_role() in ('clinic_admin', 'clinician', 'clinic_viewer') and p.clinic_id = app_clinic()))
   order by e.at desc
$$;

revoke all on function app_is_read_only(), app_sees_billing(uuid), app_writes_billing() from public;
grant execute on function app_is_read_only(), app_sees_billing(uuid), app_writes_billing() to thelivu_app;
