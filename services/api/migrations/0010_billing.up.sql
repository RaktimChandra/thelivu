-- 0010 Billing: what each clinic pays, GST invoices, and a patient limit.
--
-- Prices differ per clinic contract, so the fee lives on each clinic's billing
-- account rather than in a fixed price list. Invoices are tax documents: they are
-- numbered without gaps per Indian financial year, keep a copy of the buyer's and
-- seller's details as they were on the day of issue, and are never deleted (a
-- mistake is voided and a new invoice issued). Payments are recorded by the owner
-- (bank transfer or UPI reference); an online payment gateway is a later step that
-- needs the owner's merchant account (docs/ROADMAP-TO-PRODUCTION.md).
--
-- Not paying never locks patients out mid-treatment: billing only stops new
-- enrolments beyond the patient limit. Suspending a clinic stays a deliberate
-- decision of the owner (ADR-0014).

-- The owner's own details, printed on every invoice. One row.
create table platform_settings (
  id                 boolean primary key default true check (id),
  seller_name        text not null default '',
  seller_address     text not null default '',
  seller_gstin       text not null default '' check (seller_gstin = '' or seller_gstin ~ '^[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z][1-9A-Z]Z[0-9A-Z]$'),
  seller_state_code  text not null default '' check (seller_state_code ~ '^([0-9]{2})?$'),
  sac_code           text not null default '' check (sac_code ~ '^([0-9]{4,8})?$'),
  invoice_prefix     text not null default 'TLV' check (invoice_prefix ~ '^[A-Z]{2,4}$'),
  payment_terms_days int not null default 15 check (payment_terms_days between 0 and 90),
  payment_note       text not null default '' check (length(payment_note) <= 600),
  updated_at         timestamptz not null default now()
);
insert into platform_settings default values;

create table billing_accounts (
  clinic_id          uuid primary key references clinics(id),
  legal_name         text not null default '',
  address            text not null default '',
  state_code         text not null default '' check (state_code ~ '^([0-9]{2})?$'),
  gstin              text not null default '' check (gstin = '' or gstin ~ '^[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z][1-9A-Z]Z[0-9A-Z]$'),
  billing_email      citext,
  monthly_fee_paise  bigint not null default 0 check (monthly_fee_paise between 0 and 100000000000),
  cycle_months       int not null default 1 check (cycle_months in (1, 3, 6, 12)),
  gst_bp             int not null default 1800 check (gst_bp between 0 and 2800),   -- basis points: 1800 = 18%
  patient_limit      int check (patient_limit > 0),                                -- null = no limit
  next_period_start  date,                                                          -- first day not yet invoiced
  updated_at         timestamptz not null default now()
);

create table invoice_counters (
  fy    text primary key,     -- '2026-27'
  last  int not null
);

create table invoices (
  id              uuid primary key default gen_random_uuid(),
  clinic_id       uuid not null references clinics(id),
  number          text unique not null,            -- TLV/2627/00001 (at most 16 characters, as GST requires)
  period_start    date not null,
  period_end      date not null,                   -- inclusive
  subtotal_paise  bigint not null check (subtotal_paise >= 0),
  cgst_paise      bigint not null default 0,
  sgst_paise      bigint not null default 0,
  igst_paise      bigint not null default 0,
  total_paise     bigint not null,
  gst_bp          int not null,
  seller          jsonb not null,                   -- as on the day of issue
  buyer           jsonb not null,
  sac_code        text not null default '',
  status          text not null default 'issued' check (status in ('issued', 'paid', 'void')),
  issued_on       date not null,
  due_on          date not null,
  paid_on         date,
  payment_ref     text not null default '' check (length(payment_ref) <= 120),
  void_reason     text not null default '' check (length(void_reason) <= 300),
  created_at      timestamptz not null default now(),
  check (period_end >= period_start),
  check (total_paise = subtotal_paise + cgst_paise + sgst_paise + igst_paise),
  check ((status = 'paid') = (paid_on is not null))
);
create index on invoices (clinic_id, issued_on desc);

-- The owner manages billing; a clinic's admins can read their own account and invoices.
alter table platform_settings enable row level security;
alter table billing_accounts  enable row level security;
alter table invoice_counters  enable row level security;
alter table invoices          enable row level security;
create policy platform_settings_read on platform_settings for select using (app_role() in ('platform_admin', 'clinic_admin'));
create policy platform_settings_write on platform_settings for update using (app_is_platform()) with check (app_is_platform());
create policy billing_accounts_read on billing_accounts for select
  using (app_is_platform() or (app_role() = 'clinic_admin' and clinic_id = app_clinic()));
create policy billing_accounts_write on billing_accounts for all using (app_is_platform()) with check (app_is_platform());
create policy invoice_counters_owner on invoice_counters for all using (app_is_platform()) with check (app_is_platform());
create policy invoices_read on invoices for select
  using (app_is_platform() or (app_role() = 'clinic_admin' and clinic_id = app_clinic()));
create policy invoices_insert on invoices for insert with check (app_is_platform());
create policy invoices_update on invoices for update using (app_is_platform()) with check (app_is_platform());
revoke all on platform_settings, billing_accounts, invoice_counters, invoices from thelivu_app;
grant select, update on platform_settings to thelivu_app;
grant select, insert, update on billing_accounts, invoice_counters to thelivu_app;
grant select, insert, update on invoices to thelivu_app;

-- An issued invoice's amounts, parties and period never change; only its payment
-- state does (issued -> paid, issued -> void, paid -> issued if a payment bounced).
create function invoices_guard() returns trigger language plpgsql as $$
begin
  if (new.clinic_id, new.number, new.period_start, new.period_end, new.subtotal_paise, new.cgst_paise,
      new.sgst_paise, new.igst_paise, new.total_paise, new.gst_bp, new.seller, new.buyer, new.sac_code,
      new.issued_on, new.due_on)
     is distinct from
     (old.clinic_id, old.number, old.period_start, old.period_end, old.subtotal_paise, old.cgst_paise,
      old.sgst_paise, old.igst_paise, old.total_paise, old.gst_bp, old.seller, old.buyer, old.sac_code,
      old.issued_on, old.due_on) then
    raise exception 'an issued invoice cannot be changed; void it and issue a new one' using errcode = '55000';
  end if;
  if old.status = 'void' then
    raise exception 'a void invoice cannot be changed' using errcode = '55000';
  end if;
  return new;
end $$;
create trigger invoices_guard before update on invoices for each row execute function invoices_guard();

-- Every clinic gets a billing account (fee 0 until the owner sets the contract).
insert into billing_accounts (clinic_id, legal_name) select id, name from clinics;
create function clinics_billing_account() returns trigger
language plpgsql security definer set search_path = public as $$
begin
  insert into billing_accounts (clinic_id, legal_name) values (new.id, new.name) on conflict do nothing;
  return null;
end $$;
create trigger clinics_billing_account after insert on clinics for each row execute function clinics_billing_account();

-- Patient limit: checked in the database so no code path can enrol past it. Two
-- enrolments at once in the same clinic queue on an advisory lock. Withdrawn and
-- erased patients do not count.
create function patients_limit() returns trigger
language plpgsql security definer set search_path = public as $$
declare lim int; n int;
begin
  select patient_limit into lim from billing_accounts where clinic_id = new.clinic_id;
  if lim is null then return new; end if;
  perform pg_advisory_xact_lock(hashtext('patients_limit:' || new.clinic_id::text));
  select count(*) into n from patients where clinic_id = new.clinic_id and status in ('active', 'paused');
  if n >= lim then
    raise exception 'this clinic''s plan allows % active patients', lim using errcode = '53400';
  end if;
  return new;
end $$;
create trigger patients_limit before insert on patients for each row execute function patients_limit();
