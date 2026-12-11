drop function outbox_claim(int);
create function outbox_claim(p_limit int)
returns table (id bigint, to_addr text, subject text, body text)
language plpgsql security definer set search_path = public as $$
begin
  update email_outbox o
     set attempts = 8, last_error = 'not sent: address suppressed (' || s.reason || ')'
    from email_suppressions s
   where o.sent_at is null and o.attempts < 8 and o.to_addr = s.addr;
  return query
  update email_outbox o
     set attempts = o.attempts + 1,
         next_attempt_at = now() + make_interval(mins => least(60, power(2, o.attempts)::int))
   where o.id in (select e.id from email_outbox e
                   where e.sent_at is null and e.next_attempt_at <= now() and e.attempts < 8
                   order by e.id limit p_limit for update skip locked)
  returning o.id, o.to_addr::text, o.subject, o.body;
end $$;
revoke all on function outbox_claim(int) from public;
grant execute on function outbox_claim(int) to thelivu_app;
alter table email_outbox drop column if exists invoice_id;
