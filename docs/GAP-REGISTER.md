# THL-GAP-001 · Gap register: 200 things still between Thelivu and years of daily use

Release 0.4.1 · 10 December 2026 · updated for 0.4.5, 22 December 2026 · written to be critical, including about work already done.

## How this list was made

We imagined Thelivu **18 months after launch**: 8 clinics and hospitals, about 10,000 patients enrolled and 5,000–7,000 of them training every day. Each patient answers about 300 scored trials a day, which comes to roughly **1.5–2 million rows a day and 600–700 million a year**. Most training happens between 6 and 10 pm. Staff come and go, phones get lost, an auditor asks questions, and an upset patient complains. We then asked of every part: *what breaks, what is missing, what would an auditor, a regulator or a careful clinician object to?*

**Short answer to "is only hosting, data, pilot, launch, scale, medical and legal left?"** Mostly, but not only. The software works end to end and is tested, yet three other kinds of work remain:

1. **Proof with real people and real phones.** Our acceptance tests are scripts we wrote. No clinician, patient or real low-end phone has used this release yet.
2. **Content and accounts** that need money, licences or people: voices, face photos, videos, a Play Store account, an email domain.
3. **Software that only matters at scale or under audit:** data partitioning, monitoring, credit notes, blinding, access by need-to-know, and so on.

**Priority:** **P0** before the pilot with real patients · **P1** before selling to more clinics · **P2** before about 5,000 daily users or the first year ends · **P3** when the need appears.
**Who:** Owner · Dev (engineer) · Clinical (SRM / SCARF team) · Counsel (lawyer or regulatory consultant) · Clinic.

Items marked ✅ were fixed after this review was written (0.4.0 to 0.4.5); the note after each says how. They stay listed so the reasoning is visible.

---

## A. Patient app (Android): 30

| ID | What is missing | What goes wrong at scale | When | Who |
|---|---|---|---|---|
| G-001 | Testing on real low-end phones (2–3 GB RAM, Android 8–14, Xiaomi/Vivo/Oppo/Samsung). `PHONE-TEST-PLAN.md` (69 checks) has not been run | Crashes or slowness on the phones patients actually own; nobody notices until patients stop playing | P0 | Dev, Clinical |
| ✅ G-002 | Play Store needs an Android App Bundle (AAB). The export uses Godot's non-Gradle build, which makes only APKs — ✅ Gradle export preset (AAB) and CI job build and check the bundle | Cannot publish on Play; must switch the export to the Gradle build and re-test | — | Dev |
| G-003 | A production signing key with Play App Signing. Today's key is a demo key | A lost or leaked key means no updates ever, or a forged app | P1 | Owner, Dev |
| ✅ G-004 | Meeting Play's current target-SDK level at every yearly deadline — ✅ target API 36 in the Gradle presets, checked in CI | Play blocks updates of apps that fall behind | — | Dev |
| ✅ G-005 | A minimum-version check: the API cannot tell an old app to update — ✅ 0.4.3: apps send their version; below `MIN_APP_VERSION` patient calls get 426 and the app asks for an update, keeping all training queued | Months-old apps in the field send old data shapes after an API change; silent data loss | — | Dev |
| ✅ G-006 | Crash and error reporting from phones in the field — ✅ 0.4.4: phone errors are captured, scrubbed of personal details and sent to the owner's App errors page | At 5,000 users some crash daily; without reports you learn from complaints, weeks late | — | Dev |
| ✅ G-007 | Daily reminder notification ("time for today's training") — ✅ 0.3.5: Android reminder plug-in (Settings, 15-minute steps); in the Gradle builds | Adherence is the main driver of benefit; most health apps lose half their users without reminders | — | Dev, Clinical |
| ✅ G-008 | Upload despite phone makers' battery savers (Xiaomi, Vivo, Oppo stop background work) — ✅ 0.3.5: battery-saver check and a button to the phone's setting, with maker hints | Data reaches the clinic only when the app is opened again; the roster shows "not seen" for patients who did train | — | Dev |
| ✅ G-009 | Limits on the offline queue (weeks offline, phone storage full) — ✅ 0.4.3: past 30,000 rows the oldest are archived compressed on the phone and sent back in order; the patient is asked to get online | A phone offline for a month may lose answers or slow down | — | Dev |
| ✅ G-010 | Trusting the phone's clock: trial times come from the device — ✅ 0.4.3: uploads carry the phone clock; wrong clocks are corrected and the shift kept in `clock_skew_s` (rows were refused before) | Wrong dates on phones with a bad clock put training on the wrong day; adherence looks wrong | — | Dev |
| G-011 | Two patients sharing one phone (common in families) | Today one sign-in per phone at a time; switching is clumsy and risks mixing data | P2 | Dev, Clinical |
| G-012 | Recorded voice instructions in Tamil, Hindi and English (about 300 clips each) | The phone's own voices sound robotic; some phones have no Tamil or Hindi voice | P1 | Clinical, Owner |
| G-013 | Licensed or validated face photos for the social-cognition tasks | Research-licence face sets cannot be used commercially; synthetic faces need rater validation (ADR-0005) | P1 | Clinical, Counsel |
| G-014 | Native-speaker clinical review of every Tamil and Hindi string | Review workbook of all 548 strings, side by side with columns for reviewers: `tools/i18n/review_sheet.py` (in the delivery). The review itself is the clinical team's | P0 | Clinical |
| G-015 | Usability test with 5–8 real patients, including low literacy, low vision and tremor | Designs that work for us may confuse patients; the main risk to adherence | P0 | Clinical, Dev |
| ✅ G-016 | Screen reader (TalkBack) and large-font support checked — ✅ 0.4.4: every button has a spoken name; optional read-aloud; checked by test_access (TalkBack itself: not possible in Godot 4.5) | Visually impaired patients cannot use it | — | Dev |
| ✅ G-017 | Colour-blind-safe check of every game — ✅ 0.4.4: tools/a11y/colour_check.py simulates colour-blind vision for the app and portal pairs | Some tasks may depend on colours a patient cannot tell apart | — | Dev |
| G-018 | Battery and mobile-data use measured | Patients on prepaid data or old batteries stop using apps that drain them | P1 | Dev |
| G-020 | Patient-facing progress view checked with patients (motivating, not discouraging) | Showing scores to people with low self-esteem can backfire | P1 | Clinical |
| G-021 | Caregiver mode (a family member helps, sees reminders) | Many patients rely on a caregiver; there is no role for them | P3 | Clinical, Dev |
| G-022 | A message from the clinic to the patient in the app | Clinics must phone for everything | P3 | Dev |
| G-023 | iPhone app | Some urban patients use iPhones; needs a Mac, an Apple developer account and testing | P3 | Owner, Dev |
| G-024 | App size and first-launch time measured on a slow phone — 0.4.7 (size part): universal APK 60 MB (Godot engine for 32- and 64-bit phones; app files 11 MB, largest the 2.8 MB Tamil/Hindi text data); a Play bundle delivers about 36 MB per phone. First-launch time still to measure on a slow phone | A large download over mobile data puts people off at enrolment | P1 | Dev |
| ✅ G-025 | Visible credits for fonts and Twemoji graphics (CC-BY 4.0 needs attribution) in the app's About screen — ✅ 0.4.3: Settings → Credits and licences (Twemoji CC-BY 4.0, fonts OFL, Godot MIT notice, each game's credits) | Licence breach if the attribution is only in the repository | — | Dev |
| G-026 | Play listing, data-safety form, content rating, health-app declarations (the 512 px icon and 1024 × 500 feature graphic are ready in `docs/brand/`, 0.4.2; phone screenshots and the forms remain) | Rejected or removed listing; health apps get extra review | P1 | Owner, Dev |
| G-027 | ✅ Distribution for the pilot without Play | `operations/PILOT-INSTALL.md`: checked APK, per-brand steps, battery settings, shared phones | — | Dev, Clinic |
| G-028 | Rooted-device and tamper checks | Low risk here; only if cheating or data tampering appears | P3 | Dev |
| G-029 | The 21 tasks' difficulty thresholds confirmed by the clinical team (decisions D1–D7) | Defaults are ours, not clinically owned | P0 | Clinical |
| G-030 | Strategy prompts and daily-life questions validated with patients | If patients misunderstand them, the transfer outcome is noise | P1 | Clinical |
| G-031 | Seasonal and festival content variety | Boredom after months of the same tasks lowers adherence | P3 | Clinical, Dev |

## B. API and database: 40

| ID | What is missing | What goes wrong at scale | When | Who |
|---|---|---|---|---|
| G-032 | Monthly partitioning of `trials`, `events` and `audit_log` | 600+ million rows a year: slow deletes, slow backups, index bloat, painful migrations | P2 | Dev |
| G-033 | Archiving raw trials older than the study needs to cheap storage | Database cost grows every month without limit | P2 | Dev, Owner |
| ✅ G-034 | Streaming research and patient exports — ✅ 0.4.7: bounded whole-patient pages with a cursor (next / complete, X-Thelivu-Next) instead of streaming, because the disclosure check needs the whole page; nothing is cut off silently | 0.4.1 removed the full-table scans (46 s → 2 s for a day at 10,000 patients) and stops at the limit; very large exports still build in memory | P2 | Dev |
| G-035 | ✅ (partly) Load test at the target | 0.4.1 simulation: 10 hospitals, 10,000 patients, about 5 million answers, 50 rounds × 50 checks (`testing/SIMULATION-REPORT.md`). Still open: a year of data (600+ million rows) and separate database and API servers | P2 | Dev |
| G-036 | A connection pooler (PgBouncer or RDS Proxy) | Each API instance opens 20 connections; with several instances and jobs PostgreSQL runs out | P2 | Dev |
| G-037 | A read replica for the owner's views, exports and research | Heavy reads slow down patients' uploads in the evening peak | P2 | Dev |
| ✅ G-038 | Point-in-time recovery (continuous WAL archiving); today it is a nightly dump — ✅ (guide) 0.4.3: `BACKUPS.md` §5: managed PostgreSQL with 35-day point-in-time restore; nightly encrypted dump stays as the independent copy | A failure at 9 pm loses a day of 5,000 patients' training | — | Dev |
| G-039 | ✅ (drill) Restore drill | Done on the 10,000-patient simulation database, timed (`testing/SIMULATION-REPORT.md`). Repeat on the real host before the pilot (DEPLOYMENT §6f) | P0 (host) | Dev |
| G-040 | A disaster-recovery plan in a second region (Hyderabad), with a target downtime | A regional outage stops every clinic | P3 | Dev, Owner |
| G-041 | Practice for zero-downtime migrations on large tables | Adding a column or index to a 600-million-row table locks it during clinic hours | P2 | Dev |
| ✅ G-042 | Rotation of the token-signing key without signing everyone out (key IDs) — ✅ 0.4.4: two token keys accepted during a change; nobody is signed out | A suspected leak forces every patient to re-enter their PIN at once | — | Dev |
| ✅ G-043 | Rotation of the data key that protects two-factor secrets — ✅ 0.4.4: data key rotation (`api rotate-data-key`), previous key kept for reading | Same, for staff two-factor | — | Dev |
| ✅ G-044 | Secrets in a secrets manager instead of an `.env` file on the server — ✅ 0.4.4: every secret can come from a file (`NAME_FILE`) | Anyone with shell access reads every secret | — | Dev |
| ✅ G-045 | A sign-in rate limit shared across API instances (today it is per instance) — ✅ 0.4.4: sign-in limit kept in the database, shared by all API instances | With 3 instances, an attacker gets 3 times the guesses | — | Dev |
| ✅ G-046 | Metrics: request rate, errors, latency, outbox backlog, database size and connections — ✅ 0.4.3: `/metrics` (requests, latency, DB connections, email queue, alerts, DB size, last billing/retention/backup) | You learn about slowness from clinics, not dashboards | — | Dev |
| ✅ G-047 | Alerting that pages a person: errors, `readyz` down, backup failed, disk 80% full — ✅ 0.4.3: `watch.sh` every 5 minutes → phone (ntfy/Slack/email): API down, backup late or unencrypted, jobs failed, mail failing, escalated alerts, disk, certificate | A Sunday-night outage found on Monday morning | — | Dev, Owner |
| ✅ G-048 | Central log storage with search and 1-year retention (DPDP rule 6) — ✅ 0.4.4: log rotation and shipping to CloudWatch | Logs on one VM vanish with it; the law asks for a year | — | Dev |
| G-049 | Tracing a slow request through the API and the database | Hard to find why "the portal is slow at 9 pm" | P3 | Dev |
| G-050 | A web application firewall and DDoS protection in front of the API | A cheap flood takes every clinic offline | P2 | Dev |
| ✅ G-051 | Container image scanning and a software bill of materials in CI — ✅ 0.4.4: security.txt on both domains | A vulnerable base image goes unnoticed | — | Dev |
| ✅ G-052 | Automatic dependency-update pull requests (Go, npm, Godot) — ✅ 0.4.4: Dependabot for Go, npm, Docker and Actions | Updates pile up until one is urgent | — | Dev |
| ✅ G-053 | An API versioning policy (how long an old app version keeps working) — ✅ 0.4.3: `docs/architecture/API-VERSIONING.md` (additive changes, 6-month support, 426 gate) | Breaking changes strand patients on old apps | — | Dev |
| G-054 | ✅ Missed-days alerts could run twice at once on two instances | Duplicate alerts. Fixed: advisory lock | — | Dev |
| G-055 | ✅ Two billing jobs at once could invoice a period twice; and (found by the simulation) moving a clinic's next period back over an invoiced period made the job bill those days again | Fixed: row lock and re-check in the job; the API refuses such a date; the database refuses any second invoice for the same days (migration 0013) | — | Dev |
| G-056 | ✅ A password reset did not end a sign-in issued in the same second | Fixed: sign-ins end from the next second | — | Dev |
| ✅ G-057 | Email bounce and complaint handling (SES requires it) — ✅ 0.4.3: SES bounce/complaint endpoint blocks addresses; owner can unblock | Sending to dead addresses gets the account suspended; alerts stop | — | Dev |
| ✅ G-058 | A visible warning when the email outbox has failures — ✅ 0.4.3: Email delivery page and a warning on the owner's Overview | Alert emails failing silently for days | — | Dev |
| G-059 | SMS alerts (needs DLT registration of the sender ID and every template with an operator) | Many clinicians read SMS before email | P2 | Owner, Dev |
| G-060 | WhatsApp alerts (Business API, approved templates, opt-in) | WhatsApp is how Indian clinics actually communicate | P3 | Owner, Dev |
| ✅ G-061 | Escalation: an alert not followed up in N hours goes to the clinical lead, then the owner — ✅ 0.4.3: after `ESCALATE_HOURS` (24) to the clinic's admins, after twice that to the owner (pseudonym only) | A "not feeling well" alert sits over a weekend; the most serious safety gap at scale | — | Dev, Clinical |
| ✅ G-062 | A clinically defined "performance drop" alert (the kind exists in the schema, no rule raises it) — ✅ 0.4.4: per-clinic rule (measure, drop, periods), off until the clinical team sets it | A sudden fall in performance can be an early sign of relapse; no rule exists without a clinician | — | Clinical, Dev |
| ✅ G-063 | Missed-days threshold set per clinic (today one number for all) — ✅ 0.4.3: each clinic admin sets the days (or off) on the Safety alerts page; the email states the clinic's own number | Clinics with different protocols get too many or too few alerts | — | Dev |
| ✅ G-064 | Quiet hours and a daily digest for alert emails — ✅ 0.4.4: morning digest of routine alerts; 'not feeling well' at once | Staff switch off emails because of night-time noise, then miss real alerts | — | Dev |
| ✅ G-065 | Background jobs (billing, retention) scheduled inside the platform rather than host cron — ✅ 0.4.3: `api jobs` service runs billing daily and retention monthly, with run records | Cron on one VM is forgotten when the VM is replaced | — | Dev |
| ✅ G-066 | Audit-log growth: every roster view writes a row — ✅ 0.4.4: IP, device and request ID on every row; repeated views within 10 minutes recorded once | Tens of millions of audit rows a year; slow audit page | — | Dev |
| ✅ G-067 | Search and export on the audit trail (by person, patient, date) — ✅ 0.4.3: Audit page search (name, action, record ID, dates) and CSV download, itself audited | An auditor's question takes an engineer a day | — | Dev |
| ✅ G-068 | Data-quality checks on uploads (impossible times, duplicates across devices) — ✅ 0.4.4: data-quality page; impossible uploads refused | Bad data skews research results | — | Dev |
| ✅ G-069 | A staging environment that mirrors production — ✅ (guide) 0.4.3: `docs/operations/STAGING.md`; needs a second VM (₹1,500–2,500 a month) | Releases are first tested on clinics | — | Dev |
| G-070 | Feature flags to switch a feature on per clinic | All-or-nothing releases; no gradual rollout | P3 | Dev |
| G-071 | Time-zone handling outside India | Everything assumes India time; fine until a clinic abroad signs | P3 | Dev |

## C. Clinic portal: 25

| ID | What is missing | What goes wrong at scale | When | Who |
|---|---|---|---|---|
| G-072 | ✅ Automatic sign-out after inactivity, with a warning | Shared hospital computers left signed in for 8 hours showed patient data to anyone. Fixed: warning after 14 minutes, sign-out at 15 (`VITE_IDLE_MINUTES`) | — | Dev |
| ✅ G-073 | A printable patient progress report for the case file — ✅ 0.4.3: patient page → "Progress report to print" (30/60/90 days, notes and signature space) | Clinicians copy numbers by hand; doctors expect a one-page report in the file | — | Dev, Clinical |
| ✅ G-074 | Monthly clinic report (PDF) for the clinic head — ✅ 0.4.4: monthly clinic report (PDF) | Clinic leaders cannot show value to their management; renewals suffer | — | Dev |
| ✅ G-075 | Need-to-know access: a therapist sees only their assigned patients — ✅ 0.4.4: optional need-to-know: clinicians see, and are emailed about, only assigned patients (0033) | In a 50-staff hospital everyone sees every patient; poor practice under DPDP and the Mental Healthcare Act | — | Dev, Counsel |
| ✅ G-076 | Read-only roles (researcher, auditor, supervisor) — ✅ 0.4.5: clinic_viewer (read-only: supervisor, auditor, monitor) and platform_support; changes refused by the API and by a database trigger (0034) | People get admin rights just to look | — | Dev |
| G-077 | ✅ Study blinding | Fixed in 0.4.1: arms are shown to, and set by, only staff a clinic admin marks as unblinded (the study coordinator); blinded exports leave the arm out | — | Dev |
| ✅ G-078 | Paging on the alerts, audit and invoice pages — ✅ 0.4.4: alerts paged, open total shown | Thousands of rows load at once | — | Dev |
| ✅ G-079 | Roster figures past the first 2,000 patients count only loaded rows — ✅ 0.4.4: roster counts per status | The owner's totals on the Patients page are partial past 2,000 (the Overview is complete) | — | Dev |
| G-080 | Portal in Tamil and Hindi | Some staff (nurses, community workers) prefer it | P3 | Dev, Clinical |
| ✅ G-081 | Tablet and phone layout tested — ✅ 0.4.5: the portal works on tablets and phones (compact top bar, nothing wider than the screen); tools/portal/audit.sh checks every page for every role at 1280 and 390 px in CI | Clinicians check alerts on their phones | — | Dev |
| ✅ G-082 | Old browsers on hospital PCs tested (and a clear "unsupported browser" message) — ✅ 0.4.3: browsers older than Chrome/Edge 92, Firefox 90, Safari 15.4 see a plain "please use a newer browser" page | Blank pages on outdated computers | — | Dev |
| ✅ G-083 | Error reporting from the browser — ✅ 0.4.4: portal errors reported the same way, with an error boundary | Portal bugs are only known when reported | — | Dev |
| G-084 | A full WCAG 2.1 AA audit by a person (automated checks pass) — ✅ 0.4.5 (automated part): axe WCAG 2.1 A/AA on every portal page for every role, 0 violations, in CI; a person's audit is still recommended | Staff with disabilities; some hospital tenders ask for it | P2 | Dev |
| ✅ G-085 | Bulk enrolment from a spreadsheet — ✅ 0.4.4: bulk enrolment from CSV | A hospital joining with 200 patients enrols them one by one | — | Dev |
| ✅ G-086 | Moving a patient to another clinic — ✅ 0.4.4: possible-duplicate warning on enrolment | Patients move cities; today they are re-enrolled and their history splits | — | Dev |
| ✅ G-087 | Finding duplicate enrolments of the same person — ✅ 0.4.4: move a patient to another clinic (owner) | The same patient enrolled twice; numbers double | — | Dev |
| ✅ G-088 | Owner charts over months: growth, retention, churn, revenue — ✅ 0.4.5: owner charts over 12 months: growth, active, retained, withdrawn, invoiced and collected (/v1/platform/trends) | The Overview shows now, not trends beyond 30 days | — | Dev |
| ✅ G-089 | Cohort adherence views (week 1 vs week 8 retention per clinic) — ✅ 0.4.4: cohort adherence in the monthly report | The key business and clinical signal is not visible | — | Dev, Clinical |
| G-090 | Engagement benchmarks between clinics (anonymised) | Clinics cannot tell whether their adherence is good | P3 | Dev |
| ✅ G-091 | Export to the study's case-report system (REDCap or similar) — ✅ 0.4.5: research export as REDCap import rows (format=redcap) and a data dictionary; docs/guides/REDCAP-EXPORT.md (measures for the clinical team to confirm) | The research team re-keys data | — | Dev, Clinical |
| G-092 | Several studies or protocols per clinic | One study's settings apply to everyone | P3 | Dev |
| ✅ G-093 | In-portal help and links to the guides — ✅ 0.4.3: Help page: quick guide, what's new, who to ask | Every question becomes a support call | — | Dev |
| G-094 | Notes on a patient (clinician's free text) | Kept elsewhere today; deliberately not built, to keep clinical records in the hospital's system. Confirm with clinics | P3 | Clinical |
| ✅ G-095 | Email change and name change for staff by themselves — ✅ 0.4.4: staff change their own name and email | Admins do it; a small but constant support load | — | Dev |
| ✅ G-096 | A real-time update of the alerts page (today it refreshes on load) — ✅ 0.4.4: Safety alerts refresh every minute | An alert raised while the page is open is not seen until reload | — | Dev |

## D. Accounts, security and privacy: 25

| ID | What is missing | What goes wrong at scale | When | Who |
|---|---|---|---|---|
| ✅ G-019 | An admin cannot send a reset link to, or set a temporary password for, another staff member — ✅ 0.4.3: Staff → "Send password link" (3 an hour, audited) | When email fails, a locked-out clinician waits for an engineer | — | Dev |
| ✅ G-097 | Invite-by-email for new staff (they set their own password) instead of an admin typing a first password — ✅ 0.4.3: invitation by email is the default; the admin never types a password | Passwords told over the phone or written down | — | Dev |
| G-098 | Single sign-on with hospitals' Google Workspace or Microsoft accounts | Large hospitals require it; staff leaving the hospital keep Thelivu access | P2 | Dev |
| ✅ G-099 | Periodic access review (list of staff not signed in for 90 days, disable prompts) — ✅ 0.4.3: last sign-in on the Staff page; 90 days without sign-in is flagged | Accounts of staff who left stay active | — | Dev, Clinic |
| ✅ G-100 | Separate owner roles: support, billing, full admin — ✅ 0.4.5: owner roles: platform_support (read-only, no billing) and platform_billing (billing only, no patient data) (0034) | Today every owner account can see every patient and change everything; least privilege fails | — | Dev |
| G-101 | ✅ (software) Should the owner see identifiable patient data? | Since 0.4.1 the owner sees pseudonyms (P-xxxxxxxx) by default, not names and not Thelivu IDs (which hold name letters and birth day); names only if the owner switches them on, audited. **Counsel still decides** whether that switch may ever be used | P0 (Counsel) | Counsel |
| ✅ G-102 | Break-glass access: the owner opening a patient record is flagged and reviewed — ✅ 0.4.3: every owner look at a patient record is listed on the clinic's Audit page for review | Owner access to patient data goes unreviewed | — | Dev |
| G-103 | ✅ (software) Patients under 18 | Since 0.4.1 enrolment of anyone under 18 needs the parent's or guardian's name, relationship and recorded consent. **Counsel confirms** the consent form and any limits on monitoring children | P0 (Counsel) | Counsel, Dev |
| G-104 | Mental Healthcare Act 2017 review: confidentiality, nominated representatives, capacity | Consent from a patient who lacks capacity at that moment | P0 | Counsel, Clinical |
| G-105 | External penetration test by a CERT-In empanelled auditor | Hospitals and insurers ask for the report | P1 | Owner |
| ✅ G-106 | Security review of every `security definer` database function by a second person — ✅ 0.4.4: tools/security/definer_check.py reviews every security-definer function in check.sh | One mistake there bypasses per-clinic isolation | — | Dev |
| ✅ G-107 | Two-factor for clinicians too (today required for admins only) — ✅ 0.4.4: two-step sign-in required for all staff, per clinic or service-wide | A clinician's stolen password opens patient data | — | Owner, Dev |
| ✅ G-108 | Detecting impossible sign-ins (new country, many failed PINs across patients) — ✅ 0.4.4: bursts of failed sign-ins become security events | Credential-stuffing goes unnoticed | — | Dev |
| ✅ G-109 | Encrypted backups with the key held separately, and a tested key-recovery procedure — ✅ 0.4.3: backups encrypted with age (public key on the server, private key offline); restore and wrong-key refusal tested | Leaked backup = full data leak; lost key = no restore | — | Dev |
| G-110 | Data processing agreements with AWS and the email provider on file | DPDP needs contracts with processors | P1 | Owner, Counsel |
| G-111 | DPIA updated for email alerts, billing and the owner's access | The DPIA covers 0.3.2 only | P1 | Dev, Counsel |
| G-112 | A published grievance officer and contact, and a 90-day grievance process | Draft process written: `legal/GRIEVANCE-PROCESS.md`. The owner names the officer and publishes the contact | P0 | Owner |
| G-113 | Breach drill: practise the 6-hour CERT-In and DPDP notifications once | The first breach is the first rehearsal | P1 | Owner, Dev |
| ✅ G-114 | Retention job scheduled with the agreed period — ✅ (software) 0.4.3: set `RETENTION_DAYS` and the jobs service runs it monthly; the period itself is the study's decision | Withdrawn patients' identifiers kept indefinitely | — | Owner, Dev |
| ✅ G-115 | Consent withdrawal reflected in exports already sent (tracking who received which data) — ✅ 0.4.4: research exports record recipient and patients; shown on the consent panel | A patient withdraws research consent after data went to a collaborator | — | Clinical, Dev |
| ✅ G-116 | Pseudonymisation review of the research export (small cells, rare combinations) — ✅ 0.4.4: small-cell disclosure check on research exports | Re-identification of patients in a small clinic | — | Clinical, Dev |
| G-117 | Device management guidance for clinic phones lent to patients | A shared clinic phone keeps a previous patient signed in | P1 | Clinic |
| ✅ G-118 | Session list ("signed in on these devices") for staff — ✅ 0.4.4: own recent sign-ins and 'sign out everywhere' | Staff cannot see or end their own other sessions | — | Dev |
| G-119 | Cyber insurance | One breach can cost more than a year's revenue | P1 | Owner |
| ✅ G-120 | Bug-bounty or security contact (security.txt) — ✅ 0.4.4: SBOM and image scan in CI | Researchers who find a flaw have nowhere to report it | — | Owner, Dev |

## E. Billing and money: 15

| ID | What is missing | What goes wrong at scale | When | Who |
|---|---|---|---|---|
| ✅ G-121 | Credit notes. Today a wrong invoice is voided — ✅ 0.4.3: numbered credit notes, GST split as on the invoice, never more than the invoice | Once an invoice is reported in a GST return, GST practice is a credit note, not a cancellation. The accountant must confirm | — | Dev, Owner |
| ✅ G-122 | Part payments and TDS: hospitals usually deduct TDS before paying — ✅ 0.4.3: part payments with TDS; removable with a reason | Every payment arrives short of the invoice; today an invoice is either paid or not | — | Dev |
| ✅ G-123 | Invoice as a PDF attached to the email — ✅ 0.4.4: invoice PDF, attached to the invoice email | Hospital accounts staff have no portal login and cannot open the link | — | Dev |
| ✅ G-124 | Overdue reminders (7, 15, 30 days) — ✅ 0.4.3: reminder emails 7, 15 and 30 days after the due date, each once, with the balance; one catch-up email after downtime | The owner chases payments by hand | — | Dev |
| G-125 | Online payment links (Razorpay or similar; needs merchant account and KYC) | Slower collection | P2 | Owner, Dev |
| G-126 | E-invoicing (IRN) once turnover crosses the government threshold | Invoices without IRN are invalid above the threshold | P3 | Owner, Dev |
| ✅ G-127 | Export to the accounting system (Tally, Zoho Books) — ✅ 0.4.4: accounting CSV export | Double entry by the accountant | — | Dev |
| G-128 | Pro-rating when a clinic changes plan mid-period | Manual adjustments | P3 | Dev |
| G-129 | Discounts and pilot pricing on an invoice line | Free pilots and discounts handled outside the system | P3 | Dev |
| G-130 | SAC code and GST treatment confirmed by a chartered accountant | Wrong tax on every invoice | P0 (first invoice) | Owner |
| ✅ G-131 | Purchase-order number on invoices (hospitals require it) — ✅ 0.4.3: PO number on the clinic's account, printed on every invoice | Invoices rejected by hospital accounts | — | Dev |
| ✅ G-132 | Revenue reports (monthly, per clinic, GST collected) — ✅ 0.4.3: revenue report (monthly per clinic) and invoice register CSV | Filing GST returns needs these numbers | — | Dev |
| G-133 | Multi-seller support (if the product moves to a new company) | Invoices in the old company's name | P3 | Dev |
| G-134 | Usage-based pricing (per active patient) if the owner chooses it | Today the fee is fixed per clinic | P3 | Dev, Owner |
| ✅ G-135 | A billing contact role for clinics (accounts staff see invoices only) — ✅ 0.4.5: clinic_billing: a clinic's accounts staff see its invoices only, never patients (0034) | Accounts staff get clinic-admin rights to see invoices | — | Dev |

## F. Clinical, medical and research: 20

| ID | What is missing | What goes wrong at scale | When | Who |
|---|---|---|---|---|
| G-136 | Regulatory determination: is Thelivu medical device software, and which class (CDSCO) | Selling a regulated device without a licence | P0 | Counsel, Owner |
| G-137 | If it is a device: risk management file (ISO 14971), hazard log, quality system (ISO 13485), software lifecycle (IEC 62304), usability file (IEC 62366) | No licence without them; months of work | P1 if device | Owner, Dev, Clinical |
| G-138 | The SCARF / SRM study run and reported | No evidence that Thelivu helps; no claim allowed | P1 | Clinical |
| G-139 | Registration of the study with the Clinical Trials Registry of India | Journals and regulators expect it | P0 (study) | Clinical |
| G-140 | Comparison of the 21 tasks with a standard battery (MATRICS-type) | Clinicians cannot interpret task levels against known scales | P2 | Clinical |
| G-141 | Indian norms by age and education for task performance | "Is level 5 good for a 45-year-old with 8 years of schooling?" has no answer | P2 | Clinical |
| G-142 | A written clinical interpretation guide (what a plateau or a drop means, what to do) (draft written: `clinical/CLINICAL-SAFETY-SOPS-DRAFT.md`, needs sign-off) | Each clinician reads the charts differently | P1 | Clinical |
| G-143 | Adverse-event reporting process (distress during or after training) (draft written: `clinical/CLINICAL-SAFETY-SOPS-DRAFT.md`, needs sign-off) | Events are not captured; required in a study and for a device | P0 | Clinical |
| G-144 | A named psychiatrist signs off the clinical content and each release that changes it (draft written: `clinical/CLINICAL-SAFETY-SOPS-DRAFT.md`, needs sign-off) | No accountable clinical owner | P0 | Clinical, Owner |
| G-145 | Protocol for patients in acute relapse (pause training, who decides) (draft written: `clinical/CLINICAL-SAFETY-SOPS-DRAFT.md`, needs sign-off) | Training during an acute episode may distress | P0 | Clinical |
| G-146 | Suicide-risk pathway: "not feeling well" is not a crisis service (draft written: `clinical/CLINICAL-SAFETY-SOPS-DRAFT.md`, needs sign-off) | Patients may treat the button as an emergency line; the app says it is not, and the clinic must have a pathway | P0 | Clinical |
| G-147 | Cultural and language adaptation study of the tasks | Tasks designed elsewhere may not fit rural Tamil Nadu | P2 | Clinical |
| G-148 | Inter-rater validation of the face sets (synthetic faces) | Emotion tasks measure the wrong thing if faces are ambiguous | P1 | Clinical |
| G-149 | Data-monitoring plan for the study (who looks at safety data, how often) (draft written: `clinical/CLINICAL-SAFETY-SOPS-DRAFT.md`, needs sign-off) | Required by ethics committees for trials | P0 (study) | Clinical |
| G-150 | Pre-registered analysis plan for the outcomes | Results questioned later | P1 | Clinical |
| G-151 | Plan for publishing results (positive or not) | Selective reporting | P2 | Clinical |
| G-152 | Clinician training and competence record (who was trained, when) | Untrained users misread data | P1 | Owner, Clinic |
| G-153 | Contraindications and exclusions written down (e.g. severe visual impairment, acute psychosis) (draft written: `clinical/CLINICAL-SAFETY-SOPS-DRAFT.md`, needs sign-off) | Wrong patients enrolled | P0 | Clinical |
| G-154 | Post-market surveillance plan (complaints and incidents trended) | Needed if a device; good practice anyway | P2 | Owner, Clinical |
| G-155 | Clinical-claims review of every marketing item before use | One brochure line can make it a regulated device | P1 | Counsel |

## G. Legal and business setup: 15

| ID | What is missing | What goes wrong at scale | When | Who |
|---|---|---|---|---|
| G-156 | The legal entity that owns Thelivu (company or LLP, or the university) | Nobody can sign contracts, register GST or open the Play account | P0 | Owner |
| G-157 | IP ownership agreement between the developer(s), the university and the owner | A dispute over who owns the code blocks a sale or investment | P0 | Owner, Counsel |
| G-158 | Trademark for "Thelivu" and the new logo mark (class 9 and 44; logo files in `docs/brand/`) | Someone else registers it | P1 | Owner, Counsel |
| G-159 | GST registration, PAN, bank account, D-U-N-S number (for the Play organisation account) | No invoices with GST; no Play account | P1 | Owner |
| G-160 | A lawyer's review of all seven legal templates (we drafted them) | Templates not reviewed by Indian counsel | P0 | Counsel |
| G-161 | Clinic agreement terms matching what support can actually deliver (hours, response times) | Promises the team cannot keep | P1 | Owner, Counsel |
| G-162 | Professional indemnity and product liability insurance | A claim against the company | P1 | Owner |
| G-163 | Licence terms for any licensed face database used in the pilot | Research licence used beyond its terms | P0 | Clinical, Counsel |
| G-164 | Contributor and employee agreements (IP, confidentiality) for anyone who joins | Unclear IP | P1 | Owner |
| G-165 | Privacy policy and terms on a public website | Play and DPDP require a public notice | P1 | Owner |
| G-166 | Domain name, business email, website | Emails from a personal address look unsafe | P0 | Owner |
| G-167 | Escrow or backup of the source code and the signing key with the owner | The owner depends on one developer's laptop | P1 | Owner, Dev |
| G-168 | Pricing decided and written into the agreement | Invoices cannot be set up | P1 | Owner |
| G-169 | Rules for selling outside India (data transfer, other regulators) | A foreign enquiry cannot be answered | P3 | Counsel |
| G-170 | Funding for year one (people, hosting, regulatory) | The product stalls after the pilot | P0 | Owner |

## H. Content and training material: 10

| ID | What is missing | What goes wrong at scale | When | Who |
|---|---|---|---|---|
| G-171 | Clinician training video (15–20 min, screen recording with voice) | Every new staff member needs a live session | P1 | Owner, Clinical |
| G-172 | Patient onboarding video in Tamil, Hindi and English (3–5 min each) | Patients forget the in-clinic explanation | P1 | Clinical |
| G-173 | Printed patient guide translated and checked (draft in `docs/guides`) | English-only handout | P0 | Clinical |
| G-174 | Clinician quick guide reviewed by clinicians (draft in `docs/guides`) | Written by developers | P0 | Clinical |
| G-175 | Help centre / FAQ pages for clinics | Repeated support questions | P2 | Owner |
| G-176 | Screenshots and demo video for sales (synthetic data only) | Sales depends on a live demo every time | P2 | Owner |
| G-177 | Voice-artist contract with a licence to use the recordings commercially | Recordings that cannot legally be used | P1 | Owner, Counsel |
| ✅ G-178 | Release notes written for clinics with every update — ✅ 0.4.3: `docs/release-notes/CLINIC-RELEASE-NOTES.md`, shown in the portal's Help | Clinics surprised by changes | — | Dev |
| G-179 | Brochure and website copy within the allowed claims | Claims beyond the regulatory status | P1 | Owner, Counsel |
| G-180 | Case study from the pilot clinic (with permission) | Hard to sell to the second clinic without one | P2 | Owner |

## I. Operations and people: 10

| ID | What is missing | What goes wrong at scale | When | Who |
|---|---|---|---|---|
| G-181 | Hosting set up (AWS Mumbai), domain, certificates, email relay | Nothing runs for real yet | P0 | Owner, Dev |
| G-182 | An on-call rota (who answers at 9 pm on a Sunday) | The evening peak has nobody watching | P1 | Owner |
| G-183 | At least two engineers who know the system | One person's illness stops fixes; the "bus factor" is one | P1 | Owner |
| G-184 | Support staff (one person per 5–10 clinics to start) | The developer answers support and stops building | P1 | Owner |
| ✅ G-185 | A status page for clinics — ✅ 0.4.5: public status page in the portal (/status), checked every minute, with what an outage means for patients | Clinics phone during an outage | — | Dev |
| G-186 | Cost alerts on the cloud account | Steps written: DEPLOYMENT §6e. Do them the day the account opens | P0 | Owner |
| ✅ G-187 | A release calendar and change process (tested on staging, two phones, staged Play rollout) — ✅ (process) 0.4.3: release process and calendar in `STAGING.md` | Untested releases reach all clinics at once | — | Dev |
| G-188 | Customer-success check-ins per clinic (monthly) | Silent churn | P2 | Owner |
| G-189 | Yearly review of every document (legal, DPIA, playbooks) | Documents drift from the product | P2 | Owner |
| G-190 | A business continuity plan (key people, accounts, passwords in a vault) | Losing access to the cloud or Play account | P1 | Owner |

## J. Testing still to do: 10

| ID | What is missing | What goes wrong at scale | When | Who |
|---|---|---|---|---|
| G-191 | Acceptance testing by real clinicians, not by our scripts | Our UAT proves the flows work, not that clinicians find them right | P0 | Clinical |
| G-192 | Patient usability sessions (see G-015), recorded and acted on | — | P0 | Clinical |
| ✅ G-193 | A soak test: the API running a week with a realistic load (memory, connections, outbox) — ✅ 0.4.4: tools/chaos/run.sh (database, network and disk failures) | Slow leaks appear only after days | — | Dev |
| ✅ G-194 | Failure tests: database restart, a full disk, the email relay down, one API instance killed — ✅ 0.4.4: soak run in the chaos suite; 503 with Retry-After while the database is down | Unknown behaviour on a bad day | — | Dev |
| ✅ G-195 | Upgrade test: the previous app version against the new API, every release — ✅ 0.4.3: CI keeps an old-app (0.3.3-style) request suite; staging step tests the previous APK first | Old apps break silently (G-005) | — | Dev |
| ✅ G-196 | Midnight and month-end tests in India time (training across midnight, invoices on 31 March) — ✅ 0.4.3: tests for midnight IST and 31 March/1 April invoices, 31 January periods | Wrong day or financial year | — | Dev |
| G-197 | Email delivery tested to Gmail, Outlook and two hospital mail servers | Alerts land in spam at a hospital | P1 | Dev |
| G-198 | Tamil and Hindi text on real phones | Web-build screenshots of every screen in Tamil and Hindi are ready for reviewers (`tools/i18n/screens.py`); Android shapes text with its own engine, so real phones are still needed | P0 | Dev, Clinical |
| G-199 | An accountant checks three sample invoices (same state, other state, no GSTIN) | Tax errors on real invoices | P0 (first invoice) | Owner |
| G-200 | A test of the whole onboarding playbook with the pilot clinic, timed | The playbook's 2-hour estimate is a guess | P0 | Owner, Clinic |

---

## The P0 items: what must happen before the pilot

After release 0.4.1 the **engineering** P0 items are done except those that need real phones (G-001, G-198). Drafts exist for the clinical procedures (G-142 to G-146, G-149, G-153), the grievance process (G-112) and the translation review (G-014); they need the clinical team's and counsel's sign-off. What remains is theirs and the owner's:

| Who | Items |
|---|---|
| **Owner** | G-112 name the grievance officer · G-130 accountant confirms GST · G-156 legal entity · G-157 IP agreement · G-166 domain and business email · G-170 funding · G-181 hosting · G-186 cost alerts (steps written) · G-199 accountant checks sample invoices · G-200 onboarding rehearsal |
| **Counsel** | G-101 may the owner ever see names · G-103 the guardian consent form · G-104 Mental Healthcare Act · G-136 medical-device status · G-160 review of the seven templates · G-163 face-database licence |
| **Clinical** | G-014 review the 548 strings (workbook ready) · G-015 and G-192 patient usability · G-029 difficulty thresholds · G-139 trial registry · G-143, G-144, G-145, G-146, G-149, G-153 sign the drafted procedures · G-173, G-174 guides · G-191 clinician acceptance testing |
| **Dev, with phones** | G-001 the 69-check phone plan on real low-end phones · G-198 Tamil and Hindi text on those phones · G-039 repeat the restore drill on the real host |
