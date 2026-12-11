-- 0020 Performance-drop alert (GAP G-062), OFF until the study team defines it.
--
-- The rule is a set of numbers each clinic can set (or the owner for any clinic),
-- so the clinical definition, when it is agreed, is entered in the portal without
-- new code. null or enabled=false: no performance-drop alerts for that clinic.
--
-- What it compares, per patient and per game, using only real (non-practice)
-- trials: the last `recent_days` days against the `baseline_days` days before
-- them. A game counts as dropped when both periods have at least `min_trials`
-- trials and
--   metric 'accuracy': accuracy fell by at least `drop_pct` per cent of its
--                      baseline value (82% -> 61% is a 26% fall), or
--   metric 'level':    the average difficulty level fell by at least `level_drop`, or
--   metric 'either':   either of the two.
-- (The audit entry spells the numbers out without colons: the portal splits
-- actions on ':'.)
-- An alert is raised when at least `min_modules` games dropped. Because the games
-- adapt their difficulty to keep accuracy steady, a falling level is often the
-- clearer sign; which to use is the study team's decision.
-- One open alert per patient at a time, and not again within `recent_days` of the
-- last one, so an acknowledged alert is not raised again from the same data.

alter table clinics add column perf_rule jsonb check (perf_rule is null or (
      jsonb_typeof(perf_rule->'enabled') = 'boolean'
  and perf_rule->>'metric' in ('accuracy', 'level', 'either')
  and (perf_rule->>'recent_days')::int between 3 and 30
  and (perf_rule->>'baseline_days')::int between 7 and 90
  and (perf_rule->>'min_trials')::int between 10 and 500
  and (perf_rule->>'drop_pct')::int between 5 and 80
  and (perf_rule->>'level_drop')::numeric between 0.5 and 10
  and (perf_rule->>'min_modules')::int between 1 and 10));

create function clinic_set_perf_rule(p_clinic uuid, p_rule jsonb)
returns boolean language plpgsql security definer set search_path = public as $$
declare n int;
begin
  if not (app_role() = 'platform_admin' or (app_role() = 'clinic_admin' and p_clinic = app_clinic())) then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  update clinics set perf_rule = p_rule where id = p_clinic;
  get diagnostics n = row_count;
  if n > 0 then
    insert into audit_log (actor_id, actor_role, clinic_id, action, entity, entity_id)
    values (current_setting('app.user_id', true), app_role(), p_clinic,
            'perf_rule:' || case when p_rule is null then 'cleared'
                                 when (p_rule->>'enabled')::boolean then
                                   format('on, %s, last %s vs %s days, %s answers, accuracy -%s%%, level -%s, %s game(s)',
                                          p_rule->>'metric', p_rule->>'recent_days', p_rule->>'baseline_days', p_rule->>'min_trials',
                                          p_rule->>'drop_pct', p_rule->>'level_drop', p_rule->>'min_modules')
                                 else 'off' end,
            'clinic', p_clinic::text);
  end if;
  return n > 0;
end $$;

-- Raises the alerts; returns one row per alert raised (for the emails).
create function raise_performance_drop_alerts()
returns table (clinic_id uuid, thelivu_id text, context text)
language plpgsql security definer set search_path = public as $$
#variable_conflict use_column
begin
  if app_role() <> 'system' then
    raise exception 'not allowed' using errcode = '42501';
  end if;
  perform pg_advisory_xact_lock(hashtext('raise_performance_drop_alerts'));
  return query
  with rules as (
    select c.id as clinic_id, c.perf_rule->>'metric' as metric,
           (c.perf_rule->>'recent_days')::int as recent_days, (c.perf_rule->>'baseline_days')::int as baseline_days,
           (c.perf_rule->>'min_trials')::int as min_trials, (c.perf_rule->>'drop_pct')::int as drop_pct,
           (c.perf_rule->>'level_drop')::numeric as level_drop, (c.perf_rule->>'min_modules')::int as min_modules
      from clinics c
     where c.status = 'active' and coalesce((c.perf_rule->>'enabled')::boolean, false)
  ), pts as (
    select p.id, p.thelivu_id, r.*
      from patients p join rules r on r.clinic_id = p.clinic_id
     where p.status = 'active'
       and not exists (select 1 from alerts a where a.patient_id = p.id and a.kind = 'performance_drop'
                        and (a.acknowledged_at is null or a.created_at > now() - make_interval(days => r.recent_days)))
  ), stats as (
    select pts.id, t.module_id,
           count(*) filter (where t.recorded_at > now() - make_interval(days => pts.recent_days)) as n_recent,
           count(*) filter (where t.recorded_at <= now() - make_interval(days => pts.recent_days)) as n_base,
           avg(t.correct::int) filter (where t.recorded_at > now() - make_interval(days => pts.recent_days)) as acc_recent,
           avg(t.correct::int) filter (where t.recorded_at <= now() - make_interval(days => pts.recent_days)) as acc_base,
           avg(t.level) filter (where t.recorded_at > now() - make_interval(days => pts.recent_days)) as lvl_recent,
           avg(t.level) filter (where t.recorded_at <= now() - make_interval(days => pts.recent_days)) as lvl_base
      from pts join trials t on t.patient_id = pts.id
     where not t.practice and t.recorded_at > now() - make_interval(days => pts.recent_days + pts.baseline_days)
     group by pts.id, t.module_id
  ), dropped as (
    select s.id, s.module_id, s.acc_base, s.acc_recent, s.lvl_base, s.lvl_recent
      from stats s join pts on pts.id = s.id
     where s.n_recent >= pts.min_trials and s.n_base >= pts.min_trials
       and ((pts.metric in ('accuracy', 'either') and s.acc_base > 0 and (s.acc_base - s.acc_recent) / s.acc_base * 100 >= pts.drop_pct)
         or (pts.metric in ('level', 'either') and s.lvl_base - s.lvl_recent >= pts.level_drop))
  ), due as (
    select pts.id, pts.clinic_id, pts.thelivu_id,
           left(format('lower results in %s game(s), last %s days vs the %s days before: %s',
                count(*), min(pts.recent_days), min(pts.baseline_days),
                string_agg(format('%s accuracy %s%%→%s%%, level %s→%s', d.module_id,
                                  round(d.acc_base * 100), round(d.acc_recent * 100),
                                  round(d.lvl_base, 1), round(d.lvl_recent, 1)), '; ' order by d.module_id)), 500) as context
      from dropped d join pts on pts.id = d.id
     group by pts.id, pts.clinic_id, pts.thelivu_id
    having count(*) >= min(pts.min_modules)
  ), ins as (
    insert into alerts (clinic_id, patient_id, kind, context)
    select due.clinic_id, due.id, 'performance_drop', due.context from due
    returning alerts.patient_id
  )
  select due.clinic_id, due.thelivu_id, due.context from due join ins on ins.patient_id = due.id;
end $$;

revoke all on function clinic_set_perf_rule(uuid, jsonb), raise_performance_drop_alerts() from public;
grant execute on function clinic_set_perf_rule(uuid, jsonb), raise_performance_drop_alerts() to thelivu_app;
