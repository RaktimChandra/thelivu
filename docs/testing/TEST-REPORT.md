# THL-TEST-002 · Test report, release 0.4.8 (app 0.3.8)

23 December 2026 (re-run for 0.4.8; rows not re-run say so) · commit history on `main` · every suite below runs on each change in GitHub Actions unless marked "manual"

## 1. Summary

| Kind of testing | What it checks | Result |
|---|---|---|
| Unit (white-box) | Functions in isolation: difficulty rules, scoring, tokens, two-factor codes, validation, configuration, legal templates, markdown, wording | App 107 test groups pass (0.4.8 adds: touch scrolling and slop everywhere, a tap on a gliding page only stops it, no hover left after a finger, Start on screen without scrolling on a short phone at the largest text, tab labels fit in 3 languages x 3 sizes, sessions continue after the app closes, sign-out asks, server address cannot be redirected, the patient's language kept at sign-in, Progress shows the review score) (incl. look and interaction: text contrast on every view, 48 dp touch targets, pressed states, Android Back, smoothness by wall-clock frame gaps, no missing pictures) (incl. the demo-finger tests on every game, the offline-queue archive, version and clock headers, reminders, screen-reader names, consistency checks, and the size checks: every screen and every game on four puzzles, three languages, two text sizes, never wider than a 360 dp phone and, at normal text, never taller than a short one; the bundled fonts reach every label); API unit tests pass (incl. GST arithmetic, financial year, email composition and header injection, REDCap export); portal 83 tests pass |
| Integration (white-box) | API + real PostgreSQL with row-level security: every feature with 150 assertions; the seven roles (26 route cases and database refusals for read-only roles); schema rules (foreign keys indexed, no app access to migration records); plus the launch suite (password reset, outbox retries, alert and missed-days emails, overview, billing, patient limit, roster search) and a race test of two billing jobs at once | Pass |
| Code coverage | Share of code run by the tests | API 78.1 % of statements (the SMTP client and the billing command are exercised by hand, not by tests); portal 79.7 % before the new pages, 77 % overall now |
| End-to-end (system) | Real database, real API, the real app running headless: sign-in, wrong PIN, privacy notice and choice, training upload, session minutes, events, alert, override, sign-out of devices, shared phone, outcomes, audit | Pass |
| System at scale | 10 hospitals, 10,000 patients, 50 rounds × 50 checks against a real API and database, peak-rate speed checks, restore drill (`SIMULATION-REPORT.md`) | 2,500 / 2,500 pass (0.4.3; not re-run for 0.4.4) |
| Black-box security | HTTP only, 495 checks: 56 routes × 5 roles, blinding, password-reset probing, another clinic's data, token tampering, SQL and script injection, malformed and oversized input, headers, CORS, rate limits | 495 / 495 pass |
| Acceptance (UAT), in a browser | 15 stories from the brief, done in the built portal with Chromium against the real API and database, plus the patient's side through the app's own calls; screenshots kept | 15 / 15 pass, no browser errors (22 December, 0.4.5) |
| Load / scalability (manual) | 2,000 patients, 51 clinics, 7.2 million answers, 600,000 events | All targets met (section 5) |
| Portal audit | `tools/portal/audit.sh`, in CI: every page for each of the 7 roles at 1280 and 390 px wide (130 pages): console errors, anything wider than the screen, axe WCAG 2.1 A/AA, a visible focus ring at each of the first 15 Tab stops | 0 / 0 / 0 / 0 |
| Dependency vulnerabilities | `govulncheck` (Go), `npm audit` (portal) | None found |
| Secret scan (manual) | Files and full git history for keys, tokens, passwords, the signing key | None found |
| Contract | Every route the server serves is in OpenAPI 2.20.0 and every documented route is served (`TestRoutesMatchContract`); allowed by CORS; example payloads match their schemas | Pass |
| Failure and soak (manual) | `tools/chaos/run.sh`: database stopped and restarted, mail relay down, 60 s soak | 13 / 13 pass; 102,000 requests, no 5xx, memory and connections flat |
| Shell scripts | shellcheck on every script, in CI | Clean |
| Visual review (manual) | 0.3.5: every app screen and all 21 games at 360×780 and 360×640, English, Tamil and Hindi (24 issues fixed, P29). 0.3.6: the sizes at A++, Plan the Errands rebuilt, portal at 390 px (P30) | Reviewed; issues fixed |
| Android emulator (manual, after 0.4.8) | The 0.3.8 APK installed from Android Studio and run on Android 17 (API 37): a 1080 x 2400 phone and a low-end 720 x 1280, 1 GB profile. Install, start, language and sign-in screens checked. Typing could not be tried: the emulator reports a hardware keyboard, so Android hides the on-screen keyboard for Godot apps | Found that nothing handled the on-screen keyboard (Godot 4.5 shrinks the window, which made every screen about a third smaller while typing); fixed with a test (PROGRESS P34). Left: everything after sign-in on Android |
| Hands-on walkthrough (manual, 0.4.8) | A whole day by hand, with finger touch events, in a 412 x 915 Chrome window running the web build of the same app against the real local server, and checked in the real portal: enrol, language, sign-in (wrong PIN, lower-case ID), comfort check, Home, a 3-game session played by screen-reading bots (one deliberate mistake), "I'm not feeling well", a break, Settings (A++, Hindi, reminder), sign-out and sign-in; then the clinician's list, alert and patient page. No Android emulator can run here (no hardware virtualisation) | 28 issues found and fixed, each with a test that fails on the old code (PROGRESS P33). Left for a real phone: a touch cancelled by a system gesture, Tamil voice, low-end speed |
| Phone test plan (manual, to do) | 69 checks on real Android phones | For the clinical team (PHONE-TEST-PLAN) |

## 2. How to run them

| Suite | Command |
|---|---|
| App unit, contracts, calibration | `tools/check.sh` |
| API unit + integration | `cd services/api && THELIVU_TEST_DATABASE_URL=postgres://... go test ./...` |
| Portal | `cd apps/clinic-portal && npx vitest run` (coverage: `--coverage`) |
| End-to-end | `tools/e2e/run.sh` |
| Black-box security | `tools/blackbox/run.sh` |
| Acceptance in a browser | `tools/uat/run.sh` (screenshots in `/tmp/thelivu-uat`) |
| Portal audit | `tools/portal/audit.sh /tmp/thelivu-portal-audit` |
| Failure and soak | `tools/chaos/run.sh` (stops and starts your local PostgreSQL: set `CHAOS_PG_STOP` / `CHAOS_PG_START`) |
| Load | `tools/load/README.md` |

## 3. Acceptance stories (UAT), all passing

1. Owner signs in and adds a subscribing clinic.
2. Owner adds the clinic's admin.
3. Owner fills in and publishes the clinic agreement, data processing agreement, staff terms and patient notice.
4. Clinic admin must read and accept before working.
5. Clinic admin enrols a patient and gets the hand-over card.
6. Patient signs in, reads the notice naming their clinic, chooses research, trains, presses "not feeling well".
7. Clinic sees today's training, the alert and the patient's choice; records the follow-up.
8. Clinic records the signed form, signed by a legal representative with a witness.
9. Clinic downloads everything held about the patient.
10. Patient withdraws; clinic erases the identifying data; sign-in stops.
11. Owner sees every clinic, every acceptance and the audit trail.
12. Owner's overview shows totals, the 30-day trend and what needs attention.
13. Owner sets up billing, issues a GST invoice and records the payment; the clinic admin sees it.
14. A clinic admin forgets the password, resets it by email and signs in.
15. Owner suspends the clinic; its staff can no longer sign in.

## 4. Defects found by this round and fixed

Release 0.4.3: a phone whose clock ran more than 10 minutes fast had every training row refused by the server (found while closing G-010; now corrected and recorded). A clinic administrator's request to change another clinic's setting was applied to their own clinic (found by its integration test before release; now refused). The billing and report dates in the portal used UTC, so after midnight in India they showed the previous day (now local).

Release 0.4.2: the client's demo video showed the instructions finger halfway to the row it pressed (an older APK). Fixed in the shared demo code for every game, with tests that fail on the old code; the finger also fades out between taps so it never rests over something it will not press.

Release 0.4.1: the 10,000-patient simulation (`SIMULATION-REPORT.md`, 2,500 of 2,500 checks after the fixes) found three slow queries (roster, overview, research export) and that a billing period could be invoiced twice; UAT found that signing in within a second of a password reset was treated as an old sign-in. All fixed, with tests.

Release 0.4.0 review: a password reset did not end a sign-in issued in the same second; missed-days alerts and the billing job could each run twice at once on two servers; the business-details form collapsed while typing; the overview counted withdrawn or erased patients as "played this week". All fixed, with tests.

Release 0.3.2 review:

| # | Found by | Defect | Fix |
|---|---|---|---|
| 1 | Load test | Owner's all-clinics list did not answer within 60 s at 7.2 million answers; one clinic's list took 0.9 s and grew daily | Daily roll-up table kept up to date on upload (migration 0008): 0.5 s and 0.055 s |
| 2 | Black-box | A malformed patient ID caused a server error (500) | Answers "not found" |
| 3 | Black-box | Another clinic's patient's consent list answered with an empty list instead of "not found", and logged the attempt as a read | "Not found", like every other patient route |
| 4 | Review | Production could start with the token key reused as the data key, or without the portal address | Refuses to start in production |
| 5 | Acceptance | The production portal offered "Explore with synthetic demo data" to real staff | Hidden in production builds |
| 6 | Acceptance | A patient enrolled minutes ago counted as "not seen for 3+ days" | Enrolment date considered |
| 7 | Acceptance | In demo mode a newly enrolled patient vanished from the clinic's list | Fixed |
| 8 | Acceptance | Activity showed the patient's own notice reading as a staff action under a raw ID | Staff actions in plain words; patient actions not duplicated |
| 9 | Acceptance | Audit trail wording like "status patient (withdrawn)" | Every action in plain words |
| 10 | Acceptance | Blanks inside bold text were not highlighted in document previews | Fixed |
| 11 | Earlier review | An erased patient's sign-in caused a server error and revealed the ID existed | Same answer as an unknown ID |
| 12 | Earlier review | Settings → Your data said "no notice" once the notice was read | Shows the current notice |
| 13 | Earlier review | Timers firing into closed screens; emotion faces' open mouth failing to draw | Fixed; test log clean |
| 14 | Earlier review | Translator notes shown to patients; awkward Tamil and Hindi grievance line | Fixed |

## 5. Load test result (one API instance, one PostgreSQL 16, development machine)

| Path | p50 | p95 |
|---|---|---|
| Owner list of every clinic's patients (2,000) | 511 ms | 601 ms |
| Clinic list (40 patients) | 55 ms | 91 ms |
| Patient progress, 30 days | 228 ms | 311 ms |
| Patient outcomes | 20 ms | 31 ms |
| Activity timeline, 30 days | 26 ms | 42 ms |
| Clinic alerts | 9 ms | 16 ms |
| Phone uploads, 50 answers each, 20 phones at once | 141 ms | 242 ms (132 uploads/s, 6,600 answers/s) |

## 6. What is not tested yet, and why

| Not tested | Why | Plan |
|---|---|---|
| Real Android phones of patients | Needs phones and people | Phone test plan, Phase 5 |
| The production servers | Not rented yet | Smoke test + load test after hosting (roadmap 4.6, 4.11) |
| An outside penetration test | Needs a paid firm | Roadmap 4.10 |
| Usability with patients | Needs ethics approval | Pilot (Phase 5) |
| Clinical effect | That is the study itself | The SCARF study |
