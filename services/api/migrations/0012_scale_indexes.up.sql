-- 0012 Indexes found by the 10,000-patient simulation (docs/testing/SIMULATION-REPORT.md).
-- Each roster row counted a patient's open alerts by scanning the clinic's alerts;
-- the overview's 30-day trend scanned every daily row to find the last 30 days;
-- the research export scanned every trial to find recent ones. A BRIN index suits
-- trials: rows arrive in time order, and it costs almost nothing to keep up.
create index alerts_open_by_patient on alerts (patient_id) where acknowledged_at is null;
create index patient_days_by_day on patient_days (day);
create index trials_recorded_brin on trials using brin (recorded_at);
