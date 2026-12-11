-- 0031 Monthly clinic report (GAP G-074) with cohort adherence (G-089).
-- One month of one clinic, for the clinic head: how many patients, how much they
-- trained, how quickly alerts were followed up, and how many patients are still
-- training 1, 4 and 8 weeks after enrolment. Aggregates only, no names. Row-level
-- security applies (security invoker): a clinic admin reports on their own clinic,
-- the owner on any.

create function clinic_month_report(p_clinic uuid, p_month date)
returns jsonb language sql stable security invoker set search_path = public as $$
  with m as (select date_trunc('month', p_month)::date as s, (date_trunc('month', p_month) + interval '1 month')::date as e),
  pts as (select p.* from patients p where p.clinic_id = p_clinic and p.status <> 'erased'),
  days as (select d.* from patient_days d, m where d.clinic_id = p_clinic and d.day >= m.s and d.day < m.e),
  per as (select patient_id, count(*) as n from days group by patient_id),
  al as (select a.* from alerts a, m where a.clinic_id = p_clinic and a.created_at >= m.s and a.created_at < m.e),
  cohort as (
    select p.id, (p.created_at at time zone 'Asia/Kolkata')::date as start from pts p
     where (p.created_at at time zone 'Asia/Kolkata')::date < (select e from m) - 7),
  ret as (
    select w, count(*) filter (where c.start + (w * 7) <= (select e from m)) as eligible,
           count(*) filter (where c.start + (w * 7) <= (select e from m) and exists (
             select 1 from patient_days d where d.patient_id = c.id and d.day >= c.start + (w - 1) * 7 and d.day < c.start + w * 7)) as active
      from cohort c, (values (1), (4), (8)) as weeks(w) group by w)
  select jsonb_build_object(
    'clinic', (select name from clinics where id = p_clinic),
    'month', to_char((select s from m), 'YYYY-MM'),
    'patients_active', (select count(*) from pts where status = 'active'),
    'patients_enrolled_in_month', (select count(*) from pts, m where (created_at at time zone 'Asia/Kolkata')::date >= m.s and (created_at at time zone 'Asia/Kolkata')::date < m.e),
    'patients_trained', (select count(*) from per),
    'training_days', (select coalesce(sum(n), 0) from per),
    'median_days_per_patient', (select percentile_cont(0.5) within group (order by n) from per),
    'patients_12_plus_days', (select count(*) from per where n >= 12),
    'scored_answers', (select coalesce(sum(trials), 0) from days),
    'alerts', (select coalesce(jsonb_object_agg(kind, n), '{}') from (select kind, count(*) as n from al group by kind) k),
    'alerts_followed_up', (select count(*) from al where acknowledged_at is not null),
    'median_hours_to_follow_up', (select round((percentile_cont(0.5) within group (order by extract(epoch from acknowledged_at - created_at) / 3600))::numeric, 1)
                                   from al where acknowledged_at is not null),
    'still_training', (select coalesce(jsonb_object_agg('week_' || w, jsonb_build_object('eligible', eligible, 'active', active)), '{}') from ret))
$$;
revoke all on function clinic_month_report(uuid, date) from public;
grant execute on function clinic_month_report(uuid, date) to thelivu_app;
