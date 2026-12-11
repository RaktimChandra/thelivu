-- 0021 Audit trail: complete fields and less noise (GAP G-066).
--
-- 1. Every entry now records where the action came from: the caller's address,
--    their browser or app (first 200 characters) and the API's request ID, which
--    matches the API's log line. The API sets these for each transaction
--    (internal/db Tx), so entries written by Go and by database functions alike
--    get them without each caller passing them. Entries from scheduled jobs have
--    none (they come from no request).
-- 2. Looking at the same thing again within 10 minutes is recorded once: the same
--    person opening the patient list, the staff list or one patient's page
--    repeatedly (a refresh, going back and forth) adds one entry, not dozens.
--    Every change, export, sign-in and erase is still recorded every time, and so
--    is the first look at each record; an auditor loses only the repeats.

alter table audit_log
  add column ip         text default nullif(current_setting('app.ip', true), ''),
  add column user_agent text default nullif(current_setting('app.ua', true), ''),
  add column request_id text default nullif(current_setting('app.request_id', true), '');

-- The repeat check reads only views, by person and record, newest first.
create index audit_log_views on audit_log (actor_id, entity, entity_id, at desc) where action in ('list', 'read');

-- security definer: the check must see the person's earlier entries even where
-- row-level security hides the audit trail from them (clinicians).
create function audit_skip_repeat_views() returns trigger language plpgsql security definer set search_path = public as $$
begin
  if new.action in ('list', 'read') and exists (
       select 1 from audit_log a
        where a.actor_id = new.actor_id and a.entity = new.entity and a.entity_id = new.entity_id
          and a.action = new.action and a.at > now() - interval '10 minutes') then
    return null;   -- a repeat of a view already recorded in the last 10 minutes
  end if;
  return new;
end $$;

create trigger audit_skip_repeat_views before insert on audit_log
  for each row execute function audit_skip_repeat_views();
