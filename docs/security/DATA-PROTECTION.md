# THL-SEC-001 · Security and data protection

| | |
|---|---|
| Status | Current as of 10 Dec 2026 (API 2.4.0, migrations 0001–0005, app 0.3.1) |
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
| Consent records | API (`consents`) | Linked to patient | Append-only; newest row per purpose is in force. |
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
| Platform admin | All clinics; research export | Onboard / suspend clinics, add staff anywhere. Cannot enrol patients into a clinic directly. |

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

**Access requests:** *Download all data* on a patient's page exports everything held about that patient (profile, consents, sessions, every trial and event, overrides, alerts) as one JSON file, without the PIN hash or sign-in counters. The export itself is audited.

## 6. Research use and model training

The client and study team intend to use data for upgrades and model training "under legal procedures". The system supports this only in the following, deliberately narrow way:

1. **Consent per purpose:** `care`, `research`, `product_improvement`, `model_training`, recorded in the portal from the signed form (form version stored). Withdrawal is one click and takes effect immediately.
2. **Export** (`GET /v1/research/trials`, platform admin only, audited) includes a patient only if their **latest** consent for that purpose is *granted*.
3. **De-identification:** a stable random pseudonym (`P-…`) replaces the patient; no name, birth year, Thelivu ID, PIN or clinic; calendar dates become day offsets from the first trial; free-text "own idea" answers are dropped.
4. No export runs automatically, and nothing leaves the database except through that endpoint.

Pseudonymised data can still be personal data if it can be re-linked. Small cohorts, rare combinations and long timelines raise that risk. Before any dataset leaves SRM for model training, the study team should review it for small cells and agree retention and onward-use terms in a data-sharing agreement.

## 7. India's DPDP Act and Rules

The Digital Personal Data Protection Rules, 2025 were notified on 14 November 2025 with phased commencement; most data-fiduciary obligations (notice, consent, security safeguards, breach intimation, retention) apply from 13 May 2027. What the system already provides towards them: purpose-specific consent with withdrawal, access control and audit, encryption in transit, minimisation (birth year only, no free text in exports), and the means to stop processing for a person (withdraw status and consent). What the operator still has to decide or provide: the notice text in Tamil, Hindi and English, the grievance contact, breach-response procedure, retention periods, and data-processing agreements with the hosting provider. Health data of research participants is also governed by the ICMR National Ethical Guidelines and the ethics committee's approval.

## 8. Known gaps and planned work

| Gap | Risk | Plan |
|---|---|---|
| On-phone encryption key lives in the app's private storage, next to the data | A rooted phone could read the local profile | Move the key to Android Keystore (needs a small Godot Android plugin). Queued trial rows hold no name or ID. |
| Rate limit is per API instance | With N instances the effective limit is N× | Also rate-limit at the load balancer / WAF. |
| Retention not automated | Data kept indefinitely | Implement once the study defines retention; a scheduled job can delete or archive per clinic. |
| Media (faces, voices) consent | Real photos must carry model releases | Procedurally drawn faces until licensed photos exist (CLIENT?-3). |
| Penetration test | Not yet done | Commission one before handling real participant data. |

## 9. Operating rules for the team

- Synthetic data only in development, demos and screenshots. Never copy production data to a laptop.
- Secrets (token secret, database passwords, signing keystore) live in the hosting provider's secret store or a password manager, never in the repository, chat or email.
- Production database access is for named on-call engineers, through the provider's audited console.
- Report suspected incidents to the study PI and the platform owner the same day.
