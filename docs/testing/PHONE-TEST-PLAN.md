# THL-TEST-001 · Phone test plan (Android, release 0.3.4)

| | |
|---|---|
| Build | `thelivu-demo-0.3.4.apk` (versionCode 7), SHA-256 `bb9c42fd…02bc8117` |
| Phones | At least one low-end Android 9–11 phone (2–3 GB RAM) and one recent phone; both screen sizes if possible |
| Data | Synthetic only. Use `THL-DEMO-01` and any 4-digit PIN such as `2468` |
| Time | About 60–75 minutes for a full pass; the quick pass (sections 1–4 and 8) takes 20 minutes |

Mark each line ☑ (as expected) or write what happened. A photo or screen recording of any problem helps.

## 1. Install

| # | Step | Expected | Result |
|---|---|---|---|
| 1.1 | Copy the APK to the phone and open it. Allow "install unknown apps" for the file manager if asked. | Android installs **Thelivu**. A Play Protect warning about an unknown developer may appear (demo key); choose *Install anyway*. | ☐ |
| 1.2 | If 0.2.0, 0.3.0 or 0.3.1 is installed, install over it. | Installs as an update (same key); the privacy notice is shown once after the next sign-in or start. | ☐ |
| 1.3 | Open the app. | Splash, then the language screen within about 5 s on a low-end phone. | ☐ |

## 2. First run

| # | Step | Expected | Result |
|---|---|---|---|
| 2.1 | Choose தமிழ். | All text switches to Tamil; Tamil letters render cleanly (no boxes). | ☐ |
| 2.2 | Sign in with `THL-DEMO-01` and `2468`. | **Your information** opens: the privacy notice in Tamil, marked as a demo version. | ☐ |
| 2.2a | Read the notice; tap *Read it aloud* if shown. | The notice scrolls smoothly; text is readable at the chosen size; the phone reads it in Tamil (only if a Tamil voice is installed). | ☐ |
| 2.2b | Under *Your choices*: the care line, then Research, Improving the app, Training computer models. | All three are **No** at first; each tap switches Yes/No and the colour changes. | ☐ |
| 2.2c | Set Research to Yes and tap *I have read this. Continue*. | The comfort check starts (2.4); after it, home greets "Meena" with a two-week demo history. | ☐ |
| 2.3 | Try `AB` and PIN `12`. | Gentle message that the ID or PIN is not right; no crash. | ☐ |
| 2.4 | Readiness check (first sign-in, or Settings → *Check my comfort settings again*): text size, voice test, tap-speed test, reading comfort, familiar places. | Each step is one question with large buttons; the tap test measures and moves on; finishing returns home. | ☐ |
| 2.4b | On a phone without a Tamil voice, reach the hearing step of the readiness check in Tamil. | A note says the phone has no Tamil voice, words will be shown, and how to add one. | ☐ |
| 2.5 | Repeat 2.1–2.2 in हिन्दी and English (Settings → Language). | Every screen switches language without restarting. | ☐ |

## 3. Daily training flow

| # | Step | Expected | Result |
|---|---|---|---|
| 3.1 | Home → *Start today's training*. | The first task opens with a one-line goal and a self-playing demonstration with voice. | ☐ |
| 3.2 | Watch the demo, then play. | A short practice that does not count, then the block. Feedback is gentle; no red colour; no score shaming. | ☐ |
| 3.3 | Finish the block. | *Well done* review: accuracy, typical time, next level, points, and one sentence on what happens next (steps up, stays or eases, and why). | ☐ |
| 3.4 | On the review, the strategy card (shown when due): a short tip and "Did this help?". Answer it. | Choice is recorded; a thank-you line appears. | ☐ |
| 3.5 | Tap *Try this skill in daily life*. | Everyday practice screen with a real-life activity for this task and simple choices to log it. | ☐ |
| 3.6 | Play badly on purpose for one block. | Next block is the same or easier, never harder. | ☐ |
| 3.7 | Play well for two blocks in a row. | Level steps up only after the second good block. | ☐ |
| 3.8 | Keep going, and slow down near the end of a block. | When the app detects tiring, the review offers *Take a short break*; it opens a rest screen with a breathing guide and *I'm ready*. Between games in a session a short rest also appears. | ☐ |
| 3.9 | On a review, *End for today*. | Session summary with minutes and games; home shows today's progress updated. | ☐ |

## 4. Safety and comfort

| # | Step | Expected | Result |
|---|---|---|---|
| 4.1 | Tap *I'm not feeling well* on home, and during a game (pause first). | Calm screen with a breathing guide and the Tele-MANAS number 14416; *Call* opens the phone dialler with 14416 (do not place the call). | ☐ |
| 4.2 | Pause during a game, wait 30 s, resume. | Timer does not count the pause; the task continues where it stopped. | ☐ |
| 4.3 | Press Android Back inside a game. | The game pauses; the app does not close. | ☐ |
| 4.3b | On the home screen press Back once, then again within 2 seconds. | First press shows "Press Back again to close Thelivu"; the second closes the app. | ☐ |
| 4.4 | Settings → Text size A++. | Text grows everywhere; nothing overlaps or is cut off on the small phone. | ☐ |
| 4.5 | Settings → Voice off. | Instructions are shown without speech; demos still play. | ☐ |
| 4.6 | Settings → Sound off. | No sounds. | ☐ |

## 5. All 21 tasks

Open each from *Activities*, play one block at level 1, and check: the demo makes the goal clear without reading, touch targets are easy to hit, the task works in Tamil, and the review appears at the end.

| Task | Name | Web deep link | Goal (what the demo should show) | Result |
|---|---|---|---|---|
| 1.A |  | `#play=d1_catch_your_bus&level=1` | Tap My bus only when your bus comes. Let the others go. | ☐ |
| 1.B |  | `#play=d1_find_on_shelf&level=1` | Find the item from your list on the shelf and tap it. | ☐ |
| 1.C |  | `#play=d1_watch_the_door&level=1` | Tap My token when the display shows your token. Tap My name when you hear your name. | ☐ |
| 2.A |  | `#play=d2_sort_deliveries&level=1` | Put each parcel in the bin with the same sticker. | ☐ |
| 2.B |  | `#play=d2_check_price_tags&level=1` | Is the code on the shelf tag the same as on your slip? | ☐ |
| 2.C |  | `#play=d2_find_the_sign&level=1` | Find this sign on the board and tap it. | ☐ |
| 3.A |  | `#play=d3_update_basket&level=1` | Remember your list, apply each change, then pick what is in the basket now. | ☐ |
| 3.B |  | `#play=d3_rearrange_errands&level=1` | Listen to your errands, then put them in the new order. | ☐ |
| 3.C |  | `#play=d3_track_van&level=1` | See where the van starts, follow the moves in your mind, then tap where it is. | ☐ |
| 4.A |  | `#play=d4_shopping_list&level=1` | Listen to the shopping list, then pick the items you heard. You will hear it twice. | ☐ |
| 4.B |  | `#play=d4_pass_message&level=1` | Listen to a phone message, then answer questions about it. | ☐ |
| 4.C |  | `#play=d4_names_roles&level=1` | Learn who does which job. Then, when you see a name, pick that person's job. | ☐ |
| 5.A |  | `#play=d5_where_put_it&level=1` | Look where each thing is kept. Then put everything back in its place. | ☐ |
| 5.B |  | `#play=d5_remember_route&level=1` | Watch the route through the building. Then walk it yourself, one junction at a time. | ☐ |
| 5.C |  | `#play=d5_pack_from_memory&level=1` | Look at what is packed in the bag. Then pick the same things from a larger set. | ☐ |
| 6.A |  | `#play=d6_plan_errands&level=1` | Put the errands in an order that works with the opening times. | ☐ |
| 6.B | Shopping | `#play=d6_shop_budget&level=1` | Buy everything on your list without going over your money. | ☐ |
| 6.C | An everyday problem | `#play=d6_household_problem&level=1` | Read the problem and choose a way forward. More than one answer can be right. | ☐ |
| 7.A | An everyday moment | `#play=d7_emotion_context&level=1` | Look at what is happening, what they say, how they say it and their face. Which feeling fits best? | ☐ |
| 7.B | An everyday conversation | `#play=d7_what_they_mean&level=1` | Read what someone says and work out what they mean. Then show which words told you. | ☐ |
| 7.C | A moment with someone | `#play=d7_another_explanation&level=1` | Something small happens with another person. Think of what could explain it, using what you saw. | ☐ |

Also try one task at a high level (e.g. 2.A at level 8): it should be harder in one way only (more items, or less time, or more similar items), never smaller buttons or text.

## 6. Offline and interruptions

| # | Step | Expected | Result |
|---|---|---|---|
| 6.1 | Turn on airplane mode and do a full session. | Everything works; nothing asks for internet. | ☐ |
| 6.2 | During a game, take a phone call or switch apps for a minute, then return. | The game is paused with the pause screen showing; it resumes cleanly and the time away is not counted. | ☐ |
| 6.3 | Swipe the app away mid-session and reopen. | Still signed in; progress up to the last finished block is kept. | ☐ |
| 6.4 | Restart the phone and reopen. | Still signed in; history and levels kept. | ☐ |
| 6.5 | Rotate the phone. | Stays in portrait. | ☐ |

## 7. Progress and settings

| # | Step | Expected | Result |
|---|---|---|---|
| 7.1 | Progress tab. | Minutes per day over the last 14 days and the domains practised this week, in the chosen language. | ☐ |
| 7.2 | Settings → Clinic connection. | Shows "Not connected. Everything is kept on this phone." in the demo build. | ☐ |
| 7.3 | Settings → Sign out, then sign in again with the same ID. | Same history and levels; the notice is not shown again. | ☐ |
| 7.4 | Settings → *Your data*. | The notice opens with Research on Yes (from 2.2c) and a Back button. Set it to No, tap *Save my choices*: "Saved" appears. Back returns to Settings. | ☐ |

## 8. Performance (low-end phone)

| # | Check | Expected | Result |
|---|---|---|---|
| 8.1 | Animations in 1.A (bus), 3.C (van), 5.B (route). | Smooth; no stutter that could change response times. | ☐ |
| 8.2 | Battery after a 30-minute session. | Under about 8% on a typical phone. | ☐ |
| 8.3 | Phone temperature after 30 minutes. | Warm at most, not hot. | ☐ |
| 8.4 | Voice delay (text-to-speech). | Speech starts within about 1 s. A longer delay on some phones is a known limitation until recorded voices are added. | ☐ |

## 9. With a clinic server (when hosting is live)

Use a build or phone with the clinic address set (DEPLOYMENT.md §5) and a patient enrolled in the portal.

| # | Step | Expected | Result |
|---|---|---|---|
| 9.1 | Sign in with the hand-over card ID and PIN; then a wrong PIN. | Right PIN signs in; wrong PIN gives the same gentle message as an unknown ID. | ☐ |
| 9.2 | Play one block; open the patient in the portal within 2 minutes. | Trials, the block decision and today's sign-in appear. | ☐ |
| 9.3 | Tap *I'm not feeling well*. | Alert appears in the portal's Safety alerts. | ☐ |
| 9.4 | In the portal, set a task's level for this patient; wait 2 minutes or end the session. | The app uses the new level. | ☐ |
| 9.5 | In the portal, *Sign out all devices*. | At its next sync the app asks the patient to sign in again; nothing played is lost. | ☐ |
| 9.6 | Owner publishes the patient notice in the patient's language; the patient opens the app (or waits 2 minutes on home). | The notice with the clinic's name appears before training; after *Continue*, the portal's Activity shows "Read the privacy notice" and the choices; a Yes appears on the Consent panel as "patient's choice in the app". | ☐ |
| 9.7 | Owner publishes the staff terms; a clinician opens the portal. | "Before you continue" asks the clinician to read and accept; until the clinic admin accepts the clinic agreement and DPA, the clinician is told to wait for them. | ☐ |

## Reporting

For each ☐ that did not go as expected, note: phone model and Android version, language, task and level, what you did, what happened, and a screenshot. Send them to the engineering team; they go into the issue list with a severity (blocks training / confusing / cosmetic).


## Added for 0.3.3

| # | Check | Pass when |
|---|---|---|
| 70 | Open each game's instructions screen and watch the demo for two taps | The finger ends exactly on the button that then lights up; between taps it fades out |
| 71 | Home screen and app drawer | The new Thelivu icon (gold-rimmed lens on teal) shows sharply; with Android 13 themed icons on, a clean single-colour version shows |
| 72 | Cold start | The splash shows the new logo, then the app opens |

## Added for 0.3.4

| # | Check | Pass when |
|---|---|---|
| 73 | Settings → set the phone's date one day ahead, play one game while online, then set the date back | The clinic portal shows the training on the real day |
| 74 | Settings → Credits and licences | The page opens, scrolls, and Back returns to Settings |
| 75 | (staging) Set `MIN_APP_VERSION` above the phone's version, open the app | Home shows "Please update Thelivu"; training still works; after lowering it again the note disappears at the next upload |
| 76 | Airplane mode for a week of daily sessions, then online | Everything reaches the portal; nothing is lost |
