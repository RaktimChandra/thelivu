# THL-STUDY-001 · Running a study with Thelivu: guidelines and templates

For the client's clinical team (the sponsor and principal investigator). 22 December 2026.

**Who does this.** Running the clinical study, validating the content and getting the approvals are the client's work. The development team provides this guide, the templates and the software features listed here, and fixes software problems found during the study. Nothing here is medical or legal advice: the investigator, the ethics committee and counsel decide.

**What Thelivu is in a study.** A training intervention with built-in usage and performance logging. Its in-app numbers (accuracy, response time, level reached) are *training metrics, not validated assessments*. Measure outcomes with an established battery, for example a MATRICS-type battery, given by trained raters.

---

## 1. Before the study

| Step | What | Template or tool in the repository |
|---|---|---|
| 1.1 | Write the protocol: aims, design (for example randomised, intervention vs. control), outcomes and their measures, sample size from a statistician, dose (the app's default is 45 minutes a session; a session counts as complete at 30 minutes or 3 games), duration, inclusion and exclusion criteria | Exclusions and safety: `docs/clinical/CLINICAL-SAFETY-SOPS-DRAFT.md` §2 |
| 1.2 | A psychiatrist reviews and signs off the clinical content: the 21 tasks, their difficulty levels, the strategy questions, the daily-life activities | Task designs: `docs/design/THL-SPEC-D1…D7`; materials: `docs/guides/CONTENT-AND-MATERIALS.md` |
| 1.3 | Native speakers review every Tamil and Hindi line the patient sees | `python3 tools/i18n/review_sheet.py review.xlsx`: a workbook with English, Tamil and Hindi side by side and a column to mark OK or write a better wording. The development team copies accepted wording back into the app |
| 1.4 | Agree the safety procedures: who answers a "not feeling well" alert and how fast, the relapse pause, the suicide-risk pathway, adverse-event reporting, data monitoring | `docs/clinical/CLINICAL-SAFETY-SOPS-DRAFT.md` (draft to adapt and sign) |
| 1.5 | Consent and notices: the study consent form, and the patient privacy notice in three languages | `services/api/internal/legal/templates/study_consent.en.md`, `patient_notice.{en,ta,hi}.md` (counsel reviews; publish in the portal under *Notices & agreements*) |
| 1.6 | Data protection: the impact assessment and data flows for the ethics committee | `docs/security/DPIA.md`, `docs/security/DATA-PROTECTION.md`, `docs/security/BREACH-RESPONSE.md` |
| 1.7 | Ethics committee submission: protocol, consent form, patient information, the DPIA, safety SOPs, a description of the app with screenshots | Screenshots: `docs/testing/screens.py` (web build) or the phone; description: `docs/guides/HOW-THELIVU-HELPS.md` |
| 1.8 | Register the trial with CTRI (ctri.nic.in) before enrolling | — |
| 1.9 | A pre-registered analysis plan (what is compared, how missing data are handled) | Exports in §3 |
| 1.10 | Patient and clinician materials, translated and checked | `docs/guides/PATIENT-GUIDE.md`, `docs/guides/CLINICIAN-GUIDE.md` |

## 2. Setting the study up in Thelivu

Once the server is running (the development team's work: `docs/operations/DEPLOYMENT.md`):

1. **The clinic and its people.** The owner adds the clinic under *Clinics*, then its clinic admin under *Staff*. The clinic admin adds the rest:
   - *clinicians* see the patients they care for, or every patient if need-to-know access is off;
   - a *clinic viewer* sees everything and changes nothing (for a study monitor);
   - *clinic billing* sees invoices only.
2. **Blinding.** At enrolment each patient gets a study arm (*intervention*, *control* or *none*). Only staff marked **unblinded** under *Staff* see or set arms. Keep the outcome raters blinded.
3. **Consent.** Record each patient's consent on their page, for each purpose: *research*, *model training*, *product improvement*. Only patients whose latest answer for a purpose is "granted" appear in that purpose's exports. A withdrawal takes effect immediately for new exports. The patient's page lists every earlier export that held their data, and who received it, so the withdrawal can be passed on.
4. **Alerts.** Under the clinic's settings: the missed-days alert (days without training), the performance-drop alert (off until your team defines a drop), and who gets the emails. "Not feeling well" emails go at once. An alert nobody follows up is escalated to the clinic's admins after 24 hours, then to the owner.
5. **Phones.** Install the study build (its server address built in) and enrol each patient in the portal. Give them the ID and PIN on the printed patient guide.

## 3. During the study

| How often | What | Where |
|---|---|---|
| Daily | Follow up safety alerts and record what was done | Portal → *Safety alerts* |
| Weekly | Adherence (days trained, minutes), drop-outs, missed-days alerts | Portal → *Overview*, *Patients*, each patient's page |
| Weekly | Data quality: gaps, phones not uploading, clock problems | Portal → *Data quality* |
| Monthly | The clinic report (PDF) for the study file | Portal → *Overview* → monthly report |
| After 2–4 weeks | Calibration: is each task's difficulty giving about 75–80% success? Change one difficulty value at a time, with the psychiatrist's agreement | Research export, then `python3 tools/analysis/calibration.py export.json` |
| As planned | Research data for analysis, pseudonymised (no names, dates of birth or IDs) | `GET /v1/research/trials` (owner account): whole-patient pages, `next` / `complete`; REDCap format and data dictionary: `docs/guides/REDCAP-EXPORT.md` |
| On request | A patient's own data (DPDP access request) or erasure | Patient's page → download, or erase |

Adverse events, protocol deviations and the outcome assessments are recorded in the study's own files, not in Thelivu.

## 4. After the study

- **Analysis.** The research export: per-trial data with day offsets and study arm; the REDCap weekly rows; and the in-app outcomes on each patient's page (game, strategy use, daily life, readiness).
- **Retention.** When the study's retention period is decided, the owner sets it on the server (`RETENTION_DAYS`). Withdrawn patients' identifiers are then erased automatically after that period.
- **Reporting.** Report the results whether positive or not (G-151). Any marketing claims must stay within what the study and the regulatory determination allow.

## 5. What the software does not do

- It is not an emergency service. The app shows Tele-MANAS 14416, and a "not feeling well" press is only as fast as the clinic's response.
- It does not diagnose, and its numbers are not validated assessments.
- It does not decide medical-device status, ethics approval or consent validity. Those are decisions for the client, the ethics committee and counsel.
