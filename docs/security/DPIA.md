# THL-SEC-003 · Data protection impact assessment (draft)

| | |
|---|---|
| Status | Engineering draft, 10 Dec 2026, for the platform owner, the study PI, counsel and the ethics committee to review and sign |
| System | Thelivu 0.4.0: patient app 0.3.2 (Android), clinic portal, API 2.8.0, PostgreSQL, an SMTP relay for email |
| Why a DPIA | Health data (mental health) of people who may at times have reduced capacity, processed at scale across clinics, with a research and model-training use. A DPIA is good practice now and is required of a Significant Data Fiduciary under DPDP Act s.10 if the government so notifies. |

## 1. The processing

| | |
|---|---|
| Who | **Platform owner** (runs Thelivu, sells subscriptions to clinics, sees every clinic's patients). **Clinics** (decide care for their own patients; see only their patients). **Study team** (receives de-identified data for the approved study). |
| Whose data | Adults with schizophrenia enrolled by a clinic; clinic staff. |
| What | Name used, birth year, sex, language, study arm, Thelivu ID, PIN hash; every training answer with time and level; strategy and everyday-practice answers; comfort settings; "not feeling well" presses; consent and notice records; staff names and work emails; an audit trail. No location, contacts, photos, camera, microphone or phone number. |
| Why | 1. Care: the clinic sees progress, adjusts difficulty, responds to distress. 2. Research (opt-in). 3. Product improvement (opt-in). 4. Model training (opt-in). |
| Where | Phone (app-private, encrypted file; backup off) → HTTPS → API and database hosted in India (hosting provider to be chosen; docs/operations/DEPLOYMENT.md). |
| How long | Until the study's retention period after withdrawal (at least one year, DPDP Rules rule 8(3)); erasure on request (§5b of THL-SEC-001). |

## 2. Necessity and proportionality

- Each data item maps to a stated purpose; the full date of birth is used once to make the ID and not stored; free text is not collected except "own idea" answers that never leave the clinic.
- Optional purposes are off by default and can be withdrawn in the app or by the clinic as easily as given; withdrawal stops export at once.
- Research and model training receive only pseudonymised rows (random `P-` code, day offsets instead of dates, no names, IDs or clinics), and only for patients whose latest consent for that purpose is granted.
- The owner's view of every clinic is needed to run the service, support clinics and meet the subscription; it is recorded in the audit trail like any other access, and the clinic agreement and DPA tell clinics about it.

## 3. Risks and measures

| # | Risk to people | Likelihood / severity before measures | Measures in place | Residual |
|---|---|---|---|---|
| R1 | Someone at clinic A sees clinic B's patients | Medium / High | Row-level security on every table; tests probe cross-clinic reads and writes; owner access audited | Low |
| R2 | A lost or shared phone exposes a patient's progress or lets someone else train as them | High / Medium | PIN sign-in, lockout, *Sign out all devices*, shared-phone set-aside, local file encrypted, Android backup off | Low–Medium (key not yet in Android Keystore, THL-SEC-001 §8) |
| R3 | Staff account taken over | Medium / High | Long passwords, lockout and rate limit, two-factor required for admins in production, revocation on disable or password change, staff terms | Low |
| R4 | Participants do not understand what happens to their data (capacity varies) | High / High | Notice in their language, read aloud on the phone, shown again on each new version; representative and impartial witness recorded on the signed form; choices off by default; clinic can explain in person | Medium: depends on the clinic's consent process (ethics committee) |
| R5 | Re-identification from research or training data | Medium / High | Pseudonyms, day offsets, consent gate, no free text; review for small cells before any dataset leaves SRM | Medium: needs the study team's review per release |
| R6 | Data kept longer than needed | Medium / Medium | Erasure on request; retention command with a one-year floor | Low once the study sets the period and schedules the command |
| R7 | Breach not noticed or not reported on time | Medium / High | Audit trail, structured logs, backups, breach procedure with the CERT-In and DPDP clocks (THL-SEC-002) | Medium until monitoring alerts are wired to a person on call |
| R8 | Clinic or staff act without an agreement in place | Medium / Medium | Portal blocks clinic staff until the current agreements and staff terms are accepted; acceptances kept as evidence | Low |
| R9 | Distress during training goes unseen | Medium / High | "I'm not feeling well" button on every screen, alerts to the clinic, Tele-MANAS 14416 shown; the app is not an emergency service (stated in notice and staff terms) | Medium: depends on the clinic's response protocol |

## 4. Still to do before real participants

1. Counsel reviews the shipped notice, agreements, staff terms and study consent form; the owner fills in the blanks and publishes them.
2. A native Tamil and Hindi speaker checks the notice and the app's privacy strings.
3. The ethics committee approves the study consent form, the capacity and representative process, and the data flows in this DPIA.
4. Choose an India-region host; sign its data processing terms; set up monitoring that pages a person.
5. Penetration test.
6. Decide the retention period and schedule the retention command.

## 5. Sign-off

| Role | Name | Decision | Date |
|---|---|---|---|
| Platform owner | | | |
| Study PI | | | |
| Counsel | | | |
| Ethics committee reference | | | |
