# THL-PITCH-001 · Presenting Thelivu to the client

About 25 minutes: 3 to open, 8 for the phone app, 8 for the clinic portal, 3 for what is left and what it costs, 3 for questions.

## Before the meeting (checklist)

- Your phone: `thelivu-demo-0.3.3.apk` installed (new logo on the home screen; uninstall nothing, it updates in place), battery full, volume up, Do Not Disturb on. Open the app once so it is not starting cold.
- A second phone or the client's phone ready for them to try (A1 in HANDOVER).
- Laptop: the clinic portal demo open in a browser tab (see "Opening the portal demo" at the end), zoom at 110 %, other tabs closed.
- Printed: the status report and the cost summary (COSTS.md §1).
- Know three numbers: **21** training tasks in **3** languages; **45** server functions, each tested for who may use it; **2,000 patients and 7.2 million answers** load-tested.

---

## Part 1 · Opening (say this)

> "You asked for an app patients use at home to train attention, memory and thinking, in Tamil, Hindi and English, and a website where each clinic follows its own patients while you, as the owner, see every clinic. That is built. Today I'll show you the phone app as a patient sees it, then the website as you and a clinic see it, and then exactly what is left before clinics can use it with real patients, and what that costs."

---

## Part 2 · The phone app (do and say)

1. **Open Thelivu, choose தமிழ்.**
   *Say:* "Everything works in Tamil, Hindi or English. It works without internet; progress is sent to the clinic when the phone is online."
2. **Sign in with `THL-DEMO-01` and PIN `2468`.**
   *Say:* "The clinic gives each patient an ID and a PIN, printed on a card. No phone number, no email, no location is collected."
3. **The privacy notice appears.** Scroll a little; tap *Read it aloud* if the phone has a Tamil voice.
   *Say:* "Before anything else, the patient reads, or hears, how their information is used. Research, app improvement and model training are separate choices, all off until the patient says yes, and they can change them any time in Settings. This is what India's new data protection rules ask for, and you control the wording from your website."
4. **Set Research to Yes → Continue.** The comfort check starts.
   *Say:* "Two minutes: text size, sound, tapping speed, reading, familiar places. Every task then adjusts to the person, so a slow hand or weak eyes don't look like a memory problem."
   Do two or three steps, then go on.
5. **Home screen.**
   *Say:* "Today's plan, minutes done, the week at a glance. And this button on every screen: 'I'm not feeling well'. It tells the clinic at once and shows the national helpline."
6. **Activities → pick 2.A Sort the Deliveries → play one round.**
   *Say:* "Each task is an everyday situation: sorting parcels, a bus stop, a shopping list, a conversation. The instructions are shown, not just written. It gets harder after two steady rounds at 80 %, and easier after a hard round. It notices tiredness and holds the level."
7. **Finish the round → the result card.**
   *Say:* "Three things are tracked separately, as your brief asks: how they do in the game, whether they used the strategy, and whether they practised it in daily life."
8. **Activities → 7.A Read the Emotion in Context → one item.**
   *Say:* "Social thinking tasks too. The drawn faces will be replaced with licensed real photographs."
9. **Hand the phone to the client** to play one round themselves. Let them lead for a minute.

---

## Part 3 · The clinic portal (do and say)

1. **Click "Demo as platform admin (all clinics)".**
   *Say:* "This is your view as the owner. Every patient of every clinic, with a clinic column and filter. Who trained today, who hasn't been seen for three days, open safety alerts."
2. **Filter to one clinic, then back to all.**
3. **Click a patient.** Show the charts, the three outcomes, then scroll to **Activity**.
   *Say:* "Everything that happened for this patient: every session, every level change, strategy answers, 'not feeling well' presses, consent changes, and which staff member did what. Every view and change is in the audit trail, which nobody can edit."
4. **Open Consent** on the same page.
   *Say:* "The clinic records the signed form. If the patient can't consent, a legal representative signs and a witness is named, as the research guidelines require. The patient's own choices from the app appear here too."
5. **Click "Notices & agreements".** Open the *Clinic subscription agreement*.
   *Say:* "You draft the agreement each clinic accepts, the data processing agreement, staff terms, the patient notice in three languages and the study consent form. The highlighted blanks are yours to fill: your company name, fees, grievance contact. It won't publish until every blank is filled."
6. **Open "Staff terms of use" → Publish → confirm.** Then **Sign out → "Explore with synthetic demo data"**.
   *Say:* "Now I'm a clinic. Because you published new terms, the clinic must read and tick before it can do anything. Every acceptance is recorded with the version and time; you see them all under Acceptances."
7. **Tick → Accept.** You're in the clinic's view.
   *Say:* "A clinic sees only its own patients. This is enforced inside the database itself, not only in the website, and I tested it by attacking it: another clinic's patient is simply 'not found'."
8. **Safety alerts** page → "Record follow-up".
   *Say:* "When a patient taps 'not feeling well', it appears here and is emailed to the staff who keep alert emails on. The email names the patient only by their Thelivu ID; the details stay behind the login. If a patient stops training for three days, an alert is raised by itself."
9. **Sign out → "Demo as platform admin" → Overview.**
   *Say:* "This is your business at a glance: clinics, patients enrolled, how many actually trained this week, alerts nobody has followed up, contract value and unpaid invoices. 'Needs attention' tells you which clinic to call today."
10. **Billing.** Fill in "Your business details" (any name and address; GSTIN `33ABCDE1234F1Z5` is a made-up example), click **Issue invoice** for the first clinic, then **View / print**.
   *Say:* "Each clinic has its own fee and patient limit. Invoices are numbered per financial year with the right GST split, can be printed or saved as PDF, and can never be edited afterwards, only voided, so your accounts stay clean. If a clinic doesn't pay, its patients keep training; it just can't enrol beyond its plan."
11. **Sign out → "Forgot your password?"** (just show the screen).
   *Say:* "Staff reset their own password by email; the link works once, for 30 minutes."

---

## Part 4 · What is left (say this, show COSTS.md §1)

> "The software is complete for a pilot, including billing, the owner's overview and email, and tested as thoroughly as I can without real servers and patients. I also wrote a list of 200 things that remain before thousands of patients use it daily, most of which are not code. What is left is not code, it is four kinds of things only you or the clinical team can do:
> 1. **Money and accounts:** a cloud server in India, a domain, a Google Play account. About ₹5,000 to ₹10,000 a month for a pilot.
> 2. **Legal:** a lawyer reviews the agreements and notice I drafted; you fill in your details and publish them. And one important question for a regulatory consultant: whether selling Thelivu to clinics makes it a medical device under the 2026 CDSCO guidance. For the research study it doesn't stop us.
> 3. **Approvals:** the ethics committee, a security test by an outside firm.
> 4. **Content:** a Tamil and Hindi speaker checks the wording; recorded voices; licensed face photos.
> To start a pilot in one clinic, budget about ₹3.5 to 8 lakh once and ₹5,000 to 10,000 a month."

Then hand over the decisions list (HANDOVER D) and ask for a date for the decisions meeting.

---

## Part 5 · Questions you may get

**"Is this a treatment?"** "Not yet as a claim. It is a training tool used in a clinical study. What we may claim when selling depends on the regulatory opinion."

**"Is the data safe?"** "Each clinic is walled off inside the database; every access is logged; admins use two-factor sign-in; data stays in India; patients can ask for their data and for it to be erased. An outside firm will test it before real patients."

**"Can it handle many clinics?"** "I loaded it with 2,000 patients and 7.2 million answers: the owner's list loads in half a second, a clinic's in a twentieth of a second, and one server takes about 6,600 answers a second. Adding servers is planned for beyond that."

**"What if a patient is in distress?"** "The button is on every screen; the clinic sees it at once; the helpline number is shown. Before the pilot we add SMS or email to the clinic so nobody has to be watching the website."

**"Can I change the agreements later?"** "Yes, any time, from your website. Everyone is asked to accept the new version automatically."

**"iPhone?"** "Android first, because most patients use Android. iPhone is possible later."

**"What does it cost to run?"** "A pilot about ₹5–10 thousand a month for servers. People, support and an engineer on call, are the larger cost at launch."

## Things not to say

- Don't call it a cure, therapy or diagnosis.
- Don't promise dates for things that depend on the ethics committee or the regulator.
- Don't show real patient data; everything in the demo is made up.

---

## Opening the portal demo

- **Shared preview:** the private "Thelivu · Clinic portal (demo)" link, shared from where it is published.
- **From the zip, on a laptop:** open a terminal in `03-Clinic-Portal-Demo`, run `python -m http.server 8000`, open `http://localhost:8000`.
- **Private web link:** drag the folder into Netlify after setting Netlify's visitor access to Private (HANDOVER C).
