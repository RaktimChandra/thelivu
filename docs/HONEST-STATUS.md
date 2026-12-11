# THL-STATUS-001 · An honest status of Thelivu

Written 11 December 2026, after release 0.4.3, at the owner's request: *what is really left*, without the gloss. The detailed list is `docs/GAP-REGISTER.md`. This page is the summary a careful outsider would write.

## The one-paragraph truth

Thelivu is a **well-tested prototype, not yet a product anyone may use with real patients.** The software is far along: the app, portal, server, billing, security controls and operations tooling all work and are tested automatically. But **nothing has been tried by a real patient or clinician, on a real low-end phone, on a real server, with real email.** The clinical content has no psychiatrist's sign-off. The Tamil and Hindi text has not been checked by native speakers. The legal documents have not been read by a lawyer. Nobody has decided whether the regulator treats the app as a medical device. Until those are done, the honest label is **"demo with synthetic data"**. The pilot can only start after the P0 items below.

## What the testing does and does not prove

| What we say | What it really means |
|---|---|
| "1,000 of 1,000 checks passed with 10,000 patients" | A program pretending to be 10,000 patients, on **one machine** with the database, API and load generator side by side, with no real network, no real phones and no flaky mobile data. It proves the design scales and the database rules hold. It does not prove how it feels on a ₹7,000 phone on 3G in Madurai. |
| "UAT 15 of 15" | Scripts written by the same team that wrote the software, in headless Chrome only. Not Safari, not Firefox, not a hospital's old Windows PC. **Real acceptance testing by clinicians has not happened** (G-191). |
| "App 61 of 61 tests" | Headless Godot on a Linux server. **Never run on a physical Android phone by us** (G-001). The phone test plan (76 checks) is written and waiting for someone with phones. |
| "Production smoke test passes" | A full production stack in CI with self-signed certificates for `localhost`. **No real server, domain or certificate has ever existed** (G-181). |
| "Emails are sent" | To a log file. **No email has ever left this system to a real inbox** (G-197). Gmail and Outlook spam filters are untested. |
| "Encrypted backups, restore tested" | Tested on a copy of the test database and in CI. The monthly drill on a real server has never run. |
| "Security: 409 black-box checks, RLS everywhere" | Our own tests of our own code. **No independent penetration test** (G-105). The 40+ privileged database functions have not been reviewed by a second person (G-106). |

## Must be done before the first real patient (P0), and who does it

**Clinical team (cannot be done by software):**
1. A named psychiatrist signs off the clinical content and each release (G-144).
2. The 21 tasks' difficulty thresholds, D1–D7, are confirmed (G-029).
3. The safety SOPs are signed: adverse events, acute relapse, suicide-risk pathway, contraindications and the data-monitoring plan (G-143, G-145, G-146, G-153, G-149). Drafts exist in `docs/clinical/`.
4. Native-speaker review of every Tamil and Hindi string, including the strings added in 0.4.3 (G-014, G-198). **Every Tamil and Hindi line in the app was written by us, not by a native-speaking clinician.**
5. Usability sessions with 5–8 real patients, including low literacy, low vision and tremor (G-015, G-192). Clinician acceptance testing (G-191).
6. The printed patient guide translated and checked; the clinician guide reviewed (G-173, G-174).
7. The study registered with CTRI (G-139).

**Owner and counsel:**
1. The legal entity, IP agreement, domain, business email and year-one funding (G-156, G-157, G-166, G-170).
2. A lawyer reviews all seven legal templates (G-160) and the Mental Healthcare Act points (G-104).
3. The **regulatory determination**: is this medical-device software under CDSCO, and which class (G-136)? If yes, a quality system is needed (G-137), and that is months of work.
4. A grievance officer published (G-112). A chartered accountant confirms the SAC code and GST and checks three sample invoices (G-130, G-199).
5. Hosting set up in AWS Mumbai with cost alerts (G-181, G-186).
6. The onboarding playbook tested with the pilot clinic, timed (G-200).

**Engineering (needs devices or accounts we do not have here):**
1. Test on 3–4 real low-end phones: Xiaomi, Vivo, Oppo, Samsung; Android 8–14 (G-001).
2. A production signing key with Play App Signing (G-003). **The APKs so far are signed with a demo key whose password is written in our documents. Never publish them.**
3. An Android App Bundle (AAB) for the Play Store (G-002): needs the Godot Gradle build and the Android SDK with network access.

## Known weaknesses in what is built

These are honest defects or shortcuts, not missing features:
- **No crash reports from phones or browsers** (G-006, G-083). If the app crashes for a patient, nobody finds out unless they tell the clinic. *(Being built now; see below.)*
- **No daily reminder notification** (G-007). Patients must remember to open the app. This probably costs adherence more than anything else, and it needs an Android plugin that has not been built.
- **Phone makers' battery savers** (Xiaomi, Vivo, Oppo) may stop uploads in the background (G-008). Uploads happen when the app is open, so data is late, not lost.
- **The "performance drop" alert does not exist.** The database has the alert type, but no rule raises it, because the clinical team has not defined a drop (G-062).
- **The portal's demo mode re-implements some server rules in the browser** (billing balances, credit-note tax). They can drift apart. They matter only for the demo, never for real data, and tests cover both, but it is duplication.
- **Every roster view writes an audit row** (G-066). At 10,000 patients the audit table grows by a few hundred thousand rows a month, mostly noise.
- **One server is a single point of failure.** No second instance, no read replica, no second region (G-036, G-037, G-040). A VM failure means downtime until it is rebuilt from backup (target: under 4 hours, never practised).
- **Secrets live in a `.env` file on the server** (G-044). The scheduler and backup containers hold the database owner's password.
- **The token-signing key cannot be rotated without signing everyone out** (G-042). *(Being built now.)*
- **The sign-in rate limit is per server instance** (G-045). With two instances an attacker gets twice the attempts. *(Being built now.)*
- **No independent check of colour-blind safety, TalkBack or large fonts in the games** (G-016, G-017). The portal passes automated accessibility checks only.
- **Pre-0.3.4 apps cannot be told to update**: they do not send their version. Only the demo APKs are affected, and none is with patients.
- **The clock correction trusts the phone's own clock header.** A tampered app could shift its own patient's times. It cannot touch anyone else's data.
- **The research export has not had a re-identification review** (small cells, rare combinations; G-116).

## What will cost money

Hosting (₹6,000–12,000 a month for the pilot), a staging VM (₹1,500–2,500 a month), the Play developer account ($25), a CERT-In empanelled penetration test (₹1.5–4 lakh), cyber, indemnity and product-liability insurance, trademark filing, the lawyer's review, the chartered accountant, recorded voice instructions (about 900 clips), an onboarding video, and if the app is a medical device, a quality system. University or investor funding can cover these; each is flagged in the gap register.

## Bottom line

- **Software:** about 85% of a first production release. What is left is mostly what needs real phones, real accounts and real servers.
- **Product readiness for real patients:** well under half, because the clinical, legal and regulatory work has barely started, and that work is what makes it safe and lawful to use.

The fastest path to a pilot runs through the psychiatrist's sign-off, the native-speaker review, real-phone testing and the regulatory determination, not through more code.
