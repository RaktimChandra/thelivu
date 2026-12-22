# What's new in Thelivu

Written for clinic staff. The newest release is first. Your administrator may also receive these by email.

## December 2026 (portal 0.4.8, app 0.3.8, API 2.21.1)

Found by playing a full day as a patient, with finger touches, and checking it as a clinician.

**Patient app 0.3.8**
- **Scrolling with a finger works everywhere.** A page now scrolls even when the finger starts on a button or a card; a tap that wobbles a little still counts as a tap (helpful for shaky hands); tapping a page that is still gliding only stops it, without opening what is underneath.
- **Start is always on screen.** Before each game, Practise and Start stay at the bottom of the screen, so nobody has to scroll to find them on a small phone.
- **Choices show at once.** The answer just tapped now looks picked straight away.
- **Clearer words.** Home says "today's practice: attention" in Tamil and Hindi (it read "today's attention: attention"). After a strong first round, the app says one more round like it opens the next level.
- **Picks up where it left off.** If the phone closes the app between games, the day continues with the right game number and time.
- **Safer settings.** Sign out asks first. The clinic server address cannot be changed on a phone that has one built in. Checking comfort settings again can be left at any step. The patient's own language choice stays after signing in again.
- **Sign-in** accepts IDs typed with long dashes or with the letter O for zero in the date.

**Clinic portal 0.4.8**
- **Complete days match the app.** A day the app called done (30 minutes or 3 games) now shows as complete on the patient page, even if the app was closed and reopened in between.
- **Alerts say where in words:** "During 'Watch the Door, Listen for Your Name'", "Home screen", "Break between games". Alert emails say the same.

## December 2026 (portal 0.4.7, API 2.21.0)

- **Demo of every role.** The portal's demo sign-in has a new list, *Or see it as*, so anyone trying the demo can see exactly what a clinician, a viewer, clinic billing, owner support or owner billing sees.
- **Research exports never stop part-way.** A large export now comes in pages of whole participants, and each page says whether more follow. Before, an export that reached its row limit stopped in the middle of a participant without saying so. *For research teams:* see the REDCap guide.
- **Server set-up in one command** for the team that runs Thelivu (no change for clinics).

## December 2026 (portal 0.4.6, app 0.3.7)

**Patient app 0.3.7**
- **Easier to tap.** Every button is now at least 48 dp each way (Android's own minimum), including Pause, the theme choices, the settings switches and the Back arrow; some were 40 dp. In Solve the Household Problem a tap anywhere on an answer card counts, not only on its words.
- **Every tap shows.** Buttons in Sort the Deliveries and Shop on a Budget now change when pressed, like everywhere else.
- **Easier to read.** Messages that say a plan or a situation has changed are in a darker colour (they were too pale for some eyes).
- **Sign-in.** A build that connects to the clinic's server sends every ID to that server; a "DEMO" ID no longer opens the demo on such a build.

**Clinic portal 0.4.6**
- **Keyboard users** see a clear ring on every field, including dates, wherever they are on the page.
- **On a phone**, the menu fades at its edge to show it scrolls, instead of cutting a word in half.

## December 2026 (portal 0.4.5, app 0.3.6)

**Patient app 0.3.6**
- **Plan the Errands is easier to read.** Each place is now one card with its picture, its name and its opening hours; tap the card to add it to the plan. Before, every place was listed twice. The hours stay on the card after the place is used. Everything fits on a small phone in Tamil and Hindi, and long Tamil words are never broken in the middle.
- **Every game checked on small phones.** Each game is now measured automatically on four different puzzles, in English, Tamil and Hindi, at normal and largest text size. Nothing is wider than the screen, and at normal text size nothing needs scrolling.
- **Settings paths** in the "no voice" message ("Settings › Accessibility › Text-to-speech") use a character the app's own font has.

**Clinic portal 0.4.5**
- **Works on tablets and phones.** The menu becomes a bar across the top, the page you are on stays in view, and "Sign out" is always there. Nothing is wider than the screen; wide tables scroll inside their box.
- **More roles.** The service owner can add *support* and *billing* staff for the owner's side, and a clinic can add a *viewer* (sees everything in the clinic, changes nothing) and a *billing* person (invoices only). Each role sees only what it needs: for example, support staff do not see invoice amounts.
- **Owner trends:** patients, minutes trained and revenue month by month.
- **REDCap export** for research teams who use REDCap, with its data dictionary.
- **Status page** (linked from the sign-in page) that shows whether the service is up.
- **Alert emails follow need-to-know access:** if your clinic uses it, alert emails go only to staff who may see that patient.
- The **overdue-invoice reminder** no longer asks you to reply to an address that is not read; it says to send the payment reference to your Thelivu contact.

## December 2026 (portal 0.4.4, app 0.3.5)

**Patient app 0.3.5**
- **Daily reminder.** Patients can switch on one reminder a day and choose its time in Settings. On phones whose battery saver blocks reminders (common on Xiaomi, Vivo and Oppo), the app explains how to allow them.
- **Clearer screens.** Every game now shows its heading in the same place and style. Settings is grouped into sections, and "Sign out" stands apart so it is not pressed by mistake. Text is never smaller than before, and a few small labels are larger. Buttons in Tamil and Hindi no longer cut off letters.
- **Counts and days.** "1 game played" instead of "1 games". Days on Home and Progress now follow the phone's own date (before, early-morning training could show on the previous day). "This week by area" now means the last 7 days, the same as the day dots, with a key that explains them.
- **Three strategy questions reworded** so they fit the answers "Yes, it helped / A little / Not really" (Catch Your Bus, Watch the Door, Consider Another Explanation). *For the responsible psychiatrist's approval.*
- **Comfort check:** the "Did you hear it?" answers look the same, so neither is suggested; a Back button goes one step back.
- **Errors reach us.** If the app hits a problem, a short report without personal details is sent to the service, so it can be fixed without the patient having to describe it.

**Clinic portal 0.4.4**
- **Performance-drop alert** you can switch on for your clinic and tune: which measure, how big a drop, over which days. It is off until your clinical team sets it.
- **Need-to-know access** (optional): clinicians see only the patients assigned to them.
- **Two-step sign-in for all staff**, if your administrator switches it on.
- **Bulk enrolment** from a spreadsheet, a warning when a new patient looks like an existing one, and moving a patient to another clinic (service owner only).
- **Morning summary email** of routine alerts; "not feeling well" is still sent at once.
- **Monthly clinic report** (PDF) and a **data-quality** page.
- **Your account:** change your own name and email, see your recent sign-ins, sign out of every device.
- **Invoices as PDF**, attached to the invoice email; an export for your accountant.
- **Research exports** record who received whose data, and patients' consent panels show it.
- The **audit trail** shows the computer and browser each action came from.

## December 2026 (portal 0.4.3, app 0.3.4)

**For everyone**
- **Progress report to print.** On a patient's page, "Progress report to print" makes a one- or two-page summary for the case file: days trained, minutes, levels and accuracy per game, hints and breaks, with space for your notes and signature.
- **Alerts that nobody follows up are escalated.** An alert left open for a day is emailed to your clinic's administrators; after two days, to the service owner. The Safety alerts page marks escalated alerts.
- **Help** is now in the menu: this page, the quick guide, and who to contact.

**For clinic administrators**
- **Invite new staff by email.** They choose their own password; nobody has to type or pass one on.
- **Send a password link** to a colleague who cannot sign in.
- **Access review.** The Staff page shows when each person last signed in and flags anyone not seen for 90 days.
- **Owner access.** The Audit trail lists every time the service owner opened one of your patients' records.
- **Your own missed-days alert.** On Safety alerts, choose after how many days without training a patient raises an alert (or switch it off).
- **Audit search.** Search the audit trail by name, action or record, pick dates, and download it as a spreadsheet.
- **Billing:** invoices show your purchase-order number; part payments and TDS are recorded; credit notes are issued for corrections; a revenue report and invoice register can be downloaded; reminders go out 7, 15 and 30 days after an invoice's due date while something is still owed.

**On patients' phones (app 0.3.4)**
- If a phone's clock is wrong, training is still recorded at the right time.
- A phone that stays offline for weeks keeps all its training safely and sends it when it is back online.
- The app tells the patient when it needs an update, and keeps their training until then.
- A "Credits and licences" page in Settings.

## November–December 2026 (portal 0.4.0–0.4.2, app 0.3.3)

- The instruction demos' finger now lands exactly on the button it presses.
- New Thelivu logo and app icon.
- Study blinding: only staff marked by the clinic administrator see study arms.
- Guardian details for patients under 18.
- Overview page, billing, password reset by email, alert emails, missed-days alerts, sign-out after a quiet spell.
