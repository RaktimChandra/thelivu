drop function if exists alert_digests_due(timestamptz);
drop function if exists outbox_alert_routine(uuid, text, text);
drop function if exists staff_set_own_digest(boolean);
alter table staff drop column if exists last_digest_on, drop column if exists alert_digest;
