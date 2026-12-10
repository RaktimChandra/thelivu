# THL-SEC-001 · Security and data protection

| | |
|---|---|
| Status | Current as of 10 Dec 2026 (API 2.9.0, migrations 0001–0013, app 0.3.2) |
| Owner | Raktim Chandra (engineering) · data-protection decisions: SRM MCH&RC / SCARF study team and the operator's counsel |
| Scope | Patient app (Android), clinic portal (web), API, PostgreSQL, research export |

This document describes what the system does today to protect participants and their data, what it does not do yet, and which decisions belong to the study team rather than to engineering. It is not legal advice; the legal basis, consent forms and data-sharing agreements need review by the ethics committee and counsel.

## 1. What data exists and where

| Data | Where | Identifying? | Notes |
|---|---|---|---|
| Name the patient uses, birth **year**, sex, language, study arm | API database (`patients`) | Yes (with clinic context) | Full date of birth is used only to build the Thelivu ID at enrolment and is not stored. |
| Thelivu ID, PIN hash (bcrypt cost 12) | API database | ID yes; PIN never stored in clear | The portal shows a new PIN once, on the hand-over card. |
| Trials (one row per answer), block decisions, strategy answers, daily-life logs, readiness, hints | Phone queue → API (`trials`, `app_events`) | Pseudonymous (patient UUID only) | No free text except "own idea" answers, which never leave the clinic (§6). |
| Safety alerts ("I'm not feeling well") and follow-up notes | API (`alerts`) | Linked to patient | Context is the screen name, max 120 characters. |
| Consent records | API (`consents`) | Linked to patient | Insert-only under RLS (migration 0007); newest row per purpose is in force. Records who signed (patient or legal representative, by name), an impartial witness, and whether it came from the signed form (`portal`) or the patient's own choice in the app (`app`). |
| Notices, agreements and acceptances | API (`legal_documents`, `legal_acceptances`) | Acceptances name the party | Versioned documents the owner publishes; acceptances are append-only evidence (who, which version, when, which choices). |
| Staff accounts | API (`staff`) | Yes (name, work email) | Disabled, never deleted, so the audit trail stays meaningful. |
| Audit trail | API (`audit_log`) | Actor IDs | Append-only for the application role (no update or delete grant). |
| Local profile and progress | Phone, app-private storage | Display name | Encrypted file; Android backup disabled (`allow_backup=false`). |

The phone never holds other patients' data. The portal stores only the session token in `sessionStorage` (cleared when the tab closes).

## 2. Who can see what (authorisation)

Enforced in two layers: role checks in the API and **PostgreSQL row-level security** on every table (ADR-0006). Every query runs in a transaction that sets the caller's role, clinic and patient; the policies decide what rows exist for that caller. A bug in a handler cannot show another clinic's rows.

| Role | Sees | Can change |
|---|---|---|
| Patient (app) | Own overrides; writes own trials, events, alerts | Nothing else |
| Clinician | Patients, progress, outcomes, consents, alerts **of their clinic** | Enrol, overrides, consent, account state, alert follow-up |
| Clinic admin | As clinician, plus staff of their clinic | Add and disable staff of their clinic |
| Platform admin (owner) | Every clinic's every patient (roster with a clinic column and filter, progress, activity timeline, consents), all acceptances, research export | Onboard / suspend clinics, add staff anywhere, draft and publish notices and agreements, erase a withdrawn patient. Cannot enrol patients into a clinic directly. |

**Deletes** are limited by RLS to the clinic admin and the owner (migration 0007); clinicians can only clear their own difficulty overrides. Consents and the audit trail cannot be updated or deleted by the application at all, and patient rows are never deleted (an erased patient stays as a tombstone, §5a).

Tested by `internal/server/integration_test.go`: cross-clinic reads, writes, consent, sign-out and alert follow-up all return 404; a raw SQL probe as clinic B sees zero rows; clinicians cannot manage staff; clinic admins cannot create platform admins or add staff to another clinic.

## 3. Authentication and sessions

- **Patients:** Thelivu ID + 4–6 digit PIN. Trivial PINs (1111, 1234) are refused at enrolment in the portal. Wrong ID, wrong PIN and locked account give the **same** answer, so the API never reveals which IDs exist.
- **Staff:** email + password, 12–128 characters, not only digits (length-first policy per NIST SP 800-63B). Change own password from *My account*; other sessions end.
- **Two-factor sign-in (migration 0005):** staff can add an authenticator-app code (RFC 6238) to their password; in production clinic and platform admins must (`THELIVU_REQUIRE_ADMIN_2FA=1`): until they set it up, the API lets them do nothing else. Secrets are encrypted at rest (AES-256-GCM, key `THELIVU_DATA_KEY`), each code works once, and an admin can reset a colleague's two-factor after a lost phone.
- **Lockout:** 5 wrong attempts lock the account for 15 minutes (patients and staff).
- **Rate limit:** sign-in endpoints allow 10 attempts per client address per minute (configurable). Behind the load balancer, the client address is the last `X-Forwarded-For` hop, which a client cannot spoof.
- **Tokens:** HS256-signed, 8 hours for staff, 30 days for patients (phones stay signed in for daily training). The signing secret is at least 32 bytes and comes from the environment, never the repository.
- **Revocation (migration 0003):** every request also checks the account: patient active, staff not disabled, clinic active, and token issued after the account's `tokens_valid_after`. The clinic can **sign out all of a patient's devices** (lost or shared phone), and pausing or withdrawing a patient, resetting a PIN, disabling staff or suspending a clinic all end access on the next request. The app drops a revoked token and keeps the patient's unsent data queued.
- **Shared phones:** if a different patient signs in on a phone, the previous person's unsent rows are set aside on the phone and never uploaded under the new account (tested end to end).

## 4. Transport, headers and input

- HTTPS only in production (TLS terminates at the load balancer; HSTS two years). The app refuses a non-HTTPS clinic address in release builds.
- CORS: only the configured portal origins; methods checked against the routes by `contracts/validate_contracts.py`.
- Response headers: `nosniff`, `no-referrer`, `no-store` on every API reply.
- Request bodies are capped at 4 MB and decoded strictly (unknown fields rejected). Every write is validated (types, ranges, enumerations, sizes) and the JSON shapes are fixed in `contracts/openapi.yaml`.
- SQL uses parameters only; there is no string-built SQL.

## 5. Audit

Every read of a patient's data (progress, outcomes, consents, roster) and every change (enrolment, override, consent, status, PIN reset, sign-out, alert follow-up, staff and clinic changes, password change, research export) writes an `audit_log` row: who, role, clinic, action, entity, time. The application role can insert but not update or delete audit rows. Clinic admins can read their clinic's trail in the portal (*Audit trail*); the platform admin can read all.

**Activity timeline:** `GET /v1/patients/{id}/activity` (portal: *Activity* on a patient's page) lists sessions, games with level changes, strategy and everyday-practice answers, comfort checks, alerts, consent and notice changes, overrides and staff actions on the patient. Reading it is itself audited.

**Access requests:** *Download all data* on a patient's page exports everything held about that patient (profile, consents, sessions, every trial and event, overrides, alerts) as one JSON file, without the PIN hash or sign-in counters. The export itself is audited.

## 5a. Notices, agreements and the patient's choices

The owner drafts each document in the portal (*Notices & agreements*) from a shipped template, fills in the highlighted blanks and publishes it. One patient notice per language serves every clinic: the patient's own clinic name is filled in each time it is shown. Publishing is refused while any `{{BLANK}}` remains, retires the previous version, and freezes the text. The templates were written against DPDP Rules 2025 rule 3 (itemised data, each purpose and what it enables, how to withdraw as easily as consenting, the rights, the grievance contact and the Data Protection Board), ICMR 2017 consent requirements and MHCA 2017 s.23 confidentiality. They are drafts for counsel and the ethics committee, not legal advice.

| Document | Who accepts | Where | Effect |
|---|---|---|---|
| Clinic subscription agreement, Data processing agreement | Clinic admin, once per clinic per version | Portal | Until both are accepted, nobody at that clinic can use the portal (403 `agreements_required`). |
| Staff terms of use | Every staff member, per version | Portal | Same gate, per person. |
| Patient privacy notice (Tamil, Hindi, English) | Patient, per version | App, after sign-in and whenever a new version is published | Acknowledgement plus optional choices for research, product improvement and model training, all off by default. Each change becomes a consent row with `method = app`. "Care" is not an app choice: it is recorded by the clinic from the signed form. Settings → *Your data* reopens the notice and choices at any time. |
| Study consent form | Signed on paper | Printed from the portal | The clinic records the signed purposes (and representative / witness) on the patient's Consent panel. |

Acknowledging a notice is not consent; only the ticked choices and the signed form are consent records.

## 5b. Erasure and retention

- **Erasure on request** (DPDP Act s.12): a clinic admin or the owner erases a **withdrawn** patient from the patient's page. *Identifiers* removes name, birth year, sex, PIN and alert free text and keeps de-identified training data the study must retain; *Everything* also deletes trials, events, sessions, alerts and overrides. Consent and acceptance records and the audit trail stay as evidence. The erasure is audited under the patient's clinic with its reason and counts, and is final: the database refuses any later change and the patient can never sign in again.
- **Retention:** `api retention -days N [-mode identifiers|all] [-apply]` lists, or erases, patients withdrawn more than N days ago, through the same code and audit. N must be at least 365 (DPDP Rules rule 8(3) keeps personal data and processing logs for at least a year). It does nothing until the study decides a period and someone schedules it (docs/operations/DEPLOYMENT.md).

## 5c. Email, password reset and billing (0.4.0)

- **Emails carry no health data.** Alert emails name the patient by Thelivu ID only and send the reader to the portal; reset emails carry a link; invoice emails carry the number, amount and due date. Staff choose whether to receive alert emails.
- **Outbox:** emails are queued in the database; the API role can add to the queue but not read it. A sent reset email's link is wiped; sent emails are deleted after 30 days. SMTP is TLS-only; production refuses to start with the development mailer.
- **Password reset:** a 256-bit random token, stored only as SHA-256, single use, 30 minutes; the request answers the same for unknown addresses; at most 3 emails an hour per account and the sign-in rate limit apply; a reset ends every existing sign-in and keeps two-factor on; requests and resets are audited.
- **Billing data** (legal names, addresses, GSTINs, fees) is business data of clinics, not patient data. Only the owner changes it; a clinic admin reads their own. Issued invoices cannot be changed by any database role.
- **Email provider** (for example Amazon SES, Mumbai) is a processor: list it in the data processing agreement and the notice (GAP G-110).
- **Idle sign-out:** the portal signs out real accounts after 15 minutes without activity, with a one-minute warning.

## 5d. Blinding, the owner's pseudonymous view and patients under 18 (0.4.1)

- **Owner sees pseudonyms.** By default the owner's accounts see each patient as `P-` and eight characters derived from the internal ID: not the name, and not the Thelivu ID (which holds the first letters of the name and the day and month of birth so patients can remember it). Search works on the pseudonym only. The owner can switch names on (audited); counsel decides whether that is ever allowed (GAP G-101).
- **Blinding.** Study arms are visible to, and settable by, only staff a clinic admin marks as unblinded; exports by blinded staff leave the arm out; every change is audited.
- **Under 18.** Enrolment of a person under 18 on the day of enrolment requires the parent's or lawful guardian's name and relationship, and the enrolling staff member's confirmation that consent was recorded (DPDP Act s.9). The database refuses a minor's record without them.

## 6. Research use and model training

The client and study team intend to use data for upgrades and model training "under legal procedures". The system supports this only in the following, deliberately narrow way:

1. **Consent per purpose:** `care`, `research`, `product_improvement`, `model_training`, recorded in the portal from the signed form (form version stored), or, for the three optional purposes, chosen by the patient in the app. Withdrawal is one tap or click and takes effect immediately.
2. **Export** (`GET /v1/research/trials`, platform admin only, audited) includes a patient only if their **latest** consent for that purpose is *granted*.
3. **De-identification:** a stable random pseudonym (`P-…`) replaces the patient; no name, birth year, Thelivu ID, PIN or clinic; calendar dates become day offsets from the first trial; free-text "own idea" answers are dropped.
4. No export runs automatically, and nothing leaves the database except through that endpoint.

Pseudonymised data can still be personal data if it can be re-linked. Small cohorts, rare combinations and long timelines raise that risk. Before any dataset leaves SRM for model training, the study team should review it for small cells and agree retention and onward-use terms in a data-sharing agreement.

## 7. India's DPDP Act and Rules

The Digital Personal Data Protection Rules, 2025 were notified on 14 November 2025 with phased commencement; most data-fiduciary obligations (notice, consent, security safeguards, breach intimation, retention) apply from 13 May 2027. What the system already provides towards them: purpose-specific consent with withdrawal, access control and audit, encryption in transit, minimisation (birth year only, no free text in exports), and the means to stop processing for a person (withdraw status and consent). What the system now also provides: the itemised notice in Tamil, Hindi and English with versioned acknowledgement, choices that are as easy to withdraw as to give, erasure and a retention command, agreements with clinics (including a data processing agreement) and staff terms that gate access, an activity timeline, and a breach-response procedure (docs/security/BREACH-RESPONSE.md) and DPIA (docs/security/DPIA.md). What the operator still has to decide or provide: the values for each document's blanks (owner name, grievance contact and days, retention, hosting region, fees, jurisdiction), counsel's review of the templates, a native speaker's check of the Tamil and Hindi notice, the retention period, and a data processing agreement with the hosting provider. Health data of research participants is also governed by the ICMR National Ethical Guidelines and the ethics committee's approval.

## 8. Known gaps and planned work

| Gap | Risk | Plan |
|---|---|---|
| On-phone encryption key lives in the app's private storage, next to the data | A rooted phone could read the local profile | Move the key to Android Keystore (needs a small Godot Android plugin). Queued trial rows hold no name or ID. |
| Rate limit is per API instance | With N instances the effective limit is N× | Also rate-limit at the load balancer / WAF. |
| Retention period not yet decided | Withdrawn patients' data kept until someone erases it | The retention command exists (§5b); schedule it once the study sets a period of at least one year. |
| Media (faces, voices) consent | Real photos must carry model releases | Procedurally drawn faces until licensed photos exist (CLIENT?-3). |
| Penetration test | Not yet done | Commission one before handling real participant data. |

## 9. Operating rules for the team

- Synthetic data only in development, demos and screenshots. Never copy production data to a laptop.
- Secrets (token secret, database passwords, signing keystore) live in the hosting provider's secret store or a password manager, never in the repository, chat or email.
- Production database access is for named on-call engineers, through the provider's audited console.
- Report suspected incidents at once and follow docs/security/BREACH-RESPONSE.md (CERT-In within 6 hours; Data Protection Board and affected people without delay; the Board's detailed report within 72 hours).
