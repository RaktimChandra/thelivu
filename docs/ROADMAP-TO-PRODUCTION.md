# THL-ROADMAP-001 · From demo to a product clinics use every day

Release 0.4.6 (app 0.3.7) · rewritten 22 December 2026 · the critical 200-item list of gaps is GAP-REGISTER.md

This is every step left between today's demo and Thelivu running in many clinics with thousands of patients, owned and sold by the client. Steps are in the order to do them. Each one says **who**, **what**, **why**, **how** and **when**; the money for each is in `COSTS.md`.

Who: **Owner** = the client (owns Thelivu, sells subscriptions). **Dev** = Raktim or a hired engineer. **Clinical** = the SRM / SCARF clinical team. **Counsel** = a lawyer. **IEC** = the institutional ethics committee. **Clinic** = a subscribing clinic.

---

## Where things stand

**The software is built and tested; nothing is hosted yet.**

- **Patient app (Android, 0.3.7):** 21 training tasks in English, Tamil and Hindi, block-based difficulty, sessions and rest, safety button, privacy notice and choices, daily reminder, offline-first with an upload queue. Every screen and game is checked automatically for text contrast (WCAG), 48 dp touch targets, a visible pressed state, Android Back, fitting small phones in three languages at two text sizes, missing pictures and frame smoothness.
- **Clinic portal (0.4.6):** patients, progress and outcomes, safety alerts with escalation, consent, staff in seven roles, need-to-know access, audit trail, data quality, monthly report, billing with GST invoices, credit notes, TDS and reminders, the owner's view of every clinic with trends, REDCap export, status page. Works on desktop, tablet and phone; audited on every change (130 pages × 7 roles: errors, overflow, WCAG 2.1 A/AA, keyboard focus).
- **Server (API 2.20.0, PostgreSQL 16):** about 80 routes, every clinic isolated inside the database by row-level security, two-step sign-in, email alerts and digests, scheduled jobs, encrypted backups with a tested restore, metrics, failure and load tests.
- **Production set-up files:** Docker Compose with HTTPS (Caddy), backups, smoke test, watch script. They have run only in CI with test certificates.

**What does not exist yet:** a server on the internet, a domain, real email, a Play Store listing, and any use by a real patient or clinician.

### How the demo works today (no server)

The demo APK (`thelivu-demo-0.3.7.apk`) is built **without a server address**, so it runs entirely on the phone:
- any Thelivu ID and 4-digit PIN signs in (for example `THL-DEMO-01` / `2468`), and a demo patient with two weeks of history is shown;
- everything the patient does is stored only on that phone, encrypted, in the app's private storage; nothing is sent anywhere;
- the clinic portal demo is a separate web page with synthetic data built in; it does not see what is played on the phone.

The app is already able to connect: **Settings › Clinic connection** accepts a server address (`https://…`, HTTPS only in release builds). Once a server exists, the study build has that address built in, patients sign in with the ID and PIN their clinic gives them, and the app uploads trials, events and "not feeling well" presses whenever the phone has internet (every 2 minutes while open, and when sent to the background). Data waits on the phone while offline, so nothing is lost.

### Where the server will live

Planned: **AWS Mumbai (ap-south-1)**, data kept in India. For the pilot, one small server for the API and the portal plus a managed PostgreSQL database with automatic backups: about **₹5,000–8,000 a month** (COSTS.md §3). Addresses would be `api.<domain>` and `portal.<domain>`. If SRM can host it on its own servers with public HTTPS, the same Docker set-up runs there. Setting it up is Phase 4 below; it needs the owner's cloud account, a domain and an email provider first.

---

## Who does what (agreed December 2026)

- **Development team (Raktim):** everything technical. That means building, testing and fixing the app, portal and server; setting up and running the hosting (`infra/production/setup.sh`); and providing the guidelines and templates for the study (`docs/clinical/STUDY-GUIDE.md`). The handover steps are in `docs/CLIENT-HANDOVER.md`.
- **Client (owner, his group and startup):** testing the app on his phone and accepting it. Then everything clinical and legal: the clinical study and its validation, the psychiatrist's sign-off, the native-speaker review, ethics approval and CTRI, counsel, the medical-device determination. Also the business accounts, which are in the startup's name.

In the gates below, items marked Clinical, Counsel or Owner are the client's; items marked Dev are the development team's.

## Release gates, in order

Each gate needs the ones before it. The items are in GAP-REGISTER.md with their IDs.

**Gate 1 · Before the first real patient (pilot, research use).** 33 open P0 items. They need people and accounts, not code:
1. *Clinical:* the psychiatrist signs off the clinical content and the three reworded strategy questions (G-144); difficulty thresholds and decisions D1–D7 (G-029); safety SOPs (adverse events, relapse, suicide-risk pathway, data monitoring, exclusions: drafts written, G-143, G-145, G-146, G-149, G-153).
2. *Language:* native speakers check every Tamil and Hindi line (G-014), then on real phones (G-198); printed patient guide and clinician guide reviewed (G-173, G-174).
3. *Phones and people:* the 69-check phone test plan on low-end phones (G-001); usability with 5–8 patients, including low literacy, low vision and tremor (G-015, G-192); acceptance by real clinicians (G-191).
4. *Legal and ethics:* the owning entity and IP agreement (G-156, G-157); a lawyer reviews the seven templates (G-160); Mental Healthcare Act review (G-104); the medical-device determination (G-136); ethics approval and CTRI registration (G-139); grievance officer (G-112).
5. *Infrastructure:* domain and email (G-166); hosting with cost alerts (G-181, G-186); an accountant checks invoices and the SAC/GST treatment (G-130, G-199); funding for year one (G-170); a timed run of the onboarding playbook (G-200).

**Gate 2 · Before selling to more clinics.** 38 open P1 items, among them: a production signing key and Play listing (G-003, G-026); an external penetration test (G-105); recorded voices and licensed face photographs (G-012, G-013); battery, data use, app size and first launch measured on a slow phone (G-018, G-024); email delivery tested to Gmail, Outlook and hospital servers (G-197); insurance, trademark, pricing, a public privacy policy, support staff, an on-call rota and a second engineer (G-119, G-158, G-162, G-165, G-168, G-182–G-184); if it is a medical device, the quality system and risk file (G-137).

**Gate 3 · Before thousands of daily users.** 23 open P2 items: partitioning and archiving, a connection pooler and read replica, a firewall in front of the API, SMS alerts, a person's accessibility audit, online payment links, norms and validation studies (G-032–G-037, G-050, G-059, G-084, G-125, G-140–G-147).

**Later, if asked (P3):** iPhone app, portal in Tamil and Hindi, WhatsApp alerts, caregiver mode, messages from the clinic to the patient, other countries.

---

## Phase 1 · This week: show the client (no cost)

**1.1 Rehearse the demo.** Who: Dev. What: install `thelivu-demo-0.3.7.apk` on your own phone and walk through `CLIENT-PITCH.md` twice. Why: a smooth first show wins trust. How: follow the script; time it (about 20 minutes). When: before the meeting.

**1.2 Install on the client's phone.** Who: Dev with the client. What: the APK. Why: they see it on their own device. How: `HANDOVER.md` A1 (send as a document, allow install, Play Protect: Install anyway, sign in `THL-DEMO-01` / `2468`). When: at the meeting.

**1.3 Show the clinic portal.** Who: Dev. What: the portal demo (the `03-Clinic-Portal-Demo` folder, opened from a private link, or the shared preview). Why: the client sees the owner's view of every clinic. How: `CLIENT-PITCH.md` part 3. When: at the meeting.

**1.4 Tag the release.** Who: Dev. What: GitHub release `v0.4.6` with the APK. Why: fixes exactly what the client tested. How: `HANDOVER.md` B. When: the same day. Cost: none.

**1.5 Agree the decisions list.** Who: Owner and Clinical. What: D1 to D7 in `HANDOVER.md` D (difficulty thresholds, voices, faces, choice lists, strategy prompts, consent form name, retention period). Why: the defaults work, but the clinical team should own them. How: one meeting, answers by email. When: within two weeks.

---

## Phase 2 · Business set-up (Owner) · weeks 1–4

**2.1 Decide the legal entity that owns Thelivu.** What: a company (Private Limited or LLP) or the university, named in every agreement. Why: contracts, the Play Store, invoices and the data-protection role ("Data Fiduciary") need a legal owner. How: a company secretary registers it if needed. Cost: see COSTS.md (company registration).

**2.2 Open a bank account and GST registration** for the entity. Why: to bill clinics. How: bank and GST portal; a chartered accountant helps.

**2.3 Get a D-U-N-S number** (free). Why: Google Play requires it for an organisation account. How: Dun & Bradstreet's website; takes days to weeks.

**2.4 Buy the domain** (for example `thelivu.in`). Why: the portal and server need addresses clinics trust. How: any registrar; turn on auto-renew and two-factor.

**2.5 Set up work email** on the domain (for example `support@`, `grievance@`, `security@`). Why: the grievance contact in the notice, the breach procedure and the Play listing need real addresses. How: Google Workspace or Zoho Mail.

**2.6 Set up a password manager for the team** (Bitwarden or 1Password). Why: server secrets, the signing key password and admin accounts must not live in chat or notes. How: create a shared vault "Thelivu production".

**2.7 Choose the grievance officer.** What: a named person who answers privacy questions and complaints within the time you publish (90 days at most under the DPDP Rules). Why: the notice must name them. How: usually the owner or a manager; publish their contact in the notice.

---

## Phase 3 · Legal and regulatory · weeks 1–12 (starts in parallel with Phase 2)

**3.1 Decide the intended use and check medical-device status (most important).** Who: Owner with a regulatory consultant. What: write one paragraph saying what Thelivu is for and who uses it, then confirm whether it is "medical device software" under the Medical Devices Rules 2017 and CDSCO's 2026 guidance, and its risk class. Why: software for a medical purpose is regulated as a medical device in India; selling a regulated device without a licence is not allowed, while research use follows the clinical-investigation route. How: a CDSCO regulatory consultant reviews the app, the claims on the Play listing and in sales material, and gives a written opinion. If it is a device: class, licence route (state authority for Class A/B, CDSCO for C/D), a quality management system (ISO 13485-style), and possibly a clinical investigation. When: before any sale outside the research study. Cost: consultant fee; government fees are small (COSTS.md).
*Until this is settled, describe Thelivu as a research tool used under a clinical study, not as a treatment.*

**3.2 Counsel reviews the seven templates.** Who: Counsel. What: patient notice (3 languages), clinic subscription agreement, data processing agreement, staff terms, study consent form. Why: they are engineering drafts written against the DPDP Act and Rules, ICMR 2017 and MHCA 2017, not legal advice. How: send `05-Legal-Templates`; counsel returns tracked changes; Dev updates the templates (`services/api/internal/legal/templates/`, copies checked automatically). When: weeks 2–6.

**3.3 Fill the blanks and publish** (after hosting, step 4.12). Who: Owner. What: owner's legal name, grievance contact and reply days, retention text, hosting region and provider, plan, fees, payment terms, notice days, availability, export days, liability clause, jurisdiction city, sub-processor notice days, and the study form's details. Why: publishing is refused while a blank remains. How: portal → Notices & agreements → New draft from template → Edit → Save draft → Publish. When: before the first clinic.

**3.4 Native-speaker check of Tamil and Hindi.** Who: Clinical (a fluent speaker each). What: the patient notice and every patient-facing string in the app (`apps/patient-app/locales/ta.json`, `hi.json`). Why: they are machine-assisted translations; patients must understand them. How: read beside the English; send corrections; Dev updates. When: weeks 2–6. Cost: staff time or a translator.

**3.5 Ethics committee approval.** Who: Clinical (PI) with the IEC. What: the protocol, the study consent form, the capacity and legal-representative process, the data flows, the DPIA. Why: required by ICMR 2017 before research with participants. How: the IEC's submission format; attach `DPIA.md`, `DATA-PROTECTION.md`, the consent form. When: before the pilot.

**3.6 Clinical trial registration (CTRI)** if the study is a trial. Who: PI. Why: ICMR and journals expect it. How: ctri.nic.in. When: before enrolling.

**3.7 Sign the DPIA.** Who: Owner, PI, Counsel. What: `DPIA.md` §5. Why: records that the risks were considered. When: before the pilot.

**3.8 Data-sharing agreement** for model training. Who: Owner with the university research office. Why: before any pseudonymised data leaves SRM. When: before the first export for training.

**3.9 Breach procedure contacts.** Who: Owner. What: fill the roles table in `BREACH-RESPONSE.md` §1. Why: CERT-In must hear within 6 hours. When: before go-live.

**3.10 Trademark "Thelivu"** (optional). Who: Owner. Why: protects the name before marketing. How: a trademark attorney searches and files. When: before public marketing.

---

## Phase 4 · Hosting and go-live engineering · weeks 3–8

**4.1 Open the cloud account** (Owner). Provider with an India region (AWS Mumbai or Hyderabad, Azure Central India, Google Cloud Mumbai). Billing in the entity's name; turn on two-factor for the root account; create a separate admin user for Dev.

**4.2 Accept the provider's data processing terms** (Owner). Note them for the IEC and the clinic DPA's sub-processor list.

**4.3 Create the server and database** (Dev). Start with one virtual machine for the API and portal, and a managed PostgreSQL 16 database (automatic backups, point-in-time restore). `DEPLOYMENT.md` §2.

**4.4 Point the domain** (Dev): `api.<domain>` and `portal.<domain>` to the server.

**4.5 Generate the secrets** (Dev): four values with `openssl rand -hex 32` into `.env`; store them in the password manager. `DATA_KEY` must survive with the backups. The API refuses to start in production if the data key is missing or equals the token secret.

**4.6 Deploy** (Dev): `docker compose up -d --build`; check `https://api.<domain>/readyz`; run `infra/production/smoke.sh`. `DEPLOYMENT.md` §3.

**4.7 First owner account** (Dev then Owner): create it (`DEPLOYMENT.md` §3.7), sign in, turn on two-factor, change the password.

**4.8 Off-site backups** (Dev): copy a backup weekly to a separate storage bucket in another region; keep a year. Test a restore before go-live and monthly after.

**4.9 Monitoring that reaches a person** (Dev): an uptime monitor on `/readyz` that phones someone; disk and database alarms; log retention one year.

**4.10 Penetration test** (Owner pays, Dev fixes). Scope: web portal, API, Android app. Give testers test accounts, not production admin passwords. Fix findings, then a retest. CERT-In-empanelled firms are preferred by hospitals.

**4.11 Load test on the real server** (Dev): `tools/load/README.md` against a copy of production with synthetic data; confirm the numbers hold on the chosen machine size.

**4.12 Publish the documents** (Owner): step 3.3 now that the portal is live.

**4.13 Release signing key** (Dev, once ever): `HANDOVER.md` G1. Keep two offline copies. Losing it means every phone must reinstall.

**4.14 Android Keystore for the phone's local key** (Dev, about a day). Moves the local encryption key into the phone's secure hardware.

**4.15 Build the study APK** (Dev): the project setting `thelivu/api_base` set to `https://api.<domain>`, the next version, signed with the release key (4.13), demo sign-in switched off.

**4.16 Google Play** (Owner opens the account, Dev uploads): organisation developer account (needs the D-U-N-S number), app listing, privacy policy link (the published notice), data-safety form, content rating, internal testing track first. Health apps get extra review; the listing must match the intended use from 3.1.

---

## Phase 5 · Pilot in one clinic · about 8–12 weeks

**5.1 Pick the pilot clinic and 10–30 patients** (Clinical). With research consent recorded.

**5.2 Train the clinic staff** (Dev and Clinical, 2 hours): enrolling, the hand-over card, alerts, consent, overrides, erasure. Use the portal itself; give a one-page guide.

**5.3 Phone checks** (Clinical): `PHONE-TEST-PLAN.md` on one low-end and one recent phone used by patients.

**5.4 Safety protocol** (Clinical): who answers a "not feeling well" alert, how fast, what they do, outside clinic hours too. Thelivu is not an emergency service; the app shows Tele-MANAS 14416.

**5.5 Weekly review** (Clinical and Dev): portal Activity, alerts, drop-outs, comments; fix problems in small releases.

**5.6 Alert notifications** · email built (0.4.0), with a morning digest, escalation to admins and the owner, and need-to-know routing (0.4.5). Owner: set up the email relay (DEPLOYMENT.md §6c). SMS still needs DLT registration (G-059).

**5.7 Calibrate difficulty** (Clinical then Dev): after 2–4 weeks, the owner downloads the research export; `tools/analysis/calibration.py` shows accuracy and times per task and level; change one difficulty variable at a time.

**5.8 Pilot report** (Clinical and Owner): what worked, what changes, whether to launch. Decide price and plans for clinics.

---

## Phase 6 · Content and quality before launch · in parallel with the pilot

**6.1 Recorded voices** (Clinical arranges, a voice artist records): about 300 short lines per language in Tamil, Hindi and English, saved as `i18n/voice/<lang>/<clip>.ogg`. Phone voices are robotic and some phones lack Tamil or Hindi.

**6.2 Licensed face photographs** for task 7.A (Clinical applies): IIM Indore Indian Face Database or AIIMS AFTER research licence; photos in `assets/media/faces/`.

**6.3 Accessibility pass with real users** (Clinical): two or three patients with low vision or tremor try the comfort check and the tasks.

**6.4 Clinician guide and patient handout** (Clinical with Dev): one page each, in three languages.

---

## Phase 7 · Launch to more clinics · after the pilot

**7.1 Onboarding playbook** (Owner) · written: `operations/CLINIC-ONBOARDING.md`: contract signed in the portal → clinic created → clinic admin added → admin accepts the agreements → staff added → training session → patients enrolled. About one hour per clinic.

**7.2 Support** (Owner) · playbook written: `operations/SUPPORT.md`: a support email and phone line, office hours, a response promise in the clinic agreement, a simple ticket list.

**7.3 Staff password reset by email** · built in 0.4.0. Owner: set up the email relay (DEPLOYMENT.md §6c).

**7.4 Billing** · built in 0.4.0 (DEPLOYMENT.md §6d). Owner: business details, each clinic's fee, accountant checks the first invoices. Credit notes, part payments with TDS, reminders and invoice PDFs built since; online payment links still to add (G-125).

**7.5 Owner dashboard** · built in 0.4.0 (Overview page). Trends by month and the monthly report built since (G-088, G-089).

**7.6 Release process** (Dev): every release tagged, tested in CI, tried on two phones, then Play internal → production; database migrations run first; notes to clinics.

**7.7 Marketing material** (Owner): only claims that 3.1 allows.

---

## Phase 8 · Scale to thousands · as numbers grow

**8.1 Paging and search on the server for the owner's patient list** · built in 0.4.0.

**8.2 Two API servers behind a load balancer** (Dev): for uptime during updates and failures.

**8.3 Database with a standby in a second zone** (Multi-AZ) and a read replica for exports.

**8.4 On-call rota** (Owner): someone reachable for outages and the 6-hour CERT-In clock.

**8.5 ISO 27001** (optional, Owner): large hospitals often ask for it.

**8.6 iPhone app** (if clinics ask): Godot exports to iOS; needs an Apple developer account and testing on iPhones.

**8.7 Portal in Tamil and Hindi** (if clinic staff ask).

**8.8 Ayushman Bharat Digital Mission (ABDM) links** (optional): if clinics want records linked to ABHA IDs.

---

## Ongoing duties (put them in a calendar)

| How often | What | Who |
|---|---|---|
| Daily | Look at alerts monitoring; answer support | Owner / support |
| Weekly | Off-site backup copy arrives; review safety alerts were followed up | Dev / Clinic |
| Monthly | Restore a backup to a test machine; update dependencies (CI flags known vulnerabilities); review new staff accounts | Dev |
| Quarterly | Access review (disable leavers); review the audit trail for unusual reading; disaster drill | Owner / Dev |
| Yearly | Penetration test; review the DPIA, notices and agreements; renew domain and certificates (automatic); review retention erasures | Owner / Counsel / Dev |
| On every legal change | Update templates, publish new versions; everyone re-accepts automatically | Owner / Counsel |
