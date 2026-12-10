drop function if exists invoice_settle(uuid);
drop view if exists invoice_balances;
drop trigger if exists credit_notes_frozen on credit_notes;
drop function if exists credit_notes_frozen();
drop table if exists credit_notes;
drop table if exists invoice_payments;
delete from invoice_counters where fy like 'CN-%';
create or replace function invoices_guard() returns trigger language plpgsql as $$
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
alter table invoices drop column if exists po_number;
alter table billing_accounts drop column if exists po_number;
