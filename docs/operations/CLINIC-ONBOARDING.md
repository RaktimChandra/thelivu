# THL-OPS-002 · Clinic onboarding playbook

| | |
|---|---|
| For | The owner's team (whoever signs up and sets up a new clinic) |
| Time | About 2 hours of the owner's time per clinic, spread over two weeks |
| Status | Release 0.4.0 · 10 December 2026 |

A new clinic goes from "signed" to "patients training every day" in five stages. Do them in order; each ends with a check. Copy the checklist at the end into the clinic's file.

---

## Stage 1 · Before setup (week 0)

| # | What | Who | Why | How |
|---|---|---|---|---|
| 1.1 | Clinic agreement and data processing agreement agreed | Owner, clinic head | They set the fee, the patient limit, support hours and who is responsible for patient data | Use the published templates (Notices & agreements). The clinic accepts them in the portal in Stage 3; a signed paper copy is optional |
| 1.2 | Name a **clinic admin** and a **clinical lead** | Clinic | The admin manages staff and accounts; the clinical lead owns safety follow-up | One name each, with work email and mobile |
| 1.3 | Agree the **safety procedure** for alerts | Clinical lead | Thelivu raises "not feeling well" and "missed days" alerts; the clinic decides who calls the patient, how fast, and what counts as urgent | One paragraph, kept by the clinic. Thelivu never contacts patients itself |
| 1.4 | Ethics approval, if the clinic uses Thelivu in research | Clinic | Research use needs its own ethics committee approval | The clinic's IEC; not needed for routine care once regulatory status allows it |
| 1.5 | Patients' phones | Clinic | Thelivu runs on Android 8 or newer, about 150 MB free | Ask the first patients; keep one clinic phone for patients who have none |

**Check:** agreements agreed, two named people, safety procedure written.

## Stage 2 · Set up the clinic (day 1, 20 minutes, owner)

1. **Clinics → Add a clinic**: name, city, plan.
2. **Billing → Edit** for the clinic: legal name and address for invoices, state, GSTIN if it has one, billing email, fee, cycle, patient limit. Do not issue an invoice yet unless the contract says so.
3. **Staff → Add**: the clinic admin, with a temporary password. Send the password by a different route from the email address (for example, tell it on the phone).
4. Tell the admin to sign in at the portal address, change the password under **My account**, and set up two-factor sign-in (an authenticator app on their phone). Two-factor is required for admins.

**Check:** the clinic appears on **Overview** with "No patients enrolled yet". That line clears in Stage 4.

## Stage 3 · Clinic admin's first sign-in (day 1–2, 30 minutes, clinic admin)

1. Sign in, read and accept the clinic agreement, the data processing agreement and the staff terms. The portal does not open until they are accepted.
2. **Staff → Add** each clinician (psychiatrist, psychologist, occupational therapist, nurse). Each one accepts the staff terms at first sign-in.
3. Each person sets **Alert emails** on or off under **My account**. At least two people should keep them on, so an alert is not missed when one is away.

**Check:** on **Notices & agreements → Acceptances**, the owner sees the clinic's acceptances.

## Stage 4 · Training session (day 3–5, 60 minutes, owner with the clinic team)

Hold it in person or on a video call, with one staff phone that has the app installed.

| Minutes | Topic | Show |
|---|---|---|
| 0–10 | What Thelivu is for and what it is not | It supports cognitive-remediation programmes; it does not diagnose or replace assessments. `docs/guides/HOW-THELIVU-HELPS.md` |
| 10–25 | Enrol a practice patient | **Patients → Enrol**, the hand-over card (Thelivu ID and PIN), the patient's language |
| 25–35 | The patient's first session | Sign in on the phone, the privacy notice and choices, one game, the "I'm not feeling well" button |
| 35–50 | Reading progress | Patient list (who played), the patient page: daily time, levels by task, errors, three outcomes, adjusting difficulty |
| 50–55 | Alerts | Safety alerts page, recording the follow-up, alert emails |
| 55–60 | Everyday admin | Forgotten PIN, lost phone (sign out devices), pausing and withdrawing a patient, staff password reset by email |

Withdraw the practice patient at the end.

**Check:** every clinician has enrolled or opened a patient once.

## Stage 5 · First patients and week-1 check (days 5–14)

1. The clinic enrols its first 3 to 5 patients during a clinic visit, installs the app on each phone, and watches each patient do the first session. Patients with low vision or a tremor do the comfort check first.
2. Give each patient the printed patient guide in their language (`docs/guides/PATIENT-GUIDE.md`).
3. **Day 7, owner:** look at the clinic on **Overview**. Healthy: most active patients played this week; no alert waits more than a day. If not, call the clinical lead the same day. A low-engagement clinic in week 1 usually has a phone or habit problem that is easy to fix now and hard later.
4. **Day 14, owner:** 15-minute call with the clinic admin: what is confusing, what is missing. Log requests in the support list.

**Check:** the clinic's "played this week" is above 60% and no alert is older than 24 hours.

---

## Checklist (copy per clinic)

```
Clinic: ____________________   Start date: __________
[ ] 1.1 Agreements agreed            [ ] 1.2 Admin and clinical lead named
[ ] 1.3 Safety procedure written     [ ] 1.4 Ethics approval (if research)
[ ] 2   Clinic, billing, admin set   [ ] 3   Agreements accepted, staff added
[ ] 3.3 Two people get alert emails  [ ] 4   Training held (date ______)
[ ] 5.1 First patients enrolled      [ ] 5.3 Day-7 check  [ ] 5.4 Day-14 call
```

## When a clinic leaves

1. Agree the end date and what happens to the data (the data processing agreement sets this).
2. Export each patient's data if the clinic asks (**patient → Download all data**).
3. Withdraw patients, then suspend the clinic (**Clinics → Suspend**). Suspension signs everyone out and keeps the data.
4. Erase identifiers when the agreed retention period ends (`DEPLOYMENT.md` §6b).
5. Void any invoice issued for a period after the end date.
