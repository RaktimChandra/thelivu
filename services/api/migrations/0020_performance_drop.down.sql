drop function if exists raise_performance_drop_alerts();
drop function if exists clinic_set_perf_rule(uuid, jsonb);
alter table clinics drop column if exists perf_rule;
