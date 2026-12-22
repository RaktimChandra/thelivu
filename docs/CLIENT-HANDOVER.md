# THL-HANDOVER-002 · Handing Thelivu over to the client

22 December 2026 · release 0.4.7 (app 0.3.7, API 2.21.0)

This is the path from "the client tests it" to "the client, his group and his startup own it". It is in four stages: who does what, test it, accept it, take it over.

## 1. Who does what

| | Development team (Raktim) | Client (owner, his group and startup) |
|---|---|---|
| App, portal, server software | Builds, tests, fixes, documents | Tests on his own phone; accepts |
| Server and hosting | Sets up and deploys (`infra/production/setup.sh`), monitors, backs up, updates | Opens and pays for the cloud account, domain and email service |
| Clinical study and validation | Provides guidelines and templates (`docs/clinical/STUDY-GUIDE.md`); adds features the study needs | Runs the study: psychiatrist sign-off, native-speaker review, ethics approval, CTRI, consent, outcomes, analysis |
| Legal, regulatory, business | Drafts templates and checklists | Counsel's review, the medical-device determination, the company, Play account, pricing |

## 2. Test it on your phone (about 30 minutes)

Install `thelivu-demo-0.3.7.apk`:
1. Send it to yourself as a document.
2. Open it, allow "install unknown apps" for that app, and choose **Install anyway** if Play Protect asks.

The demo runs entirely on the phone, with no server. Any ID and a 4-digit PIN signs in, for example `THL-DEMO-01` and `2468`. A demo patient, Meena, has two weeks of history.

Tick each line, or note what went wrong and on which screen:

- [ ] **Language and sign-in:** choose Tamil, then Hindi, then English in Settings; every screen changes language.
- [ ] **Home:** today's minutes, the week's dots and today's focus make sense; "Continue today's session" starts training.
- [ ] **A session:** play three games. Each shows instructions with a moving demo, a practice round, then the game; the rest screen appears between blocks.
- [ ] **All 21 games:** open each from *Activities*, read the instructions, play one round. Nothing is cut off or overlaps, and every button responds.
- [ ] **Text size:** Settings, then A++; Home and two games still read well (they may scroll).
- [ ] **Safety:** "I'm not feeling well" on Home shows the help screen with Tele-MANAS 14416.
- [ ] **Interruptions:** take a call, or switch apps, in the middle of a game; it pauses and continues.
- [ ] **Offline:** airplane mode on; everything still works.
- [ ] **Back button:** Android Back on each screen goes back. In a game it pauses. On Home, a second press within 2 seconds closes the app.
- [ ] **Reminder:** Settings, then a daily reminder for a minute from now; close the app; the reminder arrives. Some Xiaomi, Vivo and Oppo phones need "allow" for the app's battery use; the app explains how.
- [ ] **Progress:** the Progress screen matches what you played.

The clinic portal demo is a private web page with made-up data. Its sign-in screen offers:
- **Explore with synthetic demo data:** a clinic admin;
- **Demo as platform admin:** the owner, who sees all clinics;
- **Or see it as:** a clinician, a viewer, clinic billing, owner support or owner billing.

Try at least the owner, a clinician and a viewer. Each sees only what that kind of account may see. The full 69-check plan for the clinical team's phones is `docs/testing/PHONE-TEST-PLAN.md`.

**Report a problem** with three things: the screen or game, what you did, and a screenshot. Every fix comes back as a new APK that installs over the old one.

## 3. Acceptance

The client confirms in writing (an email is enough) that:
1. the app and portal work as tested above, on his phone;
2. the documents listed in §5 were received.

From then on, changes are new requests, not fixes.

## 4. Taking it over

| What | How | Who |
|---|---|---|
| Source code and its history | GitHub: *Settings → Transfer ownership* of `RaktimChandra/thelivu` to the startup's GitHub account (or a copy pushed to theirs). CI and the documents move with it | Raktim, once the client has a GitHub organisation |
| The server | `setup.sh` on the startup's own cloud account; the secrets (`.env`) and the backup key go into the startup's password manager | Raktim deploys; the client holds the keys |
| The app signing key | The demo key is for demos only and never goes to Play. For Play, a new key is made in the startup's name (`HANDOVER.md` G1) with Play App Signing | Raktim makes it with the client; the client keeps it |
| Accounts | Cloud, domain, email, Google Play, Apple (if ever): all in the startup's name, with two-step sign-in; the developer gets his own login, not the owner's | Client |
| Documents | The repository's `docs/` folder (§5) | Already in the repository |

## 5. What is in the repository

| Need | File |
|---|---|
| Where everything stands, what is left | `docs/ROADMAP-TO-PRODUCTION.md`, `docs/HONEST-STATUS.md`, `docs/GAP-REGISTER.md` |
| Costs | `docs/COSTS.md` |
| Running a study | `docs/clinical/STUDY-GUIDE.md`, `docs/clinical/CLINICAL-SAFETY-SOPS-DRAFT.md` |
| Language review | `python3 tools/i18n/review_sheet.py review.xlsx` (English, Tamil and Hindi side by side) |
| Legal templates (for counsel) | `services/api/internal/legal/templates/` |
| Data protection | `docs/security/DPIA.md`, `DATA-PROTECTION.md`, `BREACH-RESPONSE.md`, `docs/legal/GRIEVANCE-PROCESS.md` |
| Deploying and running the server | `docs/operations/DEPLOYMENT.md`, `docs/operations/` playbooks |
| Testing | `docs/testing/TEST-REPORT.md`, `PHONE-TEST-PLAN.md`, `ACCESSIBILITY.md` |
| Guides for patients and clinicians | `docs/guides/` |
| Engineering history | `docs/PROGRESS.md`, `docs/adr/` |
