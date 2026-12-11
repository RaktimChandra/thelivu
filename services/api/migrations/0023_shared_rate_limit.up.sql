-- 0023 Sign-in rate limit shared by every API instance (GAP G-045).
-- Each instance also keeps its own in-memory limit; this one makes the budget per
-- address hold when the API runs on several machines behind a load balancer, so
-- an attacker cannot multiply their tries by the number of instances.
-- Unlogged: counters are worthless after a crash and must not slow the WAL.

create unlogged table rate_windows (
  key          text not null,
  window_start timestamptz not null,
  hits         int not null default 0,
  primary key (key, window_start)
);
alter table rate_windows enable row level security;
revoke all on rate_windows from thelivu_app;

-- Counts one attempt for p_key in the current window of p_seconds and says
-- whether it is within p_limit. Old windows are cleared now and then.
create function rate_hit(p_key text, p_limit int, p_seconds int)
returns boolean language plpgsql security definer set search_path = public as $$
declare w timestamptz := to_timestamp(floor(extract(epoch from now()) / p_seconds) * p_seconds);
        n int;
begin
  insert into rate_windows (key, window_start, hits) values (left(p_key, 200), w, 1)
  on conflict (key, window_start) do update set hits = rate_windows.hits + 1
  returning hits into n;
  if random() < 0.01 then
    delete from rate_windows where window_start < now() - interval '1 hour';
  end if;
  return n <= p_limit;
end $$;
revoke all on function rate_hit(text, int, int) from public;
grant execute on function rate_hit(text, int, int) to thelivu_app;
