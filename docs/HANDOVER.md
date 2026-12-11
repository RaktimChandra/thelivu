# THL-HANDOVER-001 · What is left, who does it, why, how and when

Release 0.4.3 · 11 December 2026 (Android app 0.3.4) · the full step-by-step list to production is in ROADMAP-TO-PRODUCTION.md, costs in COSTS.md

Everything that can be built and tested without your accounts, your money or the clinical and legal teams' decisions is done and tested. This list is the rest, in the order to do it. Each item says **who**, **why**, **how** and **when**.

Legend: 🧑 you (Raktim) · 🏥 SRM / SCARF clinical team · ⚖️ counsel / ethics committee · 🏛 university or client (accounts, money, approvals) · 🛠 engineer (Raktim or a hired developer), once the item before it is done.

---

## 0. How the owner sees every clinic's every patient (already built)

The client (platform owner) signs in to the **clinic portal** as *platform admin*. There he sees:

- **Patients:** every patient of every clinic, with a *Clinic* column and a clinic filter; today's sign-ins, training, alerts.
- **A patient's page:** progress charts, the three outcomes, an **Activity** timeline (every session, game, level change, strategy and everyday-practice answer, comfort check, "not feeling well" press, consent and notice change, override and staff action), consent history, account, and *Download all data*.
- **Clinics:** add, suspend and reactivate subscribing clinics. **Staff:** add staff to any clinic. **Audit trail:** every view and change by anyone.
- **Notices & agreements:** draft, fill in and publish the clinic agreement, data processing agreement, staff terms, the patient notice in Tamil, Hindi and English, and the study consent form; see every acceptance.

Each clinic sees only its own patients. This needs the hosted server (E below); until then the portal runs on synthetic demo data (*Demo as platform admin*).

---

## A. For the client meeting 🧑 · when: now

### A1. Install the app on the client's phone

**Why:** the client checks the app on their own phone.

**How:**

1. Send `thelivu-demo-0.3.4.apk` to the phone (WhatsApp as a *document*, email, Google Drive or a USB cable).
2. On the phone, tap the file. If Android asks, allow *Install unknown apps* for that app (WhatsApp, Files or Chrome).
3. Google Play Protect may warn about an unknown developer, because the demo key is not a Play Store key. Tap *More details → Install anyway*.
4. Open **Thelivu**, choose a language, sign in with **`THL-DEMO-01`** and PIN **`2468`**. The app now shows the **privacy notice** in the chosen language with three optional choices (all off), then the comfort check, then home. Demo IDs containing `DEMO` show two weeks of sample history; any other ID with 4 or more characters starts a fresh profile.
5. If an earlier 0.3.x is already on the phone, 0.3.4 installs over it and keeps the progress (it shows the notice once).

**Good to know:** the app works fully offline. *Settings → Your data* reopens the notice and choices. If the phone has no Tamil or Hindi text-to-speech voice, the words appear on screen.

### A2. Show the clinic portal

**How:** open the shared portal preview link, or serve the `03-Clinic-Portal-Demo` folder from the delivery zip (CLIENT-PITCH, "Opening the portal demo"). Synthetic data only; nothing is saved. Try:

1. *Demo as platform admin (all clinics)* → Patients (two clinics, clinic column) → a patient → Activity.
2. *Notices & agreements* → *Staff terms of use* → **Publish**. Then *Sign out* → *Explore with synthetic demo data*: the clinic admin must read and accept the terms before working.

### A3. Present the status report
`Thelivu-Status-Report-2026-12-10.docx`. Its last section lists the decisions to take (D below).

---

## B. GitHub: tag and release 0.4.3 🧑 · when: today, about 3 minutes

**Why:** pins the exact code behind the APK the client tested, and keeps the APK with it.

**Why it is a manual step:** the automated GitHub access used to build this project can push commits but cannot create tags or releases (HTTP 403). That is a limit of that access, not a repository setting.

1. `https://github.com/RaktimChandra/thelivu` → **Releases** → **Draft a new release**.
2. **Choose a tag** → type `v0.4.3` → **Create new tag: v0.4.3 on publish**. Target: **main**.
3. Title: `Thelivu 0.4.3 (demo)`.
4. Description: paste the release notes from section L.
5. **Attach binaries**: drag in `thelivu-demo-0.3.4.apk`.
6. Tick **Set as a pre-release** → **Publish release**.

*From a terminal instead:* `gh release create v0.4.3 thelivu-demo-0.3.4.apk --repo RaktimChandra/thelivu --target main --prerelease --title "Thelivu 0.4.3 (demo)" --notes-file notes.md`

---

## C. Web demo on Netlify, kept private 🧑 · when: whenever you want a browser copy, about 5 minutes, free

**Why:** a playable copy of the patient app for people without an Android phone.

**Why it is a manual step:** on the Free plan a project's visibility can only be set in the Netlify dashboard; uploading first would make it public for a while.

1. `app.netlify.com` → **Team settings → General → Visitor access → Default project visibility** → **Private** → Save.
2. Unzip `Thelivu-Web-Demo-0.3.4.zip` (in the delivery: `02-Patient-App-Web-Demo`) into a folder.
3. **Projects → Add new project → Deploy manually** → drag the **folder** in.
4. Check the project's **Project configuration → General → Visitor access** says **Private**.

---

## D. Decisions from the clinical team 🏥 · when: next meeting

The app already works with Thelivu's proposed answer; these confirm or change it.

| # | Decision | Why it matters | What we use now |
|---|---|---|---|
| D1 | Level-change thresholds (CLIENT?-1) | How quickly tasks get harder or easier | Up after 2 blocks ≥ 80% (and ≥ 70% within the time goal); down after 1 block < 60% or 2 < 70% |
| D2 | Recorded voices (CLIENT?-2) | Phone voices are robotic; some phones lack Tamil or Hindi | Phone voice, else words on screen (F1) |
| D3 | Face photographs for 7.A (CLIENT?-3) | Validated faces make emotion tasks credible | Drawn faces (F2) |
| D4 | Choice lists for "generate alternatives" (CLIENT?-4) | Typing is hard on a phone | Choices plus "something else" |
| D5 | Strategy prompts Thelivu proposed (CLIENT?-5) | C11 needs one per task | Marked "proposed" in the task specs |
| D6 | Consent form version name | The portal records which form was signed | `SCARF-ICF-v1` |
| D7 | Retention period after withdrawal | How long data is kept (at least one year by law) | Not set; nothing is erased automatically |

**How:** one meeting; send the answers. Each change is one commit.

---

## E. Hosting the real system 🏛 then 🛠 · when: as soon as the university or client agrees to pay

**Why:** until a server exists, the app is an offline demo and the portal shows synthetic data. The owner's view of every clinic (section 0) needs this.

**Cost (indicative):** ₹1,500–3,500 a month for one server, or ₹5,000–10,000 a month with a managed database (recommended), plus ₹800–1,500 a year for a domain. **Paid item: flag to the funder.**

1. 🏛 Choose a provider with an **India region** (AWS Mumbai/Hyderabad, Azure Central India, Google Cloud Mumbai, or SRM's servers if they can serve HTTPS to the internet). Billing in the university's or project's name.
2. 🏛 Buy a domain (e.g. `thelivu.in`); point `api.<domain>` and `portal.<domain>` at the server.
3. 🏛 Accept the provider's data processing terms; note them for the ethics committee.
4. 🛠 Deploy with `docs/operations/DEPLOYMENT.md` §3: copy the repo, fill `.env` with four secrets (`openssl rand -hex 32`), `docker compose up -d --build`, check `/readyz`.
5. 🧑 Keep `.env` in a password manager. `DATA_KEY` must survive with the backups.
6. 🛠 Create the first platform admin (DEPLOYMENT.md §3.7); in the portal turn on two-factor, change the password.
7. 🧑 **Publish the documents (H2) before adding the first clinic.**
8. 🛠 Add the clinic and its clinic admin; run the clinic-server checks in the phone test plan §9 with a real phone.
9. 🏛 Copy backups off the server weekly; keep them a year; test a restore monthly (DEPLOYMENT.md §6).

---

## F. Content still to come 🏥 · when: during the pilot

- **F1. Recorded voices:** a native speaker records each line (about 300 per language) on a phone; files go in `i18n/voice/<lang>/<clip>.ogg`. The app plays them first when present.
- **F2. Licensed face photographs:** apply for the IIM Indore Indian Face Database or AIIMS AFTER research licence; photos go in `assets/media/faces/`.

---

## G. Study build of the app 🧑 then 🛠 · when: after E

### G1. Create the release signing key 🧑 (once, ever)

**Why:** Android only installs an update signed with the same key. Lose it and every phone must reinstall. The demo key must not be used for the study.

```
keytool -genkeypair -v -keystore thelivu-release.keystore -alias thelivu -keyalg RSA -keysize 4096 -validity 10000
```
Long password; press Enter at the key password so both match. Store the file and password in a password manager **and** one offline copy (the 3 TB SSD). Never commit it or send it in chat.

### G2. Build the study APK 🛠
Set the server address (`thelivu/api_base` in `project.godot`, or per phone in *Settings → Clinic connection*), bump the version, export, sign with the release key (Godot reads `GODOT_ANDROID_KEYSTORE_RELEASE_PATH`, `_USER`, `_PASSWORD`).

### G3. Optional: Google Play internal testing 🏛
Easier installs and updates. Needs a Google Play developer account (one-time fee). **Paid item.**

---

## H. Data protection and approvals ⚖️ 🏛 🏥 · when: before any real participant; DPDP duties apply from 13 May 2027

**Built and tested:** patient notice in three languages with versioned acknowledgement; optional choices off by default and withdrawable in the app; consent records with representative and witness (ICMR 2017); clinic agreement, data processing agreement and staff terms that block portal use until accepted; erasure of withdrawn patients; a retention command; access-request export; activity timeline; audit trail; breach-response procedure (`docs/security/BREACH-RESPONSE.md`); DPIA draft (`docs/security/DPIA.md`).

**Left for people:**

| # | Who | What | Why | How |
|---|---|---|---|---|
| H1 | ⚖️ | Review the seven shipped templates | They are engineering drafts written against DPDP rule 3, ICMR 2017 and MHCA s.23, not legal advice | Read them in the portal (*Notices & agreements*, owner) or in `services/api/internal/legal/templates/`; send changes; the engineer updates the templates |
| H2 | 🧑 owner | **Fill the blanks and publish** | Nothing is shown to clinics, staff or patients until published; publishing is refused while a `{{BLANK}}` remains | Portal → *Notices & agreements* → each document → *New draft from template* → *Edit* → replace every highlighted blank → *Save draft* → *Publish*. Blanks: owner's legal name, grievance contact and reply days (**90 or fewer**, DPDP rule 14), retention text, hosting region and provider, plan, fees, payment terms, notice days, availability, export days, liability clause, jurisdiction city, sub-processor notice days; for the study form: title, protocol ID, PI and IEC names and contacts, purpose, duration, days per week, risks, benefits, costs, withdrawal handling |
| H3 | 🏥 | Native-speaker check of the Tamil and Hindi notice and the app's privacy strings | Machine-assisted translations | Check against English; send corrections |
| H4 | ⚖️ 🏥 | Ethics committee approval | Required now (ICMR 2017) | Submit the study consent form, capacity and representative process, the DPIA and the data flows |
| H5 | 🏥 | Retention period (D7) | Data kept until erased | Decide, then schedule `retention` (DEPLOYMENT.md §6b) |
| H6 | 🏛 | Data-sharing agreement | Before any pseudonymised data leaves SRM for model training | Template from the university's research office |
| H7 | 🧑 | Fill the roles table in the breach procedure | The CERT-In clock is 6 hours | `docs/security/BREACH-RESPONSE.md` §1 |
| H8 | 🧑 ⚖️ 🏥 | Sign the DPIA | Records that risks were considered | `docs/security/DPIA.md` §5 |

---

## I. Testing on real phones 🧑 🏥 · when: this week

Follow `Thelivu-Phone-Test-Plan-0.3.2.docx` on one low-end phone (2–3 GB RAM, Android 9–11) and one recent phone. For anything that does not match, note phone, Android version, language, task and level, what happened, and a screenshot. Each item becomes a fix.

---

## J. Calibration pilot 🏥 then 🛠 · when: after E, G and H

1. 🏥 A small group trains 1–2 weeks with research consent recorded.
2. 🛠 Owner downloads the research export (`GET /v1/research/trials?purpose=research&recipient=<who receives it>`; the recipient is recorded with the pseudonyms the export holds).
3. 🛠 `python3 tools/analysis/calibration.py export.json` reports accuracy, response times and flags per task and level.
4. 🏥 The team decides changes, one difficulty variable at a time; an engineer updates `levels.json`.

---

## K. Before real participant data 🏛 🛠 · when: before J

| Item | Why | How |
|---|---|---|
| Penetration test | An outside check finds what builders miss | A security firm or SRM's information-security team. **Paid item** |
| Android Keystore for the on-phone key | The local key sits in app storage | Small Godot Android plugin (about a day) |
| Admin two-factor on | Production default | Check `REQUIRE_ADMIN_2FA=1` in `.env` |
| Rate limit at the load balancer | The app's limit is per server | Provider's WAF rule |
| Monitoring that reaches a person | Breach clocks | Built in from 0.4.3: `METRICS_TOKEN` + `watch.sh` → ntfy on the owner's phone (`docs/operations/MONITORING.md`) |

---

## L. Release notes for v0.4.3 (paste into the GitHub release)

```
Thelivu 0.4.3 (demo) · Android app 0.3.4

New in 0.4.3:
- Staff: invite by email (they choose their own password); admins send password links; last sign-in and a 90-day access review.
- Safety: alerts nobody follows up go to the clinic's admins after a day, then to the owner; each clinic sets its own missed-days alert.
- Transparency: every time the owner opens a patient record is listed on that clinic's Audit page; the audit trail can be searched and downloaded.
- Email health: bounces and complaints stop mail to an address; the owner's Email delivery page shows failures and resends; a warning on the Overview.
- Billing: purchase-order numbers, part payments with TDS, credit notes, reminders at 7/15/30 days overdue, a revenue report and invoice register (CSV).
- Portal: a progress report to print for the case file; a Help page with the guide and these notes; a plain message on browsers too old for the portal.
- App 0.3.4: sends its version (old apps can be asked to update without losing training); a wrong phone clock no longer loses data; a phone offline for weeks keeps everything; credits and licences screen.
- Operations: built-in scheduler (billing daily, retention monthly), backups encrypted with age (restore tested), /metrics and watch.sh alerts to a phone, staging and release process.
- Tests: midnight and 31 March in India time; black-box 409 checks; UAT 15 journeys; 20-round 10,000-patient simulation.
- API 2.10.0 (76 endpoints), migrations 0014-0018.

From 0.4.2:
- Instruction demos: the demo finger always lands on the button it presses, at any size (the client saw it halfway to the right row in an earlier APK); it follows its target while moving and fades out between taps. Two new tests check every game's demo, including on the real instructions screen.
- New Thelivu logo (a lens of clarity with rising steps): app icon (standard, adaptive, Android 13 themed), splash screen, language and sign-in screens, portal, web demo, store graphics. Brand guide: docs/brand/BRAND.md.

From 0.4.1:

New in 0.4.1 (server and portal; the Android app is 0.3.2, unchanged):
- Study blinding: only staff marked as unblinded (the study coordinator) see or set study arms.
- The owner sees patients as pseudonyms (P-xxxxxxxx) by default; names only if switched on, audited.
- Patients under 18 need a parent's or guardian's name, relationship and recorded consent.
- Speed at 10,000 patients: roster, overview and research export rewritten; new indexes (migrations 0012-0013).
- Billing: a period can never be invoiced twice (found by the simulation).
- Simulation of 10 hospitals and 10,000 patients, 50 rounds x 50 checks, with a timed restore drill.
- Drafts for clinical safety procedures, the grievance process and pilot installation; a translation review workbook.
- API 2.9.0 (61 endpoints), migrations 0011-0013.

From 0.4.0:

New in 0.4.0 (server and portal; the Android app is 0.3.2, unchanged):
- Overview for the owner: totals per clinic, patients who played each of the last 30 days, and what needs attention (alerts waiting, low engagement, overdue invoices, plan limits).
- Billing: each clinic's fee, cycle and patient limit; numbered GST invoices (CGST+SGST or IGST; bill of supply without a GSTIN), printable; payments and voids recorded; a daily job issues invoices when a period starts. Patients are never locked out for non-payment.
- Staff password reset by email (30-minute single-use link), alert emails to clinic staff (patient named by Thelivu ID only), and alerts for patients who stop training.
- Roster search on the server past 2,000 patients; sign-out after 15 idle minutes on real accounts.
- API 2.8.0 (58 endpoints), migrations 0009-0010. Clinic onboarding and support playbooks, guides, and a 200-item gap register.

From 0.3.2:

- Owner and clinics: the platform owner sees every clinic's patients (clinic column and filter) and each patient's full activity timeline.
- Notices and agreements: the owner drafts, fills in and publishes the clinic agreement, data processing agreement, staff terms, the patient notice (Tamil, Hindi, English) and the study consent form; clinic staff must accept the current versions before using the portal; every acceptance is kept.
- Patients see the notice in their language after sign-in and on each new version, can listen to it, and choose research, app improvement and model training (all off by default); Settings > Your data changes them.
- Consent records who signed (patient or legal representative) and any impartial witness.
- Erasure of withdrawn patients (name and details only, or everything), final and audited; a retention command with a one-year floor; deletes limited to clinic admins and the owner.
- Fixes: emotion faces' open mouth could fail to draw; timers could fire into closed screens; sign-in now goes through the notice and the comfort check.
- API 2.7.0 (45 endpoints), migrations 0006-0007 (0.3.2).

Demo APK: offline; sign in with THL-DEMO-01 / 2468. Signed with the demo key: not for the Play Store or the study.
SHA-256: f19a81f9918eb92dbbb790c74a4ad0a33d2f636e0fdd00b34a20a34d3c2450c5
Synthetic data only. Training prototypes; not a validated assessment.
```

---

## M. Where everything is

| Thing | Where |
|---|---|
| Source code, docs, history | Private GitHub repo `RaktimChandra/thelivu` (also `Thelivu-Source-0.3.2.zip`) |
| Week-by-week log | `docs/PROGRESS.md` |
| How to run, test, deploy | `README.md`, `docs/operations/DEPLOYMENT.md` |
| Security and data protection | `docs/security/DATA-PROTECTION.md`, `DPIA.md`, `BREACH-RESPONSE.md` |
| Legal templates | `services/api/internal/legal/templates/` (also in the portal) |
| Requirements and status | `docs/requirements/REQUIREMENTS.md` |
| Task specifications | `docs/design/THL-SPEC-D1…D7` |
| Demo signing key | `thelivu-demo.keystore` (sent earlier; keep it and its password private). Needed only to build more demo APKs that install over this one |
| Automated checks | GitHub → Actions (six jobs on every push) |
