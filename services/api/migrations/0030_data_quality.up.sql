-- 0030 Data-quality report (GAP G-068). Uploads are already checked one by one
-- (impossible values are refused); this looks across uploads for what one trial
-- cannot show, so the study team can review it before analysis:
--   fast      correct answers faster than 150 ms (faster than a person can react;
--             analysis already leaves them out of reaction times)
--   skewed    trials whose time was corrected because the phone's clock was off
--             by more than an hour
--   overlap   two sessions of the same patient at the same time (two phones,
--             or a shared phone signed in as two people)
--   bursts    more than 600 scored trials by one patient in one day (far beyond
--             the 30-minute session; a stuck client or someone else playing)
-- Per clinic and day, over the last p_days. Clinic admins see their own clinic,
-- the owner every clinic (row-level security applies: security invoker).

create function data_quality(p_days int)
returns table (clinic_id uuid, clinic_name text, day date, trials bigint, fast bigint, skewed bigint, overlapping bigint, bursts bigint)
language sql stable security invoker set search_path = public as $$
  with d as (select greatest(1, least(p_days, 90)) as n),
  t as (
    select tr.clinic_id, (tr.recorded_at at time zone 'Asia/Kolkata')::date as day, tr.patient_id,
           count(*) as trials,
           count(*) filter (where tr.correct and tr.rt_ms between 0 and 149) as fast,
           count(*) filter (where abs(coalesce(tr.clock_skew_s, 0)) > 3600) as skewed,
           count(*) filter (where not tr.practice) as scored
      from trials tr, d where tr.recorded_at > now() - make_interval(days => d.n)
     group by 1, 2, 3),
  o as (
    select s1.clinic_id, (s1.started_at at time zone 'Asia/Kolkata')::date as day, count(*) as overlaps
      from sessions s1 join sessions s2 on s2.patient_id = s1.patient_id and s2.id > s1.id
       and s2.started_at < coalesce(s1.ended_at, s1.started_at + interval '1 hour')
       and s1.started_at < coalesce(s2.ended_at, s2.started_at + interval '1 hour'), d
     where s1.started_at > now() - make_interval(days => d.n)
     group by 1, 2)
  select t.clinic_id, c.name, t.day, sum(t.trials)::bigint, sum(t.fast)::bigint, sum(t.skewed)::bigint,
         coalesce(max(o.overlaps), 0)::bigint, count(*) filter (where t.scored > 600)::bigint
    from t join clinics c on c.id = t.clinic_id left join o on o.clinic_id = t.clinic_id and o.day = t.day
   group by t.clinic_id, c.name, t.day
  having sum(t.fast) > 0 or sum(t.skewed) > 0 or coalesce(max(o.overlaps), 0) > 0 or count(*) filter (where t.scored > 600) > 0
   order by t.day desc, c.name
$$;
revoke all on function data_quality(int) from public;
grant execute on function data_quality(int) to thelivu_app;
