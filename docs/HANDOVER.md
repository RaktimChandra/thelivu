# THL-HANDOVER-001 · What is left, who does it, why, and how

Release 0.3.1 · 10 December 2026

Everything that can be built and tested without your accounts, your money or the clinical team's decisions is done and tested. This list is the rest: every remaining step, in the order to do it. Each item says **who**, **why** and **how**.

Legend: 🧑 you (Raktim) · 🏥 SRM / SCARF clinical team · 🏛 university or client (accounts, money, approvals) · 🤖 Claude or an engineer, once the item before it is done.

---

## A. For the client meeting (today)

### A1. Install the app on the client's phone 🧑

**Why:** the client checks the app on their own phone.

**How:**

1. Send `thelivu-demo-0.3.1.apk` to the phone (WhatsApp as a *document*, email, Google Drive or a USB cable).
2. On the phone, tap the file. If Android asks, allow *Install unknown apps* for that app (WhatsApp, Files or Chrome).
3. Google Play Protect may warn about an unknown developer, because the demo key is not a Play Store key. Tap *More details → Install anyway*.
4. Open **Thelivu**, choose a language, sign in with **`THL-DEMO-01`** and PIN **`2468`**. Demo IDs containing `DEMO` show two weeks of sample history; any other ID with 4 or more characters starts a fresh profile.
5. If 0.3.0 is already on the phone, 0.3.1 installs over it and keeps the progress.

**Good to know:** the app works fully offline. If the phone has no Tamil or Hindi text-to-speech voice, the words appear on screen and the readiness check says how to add a voice (Settings → Accessibility → Text-to-speech → *Speech Services by Google* → install the language).

### A2. Show the clinic portal 🧑

**Why:** the clinician side of the platform.

**How:** open the artifact **"Thelivu · Clinic portal (demo)"** in Claude. To let the client open it, use *Share* on that page. It holds synthetic data only and nothing is saved. Two entries: *Explore with synthetic demo data* (clinic admin) and *Demo as platform admin (all clinics)*. Printing the hand-over card does not work inside that preview; it works on the real hosted portal.

### A3. Present the status report 🧑
`Thelivu-Status-Report-2026-12-10.docx` (5 pages). Section 8 lists the decisions to take with the client (see D below).

---

## B. GitHub: tag and release 0.3.1 🧑 (about 3 minutes)

**Why:** a release pins the exact code behind the APK the client tested, and keeps the APK with it.

**Why Claude could not:** in this kind of session GitHub accepts commits to branches but refuses tags and releases (HTTP 403, "not permitted for this session type"). That is a limit of the session itself, not a setting in your repository, so there is nothing to switch on. Do it yourself in the browser:

1. Open `https://github.com/RaktimChandra/thelivu` → **Releases** (right-hand column) → **Draft a new release**.
2. **Choose a tag** → type `v0.3.1` → **Create new tag: v0.3.1 on publish**. Target: **main**.
3. Title: `Thelivu 0.3.1 (demo)`.
4. Description: paste the release notes from section L at the end of this file.
5. **Attach binaries**: drag in `thelivu-demo-0.3.1.apk`.
6. Tick **Set as a pre-release** (it is a demo build) → **Publish release**.

The repository is private, so the release is visible only to you and collaborators you add.

*Alternative, from a terminal with the GitHub CLI:* `gh release create v0.3.1 thelivu-demo-0.3.1.apk --repo RaktimChandra/thelivu --target main --prerelease --title "Thelivu 0.3.1 (demo)" --notes-file notes.md`

---

## C. Web demo on Netlify, kept private 🧑 (about 5 minutes, free)

**Why:** a playable web copy of the patient app for people without an Android phone.

**Why Claude did not upload it:** on your Free plan, a project's visibility can only be set in the Netlify dashboard. Uploading first would have made it public for a while.

**How:**

1. `app.netlify.com` → **Team settings → General → Visitor access → Default project visibility** → **Private** → Save. New projects now start private; on the Free plan only you, signed in, can open them.
2. Unzip `Thelivu-Web-Demo-0.3.1.zip` into a folder.
3. **Projects → Add new project → Deploy manually** and drag the **folder** onto the page.
4. Open the project's **Project configuration → General → Visitor access** and check it says **Private**.
5. Later, to share it with the client: switch it to Public, or use a shared password (Netlify Pro), or ask Claude to redeploy it elsewhere.

To rebuild the zip after changes: `tools/package_web.sh`.

---

## D. Decisions from the clinical team 🏥

Each is written up in `docs/design/THL-DES-001` and the task specs. The app already works with Thelivu's proposed answer; these confirm or change it.

| # | Decision | Why it matters | What we use now |
|---|---|---|---|
| D1 | **Level-change thresholds** (CLIENT?-1) | Decides how quickly tasks get harder or easier | Up after 2 blocks ≥ 80% accuracy (and ≥ 70% within the time goal); down after 1 block < 60% or 2 < 70%. Clinic settings. |
| D2 | **Recorded voices** (CLIENT?-2) | Phone voices sound robotic and some phones lack Tamil or Hindi | Phone voice, else words on screen. About 300 short clips per language would replace it (see F1). |
| D3 | **Face photographs** for 7.A (CLIENT?-3) | Validated faces make emotion tasks credible | Drawn faces. Request the IIM Indore Indian Face Database (or AIIMS AFTER) licence. |
| D4 | **Choice lists for "generate alternatives"** (CLIENT?-4) | 6.C and 7.C ask for free answers; typing is hard on a phone | Choices plus "something else" at lower levels. |
| D5 | **Strategy prompts** Thelivu proposed (CLIENT?-5) | C11 needs one per task; the document gave some | Marked "proposed" in `THL-SPEC-D2…D4`; confirm or rewrite. |
| D6 | **Consent form version names** | The portal records which form a patient signed | `SCARF-ICF-v1` by default |

**How:** go through the table in one meeting and send the answers. Claude (or an engineer) changes the settings or content; every change is one commit.

---

## E. Hosting the real system 🏛 then 🤖

**Why:** until a server exists, the app is an offline demo and the portal has only synthetic data.

**Cost (indicative, paid by the university or project):** ₹1,500–3,500 a month for one server, or ₹5,000–10,000 a month with a managed database (recommended for participant data), plus ₹800–1,500 a year for a domain.

1. 🏛 **Choose a provider with an India region** (AWS Mumbai/Hyderabad, Azure Central India, Google Cloud Mumbai, or SRM's own servers if they can expose HTTPS to the internet). Set up billing in the university's or project's name.
2. 🏛 **Buy a domain** (e.g. `thelivu.in`) and create two names: `api.<domain>` and `portal.<domain>`, pointing at the server.
3. 🏛 **Sign a data-processing agreement** with the provider (most have a standard one) and note it for the ethics committee.
4. 🤖 **Deploy** with `docs/operations/DEPLOYMENT.md` §3 (about 8 steps): copy the repo, fill `.env` with four secrets made by `openssl rand -hex 32`, `docker compose up -d --build`, check `/readyz`.
5. 🧑 **Keep the secrets** (`.env`) in a password manager. `DATA_KEY` must survive with the backups.
6. 🤖 **Create the first platform admin** (one SQL line in DEPLOYMENT.md §3.7), then in the portal: turn on two-factor, change the password, add the clinic, add its clinic admin.
7. 🤖 **Run the clinic-server checks** in `THL-TEST-001` section 9 with a real phone.
8. 🏛 **Copy backups off the server weekly** (e.g. to university storage) and test a restore once a month.

---

## F. Content still to come 🏥

### F1. Recorded voices

**Why:** better than phone speech; works on every phone.

**How:** a native speaker records each line in a quiet room on a phone (voice recorder app, highest quality), one file per line, named as in the list Claude can generate per task (`i18n/voice/<lang>/<clip>.ogg`). The app already plays recorded clips first when they exist. About 300 clips per language.

### F2. Licensed face photographs

**Why:** task 7.A.

**How:** apply for the IIM Indore Indian Face Database (research licence) or AIIMS AFTER; once approved, the photos drop into `assets/media/faces/` and the app uses them instead of drawings (THL-RES-002 has the details).

---

## G. Study build of the app 🧑 then 🤖

### G1. Create the release signing key 🧑 (once, ever)

**Why:** Android only installs an update if it is signed with the same key as the installed app. Lose this key and every phone must uninstall and reinstall. The current APK uses a demo key that must not be used for the study or the Play Store.

**How:** on your laptop with Java installed:
```
keytool -genkeypair -v -keystore thelivu-release.keystore -alias thelivu -keyalg RSA -keysize 4096 -validity 10000
```
Choose a long password, and when keytool asks for the key password press Enter to use the same one (Godot needs the keystore and key passwords to match). Store the file and password in a password manager **and** one offline copy (e.g. the 3 TB SSD). Never commit it or send it in chat.

### G2. Build the study APK 🤖
Set the clinic server address (`thelivu/api_base` in `apps/patient-app/project.godot`, or per phone in Settings → Clinic connection), bump the version, export, and sign with the release key. Godot reads the key from `GODOT_ANDROID_KEYSTORE_RELEASE_PATH`, `GODOT_ANDROID_KEYSTORE_RELEASE_USER` and `GODOT_ANDROID_KEYSTORE_RELEASE_PASSWORD`, so the key never sits in the project.

### G3. Optional later: Google Play (internal testing track) 🏛

**Why:** easier installs and automatic updates for participants. Needs a Google Play developer account (one-time fee) in the university's or project's name.

---

## H. Data protection and approvals 🏛 🏥

**Why:** the app processes health data of research participants. The DPDP Rules 2025 obligations on data fiduciaries apply from 13 May 2027, and the ethics committee and ICMR guidelines apply now.

1. **Patient notice** in Tamil, Hindi and English: what is collected, why, for how long, who to contact. Claude can draft it from `THL-SEC-001`; counsel and the ethics committee approve it.
2. **Consent forms** with separate choices for care, research, product improvement and model training, matching the portal's four purposes.
3. **Retention period** for study data and what happens at the end (delete or archive). Then an engineer schedules it.
4. **Data-sharing agreement** before any pseudonymised data leaves SRM for model training.
5. **Grievance contact** and a breach-response procedure (who is told, within what time).
6. **Ethics committee** approval covering the app, the data flow and the hosting provider.

---

## I. Testing on real phones 🧑 🏥

**Why:** automated tests cannot hold a real phone.

**How:** follow `Thelivu-Phone-Test-Plan-0.3.1.docx` (63 checks with expected results) on one low-end phone (2–3 GB RAM, Android 9–11) and one recent phone. For anything that does not match, note phone model, Android version, language, task and level, what happened, and a screenshot. Send the list; each item becomes a fix.

---

## J. Calibration pilot 🏥 then 🤖

**Why:** confirms the time goals and that people sit near 75–80% accuracy (R7–R9).

**How:**

1. 🏥 A small pilot group trains for 1–2 weeks with consent for research recorded in the portal.
2. 🤖 The platform admin downloads the research export (`GET /v1/research/trials?purpose=research`).
3. 🤖 `python3 tools/analysis/calibration.py export.json` writes a report: per task and level, accuracy, response times, the time goal, and flags (too easy, too hard, goal too tight or loose, too little data).
4. 🏥 The clinical team decides changes, keeping one difficulty variable per step; an engineer updates `levels.json`.

---

## K. Before real participant data 🏛 🤖

| Item | Why | How |
|---|---|---|
| Independent penetration test | An outside check finds what the builders miss | A security firm or SRM's information-security team tests the hosted system; fix findings |
| Android Keystore for the on-phone key | Today the key that encrypts the local profile sits in the app's private storage | Small Godot Android plugin (about a day of work) |
| Admin two-factor on | Already the production default (`REQUIRE_ADMIN_2FA=1`) | Check it is set in `.env` |
| Rate limit at the load balancer | The app's limit is per server | Provider's WAF or load-balancer rule |
| Off-site backups and a restore test | A backup on the same disk dies with it | Weekly copy, monthly restore test (E8) |
| Monitoring | Know when something breaks | A free uptime monitor on `https://api.<domain>/readyz` |

---

## L. Release notes for v0.3.1 (paste into the GitHub release)

```
Thelivu 0.3.1 (demo)

- All 21 client tasks (1.A–7.C) with block adaptation, strategy prompts, everyday practice and a readiness check, in Tamil, Hindi and English.
- Clinic portal: enrolment with hand-over card, progress, three outcomes, difficulty control, consent, patient accounts, safety-alert follow-up, staff, clinics, audit trail, two-factor sign-in.
- API 2.4.0 (32 endpoints): row-level security per clinic, revocable sign-ins, consent-gated pseudonymised research export, patient data export.
- Android: Back never closes the app mid-training; calls pause the task; no wrong-language voice.
- Production hosting kit verified in CI; calibration-pilot report tool.

Demo APK: offline; sign in with THL-DEMO-01 / 2468. Signed with the demo key: not for the Play Store or the study.
SHA-256: 113f232dafe5a54e0eeee85a5c4c6812cfb6c55958c8b4a21217ea31e4411c8e
Synthetic data only. Training prototypes; not a validated assessment.
```

---

## M. Where everything is

| Thing | Where |
|---|---|
| Source code, docs, history | Private GitHub repo `RaktimChandra/thelivu` (also `Thelivu-Source-0.3.1.zip`) |
| Week-by-week log | `docs/PROGRESS.md` |
| How to run, test, deploy | `README.md`, `docs/operations/DEPLOYMENT.md` |
| Security and data protection | `docs/security/DATA-PROTECTION.md` |
| Requirements and status | `docs/requirements/REQUIREMENTS.md` |
| Task specifications | `docs/design/THL-SPEC-D1…D7` |
| Demo signing key | `thelivu-demo.keystore` (sent separately; password in the message, keep both private). Needed only to build more demo APKs that install over this one. |
| Automated checks | GitHub → Actions (six jobs on every push) |
