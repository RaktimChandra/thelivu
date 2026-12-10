-- 0015 Phone clocks and app versions (GAP G-010, G-005).
--
-- Trial and event times come from the phone. A phone whose clock is wrong (set by
-- hand, a dead clock battery after a reboot without network) used to have every
-- row refused once it ran more than 10 minutes fast. The app now sends its own
-- clock with each upload; the API corrects each row by the difference and keeps
-- the correction here, so analysts can see which rows were shifted and by how much.
alter table trials add column clock_skew_s int;
alter table app_events add column clock_skew_s int;
comment on column trials.clock_skew_s is 'seconds added to the phone''s recorded_at (server time minus phone time at upload); null = not corrected';
comment on column app_events.clock_skew_s is 'seconds added to the phone''s recorded_at; null = not corrected';

-- The app version each patient last signed in with, so the owner can see who
-- still runs an old version before raising the minimum version.
alter table patients add column app_version text check (app_version ~ '^[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}$');

create function auth_patient_app_version(p_id uuid, p_version text)
returns void language sql security definer set search_path = public as $$
  update patients set app_version = p_version where id = p_id and p_version ~ '^[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}$'
$$;
revoke all on function auth_patient_app_version from public;
grant execute on function auth_patient_app_version to thelivu_app;
