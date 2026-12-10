drop function if exists mail_suppression_list(int);
drop function if exists outbox_escalation(uuid, int, text, text);
drop function if exists escalate_alerts(int);
drop index if exists alerts_open_escalation;
alter table alerts drop column if exists escalated_at;
alter table alerts drop column if exists escalation_level;
drop function if exists mail_retry(bigint);
drop function if exists mail_problems(int);
drop function if exists mail_health();
drop function if exists mail_unsuppress(text);
drop function if exists mail_suppress(text, text, text);
create or replace function outbox_claim(p_limit int)
returns table (id bigint, to_addr text, subject text, body text)
language sql security definer set search_path = public as $$
  update email_outbox o
     set attempts = o.attempts + 1,
         next_attempt_at = now() + make_interval(mins => least(60, power(2, o.attempts)::int))
   where o.id in (select e.id from email_outbox e
                   where e.sent_at is null and e.next_attempt_at <= now() and e.attempts < 8
                   order by e.id limit p_limit for update skip locked)
  returning o.id, o.to_addr::text, o.subject, o.body
$$;
drop table if exists email_suppressions;
create or replace function outbox_result(p_id bigint, p_error text)
returns void language sql security definer set search_path = public as $$
  update email_outbox
     set sent_at = case when p_error is null then now() end,
         last_error = left(p_error, 500),
         body = case when p_error is null and kind = 'password_reset' then '' else body end
   where id = p_id
$$;
drop function if exists staff_issue_reset(uuid, bytea, interval);
delete from email_outbox where kind in ('invite', 'escalation');
alter table email_outbox drop constraint email_outbox_kind_check;
alter table email_outbox add constraint email_outbox_kind_check check (kind in ('password_reset', 'alert', 'invoice'));
create or replace function auth_staff_result(p_id uuid, p_ok boolean)
returns void language plpgsql security definer set search_path = public as $$
begin
  if p_ok then
    update staff set failed_logins = 0, locked_until = null where id = p_id;
  else
    update staff set failed_logins = failed_logins + 1,
      locked_until = case when failed_logins + 1 >= 5 then now() + interval '15 minutes' else locked_until end
    where id = p_id;
  end if;
end $$;
alter table staff drop column if exists invited_at;
alter table staff drop column if exists last_sign_in_at;
