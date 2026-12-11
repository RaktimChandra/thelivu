drop trigger if exists audit_skip_repeat_views on audit_log;
drop function if exists audit_skip_repeat_views();
drop index if exists audit_log_views;
alter table audit_log drop column if exists request_id, drop column if exists user_agent, drop column if exists ip;
