# THL-CLIN-001 · Clinical safety procedures: DRAFT for clinical sign-off

| | |
|---|---|
| Status | **Draft written by the engineering side.** It is not in force until the named psychiatrist (§1) edits, signs and dates it. |
| Covers | GAP-REGISTER G-142 to G-146, G-149, G-153 |
| Release | 0.4.1 · 10 December 2026 |

These procedures say what people do. The software supports them (alerts, alert emails, follow-up notes, pausing and withdrawing patients, adverse-event notes in the audit trail), but it does not replace them. Each clinic adapts §3–§7 to its own setting and keeps a signed copy.

## 1. Clinical accountability (G-144)

| Role | Name | Signature and date |
|---|---|---|
| Responsible psychiatrist for Thelivu's clinical content | ______________________ | ______________________ |
| Clinical lead at each clinic (one per clinic) | listed in the clinic's onboarding record | |

The responsible psychiatrist approves: the 21 tasks and their difficulty rules, the strategy prompts and daily-life questions, every patient-facing text in English, Tamil and Hindi, and any release that changes them. The release notes record the approval.

## 2. Who should not use Thelivu (G-153)

**Do not enrol** a person who:
- is in an acute psychotic episode or needs inpatient care right now (enrol after stabilisation, when the treating psychiatrist agrees);
- has a severe visual or hearing impairment that the comfort check cannot accommodate;
- has a severe intellectual disability that prevents understanding the tasks after practice;
- has a neurological condition in which flashing or fast-changing screens are a risk (for example photosensitive epilepsy), unless their neurologist agrees;
- cannot give informed consent and has no nominated representative or guardian who can consent for them (Mental Healthcare Act 2017; under 18: parent or lawful guardian, which the portal enforces).

**Use with care** (the treating clinician decides): recent substance use, active suicidal ideation (see §5), significant depression, older age with possible cognitive decline.

## 3. Starting, pausing and stopping training during relapse (G-145)

1. Any member of the care team who sees signs of relapse (return of positive symptoms, agitation, marked distress during training) informs the treating psychiatrist the same day.
2. The psychiatrist decides whether to **pause** the patient. In the portal: patient page → Account → status **paused**. The app then stops the patient training and nothing is lost.
3. Training resumes only when the psychiatrist decides, and is recorded on the patient page (status **active**) with a short note in the clinic's own record.
4. A patient who stops for good is **withdrawn** (portal). Their data is kept for the agreed period, then erased if they ask (`SUPPORT.md`).

## 4. "I'm not feeling well" and missed-days alerts (G-142, G-146)

| Alert | Who acts | By when | What they do |
|---|---|---|---|
| "I'm not feeling well" | The clinician on duty (alert emails go to everyone who keeps them on) | Same working day; within 2 hours during clinic hours | Call the patient or caregiver; ask how they are, using §5 if there is any sign of risk; record the follow-up in the portal |
| Missed days (3 days without training, by default) | The patient's clinician | Within 2 working days | A short call: phone, habit or health problem? Record the follow-up |

**Out of hours:** Thelivu is not monitored at night or at weekends unless the clinic says otherwise. The app tells patients it is not an emergency service.

## 5. Suicide-risk pathway (G-146)

The app is **not a crisis service**. After the patient presses "I'm not feeling well", the app shows a calming pause, a button to call Tele-MANAS (free, 24 hours), "If you are in danger, call 112", and that the clinic will see the press.

When a clinician speaking to a patient (after an alert or at any time) has any concern about self-harm or suicide:
1. Ask directly and calmly about thoughts of self-harm or suicide; asking does not increase risk.
2. Follow the clinic's own risk assessment and the treating psychiatrist's instructions. If there is immediate danger, call **112** and the patient's emergency contact, and stay on the line if possible.
3. Give the national mental-health helpline **Tele-MANAS: 14416** (24 hours, free).
4. Pause training (§3) until the psychiatrist reviews.
5. Record what was done in the clinic's clinical record and as the alert's follow-up note (keep the note factual and short; the portal's notes are not the medical record).
6. Report it as an adverse event (§6) if it may be linked to using Thelivu.

## 6. Adverse events (G-143)

An **adverse event** is any unfavourable change in a patient's health while they use Thelivu, whether or not it seems caused by it (for example distress during or after training, headaches, worsening symptoms, a self-harm event).

1. Any staff member who learns of one tells the clinical lead within **1 working day**.
2. The clinical lead records it on the adverse-event form (below) within **2 working days** and judges seriousness and relatedness.
3. **Serious** events (death, life-threatening, hospitalisation, lasting disability) are reported to the responsible psychiatrist and, in the study, the principal investigator within **24 hours**, who report to the ethics committee within its deadline (for trials in India, typically within 24 hours of knowledge and a full report within 14 days; follow the committee's rules).
4. If Thelivu is found to be a medical device, the same records feed the regulator's vigilance reporting (Materiovigilance Programme of India).
5. The owner reviews all events monthly (anonymised), looking for patterns that point to a task, a screen or a text.

**Adverse-event form:** clinic · Thelivu ID (never the name) · date of onset · date reported · what happened · serious? (yes/no, which criterion) · related to Thelivu? (unrelated / unlikely / possible / probable / definite) · action (none / paused / withdrawn / referred) · outcome · reporter · clinical lead's signature.

## 7. Data monitoring in the study (G-149)

| What | Who | How often |
|---|---|---|
| Adverse events, withdrawals, alert response times | Principal investigator | Monthly |
| Safety review of all of the above, blinded to arm where possible | An independent person or committee named by the ethics committee | Every 3 months, or at once after any serious event |
| Data completeness (sessions recorded, missing uploads) | Study coordinator (unblinded) | Weekly |

The study coordinator is the only clinic role marked "unblinded" in the portal (Staff page); assessors stay blinded.

## 8. Reading progress consistently (G-142)

To be completed by the responsible psychiatrist. Starting points from the design:
- Accuracy stays near 70–80% by design; **progress is levels rising and answers getting faster**.
- A level flat for **3 weeks or more** despite regular training is a plateau: discuss strategies in the next session.
- A **sudden fall** in levels across several tasks over a week, without a technical cause, may signal fatigue, illness or relapse: contact the patient.
- The "tiring" flag across several sessions: suggest shorter sessions.

---

**Sign-off:** I have reviewed this document and approve it for use at ____________________ (clinic) from ____ / ____ / ______.

Responsible psychiatrist: ______________________  Clinical lead: ______________________
