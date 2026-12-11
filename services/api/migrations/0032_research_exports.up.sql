-- 0032 Which research exports held whose data (GAP G-115). Each export is recorded
-- with its purpose, period, who made it and who it is for, and the pseudonyms it
-- contained. When a patient withdraws consent, the clinic can see which exports
-- already held their (pseudonymised) data and tell those recipients to delete it,
-- as the data-sharing agreement requires.

create table research_exports (
  id         bigserial primary key,
  at         timestamptz not null default now(),
  made_by    text not null,
  purpose    text not null,
  since      date not null,
  recipient  text not null check (length(recipient) between 2 and 200),
  rows       int not null,
  people     int not null
);
create table research_export_people (
  export_id bigint not null references research_exports(id) on delete cascade,
  pseudonym text not null,
  primary key (export_id, pseudonym)
);
alter table research_exports enable row level security;
alter table research_export_people enable row level security;
revoke all on research_exports, research_export_people from thelivu_app;

create function research_export_record(p_purpose text, p_since date, p_recipient text, p_rows int, p_pseudonyms text[])
returns bigint language plpgsql security definer set search_path = public as $$
declare eid bigint;
begin
  if app_role() <> 'platform_admin' then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  insert into research_exports (made_by, purpose, since, recipient, rows, people)
  values (current_setting('app.user_id', true), p_purpose, p_since, trim(p_recipient), p_rows, coalesce(array_length(p_pseudonyms, 1), 0))
  returning id into eid;
  insert into research_export_people (export_id, pseudonym) select eid, x from unnest(p_pseudonyms) x on conflict do nothing;
  return eid;
end $$;

-- The exports that held this patient's data. Staff of the patient's clinic and the
-- owner may ask (a withdrawal is recorded by the clinic).
create function patient_research_exports(p_patient uuid)
returns table (id bigint, at timestamptz, purpose text, recipient text)
language sql stable security definer set search_path = public as $$
  select e.id, e.at, e.purpose, e.recipient
    from research_exports e join research_export_people x on x.export_id = e.id
    join research_pseudonyms r on r.pseudonym = x.pseudonym
    join patients p on p.id = r.patient_id
   where r.patient_id = p_patient and (app_role() = 'platform_admin' or (app_role() in ('clinic_admin', 'clinician') and p.clinic_id = app_clinic()))
   order by e.at desc
$$;

revoke all on function research_export_record(text, date, text, int, text[]), patient_research_exports(uuid) from public;
grant execute on function research_export_record(text, date, text, int, text[]), patient_research_exports(uuid) to thelivu_app;
