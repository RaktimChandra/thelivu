-- Back to three staff roles (0001). Staff with one of the new roles must be removed
-- or given another role first: a downgrade never deletes accounts by itself.
do $$
begin
  if exists (select 1 from staff where role in ('platform_support', 'platform_billing', 'clinic_viewer', 'clinic_billing')) then
    raise exception 'staff still have a role that 0034 added: change or remove them first';
  end if;
end $$;
drop trigger if exists staff_read_only on staff;
drop function if exists deny_read_only_staff_change();
do $$
declare t text;
begin
  foreach t in array array['alerts', 'app_events', 'billing_accounts', 'clinics', 'consents', 'credit_notes',
      'email_suppressions', 'invoice_counters', 'invoice_payments', 'invoices', 'legal_documents', 'module_overrides',
      'patient_assignments', 'patient_days', 'patients', 'platform_settings', 'research_export_people',
      'research_exports', 'research_pseudonyms', 'sessions', 'trials'] loop
    execute format('drop trigger if exists %I on %I', t || '_read_only', t);
  end loop;
end $$;
drop function if exists deny_read_only_change();
drop policy if exists staff_self_read on staff;
drop policy if exists clinics_billing_read on clinics;
drop policy if exists clinics_billing_write on clinics;

drop policy if exists billing_accounts_read on billing_accounts;
drop policy if exists billing_accounts_write on billing_accounts;
drop policy if exists invoice_counters_owner on invoice_counters;
drop policy if exists invoices_read on invoices;
drop policy if exists invoices_insert on invoices;
drop policy if exists invoices_update on invoices;
drop policy if exists invoice_payments_read on invoice_payments;
drop policy if exists invoice_payments_write on invoice_payments;
drop policy if exists credit_notes_read on credit_notes;
drop policy if exists credit_notes_insert on credit_notes;
create policy billing_accounts_read on billing_accounts for select
  using (app_is_platform() or (app_role() = 'clinic_admin' and clinic_id = app_clinic()));
create policy billing_accounts_write on billing_accounts for all using (app_is_platform()) with check (app_is_platform());
create policy invoice_counters_owner on invoice_counters for all using (app_is_platform()) with check (app_is_platform());
create policy invoices_read on invoices for select
  using (app_is_platform() or (app_role() = 'clinic_admin' and clinic_id = app_clinic()));
create policy invoices_insert on invoices for insert with check (app_is_platform());
create policy invoices_update on invoices for update using (app_is_platform()) with check (app_is_platform());
create policy invoice_payments_read on invoice_payments for select
  using (app_is_platform() or (app_role() = 'clinic_admin' and clinic_id = app_clinic()));
create policy invoice_payments_write on invoice_payments for all using (app_is_platform()) with check (app_is_platform());
create policy credit_notes_read on credit_notes for select
  using (app_is_platform() or (app_role() = 'clinic_admin' and clinic_id = app_clinic()));
create policy credit_notes_insert on credit_notes for insert with check (app_is_platform());

drop policy if exists platform_settings_read on platform_settings;
create policy platform_settings_read on platform_settings for select using (app_role() in ('platform_admin', 'clinic_admin'));
drop policy if exists platform_settings_write on platform_settings;
create policy platform_settings_write on platform_settings for update using (app_is_platform()) with check (app_is_platform());

drop policy if exists audit_read on audit_log;
create policy audit_read on audit_log for select
  using (app_is_platform() or (app_role() = 'clinic_admin' and clinic_id = app_clinic()));

drop policy if exists legal_docs_read on legal_documents;
create policy legal_docs_read on legal_documents for select
  using (app_is_platform() or (status = 'published' and app_role() in ('clinic_admin', 'clinician', 'patient')));
drop policy if exists legal_acc_insert on legal_acceptances;
create policy legal_acc_insert on legal_acceptances for insert with check (
  accepted_by = nullif(current_setting('app.user_id', true), '')::uuid and (
    (party = 'patient' and app_role() = 'patient' and party_id = app_patient() and clinic_id = app_clinic())
    or (party = 'staff' and app_role() in ('clinic_admin', 'clinician') and party_id = accepted_by and clinic_id = app_clinic())
    or (party = 'clinic' and app_role() = 'clinic_admin' and party_id = app_clinic() and clinic_id = app_clinic())));
drop policy if exists legal_acc_read on legal_acceptances;
create policy legal_acc_read on legal_acceptances for select
  using (app_is_platform() or app_is_staff_of(clinic_id)
         or (app_role() = 'patient' and party = 'patient' and party_id = app_patient()));


create or replace function auth_session_ok(p_role text, p_sub text, p_iat bigint)
returns boolean language sql stable security definer set search_path = public as $$
  select case
    when p_role = 'patient' then exists (
      select 1 from patients p join clinics c on c.id = p.clinic_id
      where p.id = p_sub::uuid and p.status = 'active' and c.status = 'active'
        and (p.tokens_valid_after is null or to_timestamp(p_iat) >= p.tokens_valid_after))
    when p_role in ('platform_admin', 'clinic_admin', 'clinician') then exists (
      select 1 from staff s left join clinics c on c.id = s.clinic_id
      where s.id = p_sub::uuid and s.role = p_role and s.disabled_at is null
        and (s.clinic_id is null or c.status = 'active')
        and (s.tokens_valid_after is null or to_timestamp(p_iat) >= s.tokens_valid_after))
    else false
  end
$$;

create or replace function app_may_see_arm() returns boolean
language sql stable security definer set search_path = public as $$
  select case
    when app_role() = 'platform_admin' then true
    when app_role() in ('clinic_admin', 'clinician') then coalesce(
      (select s.unblinded from staff s where s.id = nullif(current_setting('app.user_id', true), '')::uuid and s.disabled_at is null), false)
    else false
  end
$$;

create or replace function app_may_see_identity() returns boolean
language sql stable security definer set search_path = public as $$
  select case
    when app_role() in ('clinic_admin', 'clinician', 'patient') then true
    when app_role() = 'platform_admin' then coalesce((select owner_sees_identity from platform_settings), false)
    else false
  end
$$;

create or replace function app_sees_patient(p_clinic uuid, p_patient uuid, p_enrolled_by uuid)
returns boolean language sql stable security definer set search_path = public as $$
  select case
    when app_role() = 'platform_admin' then true
    when app_role() = 'clinic_admin' then p_clinic = app_clinic()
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
   where r.patient_id = p_patient and (app_role() = 'platform_admin' or (app_role() in ('clinic_admin', 'clinician') and p.clinic_id = app_clinic()))
   order by e.at desc
$$;

create or replace function app_is_staff_of(c uuid) returns boolean language sql stable as
  $$ select app_role() in ('clinic_admin', 'clinician') and c = app_clinic() $$;
create or replace function app_is_platform() returns boolean language sql stable as
  $$ select app_role() = 'platform_admin' $$;
drop function if exists app_is_read_only();
drop function if exists app_sees_billing(uuid);
drop function if exists app_writes_billing();

alter table staff drop constraint staff_check;
alter table staff add constraint staff_check check ((role = 'platform_admin') = (clinic_id is null));
alter table staff drop constraint staff_role_check;
alter table staff add constraint staff_role_check check (role in ('platform_admin', 'clinic_admin', 'clinician'));

