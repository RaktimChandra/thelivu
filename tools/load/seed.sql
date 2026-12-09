-- Load-test data (synthetic): :clinics clinics, :per patients each, :days days of
-- training with :tpd trials a day, plus block events, sessions and a few alerts.
-- psql -v clinics=50 -v per=40 -v days=60 -v tpd=60 -f seed.sql
\set ON_ERROR_STOP on
insert into clinics (id, name, city, plan)
select gen_random_uuid(), 'Load Clinic ' || g, 'City ' || g, 'standard' from generate_series(1, :clinics) g;

insert into staff (clinic_id, email, name, role, password_hash)
select c.id, 'admin' || row_number() over () || '@load.test', 'Load Admin', 'clinic_admin',
       '$2b$12$1XVTPhD527mpUcGKtYFd0OiH4UqNoS6LbxjU0h/FM40AFBpDdI8l.'
from clinics c where c.name like 'Load Clinic %';

insert into patients (clinic_id, thelivu_id, display_name, birth_year, sex, language, study_arm, pin_hash)
select c.id, 'LD' || lpad((row_number() over ())::text, 6, '0'), 'Load Patient ' || g, 1985, 'female', 'ta', 'intervention', '!'
from clinics c, generate_series(1, :per) g where c.name like 'Load Clinic %';

create temporary table lp as select id, clinic_id from patients where thelivu_id like 'LD%';

insert into sessions (id, clinic_id, patient_id, started_at, ended_at, minutes, games, complete, focus_domain)
select gen_random_uuid(), lp.clinic_id, lp.id, now() - make_interval(days => d) + interval '10 hours',
       now() - make_interval(days => d) + interval '10 hours 35 minutes', 35, 5, true, 'speed'
from lp, generate_series(0, :days - 1) d;

insert into trials (event_id, clinic_id, patient_id, session_id, module_id, module_version, theme_id, level, idx, practice,
                    outcome, correct, rt_ms, t_onset_ms, soft_goal_ms, stair_success, recorded_at, schema_version)
select gen_random_uuid(), lp.clinic_id, lp.id, gen_random_uuid(), 'd2_sort_deliveries', '1.0.0', 'post', 3, i, false,
       case when random() < 0.8 then 'correct' else 'wrong' end, random() < 0.8, 600 + (random() * 1800)::int, i * 1500, 2500, true,
       now() - make_interval(days => d) + interval '10 hours' + make_interval(secs => i * 20), '1.1'
from lp, generate_series(0, :days - 1) d, generate_series(1, :tpd) i;

insert into app_events (event_id, clinic_id, patient_id, type, module_id, data, recorded_at, schema_version)
select gen_random_uuid(), lp.clinic_id, lp.id, 'block', 'd2_sort_deliveries',
       jsonb_build_object('decision', 'stay', 'accuracy', 0.8, 'level_start', 3, 'level_end', 3),
       now() - make_interval(days => d) + interval '10 hours' + make_interval(mins => b * 7), '1.1'
from lp, generate_series(0, :days - 1) d, generate_series(1, 5) b;

insert into alerts (clinic_id, patient_id, kind, context, created_at)
select clinic_id, id, 'not_well', 'load', now() - interval '2 days' from lp where random() < 0.05;

analyze;
