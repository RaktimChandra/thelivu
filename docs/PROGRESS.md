# Thelivu · engineering progress log

Newest first. Each entry: date (IST), what changed, evidence (tests, commits), what's next.
This file exists so that anyone, including a new engineer, can see exactly where the project stands.

## 2026-12-23 · P34 On real Android, and the portal for many clinics (on main, not yet released)

**How it was tested.** The 0.3.8 APK was installed from Android Studio on the developer's PC and run on two Android 17 (API 37) emulators: a 1080 x 2400 phone and a low-end profile (720 x 1280, 320 dpi, 1 GB RAM). The portal was walked through as the owner, two clinic heads and each staff role, with two-factor sign-in, on the local server.

Found on Android and fixed (app):
- **Nothing reacted to Android's on-screen keyboard.** Godot 4.5 shrinks its window above the keyboard on many phones (`adjustResize`; changed in 4.6). With the 720 x 1280 "expand" canvas, a short, wide window was scaled by its height, so every screen drew about a third smaller while the patient typed. While a text field has focus and the keyboard is up, the design height now follows the window, so text keeps its size. Where the keyboard still overlaps the window, the page is padded by just the overlap, and the field typed in is scrolled into view (`shell/screen.gd`, `shell/main.gd`).
- **Sign-in:** Enter in the Thelivu ID field moves to the PIN.
- **Checked on Android:** install, start, the language screen in three scripts, and the sign-in screen at both sizes.
- **Not yet checked on Android:** typing, because the emulator reports a hardware keyboard and Android then hides the on-screen keyboard for Godot apps (a known Godot limitation, not a phone problem); everything after sign-in.

Found and fixed (portal and server):
- **Staff passwords:** common and guessable ones are refused (dictionary words, keyboard runs, the person's own name or email). Server messages show as sentences.
- **Many clinics:**
  - the owner's Staff page filters by clinic;
  - no built-in study is shown to new clinics;
  - a duplicate email or name gives a clear message instead of a database error;
  - staff always see which clinic they are signed in to (`clinic_display_name`, migration 0036).
- **Two-factor:**
  - the page says plainly when it is required;
  - nothing else shows until it is set up;
  - `api reset-2fa --email --why` gives an owner who lost the phone a way back, and is audited.
- **Billing:**
  - billing staff saw "Patients 0" because row-level security hides patients from them; `clinic_billable_patients()` (0037) returns the count only;
  - a clinic's report is "Billing history", not "Revenue report".
- **Smaller fixes:**
  - the owner overview says "no patient has played yet" instead of an empty chart;
  - the hand-over card adds "about 45 minutes a day" in the patient's language;
  - consent no longer defaults a version.
- **Tests and CI:**
  - the billing-race test makes its own clinic, so it passes in any order;
  - the definer review records why `clinic_display_name` needs no caller check.

**Evidence:**
- app 109/109;
- portal 94/94, typecheck and build;
- Go suite with integration, and the definer check (67 functions, 0 failing);
- the new keyboard test fails when either part of the fix is removed.

**Second pass, same day: every role, probed at the API as well as on screen.**
- **Cross-clinic isolation:** the Coimbatore head asked for a Madurai patient's progress, activity, export and consents, and tried to pause, sign out, erase, disable Madurai staff and send them links. Every request answered 404 and nothing changed.
- **Within a clinic:** the viewer can read but every change answers 403; the billing person cannot see patients at all.
- **Clinic switches:** "two-factor for all staff" holds the viewer and clinician on My account until they set it up (patient records answer 403 until then). Need-to-know shows a clinician only the patient assigned to them, and an unassigned one answers 404.
- **Billing:** the owner issued Madurai's first invoice (₹12,000 a month → ₹14,160.00 with CGST + SGST); the clinic's billing person sees it with 2 patients counted.
- **Fixed:**
  - "Patient not found" page instead of a raw "Not found" error;
  - failed security switches shown as errors;
  - no "view only" banner on the two-factor setup page;
  - the monthly fee accepts "12,000" and "1,20,000";
  - the "not ready to invoice" message names the right section;
  - "Billed every month" (was "1 mo");
  - the audit trail names the owner's team instead of an ID and words invoices, payments and billing changes plainly.

**Android, second try:** Android 17 has no "use on-screen keyboard" setting, so the emulator's keyboard was driven directly. Opened in its own window, the emulator froze when Thelivu was opened, and Android Studio could not stop it. That points to the emulator's graphics, not the app: Thelivu uses the GLES3 compatibility renderer, and it ran normally inside Android Studio.

**Next:** with the hung emulator processes ended on the developer's PC, finish the Android pass (sign-in, a session, Back, pause, "I'm not feeling well", settings), then release as 0.4.9.

## 2026-12-23 · P33 Release 0.4.8 (app 0.3.8, API 2.21.1): a day played by hand, as a patient and a clinician

**How it was tested.** An Android emulator cannot run here (no hardware virtualisation; system images are blocked), so the same app code was built for the web and played in a phone-sized Chrome window (412 x 915) with **finger (touch) events**, against a real local server and database, and checked in the real portal. The demo patient (Tamil) was enrolled in the portal, then: language, sign-in, the comfort check, Home, a 3-game session (bots read the screen and tapped as a careful patient would, with one deliberate mistake), "I'm not feeling well", a break, Settings (text size, Hindi, reminder), sign-out and sign-in; then the clinician's patient list, alert and patient page. Every issue found was fixed with a test that fails on the old code.

Found and fixed (app):
- **Browsers refused** the app's and the portal's headers (CORS): the web app could not sign in (round 1).
- **Touch scrolling:** a drag that began on a button or card did not scroll (Godot stops it); every control inside a scrolling page now passes drags on. A 16 dp touch slop (`Ui.TOUCH_SLOP`, twice Android's, for tremor) keeps a wobbly tap a tap. A tap on a page still **gliding** after a flick only stops it, as on Android; before, it also pressed the button passing under the finger.
- **Tapped answers looked unpicked:** a finger leaves Godot's pointer where it lifted, so the hover look covered the selection; the pointer is now moved off after a real finger lifts.
- **Start was off screen:** on a 360 x 640 phone at the largest text, Practise and Start sat ~1000 px below the screen; they are now pinned under the intro (`Screen.footer()`).
- **Tamil spills:** the largest text-size sample spilled out of its box; the bottom tab labels overlapped at the largest size (now four equal tabs, one fitted label size).
- **Wording:** Tamil and Hindi Home read "today's attention: attention" (now "today's practice"); after a perfect first round the review said "we will stay at this level until it feels steady" (now "one more round like this opens the next level", only when true).
- **Sessions after the app closes:** "Continue" planned afresh ("Today's game 1" again, a new 45-minute budget); it now counts today's earlier games. The Home ring now fills whenever Home says done (3 games or 30 min).
- **Progress showed 83%** for a round the review and the portal showed as 56% (raw vs scored accuracy); now the same everywhere.
- **Settings:** a typed server address overrode the built-in one and kept the sign-in token (anyone holding the phone could redirect it); now the built-in server wins, the box shows only in a build without one and before sign-in, and saving drops the token. Sign-out now asks. Re-check comfort settings can be left from its first step. Signing in again kept the patient's own language choice.
- **Sign-in:** IDs typed with en/em dashes, dots or O/I/L/S/B for digits in the date are accepted (server); the placeholder shows the real ID shape.

Found and fixed (portal and server):
- The patient page counted **0 complete days** while the app had told the patient "done" (the day was split by an app restart); the session that completes the day now reports complete, and the labels state the app's rule.
- Alerts and the activity log showed `game:d1_watch_the_door`; now in words. Alert emails said `gamed1_watch_the_door`; now "during a game (d1_watch_the_door)".
- Every clinician's patient page made a request only the owner may make (403 in the console); only the owner asks now.
- CI failed twice for a test that broke between 00:00 and 02:00 IST (data-quality, records set "2 hours ago"); fixed.
- The app's test runner counted a waiting test's checks under the next test; it now waits for every test.

**Evidence:** app 107/107, portal 83/83 and the 130-page audit, Go suite, contracts; each fix has a test shown to fail on the old code; screenshots of the walkthrough in the session.

**Not checked here, needs a real phone:** Godot's Android handling of a touch cancelled by a system gesture (in the browser a cancelled touch counted as a tap); a Tamil TTS voice; performance on a low-end phone; the long dashes some Android keyboards type (the server accepts them; the browser could not type them).

## 2026-12-22 · P32 Release 0.4.7 (API 2.21.0): one-command server set-up, complete research exports, handover pack

Scope agreed with the developer: the clinical study, validation and approvals are the client's. The development team builds, hosts and hands over, with guidelines and templates.

- **Server set-up in one command:** `infra/production/setup.sh`. On a fresh Ubuntu server it:
  - installs Docker if missing;
  - writes `.env` with fresh secrets, root-only;
  - makes the backup key and checks DNS;
  - builds and starts everything, then waits for HTTPS readiness;
  - creates the first owner with the new `create-owner` command (password from standard input, the portal's rules), replacing the hand-written SQL;
  - installs the 5-minute watch.

  It is safe to run again. CI's production smoke test now deploys through it, runs it twice, and signs in as the owner it made.
- **Research export:** it silently stopped mid-patient at its row limit. Pages now hold whole patients and say `next` / `complete` (header `X-Thelivu-Next` for REDCap CSV). A malformed cursor gets 422. An integration test covers the paging (G-034).
- **App size measured (G-024):** the universal APK is 60 MB, the Godot engine for 32- and 64-bit phones. A Play bundle delivers about 36 MB.
- **Handover:** `docs/CLIENT-HANDOVER.md` covers who does what, the client's 30-minute phone test, acceptance and taking it over. `docs/clinical/STUDY-GUIDE.md` maps the study's steps to templates and portal features. The language review workbook (587 strings) is generated by `tools/i18n/review_sheet.py`.
- **Evidence:**
  - Go suite and black-box 495/495;
  - the CI smoke test passed through `setup.sh`;
  - shellcheck clean.

**Not built, and why:** these matter at scale or depend on accounts or decisions.
- Partitioning, a pooler and a read replica (G-032, G-036, G-037);
- a web application firewall and a second region (G-050, G-040);
- single sign-on and payment links (G-098, G-125);
- messages from the clinic to patients, clinician notes, feature flags and tamper checks (G-022, G-094, G-070, G-028).

## 2026-12-22 · P31 Release 0.4.6 (app 0.3.7): look, touch, smoothness, keyboard and database rules measured

Asked for: check everything again, the icons, design, logo, colour, interaction, smoothness, API and database, and explain the hosting.

**New automatic checks (run on every push):**
- *App, `tests/test_look.gd`:* one walk through every screen and the instructions and first trial of every game, from the demo patient. At each it checks:
  - text contrast against its real background (796 texts; WCAG 4.5:1, or 3:1 for large text);
  - every tappable control at least 48 × 48 dp;
  - a visible pressed look on every button.

  Also: Android Back on every page and in every game; the feedback colours; every game played at normal speed with wall-clock frame gaps (slowest 11.2 ms on the test machine); and nothing missing among the pictures and icons the app asks for.
- *Portal audit:* also tabs through the first 15 stops of every page and fails if one has no visible focus ring.
- *Database:* a primary key on every table, times with their zone, money never in floating point, and a policy on every table with row-level security (ten listed tables are reached only through security-definer functions).

**What the checks found, and the fixes:**
- *Contrast:* "plan changed" messages were in turmeric text (2.1:1); a new `Ui.TURMERIC_DARK` (6.2:1) is used for text.
- *Touch:* buttons of 40–42 dp all over the app, so `Ui.button` now has a 48 dp floor (`Ui.MIN_TAP`). In Household Problem the tap area covered only an option's words; the button now covers the whole card.
- *Feedback:* two games' buttons looked the same when pressed; there is a new shared `Ui.pressed_box`.
- *Portal:* date fields lost their focus ring, and the phone menu cut words in half. The fields now keep the ring, and the menu fades at its edge.
- *Sign-in:* on a server-connected build, an ID containing "DEMO" signed in on the device with nothing reaching the clinic. It is now allowed only if the build sets `thelivu/allow_demo_ids`, which is off by default.
- *Test reliability:* tests waited a fixed number of frames for fades that run in real time, and so measured half-faded screens on fast machines. Godot's per-frame process-time monitor proved unreliable headless.
- *Reviewed with no change needed:* the brand. The launcher icon was viewed as Android crops it, along with the monochrome icon, splash, logo, favicon and the 14 UI icons.

**Load after the role changes** (960,000 trials): every path within target; clinic roster p95 90 ms; uploads 182 ms per 50 trials.

**Evidence:**
- App 92/92 and portal 79/79.
- Portal audit 130 pages pass.
- Go suite pass; black-box 495/495.
- UAT 15/15, E2E pass, chaos 13/13.
- `tools/check.sh` green.

**Docs:** `ROADMAP-TO-PRODUCTION.md` rewritten for 0.4.5+. It covers how the demo works without a server, where the server will live, and the three release gates with every open item.

## 2026-12-22 · P30 Release 0.4.5 (app 0.3.6): more roles, review of every screen, page, route and script

**Built (commits e0729d0, e1f9e10, c1f6dca):**
- *Alert emails follow need-to-know access* (G-075, migration 0033).
- *Four more staff roles* (G-076, G-100, G-135, migration 0034): clinic viewer (read-only, whole clinic), clinic billing, owner support, owner billing. The database refuses every change from read-only roles (statement triggers on 21 tables, as well as the API gate). Billing figures are visible only to billing roles.
- *Owner trends* (G-088), a *REDCap export* with its data dictionary (G-091) and a public *status page* (G-185). API 2.20.0, migrations 0033–0035.

**Review round (3a1470d … 7c7e957), what it found and fixed:**
- *App:*
  - Tamil at A++ overflowed Home; 5 games were wider than a 360 dp phone at A++; 6 were taller than a short phone. Fixed with `Ui.fit` and a play area that scrolls only at large text.
  - Plan the Errands rebuilt as one card per place, with hours always on the card. Before, each place was listed twice, and in Tamil Undo and Check were cut off below the screen.
  - The size tests had two defects:
    - They drew a random puzzle each run, so results depended on luck. Now four fixed puzzles per game, every language, both text sizes.
    - They measured some labels in Godot's built-in font, because the theme chain stops at a plain Node. CI then borrowed a system Tamil font. The app's fonts are now the engine-wide fallback, and a test checks it. Tests: app 85/85.
- *Portal:*
  - At 390 px it was 760 px wide, with the menu stacked and Sign out hidden; now there is a compact top bar.
  - An axe violation on the printable report.
  - Billing figures were shown to non-billing roles on Overview.
  - `tools/portal/audit.sh` (in CI) visits 130 pages: 7 roles × every page × 1280 and 390 px. It fails on any console error, overflow or WCAG 2.1 A/AA violation. Result: 0 / 0 / 0.
- *API and database:*
  - Contract test: every route in the code is in `openapi.yaml` and vice versa.
  - Schema rules test: no app access to `schema_migrations`; 10 missing foreign-key indexes added (migration 0035).
  - Every error comes back in the problem+json format; `no-store` is set on every response; mail headers refuse line breaks.
  - `/metrics` is behind a 32-character-plus token and answers 404 without it.
- *Operations:*
  - shellcheck over all scripts, now in CI. It caught `grep -q` under pipefail, which could fail the smoke test and the end-to-end run at random.
  - The overdue-invoice email told readers to reply to an address that is not read.
  - The chaos script exited silently if it could not stop PostgreSQL.
- *Text:* "→" in settings paths was missing from the app's font; it is now "›".

**Evidence:**
- App 85/85.
- Portal 79/79, audit 130 pages pass.
- Go suite pass.
- Black-box 495/495.
- UAT 15/15.
- E2E pass.
- Chaos 13/13 (102,000 requests in a 60 s soak, no 5xx, memory and connections flat).
- `tools/check.sh` green.
- CI green on 7c7e957.

**Next (unchanged, needs people or money):** real phones (G-001); native review of Tamil and Hindi, including the lines added since 0.3.5; the psychiatrist's approval of the three reworded strategy questions; hosting, domain and email; a pilot clinic.

## 2026-12-22 · P29 Release 0.4.4 (app 0.3.5): server gap work, and a full design audit of the Android app

**Server and portal (built 11 Dec, commits 0ef2950 … ac7be54):** error reports from phones and browsers (G-006, G-083), the performance-drop rule (G-062, off until the clinical definition), audit IP / device / request ID and repeat-view thinning (G-066), roster counts and paging (G-078, G-079, G-096), invoice PDFs (G-123), security.txt, SBOM and scans (G-051, G-052, G-120), key rotation and secrets from files (G-042–G-044), a shared sign-in limit (G-045), need-to-know access (G-075), bulk enrolment, duplicates and moving patients (G-085–G-087), two-step sign-in for all staff (G-107), security events (G-108), the alert digest (G-064), staff self-service (G-095, G-118), data quality (G-068), chaos and soak tests with 503 while the database is down (G-193, G-194), the monthly report (G-074, G-089), the accounting export and research-export records (G-115, G-127), and the disclosure check (G-116). Fix: the portal served `index.html` for `/.well-known/security.txt` (Caddy runs `try_files` before `handle`).

**Patient app 0.3.5, audit of every screen and all 21 games** (web build at 360×780 and 360×640, English, Tamil and Hindi; 120+ screenshots):
- *Bugs:* "2.0 games played" (counts read back from JSON as floats); "1 games"; days on Home and Progress were UTC dates (in India, training before 05:30 showed on the previous day); "this week by area" used a Jan-1-based week bucket that disagreed with the 7 day dots and broke at New Year; a gold focus ring sat on a button on every screen for touch users; the demo profile showed two weeks of training while every game said Level 1 and Progress said "play your first game"; Tamil "Continue today's session" clipped its last letter; instruction previews cut off the bottom of some games; Update the Basket left one item alone on a row.
- *Consistency:* 15 games drew their own heading below an empty prompt row, in three sizes and two colours, so headings jumped between games: all now use the shared prompt row; one Settings layout in sections, with Sign out set apart; one capitalisation rule for names that start a line; smallest text 22 → 24 px; the comfort check's yes/no look the same; three strategy questions reworded to fit their answers (needs the psychiatrist's approval).
- *Removed:* "Not a medical device" from the About text: the regulatory determination (G-136) has not been made.
- *Platform:* Unicode line-breaking data shipped for Tamil and Hindi; the unsupported 2D MSAA setting removed; a Gradle **demo APK preset with the reminder plug-in** (G-007), built and checked in CI (target API 36, receiver and permission in the manifest, `apksigner verify`).
- *Evidence:* app tests 79/79 (new `test_consistency`: plurals, local days, 7-day minutes, balanced rows, coherent demo history, one heading row, strategy questions); `tools/check.sh` green; `tools/e2e/run.sh` E2E PASS.

**Next:** phones (G-001), native review of the Tamil and Hindi lines added here, the psychiatrist's approval of the three reworded strategy questions.

## 2026-12-11 · P28 Release 0.4.3 (app 0.3.4): 33 more gap items closed

- **Staff and safety:** invitations by email, admin-sent password links, last sign-in with a 90-day access review; alerts nobody followed up escalate to the clinic's admins and then the owner; each clinic sets its own missed-days alert; owner access to patient records listed for each clinic; audit search and CSV.
- **Mail:** SES bounces and complaints block addresses; Email delivery page; warning on the Overview.
- **App 0.3.4 and data:** version header and 426 update gate (queue kept); phone-clock correction (rows used to be refused); offline archive past 30,000 rows; credits screen.
- **Billing:** PO numbers, part payments with TDS, credit notes, overdue reminders, revenue report and invoice register.
- **Portal:** printable progress report, Help with release notes, old-browser notice, app version per patient.
- **Operations:** scheduler, encrypted backups (restore tested), /metrics, watch.sh, staging and release process, API versioning policy; tests for midnight IST and the financial-year change.
- Migrations 0014-0018; API 2.10.0, 76 routes.

## 2026-12-10 · P27 Demo finger fixed for good, new logo; release 0.4.2 (app 0.3.3)

- **Client report:** in the APK shown at the last meeting (late November), the instructions demo of "Quick Find" tapped the right row while the finger was drawn halfway to it. Cause: the finger's position ignored that the demo is shrunk into its card. The 9 December code divided by the demo's own scale, which still breaks if a parent is scaled. Now the target is mapped through the full transform chain every frame of the glide; the press happens only where the finger is; the finger fades out between taps.
- **Tests:** every game's demo at three scales and offsets, and on the real instructions screen; with the old formula the test fails exactly as the client saw.
- **Logo:** a lens of clarity with rising steps, generated from one script into every size: launcher (legacy, adaptive, themed), splash, language and sign-in screens, portal, web demo, store graphics, brand guide.

## 2026-12-10 · P26 Engineering P0 items, the 10,000-patient simulation; release 0.4.1

- **Built:** study blinding, the owner's pseudonymous view, guardian consent for patients under 18 (migration 0011, API 2.9.0); indexes and query rewrites for scale (0012); one invoice per period in the database (0013).
- **Simulation:** 10 hospitals, 10,000 patients, 4.3 million seeded answers; 50 rounds × 50 checks against a real API and database, with a peak probe at the real evening rate and a timed restore drill. It found three slow queries and a double-billing defect; all fixed and re-run.
- **Drafts for sign-off:** clinical safety procedures (exclusions, relapse, suicide-risk pathway, adverse events, data monitoring), grievance process, pilot installation guide; translation review workbook of all 548 patient-facing strings; Tamil and Hindi screenshot script.

## 2026-12-10 · P25 Launch features, playbooks and the gap register; release 0.4.0

- **Built:** email outbox and worker (SMTP over TLS only), staff password reset by email, alert emails and missed-days alerts, owner Overview, billing with GST invoices, payments, voids and a patient limit, the daily billing job, roster search and paging on the server, idle sign-out. Migrations 0009–0010, API 2.8.0 (58 endpoints).
- **Found and fixed in review:** a reset did not end a sign-in from the same second; missed-days alerts and the billing job could run twice at once; the billing form collapsed while typing; the overview counted erased patients as playing.
- **Tests:** API integration (launch suite and a billing race test), unit tests for billing and mail, portal 34 tests, black-box 324/324, UAT 15/15, axe on the new pages, end-to-end.
- **Docs:** CLINIC-ONBOARDING.md, SUPPORT.md, guides (how Thelivu helps, clinician, patient, content and materials), ADR-0013 and ADR-0014, DEPLOYMENT §6c–6d, GAP-REGISTER.md (200 items, 35 still P0).

## 2026-12-10 · P24 Owner-managed notices and agreements, patient choices, erasure, monitoring; release 0.3.2

- **Notices and agreements** (migration 0006, OpenAPI 2.5.0): the owner drafts from seven shipped templates (patient notice in Tamil, Hindi, English; clinic agreement; data processing agreement; staff terms; study consent form), fills the blanks and publishes; publishing is refused while a blank remains and freezes the text. Clinic staff cannot use the portal until they and their clinic admin accept the current versions; clinicians cannot accept for the clinic. Every acceptance is kept.
- **Patient side:** the notice after sign-in and on each new version, read aloud if a voice exists, with research, app improvement and model training choices (off by default) that become consent records (`method = app`); *Settings → Your data*; offline queue; bundled demo notice. Consent records now carry representative and impartial witness (ICMR 2017). The patient's own clinic name is filled in when the notice is shown.
- **Erasure and retention** (migration 0007, OpenAPI 2.6.0): erase a withdrawn patient (identifiers only, or everything), final and audited; `api retention` with a one-year floor; deletes limited to clinic admins and the owner; consents insert-only.
- **Monitoring:** owner roster with clinic column and filter; per-patient activity timeline (API and portal).
- **Docs:** BREACH-RESPONSE.md (CERT-In 6 h; DPDP rule 7), DPIA.md, DATA-PROTECTION.md for 2.6.0, deployment steps to publish documents and schedule retention, HANDOVER for 0.3.2 with who/why/how/when.
- **Review passes found and fixed:** an erased patient's sign-in returned 500 and revealed the ID existed; *Your data* said "no notice" after acknowledgement; timers firing into closed screens; the emotion faces' open mouth failing to draw; translator notes shown to patients; awkward Tamil and Hindi grievance lines; the owner seeing consent buttons the API refuses; a patient language without a published notice getting none; scrollable regions not keyboard-reachable (axe).
- **Evidence:** app suite 55 passing (privacy tests added), Go unit + integration (legal gate, publish refusal, patient choices, representative consent, cross-clinic activity, clinician delete refused by RLS, erasure, erased-ID sign-in 401, export contents), 21 portal tests, end-to-end now including the owner publishing the Tamil notice and the patient's choice reaching the database, axe WCAG 2.1 AA on the new pages. Main portal script 694 kB → 265 kB by loading charts and the document editor on demand.
- `thelivu-demo-0.3.2.apk` (versionCode 5), demo key, v2 + v3 signatures verified, SHA-256 `f19a81f9918eb92dbbb790c74a4ad0a33d2f636e0fdd00b34a20a34d3c2450c5`.

## 2026-12-10 · P23 Two upload bugs that would have hidden patient activity from clinics

- **Session minutes never reached the server.** The app tracked sessions only on the phone, so the portal's "minutes trained" and session completion (R3, R4) would stay at zero for every patient. The app now keeps a session record (start, end, minutes, games, completed), updates it after every block, and uploads it with the rest; end-to-end test checks the minutes in the database.
- **One bad row blocked a phone forever.** Free play from Activities after a fresh launch produced trials with an empty session ID; the server refused the whole batch and the phone retried it endlessly, so nothing more from that phone would ever arrive. Now: every row gets a session (free play is its own session); the server stores the valid rows and reports the rest; and the phone sets aside a batch the server can never accept instead of retrying it.
- Integration test covers mixed and invalid batches; OpenAPI updated.

## 2026-12-10 · P22 Release 0.3.1 and handover

- `thelivu-demo-0.3.1.apk` (versionCode 4), demo key, v2 + v3 signatures verified, SHA-256 `113f232dafe5a54e0eeee85a5c4c6812cfb6c55958c8b4a21217ea31e4411c8e`. Contains the Android Back, background-pause and voice fixes.
- Portal: all eight pages pass automated WCAG 2.1 AA checks (axe-core); the private demo link was refreshed with two-factor, audit trail and data download.
- `docs/HANDOVER.md` (and Word copy): every remaining step with who, why and how: client demo, GitHub tag and release (sessions cannot create them), private Netlify deploy (Free plan: visibility only in the dashboard), clinical decisions, hosting, voices and faces, release signing key, data-protection approvals, phone testing, calibration pilot, pre-production security items, release notes.
- Phone test plan updated to 63 checks for 0.3.1; status report refreshed (32 endpoints, eight portal pages, two-factor, Android fixes, calibration tool).
- `tools/md2docx.py` makes the Word copies from the Markdown sources.

## 2026-12-10 · P21 Calibration-pilot report; web demo package

- `tools/analysis/calibration.py` (standard library only): from the pseudonymised research export, per task and level: participants, scored trials, accuracy, median and 75th-percentile correct response time, the time goal in force and the share of answers within it; flags levels that look too easy or hard, goals that look too tight or loose, and too little data; and reports how often participants sit near the 75–80% band. Unit-tested on synthetic data with known answers; part of the local gate.
- The research export now carries the time goal and whether each answer was within it (needed for R7).
- `tools/package_web.sh`: the web demo as a zip for any static host, with security headers and no indexing. Not uploaded: on Netlify's Free plan visibility can only be set in the dashboard, so publishing now would make it public.
- Version 0.3.1 (code 4).

## 2026-12-10 · P20 Android hardening; two-factor sign-in; access-request export; audit trail page

- **Android Back** no longer closes the app (Godot's default would have ended a game or session); a second press within 2 s closes it from home. **Backgrounding** (a call, another app) pauses the game so the time away is not counted as response time, saves state and sends queued data. **Voices:** no English voice reading Tamil or Hindi; the readiness check explains how to install a voice when the phone has none. All tested.
- **Two-factor sign-in** (migration 0005, OpenAPI 2.4.0): authenticator-app codes (RFC 6238, verified against the RFC test vectors), secrets encrypted at rest, one-time use, admin reset after a lost phone; `THELIVU_REQUIRE_ADMIN_2FA=1` (production default) keeps an admin on set-up until it is on. Portal: QR set-up under *My account*, code step at sign-in, two-factor column and reset on *Staff*. Checked in a browser against the real API.
- **Access requests:** *Download all data* on a patient's page (`GET /v1/patients/{id}/export`, audited, no secrets).
- **Audit trail page** for clinic and platform admins (`GET /v1/audit`), in plain words.
- 32 routes, all documented. Tests: app suite, Go unit + integration (2FA, enforcement, export, audit), 14 portal tests, end-to-end.

## 2026-12-10 · P19 Status report for the client

- `docs/reports/2026-12-10/Thelivu-Status-Report-2026-12-10.docx` (5 pages; source `build.js`): summary, what was built, the 21 tasks, compliance with the design rules, testing and the problems it found, hosting, deliverables, decisions needed, next two weeks, limitations.
- CI on `fcfe665`: all six jobs green (app, API + PostgreSQL, contracts, portal, end-to-end, production stack).

## 2026-12-10 · P18 Portal demo hosted (private link); in-page confirmations

- Confirmations (withdraw consent, pause/withdraw patient, sign out devices, disable staff, suspend clinic) now use an in-page dialog instead of the browser's `confirm()`, which some hosts block and which reads like a system warning.
- `VITE_DEMO_ONLY=1` builds a preview with only the synthetic-data entries (no login form that cannot reach a server).
- The demo build is published as a private shareable preview: "Thelivu · Clinic portal (demo)". Checked in that viewer: sign-in to roster works. Printing the hand-over card is blocked inside the preview viewer (works on the real hosted portal).

## 2026-12-10 · P17 Release 0.3.0 (demo APK)

- `thelivu-demo-0.3.0.apk` (versionCode 3), signed with the demo key (v2 + v3 signatures verified), 57 MB, arm64 and armv7. SHA-256 `5b7e3664a7a206b9ebbe5750eaa8285a9d5a9b5b25c47bbdc02e1066138b364c`.
- Offline demo build: no clinic address set, so IDs containing `DEMO` sign in on the phone. For the study, set the clinic address per build or per phone (DEPLOYMENT.md §5).
- Final visual pass on the same code (web build): home in Tamil, activities, 1.A, 6.B in Hindi, 7.A in Tamil, settings; no errors.
- The demo signing key is for demos only; a release key must be created and stored by the owner before any store or study distribution.

## 2026-12-10 · P16 Documentation and 3D model brought up to date

- `ARCHITECTURE.md` 1.0: current system (21 tasks, SDK 1.1, Api sync, accounts, revocation, 26 routes, portal screens, verification layers).
- `REQUIREMENTS.md`: every startup (R) and client (C) requirement now built and tested, except the calibration pilot itself, which needs participants; new platform section P1–P12 (clinics, staff, consent-gated model-training data, security, migrations, scaling, hosting, AI, blockchain n/a).
- `README.md` rewritten for the current system; how to run, test and deploy.
- 3D architecture explorer and `.glb` regenerated: all 21 tasks, the new core services (block adapter, clinic sync), research export, eight portal screens; guided tour rewritten.

## 2026-12-10 · P15b Driver vulnerability fixed

- The new `govulncheck` step found **GO-2026-5004** (SQL injection via placeholder confusion with dollar-quoted strings) in pgx 5.7.2, reachable from our code. Upgraded to pgx 5.9.2, which needs Go 1.25: Go 1.25.7 for CI, the Docker build and development; golang.org/x modules moved to the newest releases that support Go 1.25. All unit, integration and end-to-end tests pass.

## 2026-12-10 · P15 Production hosting kit, verified

- `infra/production/`: Caddy (automatic HTTPS, HSTS, strict Content-Security-Policy, compression, load balancing across scaled API containers), the API image (read-only filesystem, no capabilities), one-shot `migrate` (also sets the application-role password from the secret store), PostgreSQL 16, nightly `pg_dump` backups with retention. Secrets only in `.env` (git-ignored), required by the compose file.
- Verified here: Caddy config valid in both TLS modes; a production portal build behind Caddy with the CSP, against the real API, in a browser: sign-in, roster and patient page with charts, no console errors; documented first-admin SQL signs in.
- New CI job `production-stack` builds the real images and boots the stack with Caddy's internal CA: HTTPS, API through the proxy, headers, auth path, rate limit and a written backup.
- `docs/operations/DEPLOYMENT.md`: host options in India with indicative costs (paid; billing is the operator's), first deployment step by step, updates, backups and restore, scaling, monitoring, environment reference, and why blockchain is not needed.

## 2026-12-10 · P14 Hardening: sign-in rate limit, dependency audit, formatting gate

- **Sign-in rate limit** per client address (default 10 per minute, `THELIVU_AUTH_PER_MINUTE`), on top of per-account lockout, so one address cannot try a common PIN across many IDs. Behind our load balancer (`THELIVU_TRUST_PROXY=1`) the client is the last `X-Forwarded-For` hop, so a spoofed left-most hop cannot reset the limit. Unit-tested.
- **Dependencies:** `npm audit` found a high-severity open-redirect advisory in react-router 6 (shipped to browsers) and critical/high advisories in the dev toolchain. Upgraded to react-router 7 (declarative mode, imports from `react-router`), Vite 8, Vitest 5: **0 vulnerabilities**. Portal re-checked live in a browser.
- **CI** now also runs `gofmt`, `govulncheck` (Go dependencies and standard library) and `npm audit --audit-level=high`. Go sources formatted.

## 2026-12-10 · P13 Portal: enrolment, patient accounts, alerts follow-up, staff, clinics

- **Enrol a patient** (was missing from the portal): name, date of birth (only the year is stored), sex, language, study arm and a PIN chosen with the patient; trivial PINs (1111, 1234) refused. A printable **hand-over card** shows the new Thelivu ID and PIN once.
- **Patient account panel:** pause, withdraw, reactivate, change app language, reset a forgotten PIN, sign out all devices. Each ends current sign-ins where it should, with confirmation and audit.
- **Safety alerts** can now be closed with a short note of what was done (new `POST /v1/alerts/{id}/acknowledge`, migration 0004; once only, own clinic only). Before this, alerts could never leave the list.
- **Staff** page (clinic and platform admins), **Clinics** page (platform admin), **My account** (change password; stays signed in, other browsers signed out). Navigation follows the role. If the server ends a session, the portal returns to sign-in with a notice.
- Demo mode covers every screen (as clinic admin or as platform admin) with in-memory synthetic data.
- **Bug found in the live browser check:** CORS did not allow `PATCH`, so PIN reset and status changes failed from the browser. Fixed, unit-tested, and the contracts check now fails if any served method is missing from CORS.
- Tests: 11 portal tests; Go unit + integration (alerts acknowledgement added); live browser run as clinician, platform admin and a newly created clinic admin; audit rows checked.

## 2026-12-10 · P12 Accounts: revocable sign-ins, staff and clinic management, shared phones

- **Revocation (migration 0003):** tokens were valid until expiry (30 days for a patient) whatever happened. Every authenticated transaction now checks the account (`auth_session_ok`): patient active, staff not disabled, clinic active, token issued after `tokens_valid_after`. A revoked token gets 401 on its next request; the app then drops it.
- **New endpoints** (OpenAPI 2.2.0, 25 routes): clinic onboarding / suspension (platform admin), staff list / add / disable (clinic admin for own clinic), change own password (self-only, enforced by a security-definer function because clinicians cannot update staff rows under RLS), patient status / language / PIN reset, sign out a patient's devices. All audited. Password policy: 12–128 characters, not only digits.
- **Shared phones:** if a different patient signs in on a phone, the previous person's unsent rows are set aside on the phone (never uploaded under the new account) and the local profile starts fresh.
- Contracts check now fails if a served route is missing from `openapi.yaml` or the other way round.
- Tests: integration test covers revocation, PIN reset, pause, staff lifecycle, cross-clinic refusals, duplicate email, password change, clinic suspension; unit tests for validators; E2E adds device sign-out and the shared-phone switch. All pass.

## 2026-12-10 · P11 CI really runs; consent recorded through the API and portal

- **CI had never run:** `hashFiles()` in a job-level `if` made GitHub reject the whole workflow, so every run since November failed in 0 s. Fixed, linted with actionlint, and the app job now runs the same gate as local commits. First green run: app tests, API + PostgreSQL RLS integration, contracts, portal, and the new end-to-end job.
- **Consent gap closed:** research export depended on consent rows, but nothing could record them except SQL. New `GET/POST /v1/patients/{id}/consents` (append-only, clinic-scoped by RLS, validated, audited as `consent_granted:<purpose>` / `consent_withdrawn:<purpose>`), OpenAPI 2.1.0, integration test now grants and withdraws through the API (bad version → 422, other clinic → 404, history newest first, export follows the latest row).
- Portal: *Consent* panel per purpose (care, research, product improvement, model training) with form version, confirmation before a withdrawal, demo data, component test (8 portal tests pass).
- Portal verified against the live API in a browser: sign-in, roster, progress charts, three outcomes, override, consent; database rows and audit entries checked. Fixes from that pass: outcomes timestamps now ISO-8601 UTC; whole-number ticks on the errors chart; override form fields no longer overlap; portal no longer fails on empty 201 replies.

## 2026-12-10 · P10 App ↔ server: sign-in, sync, alerts, overrides, end-to-end test

- New `Api` service in the app (`core/services/api.gd`): signs in against `POST /v1/auth/patient/login` (wrong PIN and lockout give the same answer, so the server never reveals which IDs exist), keeps the token in private storage, and every two minutes and at the end of each session uploads queued trials and events, sends pending "not feeling well" alerts and fetches clinician difficulty overrides. Offline-first is unchanged: with no clinic address the app is the offline demo build.
- Settings: *Clinic connection* card for staff at enrolment (HTTPS-only address, waiting count, send-now button). The "any ID works" hint shows only on offline demo builds.
- **Bug found and fixed by the new end-to-end test:** queued rows were parsed and re-serialised before upload, which turned every integer into a float (`"level": 2.0`); the API's typed decoder rejects that, so no real upload would ever have succeeded. Rows are now sent exactly as stored; a torn last line after a crash is skipped.
- `tools/e2e/run.sh`: throwaway PostgreSQL database → embedded migrations → dev seed → real API → a clinician enrols a synthetic patient and sets an override → the real app (headless Godot) signs in (wrong PIN first), records trials and a block event, raises an alert and syncs → the clinician reads outcomes and alerts; database rows and the audit entry are checked. **Passes.**

## 2026-12-10 · P9b Clinic portal: 21 tasks and the three outcomes

- Task list generated from the app's manifests (`apps/clinic-portal/scripts/gen_modules.py` → `src/api/modules.generated.ts`): names, client task numbers, domains, level counts and primary targets can never drift from the app.
- New *Three outcomes* panel on the patient page: Game (per task, grouped by domain: level, blocks, last block, accuracy trend against the 75–80% band, next step and its reason), Strategy use, Daily life, Readiness (with hints and break offers kept apart from scores).
- Override form covers all 21 tasks with each task's own level range; text explains block adaptation instead of the old 79% staircase.
- Synthetic demo data covers the 21 tasks. Portal tests: 7 pass (new `OutcomesPanel.test.tsx`); production build passes.

## 2026-12-10 · P9a API v2: events, three outcomes, research export, migrations

- Migration `0002_v2_events`: SDK 1.1 trial fields (`scored`, `n`, `n_correct`), `app_events` table with the same tenancy and RLS model as trials, `research_pseudonyms`.
- Embedded migration runner (`internal/migrate`, `api migrate`): owner credentials only, one transaction per file, advisory lock, `schema_migrations` ledger. Applying twice is a no-op (tested).
- `POST /v1/events:batch` (device): idempotent; validates type, answer, rating, decision, accuracy range, sizes, timestamps.
- `GET /v1/patients/{id}/outcomes` (clinic): game, strategy and transfer kept apart (client C12), plus readiness, hints, break offers. Audited.
- `GET /v1/research/trials` (platform admin only): consent-gated per purpose (latest consent wins, withdrawal stops export), stable random pseudonyms, day offsets instead of dates, typed free text dropped. Audited.
- `api healthcheck` for distroless containers; compose now runs db → migrate → seed → api.
- Contracts: OpenAPI 2.0.0, trial schema SDK 1.1 fields, event schema `schema_version` as string (matches the app).
- Evidence: Go unit tests (events, migrate, telemetry, auth) and the PostgreSQL integration test pass, including clinic isolation of events and outcomes, consent grant/withdrawal and de-identification checks; fresh-database smoke test of migrate → seed → serve → login.

## 2026-12-10 · P8 Domain 7 Social cognition: all 21 client tasks built

- 7.A Read the Emotion in Context (`d7_emotion_context`): context, words, described voice and face; "not enough information" and confidence. Levels: clear → subtle → mixed cues (face outvoted) → insufficient. Drawn faces until a licensed photo set is chosen; photos drop into `assets/media/faces/` with no code change.
- 7.B What Might They Mean? (`d7_what_they_mean`): 19 exchanges; meaning, then the words that told you. Levels: explicit → indirect → context-dependent → several plausible meanings with "I would ask". No sarcasm.
- 7.C Consider Another Explanation (`d7_another_explanation`): 6 safe situations with facts; choose → generate → weigh (fact vs guess, ways to find out) → update after news. Unwelcome but possible explanations are never penalised.
- New contract test: exactly one official module for each of the client's 21 tasks (1.A–7.C).
- Specs: `docs/design/THL-SPEC-D7-social.md`. Tests: 51 pass.

## 2026-12-09 · P7 Domain 6 Reasoning: three new tasks

- 6.A Plan the Errands (`d6_plan_errands`): timeline of one-hour stops from 9:00 with opening hours and order rules visible. Puzzles brute-force checked: always solvable, never trivially. Variables: stops → interacting conditions → a change after planning.
- 6.B Shop Within a Budget (`d6_shop_budget`): need list, budget and running money bar on screen; sizes and prices to compare; reason for the choice logged. Variables: alternatives → needs → shrinking budget or out-of-stock.
- 6.C Solve the Household Problem (`d6_household_problem`): eight everyday problems in three languages (`tools/content/build_household_problem.py`), several defensible answers, own idea typed. Stages: clear → compare → constraint → revise.
- Specs: `docs/design/THL-SPEC-D6-reasoning.md`. Tests: 47 pass (new `tests/test_reasoning.gd`).

## 2026-12-09 · P6 Domain 5 Visual learning: three new tasks

- 5.A Where Did I Put It? (`d5_where_put_it`): cupboard compartments, immediate and delayed placement. Variables: objects → delay → similar-looking compartments. Measures swaps and retention.
- 5.B Remember the Route (`d5_remember_route`): guide dot demonstrates a route on a 4 x 4 building plan; walk it by tapping neighbouring junctions only (no planning). Variables: steps → delay → similar junctions. 16 distinct landmarks per theme.
- 5.C Pack From Memory (`d5_pack_from_memory`): study a packed bag twice; pick from a larger set. Variables: items → delay → recoloured look-alike lures.
- Specs: `docs/design/THL-SPEC-D5-visual.md`. Tests: 44 pass (new `tests/test_visual.gd`).

## 2026-12-09 · P5 Domain 4 Verbal learning: three new tasks

- 4.A Remember the Shopping List (`d4_shopping_list`): spoken lists from two categories, two learning trials, filler, delayed recognition. Variables: list length → delay → related lures.
- 4.B Pass On the Message (`d4_pass_message`): eight fictional voicemails in three languages (`tools/content/build_pass_message.py`), questions per detail with "I don't remember". Variables: details → delay → a similar interfering message.
- 4.C Learn Names and Roles (`d4_names_roles`): study, test, study, test, filler, delayed test; name visible at test. Variables: pairs → delay → similar roles from one workplace.
- Shared SDK widgets: `FillerTask` (non-verbal bubble tap for delays) and `PickGrid` (multi-select recognition).
- Specs: `docs/design/THL-SPEC-D4-verbal.md`. Tests: 40 pass (new `tests/test_verbal.gd`, including a content check of every message in all three languages).

## 2026-12-09 · P4 Domain 3 Working memory complete

- 3.A Update the Basket (`d3_update_basket`): list → hidden → remove/add/replace updates → pick the final basket. Variables: items → changes → interval between updates. Measures omissions, persistence of removed items, intrusions.
- 3.B Rearrange the Errands (`d3_rearrange_errands`): spoken and shown errands, one rule fixed per block (last-to-first or first-to-last), tap the new order with Undo. Variable: sequence length 2–6.
- 3.C Track the Delivery Van was reworked earlier today.
- Specs: `docs/design/THL-SPEC-D3-working-memory.md`. CLIENT?-5 extended to Domain 3 strategy prompts.
- Tests: 37 pass (basket replay and lure tests, errand rule tests).

## 2026-12-09 · P2 Domain 1 Attention: three new tasks

- 1.A Catch Your Bus (`d1_catch_your_bus`): bus stop, your route always visible, one large button. Variables: block length → target frequency → gap variability → background movement → longer monitoring. Correct rejections are logged but not scored.
- 1.B Find It on the Shelf (`d1_find_on_shelf`): unbranded drawn products, no reading. Variables: items → similar-looking distractors (same container and colour, different label symbol) → promotional clutter. Hints are logged and left out of accuracy.
- 1.C Watch the Door, Listen for Your Name (`d1_watch_the_door`): token display plus called names (phone voice, captions as fallback). Variables: single → spaced → mixed → overlapping streams → event pace. Dual-task cost is measured inside each block.
- SDK: a level row may set the block length (`trials`); the game screen sizes the progress bar after the module builds. `Voice.call_out()` speaks task material even when spoken instructions are off.
- Specs: `docs/design/THL-SPEC-D1-attention.md`. Tests: 35 pass (new `tests/test_attention.gd`).

## 2026-12-09 · P3 Speed tasks and Track the Delivery Van reworked to the client spec

- 2.A Sort the Deliveries (`d2_sort_deliveries`): parcels on a belt, four zone stickers (colour + shape), bins are the always-visible key. One variable: pace (self-paced → 1.55 s). Rule switching removed.
- 2.B Check the Price Tags (`d2_check_price_tags`): shelf tag vs shopping slip, shapes first, digits as an optional look. Variables in order: length → one-position differences → time limit.
- 2.C Find the Sign (`d2_find_the_sign`): pictogram noticeboard (town or hospital). Variables: array size → fixed vs shuffled layout → time limit. Touch near-misses reported apart from search errors.
- 3.C Track the Delivery Van (`d3_track_van`): self-paced cues, no time limit, visible practice. Variables: moves → grid size.
- Adaptation: accuracy alone decides "down"; "up" also needs 70% of trials within the soft goal (speed second). ADR-0008 amended.
- Specs: `docs/design/THL-SPEC-D2-speed.md`. Strategy prompts for Speed proposed by us (CLIENT?-5).
- Tests: 32 pass, including new logic tests (`tests/test_speed_wm.gd`) and the one-variable rule on all four tasks. Screens checked in the web build (en/ta/hi).
- Next: Domain 1 Attention (three new tasks), then Working memory 3.A and 3.B.

## 2026-12-09 · P1 platform: block adaptation, strategy, transfer, readiness

- Adaptation: `core/block_adapter.gd` replaces the staircase. Level is fixed for a block; the next level rises only after two stable blocks at ≥80% accuracy, falls after a block under 60% or two under 70%, and holds when a fatigue signal appears (errors bunched at the end, or a 25-point drop between halves). Clinician locks and floors win. Tests: `tests/test_block_adapter.gd`, including a simulated learner that settles at 70–88% accuracy.
- SDK 1.1 (`sdk/game_module.gd`, `sdk/game_context.gd`): block summary gains first/second-half accuracy, fatigue flag, response-time variability, hints, task-specific measures. Readiness motor factor scales time goals (1.0–1.6×).
- Readiness check (`shell/screens/readiness_screen.gd`): vision, hearing, touch speed, reading comfort, scenario familiarity. Runs before first use and from Settings; sets text size, captions, reading support and motor factor.
- Strategy prompt after each task's first block; answers logged as `strategy_response` events.
- *Practise in daily life* screen (`shell/screens/daily_life_screen.gd`): transfer activities for tasks already played, with easy/OK/hard ratings logged as `transfer_log` events.
- Review screen explains the block decision in plain words and offers a break when fatigue appears (`break_offer` event).
- Telemetry: second queue for non-trial events; `sync()` now uploads trials then events (`/v1/events:batch`, server side in P9).
- Store schema v2. Domain order follows the client (Attention first).
- Contracts: module schema 1.1 (spec fields, archived `x_` ids), new `app-event.schema.json` with examples.
- Six earlier games archived to `modules/_archive/` (reasons in THL-DES-001 §4); their logic tests kept in `tests/test_archive.gd`.
- New contract tests: one variable per level step, distinct primary targets, strategy/transfer strings in three languages, no interface variables in levels.
- `docs/sdk/MODULE_GUIDE.md` rewritten for SDK 1.1.
- Evidence: 27 test suites pass headless; contracts validate; web build screenshots of the new screens checked.
- Next: P3/P4 rework (Find the Sign, Check the Price Tags, Sort the Deliveries, Track the Delivery Van), then P2 Domain 1.

## 2026-12-09 · Client spec alignment begins

- Received the client's task-design document (1 Dec 2026); stored in `docs/client/`.
- Reconciliation: `docs/design/THL-DES-001-client-spec-reconciliation.md`. 21 official tasks; 4 earlier games reworked, 6 archived, 17 new.
- Decisions: ADR-0007 (client numbering and task set), ADR-0008 (block-based adaptation, supersedes ADR-0004), ADR-0009 (strategy and transfer as separate outcomes).
- Requirements traceability: `docs/requirements/REQUIREMENTS.md`.
- Plan, in order:
  - P1: platform (domain order, adapter, strategy, transfer, readiness, audio);
  - P2–P8: Domains 1–7;
  - P9: server and portal;
  - P10: verification, APK, test plan, report.

## 2026-11-21 · Demo APK 0.2.0

- 10 games (earlier set), clinic portal, Go API with row-level security, 3D architecture explorer, CI.
- Commits `d886db8` … `452b4a6`.
