# Thelivu data processing agreement

Version {{VERSION}} · {{DATE}}

This agreement forms part of the clinic subscription agreement between **{{OWNER_NAME}}** ("Processor") and the accepting clinic ("Clinic", the Data Fiduciary).

## 1. What is processed

| | |
|---|---|
| People | The Clinic's patients enrolled in Thelivu; the Clinic's staff users |
| Patient data | Name used, birth year, sex, language, study arm, Thelivu ID, PIN (hashed), training results, strategy and daily-life answers, comfort settings, sessions, "not feeling well" alerts, consent records |
| Staff data | Name, work email, role, password (hashed), two-factor secret (encrypted), sign-in and access records |
| Purpose | Providing the Service to the Clinic for patient care |
| Duration | The subscription term and the export period after it |

## 2. Processor duties

2.1 Process personal data only on the Clinic's documented instructions, which are this agreement and the Clinic's use of the portal.
2.2 Make sure everyone with access is bound by confidentiality.
2.3 Keep these security measures, at least:
- clinic separation enforced inside the database (row-level security);
- encryption in transit (HTTPS) and of secrets at rest;
- two-factor sign-in for administrators; lockout and rate limits on sign-in;
- an audit record of every access to patient data;
- daily backups kept off the primary server;
- dependency and vulnerability scanning of every change.
2.4 Host personal data in India ({{HOSTING_REGION}}) with the sub-processors listed below, and tell the Clinic {{SUBPROCESSOR_NOTICE_DAYS}} days before adding or replacing one.
2.5 Help the Clinic answer patients' requests: a copy of a patient's data (portal: *Download all data*), correction, and erasure.
2.6 Tell the Clinic about a personal data breach **without undue delay and in any case within 24 hours** of becoming aware of it, with what is known, so that the Clinic can inform the Data Protection Board and the people affected as the Digital Personal Data Protection Rules, 2025 require.
2.7 At the end of the Service, return the data on request and then delete it as set out in the subscription agreement.
2.8 Give the Clinic the information it reasonably needs to show compliance, and allow one audit a year on reasonable notice.

## 3. Sub-processors

| Sub-processor | Service | Location |
|---|---|---|
| {{HOSTING_PROVIDER}} | Servers, database, backups | {{HOSTING_REGION}} |

## 4. De-identified data

Data without names, IDs, birth year or dates (pseudonymised) may be used for research, product improvement and model training only where the patient's recorded consent for that purpose is in force when the data is exported. Withdrawal stops future exports. Pseudonymised data can be personal data if it can be re-linked; the Processor does not attempt to re-identify anyone.

Accepted in the Thelivu portal by the Clinic's administrator.
