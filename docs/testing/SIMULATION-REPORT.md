# THL-TEST-003 · Simulation: 10 hospitals, 10,000 patients, 50 rounds × 50 checks

Release 0.4.1 · 10 December 2026 · synthetic data only · reproduce with `tools/sim/run.sh 50 600`.

## What was simulated

Thelivu as it might look a year or two after launch: **10 hospitals** (7 in Tamil Nadu, 2 in Karnataka, 1 in Kerala), **10,000 patients** (1,000 each; about 5% withdrawn, 3% paused, 20 erased, 3% under 18 with a guardian on record, half in each study arm), **10 staff per hospital** (an admin, a study coordinator who may see arms, eight clinicians; five per hospital get alert emails), one owner, and per-hospital contracts with GST invoicing.

History seeded before the run: 4.3 million answers over the last 7 days, 630,000 daily summaries over the 120 days before that, 1% old alerts, research consent for about 70% of patients.

**One round is one compressed evening:**
- about 600 patients each upload two blocks of 60 answers and a session; 2% press "I'm not feeling well";
- every hospital's admin and a clinician open their roster; clinicians open 3 patient pages and the alerts page and record a follow-up;
- the owner opens the overview, the 10,000-patient roster and billing;
- admin work at one hospital: the coordinator enrols a patient (every 5th round a 16-year-old with a guardian), a lost phone is signed out, a PIN is reset, a patient withdraws, a clinician asks for a password reset;
- the billing job runs (one hospital's contract starts each round until all ten are invoiced; after that the owner tries to move a period back over an invoice, which must be refused) and the missed-days check runs twice;
- a **peak probe**: patients upload at the real evening rate (about 150 answers a second, the rate of 7,000 daily patients training mostly between 6 and 10 pm) while staff and the owner open their pages one after another;
- then the 50 checks below.

The burst packs about 30 times the real rate into 15 seconds to stress the system; the speed targets are judged at the peak probe's realistic rate. Everything — API, PostgreSQL and the load generator — runs on **one 2-core machine**, so production (separate database and API servers) will be faster.

## The 50 checks (run after every round)

| ID | Check |
|---|---|
| C01 | daily roll-up equals today's trials, every patient |
| C02 | no answer stored twice |
| C03 | every accepted answer is stored |
| C04 | no impossible values stored |
| C05 | a session row for every patient who trained |
| C06 | each hospital's roster total matches the database |
| C07 | no hospital sees another hospital's patients |
| C08 | the owner's roster total covers every patient |
| C09 | owner overview lists all 10 hospitals |
| C10 | overview: enrolled per hospital is exact |
| C11 | overview: played this week per hospital is exact |
| C12 | overview: open alerts per hospital are exact |
| C13 | overview: today's patients in the trend are exact |
| C14 | every 'not feeling well' press made exactly one alert |
| C15 | alert emails reach every opted-in staff member |
| C16 | no patient has two open missed-days alerts |
| C17 | no missed-days alert for a patient who trained in the last 3 days |
| C18 | every follow-up records who and what |
| C19 | no email waits more than a minute |
| C20 | no email given up |
| C21 | sent reset links are wiped |
| C22 | no email contains a patient's name |
| C23 | the owner sees pseudonyms only |
| C24 | blinded clinicians see no study arm |
| C25 | the study coordinator sees arms |
| C26 | another hospital's patient is 'not found' |
| C27 | a forged token is refused |
| C28 | a withdrawn patient's phone is signed out |
| C29 | 'sign out all devices' ends the lost phone's sign-in |
| C30 | five wrong PINs lock the account, even against the right PIN |
| C31 | every roster view is in the audit trail |
| C32 | the API's own database role cannot change or delete the audit trail |
| C33 | erased patients stay erased |
| C34 | every patient enrolled under 18 has a guardian on record |
| C35 | research export has no names or Thelivu IDs |
| C36 | invoice numbers have no gaps |
| C37 | every invoice adds up |
| C38 | GST split matches the states (CGST+SGST or IGST) |
| C39 | no period is invoiced twice |
| C40 | billing job: nothing due, nothing issued; moving a period back over an invoice is refused |
| C41 | an issued invoice cannot be altered, even by the database owner |
| C42 | no hospital is above its patient limit |
| C43 | upload p95 under 500 ms at peak |
| C44 | hospital roster (1,000 patients) p95 under 1 s at peak |
| C45 | overview p95 under 1.5 s at peak |
| C46 | owner roster (first 2,000 of 10,000) p95 under 3 s at peak |
| C47 | patient page p95 under 800 ms at peak |
| C48 | no server errors or dropped connections |
| C49 | ready, with database connections within limits |
| C50 | API memory steady (under 300 MB, under 1.5x round 1) |

## What the simulation found and what was fixed

| Found | Effect at 10,000 patients | Fix |
|---|---|---|
| Hospital roster ran four sub-queries per patient and read the caller's rights per row | 4.5 s under load (0.26 s alone) | One pass per patient over the daily summary, rights read once; index on open alerts. 0.13 s alone, about 0.12 s at peak |
| Overview ran sub-queries per hospital and scanned all daily rows for the 30-day trend | about 1 s alone, 3 s under load | Grouped once per table; index on day. About 0.4 s at peak |
| Research export scanned every answer ever stored to find each patient's first day, and row-level security's estimates chose nested scans | 46 s for one day | Consenting patients first, then each one's answers through the (patient, time) index, stopping at the limit; BRIN index on time. About 2 s for a day |
| Owner could move a hospital's next billing period back over an invoiced period; the job then billed those days again (rounds 11–18 of the first run) | Double billing | API refuses such a date; database refuses a second invoice for the same days (migration 0013); test added |

The first run was stopped at round 18 when the billing defect appeared; the results below are from the complete re-run after the fixes.

## Results

- Rounds: **50**; checks run: **2500**; passed: **2500**; failed: **0**.
- Requests: 101,983; answers uploaded and stored: 3,636,850; 'not feeling well' alerts: 606.
- API memory: 29 MB after round 1, 29 MB after round 50; database connections at most 31.

### Speed at the real evening peak (p95 per round, milliseconds)

| Request | Best round | Median round | Worst round | Target |
|---|---|---|---|---|
| Upload 50 answers | 11 | 17 | 25 | 500 |
| Hospital roster, 1,000 patients | 118 | 144 | 241 | 1000 |
| Patient page (3 requests) | 9 | 12 | 18 | 800 |
| Owner overview, 10 hospitals | 356 | 449 | 608 | 1500 |
| Owner roster, first 2,000 of 10,000 | 161 | 187 | 334 | 3000 |

### Stress burst (about 30 times the real rate; reported, not a pass/fail target)

| Request | Median round p95 | Worst round p95 |
|---|---|---|
| Upload 60 answers | 234 | 345 |
| Hospital roster | 2329 | 3502 |
| Patient page | 1811 | 2476 |
| Overview | 2964 | 3868 |
| Owner roster | 1920 | 2519 |
| Alerts page and follow-up | 1835 | 2540 |

### Failed checks

None.

### Seeding

```
seed seller                         1 rows     0.0s
seed hospitals                     10 rows     0.0s
seed billing                       10 rows     0.0s
seed owner                          1 rows     0.0s
seed staff                        100 rows     0.0s
seed patients                   10000 rows     1.0s
seed erased                        20 rows     0.0s
seed erase                         20 rows     0.0s
seed adherence                   9510 rows     0.0s
seed consents                    9980 rows     0.1s
seed trials (last 7 days)     4332200 rows   141.5s
seed history (days 8-120)      630509 rows     7.6s
seed old alerts                   101 rows     0.0s
seed analyze                        0 rows     0.4s
```

### Restore drill

```
database: 3400 MB; backup file: 420M
backup: 17 s; restore: 51 s
counts equal: yes
API role sees 0 patients in the restored copy without a clinic (must be 0)
```

## Re-run for release 0.4.3 (11 December 2026): 20 rounds × 50 checks

After migrations 0014-0018 (escalation, billing balances, clock correction, scheduler records), same 10 hospitals and 10,000 patients on a fresh database. **All 20 rounds passed all 50 checks (1,000 of 1,000).** p95 per round in milliseconds:

| Request | Median | Worst |
|---|---|---|
| upload | 18 | 137 |
| roster | 149 | 328 |
| overview | 438 | 483 |
| page | 11 | 90 |
| owner | 204 | 240 |
| upload (burst) | 252 | 305 |
| roster (burst) | 2596 | 3011 |

Inside every target and in line with 0.4.2: the balance view behind the overview and the clock-correction code cost nothing measurable. Restore drill: backup 15 s, restore 38 s for 2.5 GB, counts equal, no patients visible to the API role without a clinic. The other suites ran on the same code: app 61, API unit and integration (including the new billing, escalation, monitoring, midnight and year-end tests), portal 47, end-to-end, black-box 409, UAT 15, `tools/check.sh`.

## Re-run for release 0.4.2 (10 December 2026): 20 rounds × 50 checks

Same 10 hospitals and 10,000 patients, fresh database, after the 0.4.2 changes. **All 20 rounds passed all 50 checks (1,000 of 1,000).** Speed at the real evening peak, p95 per round in milliseconds:

| Request | Median | Worst |
|---|---|---|
| upload | 17 | 26 |
| roster | 145 | 226 |
| overview | 436 | 513 |
| page | 11 | 14 |
| owner | 200 | 244 |
| upload (burst) | 239 | 270 |
| roster (burst) | 2268 | 2773 |

Every peak figure is well inside its target (C43–C47), and the same as the 50-round run. Restore drill: backup 14 s, restore 37 s for a 2.4 GB database, row counts equal, and the app's database role sees no patient in the restored copy until a clinic is set.

Alongside it, the other suites were run on the same code: app 57 test groups (including the demo-finger tests on every game), API unit and integration tests, portal 35 tests, end-to-end, black-box 341 checks, UAT 15 journeys with no browser errors, and `tools/check.sh` all green.

## What this means, and what it does not show

- **Correct under load.** Every round kept every hospital's data separate, counted every answer once, raised and emailed every alert to the right people with no names in emails, kept arms hidden from blinded staff and names hidden from the owner, refused forged, withdrawn and signed-out sign-ins, locked accounts after five wrong PINs, billed each period exactly once, and stayed within its patient limits.
- **Fast enough at the real peak**, on one small machine running everything: every page well under its target. Under the 30-times burst, staff pages slowed to 2–4 seconds but nothing failed.
- **Steady:** API memory flat at about 30 MB for 50 rounds; at most 31 database connections.
- **Restore:** a 3.4 GB database (10,000 patients, 8 million answers) backs up to 420 MB in 17 seconds and restores in 51 seconds on this machine, complete and still protected by row-level security.
- **Watch:** the hospital roster's p95 rose from about 120 ms to about 170 ms over the 50 rounds as tables grew; a year of data (600+ million answers) has not been simulated and needs partitioning first (GAP G-032, G-035).
- **Not shown:** real phones and networks, a database and API on separate servers, a year of data, and people's judgement. Those are in GAP-REGISTER.md.
