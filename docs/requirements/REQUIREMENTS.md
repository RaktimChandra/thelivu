# Thelivu requirements and traceability

Two sources:
- **R** = requirements from the startup / Dean of Psychology meeting (21 Nov 2026);
- **C** = cross-cutting rules from the client task-design document (1 Dec 2026), detailed in `docs/design/THL-DES-001`.

Status: ✅ built and tested · 🔨 in progress · ⏳ planned.

## Startup requirements (R)

| ID | Requirement | Implementation | Status |
| --- | --- | --- | --- |
| R1 | Personal login ID from name and date of birth | `auth.NewThelivuID` (name prefix + DDMM + random suffix; year not exposed) | ✅ |
| R2 | Daily login tracking | App `mark_signed_in_today`, API `daily_activity`, portal roster | ✅ |
| R3 | Today's session completion tracking | Session engine + `sessions.complete`; portal | ✅ |
| R4 | Time taken per performance | `rt_ms`, `active_ms` per block; session minutes | ✅ |
| R5 | User authentication | Thelivu ID + PIN, lockout, signed tokens; staff email + password | ✅ |
| R6 | One game in each of 7 domains (extended to 3 per domain) | All 21 client tasks 1.A–7.C built, unit-tested and visually checked in en/ta/hi | ✅ |
| R7 | Calibration pilot to set the ideal time limit | Readiness motor baseline, per-level time goals, clinic `goal_scale`; per-trial timing and time goal in the research export; `tools/analysis/calibration.py` turns pilot data into per-level recommendations. The pilot itself needs participants (study team) | ✅ tooling · ⏳ pilot |
| R8 | Measure the 75–80% success rate | Scored block accuracy logged per block; portal shows the trend against the 75–80% band | ✅ |
| R9 | Calibration must not start above the right difficulty | New patients start at level 1; levels rise only after two stable blocks; clinician floor/ceiling | ✅ |
| R10 | See patient performance at any time | Portal roster and patient view | ✅ |
| R11 | Progression graphs | Portal: level by task over time, accuracy/RT, errors, per-task accuracy trend | ✅ |
| R12 | Cloud will be provided | Production kit (`infra/production`): Caddy HTTPS, API, PostgreSQL, backups; verified in CI; deploys to any provider (DEPLOYMENT.md) | ✅ |
| R13 | Everyday performance tracking | Daily activity series | ✅ |
| R14 | Instructions by demo or voice, not written text | Self-playing demos + voice; one-line goal only | ✅ |
| R15 | Accuracy, speed, response time, commission and omission errors | Trial outcome taxonomy + per-task measures | ✅ |
| R16 | Tweak difficulty at any time | Clinician overrides (level, lock, floor, ceiling, time scale), audited | ✅ |
| R17 | Minimise domain overlap; track by domain | One distinct primary target per task (tested); domain minutes | ✅ |
| R18 | Daily 3 games in the same domain; hard stays, easy switches; 45 min | Session engine | ✅ |

## Client design rules (C)

| ID | Rule | Implementation | Status |
| --- | --- | --- | --- |
| C1 | Distinct primary target per task | `primary_target` field + uniqueness test | ✅ |
| C2 | Raise cognitive demand, not interface difficulty | Test rejects interface variables in levels; fixed touch-target minimum | ✅ |
| C3 | Same scenario allowed across domains if the operation differs | Shared everyday scenes (shop, errands, bus) with different operations | ✅ |
| C4 | In-game everyday scenarios and separate transfer practice | Everyday scenes in every task + transfer card and log after play | ✅ |
| C5 | One difficulty variable at a time | `test_one_variable_per_level` on all 21 tasks | ✅ |
| C6 | Instructions, demonstration, practice; brief blocks; supportive feedback | Demo, practice, block length, no penalties | ✅ |
| C7 | Accuracy first, speed second; stable across blocks; reduce or break on fatigue | `BlockAdapter` (ADR-0008), unit-tested | ✅ |
| C8 | Check vision, hearing, motor speed, literacy, language, familiarity | Readiness check at first sign-in and from Settings; stored and shown in the portal | ✅ |
| C9 | Separate motor and interface problems from cognitive difficulty | Motor baseline scales time goals; interface fixed across levels | ✅ |
| C10 | Transfer low-risk; games don't substitute for clinical assessment | Manifest `claims` field fixed to "training prototype; not a validated assessment" (tested); low-risk transfer activities | ✅ |
| C11 | Strategy prompt per task | Strategy card + response log for all 21 tasks (some proposed by Thelivu, marked, CLIENT?-5) | ✅ |
| C12 | Track game, strategy and transfer separately | Separate event types, `GET /outcomes`, portal tabs | ✅ |
| C13 | Common specification for each prototype | `docs/design/THL-SPEC-D1…D7` + manifest fields (validated) | ✅ |

## Platform requirements (P)

From the 9–10 Dec 2026 brief: subscription clinics, platform admin, data for upgrades and model training under legal procedures, production readiness.

| ID | Requirement | Implementation | Status |
| --- | --- | --- | --- |
| P1 | Clinics subscribe; platform admin sees every clinic's every patient | Clinics page, suspend/reactivate, RLS per clinic; owner roster with clinic column and filter; per-patient activity timeline | ✅ |
| P2 | Clinic staff management | Staff page: add, disable; clinic admin vs clinician | ✅ |
| P3 | Patient enrolment and account care | Enrol with hand-over card; pause, withdraw, PIN reset, sign out devices | ✅ |
| P4 | Data for upgrades and model training under legal procedures | Consent per purpose, pseudonymised consent-gated export, audit (DATA-PROTECTION.md §6) | ✅ |
| P5 | Security | RLS (deletes only by clinic admin or owner), revocable sessions, lockout, rate limit, weak-PIN refusal, two-factor for admins, CSP/HSTS, audit, dependency scans | ✅ (pen test planned) |
| P6 | Authentication and authorisation | Roles, per-request account check, password change | ✅ |
| P7 | Database migration | Embedded, locked, reversible migrations 0001–0008 | ✅ |
| P8 | Scalability | Stateless API, load-balanced; managed PostgreSQL path (DEPLOYMENT.md §7) | ✅ |
| P9 | Hosting | Production kit verified in CI; live hosting needs the operator's cloud account and domain (paid) | ✅ kit · ⏳ account |
| P10 | Safety alerts followed up | Alerts with follow-up notes, audited | ✅ |
| P11 | AI | Adaptive difficulty is rule-based by design (the client's spec). Data pipeline for model training is ready; no model is trained until consented data exists | ✅ pipeline · ⏳ data |
| P13 | Owner drafts legal notices and agreements; parties agree by ticking | Notices & agreements page: templates, blanks to fill, publish, versioning; clinic agreement, DPA and staff terms gate the portal; patient notice in three languages with choices in the app; every acceptance kept (DATA-PROTECTION.md §5a) | ✅ · ⏳ counsel review |
| P14 | Data protection | Notice and choices (DPDP rule 3), consent with representative and witness (ICMR), erasure, retention command, access export, breach procedure, DPIA (§5b, BREACH-RESPONSE.md, DPIA.md) | ✅ · ⏳ approvals |
| P12 | Blockchain | Not applicable; append-only audit is proportionate (DEPLOYMENT.md §10) | n/a |
