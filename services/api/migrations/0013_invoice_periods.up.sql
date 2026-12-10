-- 0013 One invoice per period. The 10,000-patient simulation found that moving a
-- clinic's "next period starts" back into an invoiced period made the billing job
-- bill the same days twice. The API now refuses such a date; this trigger makes
-- the database refuse any second invoice for days already invoiced, whatever the
-- path. A void invoice frees its days.
create function invoices_no_overlap() returns trigger language plpgsql as $$
begin
  if new.status <> 'void' and exists (
       select 1 from invoices i where i.clinic_id = new.clinic_id and i.id <> new.id and i.status <> 'void'
          and daterange(i.period_start, i.period_end, '[]') && daterange(new.period_start, new.period_end, '[]')) then
    raise exception 'these days (% to %) are already invoiced for this clinic', new.period_start, new.period_end
      using errcode = '23P01';
  end if;
  return new;
end $$;
create trigger invoices_no_overlap before insert on invoices for each row execute function invoices_no_overlap();
