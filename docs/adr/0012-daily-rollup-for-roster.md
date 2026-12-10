# ADR-0012 · A daily roll-up per patient, maintained on insert, feeds the roster

- Status: accepted · 2026-12-10
- Context: The roster aggregated every trial a patient had ever made. A load test with 2,000 patients and 7.2 million trials showed the owner's all-clinics roster did not answer in 60 s and one clinic's roster took 0.9 s, growing with every day of use.
- Decision: `patient_days` (patient, day, trials, last activity) is updated by a statement-level trigger on `trials` (one upsert per patient and day per uploaded batch, security definer so the uploading patient needs no rights on it) and backfilled by the migration. The roster reads it.
- Consequences: owner roster 0.5 s and clinic roster 55 ms at that size; uploads still run at 6,600 trials/s on one instance. Progress charts still read trials for one patient, which stays fast. Server-side paging of the owner's roster is the next step past roughly 10,000 patients.
