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
| R6 | One game in each of 7 domains (extended to 3 per domain) | 21 client tasks | 🔨 |
| R7 | Calibration pilot to set the ideal time limit | Readiness motor baseline + per-level time windows; clinic `goal_scale`; pilot analysis plan in specs | 🔨 |
| R8 | Measure the 75–80% success rate | Block accuracy logged; adapter targets this band | 🔨 |
| R9 | Calibration must not start above the right difficulty | New patients start at level 1; levels only rise after two stable blocks | 🔨 |
| R10 | See patient performance at any time | Portal roster and patient view | ✅ |
| R11 | Progression graphs | Portal charts; to be extended per task measures | 🔨 |
| R12 | Cloud will be provided | Containerised API + PostgreSQL; cloud-agnostic | ✅ |
| R13 | Everyday performance tracking | Daily activity series | ✅ |
| R14 | Instructions by demo or voice, not written text | Self-playing demos + voice; one-line goal only | ✅ |
| R15 | Accuracy, speed, response time, commission and omission errors | Trial outcome taxonomy + per-task measures | ✅ |
| R16 | Tweak difficulty at any time | Clinician overrides (level, lock, floor, ceiling, time scale), audited | ✅ |
| R17 | Minimise domain overlap; track by domain | One primary target per task; domain minutes | 🔨 |
| R18 | Daily 3 games in the same domain; hard stays, easy switches; 45 min | Session engine | ✅ |

## Client design rules (C)

| ID | Rule | Implementation | Status |
| --- | --- | --- | --- |
| C1 | Distinct primary target per task | `primary_target` field + uniqueness test | 🔨 |
| C2 | Raise cognitive demand, not interface difficulty | Level-field review + fixed touch-target minimum | 🔨 |
| C3 | Same scenario allowed across domains if the operation differs | Shared scene assets | 🔨 |
| C4 | In-game everyday scenarios and separate transfer practice | Scenes + transfer cards | 🔨 |
| C5 | One difficulty variable at a time | Level-table test | 🔨 |
| C6 | Instructions, demonstration, practice; brief blocks; supportive feedback | Demo, practice, block length, no penalties | ✅ |
| C7 | Accuracy first, speed second; stable across blocks; reduce or break on fatigue | `BlockAdapter` (ADR-0008) | 🔨 |
| C8 | Check vision, hearing, motor speed, literacy, language, familiarity | Readiness check | 🔨 |
| C9 | Separate motor and interface problems from cognitive difficulty | Motor baseline; single-stream blocks | 🔨 |
| C10 | Transfer low-risk; games don't substitute for clinical assessment | Wording, disclaimers | 🔨 |
| C11 | Strategy prompt per task | Strategy card + log (ADR-0009) | 🔨 |
| C12 | Track game, strategy and transfer separately | Three event streams and portal tabs | 🔨 |
| C13 | Common specification for each prototype | `docs/design/THL-SPEC-D*.md` + manifest fields | 🔨 |
