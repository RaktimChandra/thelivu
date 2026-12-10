-- 0016 Billing as hospitals pay: purchase-order numbers on invoices (GAP G-131),
-- part payments and tax deducted at source (G-122), credit notes (G-121), and the
-- balances that revenue reports and the overview read (G-132).
--
-- An invoice is settled when payments received, plus TDS the hospital deducted and
-- will deposit with the income-tax department, plus credit notes, reach its total.
-- Every payment and credit note is its own row; nothing about an issued invoice
-- changes except its payment state, which follows from those rows.

alter table billing_accounts add column po_number text not null default '' check (length(po_number) <= 60);
alter table invoices add column po_number text not null default '' check (length(po_number) <= 60);

-- The PO number is printed on the invoice: like the amounts, it never changes after issue.
create or replace function invoices_guard() returns trigger language plpgsql as $$
begin
  if (new.clinic_id, new.number, new.period_start, new.period_end, new.subtotal_paise, new.cgst_paise,
      new.sgst_paise, new.igst_paise, new.total_paise, new.gst_bp, new.seller, new.buyer, new.sac_code,
      new.issued_on, new.due_on, new.po_number)
     is distinct from
     (old.clinic_id, old.number, old.period_start, old.period_end, old.subtotal_paise, old.cgst_paise,
      old.sgst_paise, old.igst_paise, old.total_paise, old.gst_bp, old.seller, old.buyer, old.sac_code,
      old.issued_on, old.due_on, old.po_number) then
    raise exception 'an issued invoice cannot be changed; void it and issue a new one' using errcode = '55000';
  end if;
  if old.status = 'void' then
    raise exception 'a void invoice cannot be changed' using errcode = '55000';
  end if;
  return new;
end $$;

-- ---------------------------------------------------------------- payments
create table invoice_payments (
  id            bigserial primary key,
  invoice_id    uuid not null references invoices(id),
  clinic_id     uuid not null references clinics(id),
  received_on   date not null,
  amount_paise  bigint not null check (amount_paise >= 0),
  tds_paise     bigint not null default 0 check (tds_paise >= 0),   -- deducted by the hospital under s.194J; claimed against Form 26AS
  ref           text not null check (length(ref) between 3 and 120),
  note          text not null default '' check (length(note) <= 300),
  recorded_by   text not null,
  created_at    timestamptz not null default now(),
  check (amount_paise + tds_paise > 0)
);
create index on invoice_payments (invoice_id);
create index on invoice_payments (clinic_id, received_on);

-- ---------------------------------------------------------------- credit notes
-- A credit note reduces what an invoice asks for (a wrong amount, a discount
-- agreed afterwards, days not delivered). Its tax is split the same way as the
-- invoice's (CGST+SGST or IGST) and it has its own gap-free number per financial year.
create table credit_notes (
  id              uuid primary key default gen_random_uuid(),
  invoice_id      uuid not null references invoices(id),
  clinic_id       uuid not null references clinics(id),
  number          text unique not null,                 -- CN/2627/00001
  issued_on       date not null,
  subtotal_paise  bigint not null check (subtotal_paise > 0),
  cgst_paise      bigint not null default 0,
  sgst_paise      bigint not null default 0,
  igst_paise      bigint not null default 0,
  total_paise     bigint not null,
  reason          text not null check (length(reason) between 5 and 300),
  created_by      text not null,
  created_at      timestamptz not null default now(),
  check (total_paise = subtotal_paise + cgst_paise + sgst_paise + igst_paise)
);
create index on credit_notes (invoice_id);
create index on credit_notes (clinic_id, issued_on);

alter table invoice_payments enable row level security;
alter table credit_notes enable row level security;
create policy invoice_payments_read on invoice_payments for select
  using (app_is_platform() or (app_role() = 'clinic_admin' and clinic_id = app_clinic()));
create policy invoice_payments_write on invoice_payments for all using (app_is_platform()) with check (app_is_platform());
create policy credit_notes_read on credit_notes for select
  using (app_is_platform() or (app_role() = 'clinic_admin' and clinic_id = app_clinic()));
create policy credit_notes_insert on credit_notes for insert with check (app_is_platform());
revoke all on invoice_payments, credit_notes from thelivu_app;
grant select, insert, delete on invoice_payments to thelivu_app;
grant usage on sequence invoice_payments_id_seq to thelivu_app;
grant select, insert on credit_notes to thelivu_app;

-- Credit notes are tax documents too: never changed or deleted.
create function credit_notes_frozen() returns trigger language plpgsql as $$
begin
  raise exception 'a credit note cannot be changed or deleted; issue another one' using errcode = '55000';
end $$;
create trigger credit_notes_frozen before update or delete on credit_notes for each row execute function credit_notes_frozen();

-- What each invoice has received, and what is left. Row-level security of the
-- tables underneath applies (security_invoker).
create view invoice_balances with (security_invoker = true) as
  select i.id as invoice_id, i.clinic_id, i.total_paise,
         coalesce(p.amount, 0)::bigint as received_paise,
         coalesce(p.tds, 0)::bigint as tds_paise,
         coalesce(c.total, 0)::bigint as credited_paise,
         case when i.status = 'void' then 0
              else greatest(i.total_paise - coalesce(p.amount, 0) - coalesce(p.tds, 0) - coalesce(c.total, 0), 0) end::bigint as balance_paise
    from invoices i
    left join (select invoice_id, sum(amount_paise) amount, sum(tds_paise) tds from invoice_payments group by invoice_id) p on p.invoice_id = i.id
    left join (select invoice_id, sum(total_paise) total from credit_notes group by invoice_id) c on c.invoice_id = i.id;
grant select on invoice_balances to thelivu_app;

-- Bring an invoice's status in line with its payments and credit notes: settled
-- ('paid', dated by the last payment or credit note) or open ('issued').
create function invoice_settle(p_id uuid) returns text
language plpgsql security definer set search_path = public as $$
declare inv record; got bigint; credited bigint; last_day date; refs text;
begin
  if app_role() not in ('platform_admin', 'system') then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  select * into inv from invoices where id = p_id for update;
  if not found or inv.status = 'void' then return coalesce(inv.status, 'missing'); end if;
  select coalesce(sum(amount_paise + tds_paise), 0), max(received_on), string_agg(ref, ', ' order by received_on, id)
    into got, last_day, refs from invoice_payments where invoice_id = p_id;
  select coalesce(sum(total_paise), 0), greatest(last_day, max(issued_on)) into credited, last_day
    from credit_notes where invoice_id = p_id;
  if got + credited >= inv.total_paise then
    update invoices set status = 'paid', paid_on = coalesce(last_day, inv.issued_on),
           payment_ref = left(coalesce(nullif(refs, ''), 'credit note'), 120)
     where id = p_id;
    return 'paid';
  end if;
  update invoices set status = 'issued', paid_on = null, payment_ref = '' where id = p_id;
  return 'issued';
end $$;
revoke all on function invoice_settle from public;
grant execute on function invoice_settle to thelivu_app;

-- Payments recorded before this release (one reference, the whole amount) become
-- payment rows, so every balance is computed the same way.
insert into invoice_payments (invoice_id, clinic_id, received_on, amount_paise, ref, recorded_by)
select id, clinic_id, paid_on, total_paise, case when length(payment_ref) >= 3 then payment_ref else 'recorded before 0.4.3' end, 'migration'
  from invoices where status = 'paid';
