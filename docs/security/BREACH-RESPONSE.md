# THL-SEC-002 · Personal data breach response

| | |
|---|---|
| Status | Draft for adoption by the platform owner, 10 Dec 2026 |
| Applies to | Thelivu API, database, backups, clinic portal, patient app, and anyone with access to them |
| Legal basis | DPDP Act 2023 s.8(6) and DPDP Rules 2025 rule 7 (from 13 May 2027); CERT-In Directions of 28 April 2022 (in force now); MHCA 2017 s.23; the study protocol and ethics approval |

This is the procedure to follow when personal data in Thelivu may have been seen, changed, lost or made unavailable by someone who should not have. It is not legal advice: counsel should confirm it before real participants are enrolled.

## 1. Roles (fill in before go-live)

| Role | Who | Contact |
|---|---|---|
| Incident lead (decides, keeps the timeline) | Platform owner: ____________ | ____________ |
| Technical lead (contains, investigates) | ____________ | ____________ |
| Study PI (clinical risk to participants) | ____________ | ____________ |
| Counsel | ____________ | ____________ |
| Hosting provider support | ____________ | account no. ________ |

## 2. Clocks

| When | What | To whom |
|---|---|---|
| Within **6 hours** of noticing | Report a cyber security incident (unauthorised access, data leak, compromise of systems) | CERT-In (incident@cert-in.org.in, or the form on cert-in.org.in) |
| **Without delay** | Short intimation: what happened, extent, when, where, likely impact | Data Protection Board of India (its online portal) |
| **Without delay** | Plain-language notice to each affected person: what happened, likely consequences, what we are doing, what they can do, who to contact | Each affected patient (through their clinic, in their language) and staff member |
| Within **72 hours** of becoming aware (the Board can extend on written request) | Detailed report: facts, cause, people affected, mitigation, remedial steps, notices given | Data Protection Board |
| Same day | Clinical risk review | Study PI and the clinics concerned; the ethics committee as its rules require |

The DPDP clocks run from when we become aware, not from when the breach is confirmed. When in doubt, start the clock.

## 3. Steps

1. **Record.** Open an incident note (time-stamped): who noticed, what they saw, when. Keep everything; do not delete logs.
2. **Contain** (technical lead), choosing only what fits:
   - leaked staff password or token: disable the account in *Staff*; it is signed out at once;
   - lost or stolen patient phone: *Sign out all devices* on the patient's page;
   - a clinic's credentials abused: suspend the clinic in *Clinics* (signs out its staff and patients, deletes nothing);
   - token-signing secret exposed: rotate `THELIVU_TOKEN_SECRET` and restart the API (every sign-in ends);
   - two-factor key exposed: rotate `THELIVU_DATA_KEY` only with a re-encryption plan (staff would otherwise re-enrol two-factor);
   - database credentials exposed: change the app role password (`THELIVU_APP_DB_PASSWORD`, migrate job) and restart.
3. **Scope.** Use the audit trail (*Audit trail* in the portal, or `audit_log`) to see who read or changed which patients and when; the hosting provider's logs for infrastructure access; backups to compare data. List the affected people and clinics.
4. **Assess** with the PI: what kind of data (identifiers, mental-health training data, consents), how many people, could it be linked to a person, and what harm could follow (stigma is a real harm for people with schizophrenia).
5. **Notify** on the clocks in §2. Each clinic tells its own patients, ideally in person, in Tamil, Hindi or English. Templates are in §5.
6. **Fix** the cause, then check the fix (tests, a re-run of `infra/production/smoke.sh`, and a review of the audit trail after the change).
7. **Review** within two weeks: what happened, why, what changes. Update this document and docs/security/DATA-PROTECTION.md.

## 4. Records to keep

The incident note, the timeline, the people and data affected, notices sent (copies and dates), reports to CERT-In and the Board, and the review. Keep them at least as long as the processing logs (one year under DPDP Rules rule 6) and as long as the study requires.

## 5. Notice to an affected person (adapt, translate, keep it short)

> We are writing about your information in Thelivu, the training app your clinic gave you. On [date], [what happened, in one sentence]. This may have exposed [what data]. It did / did not include your name. What this could mean for you: [plain consequences]. What we have done: [steps]. What you can do: [for example, ask your clinic for a new PIN]. If you have questions, contact [grievance contact]. You can also complain to the Data Protection Board of India.
