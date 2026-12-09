# THL-SPEC-D4 · Domain 4, Verbal learning and memory: task specifications

| | |
| --- | --- |
| Source | Client document, 1 Dec 2026, §4 (`docs/client/`) |
| Rules applied | THL-DES-001 C1–C13; ADR-0008; ADR-0009 |
| Status | Built, SDK 1.1, module version 1.0.0 |
| Claims | Training prototypes. Not validated assessments, not MCCB tests (in particular not the HVLT-R), no efficacy claim. |

The client's design principle for this domain is to train acquisition and later retrieval of verbal information, with repeated learning opportunities and delays.

All three tasks use:

- **Two learning opportunities.**
- **A delay filled with an unrelated, non-verbal activity.** The bubble tap (`sdk/ui/filler_task.gd`) is non-verbal so that it does not rehearse or interfere with the words.
- **Recognition or cued recall instead of free typing.** On a phone, typed recall would measure spelling and keyboard skill more than memory.

Verbal material is spoken by the phone's voice and shown as words. Pictures appear only when the readiness check turned on reading support.

Recorded native voices would be better than text-to-speech (CLIENT?-2).

The strategy prompt for 4.A is the client's own. The client gives none for 4.B or 4.C, so Thelivu proposes them (CLIENT?-5).

---

## 4.A Remember the Shopping List · `d4_shopping_list`

| Field | Specification |
| --- | --- |
| Primary target | Learning and delayed recall of verbal material |
| Secondary demands | Listening (words also shown); recognition among distractors |
| Scenario | Someone tells you what to buy before you go to the shop. |
| Trial structure | Each list runs three trials: hear the list and pick the items (learning 1), hear it again and pick again (learning 2), then the filler activity and a delayed pick. A block has two lists (6 trials); practice is one list. Items are spoken one every 1.8 s. |
| Lists | Items come from two of four categories (fruit, vegetables, staples, household), split evenly, so grouping is possible. The client's strategy prompt asks about grouping. |
| Response | Recognition grid (`sdk/ui/pick_grid.gd`): the list items plus 4 lures; tap to choose, then Done. |
| Difficulty (one variable per step) | `length` 4 → 6 → 8 items → `delay_s` 20 → 45 → 90 s of filler → `lures` unrelated → related. Unrelated lures are objects never on a shopping list (pen, umbrella…); related lures come from the list's own categories. |
| Trial success | At least 75% of the list found, with at most one wrong pick. |
| Measures | Learning across trials (`learning_1_hits_mean`, `learning_2_hits_mean`, `learning_gain`), delayed recall (`delayed_hits_mean`), `intrusions`, recognition errors on related lures (`related_lure_picks`). |
| Strategy prompt (client) | "Did grouping the items help?" |
| Transfer | Hear four or five things to buy, collect them from memory, then check against a written list for omissions. |

## 4.B Pass On the Message · `d4_pass_message`

| Field | Specification |
| --- | --- |
| Primary target | Memory for meaningful spoken information |
| Secondary demands | Listening comprehension; reading short answer options |
| Scenario | Voicemails from the library, a tailor, the gas agency, a cousin, a walking group, a drawing class, the bank and the electricity office. All are fictional and low-stakes, with no medication instructions (client design boundary). Content source: `tools/content/build_pass_message.py`, eight messages, each with five detail clauses in English, Tamil and Hindi. |
| Trial structure | Play the message (phone voice; sentences shown as captions when needed), filler activity, then one question per detail. A block has two messages. |
| Response | Four choices per question: the right detail, the detail from the similar message, another wrong detail, and "I don't remember". |
| Difficulty (one variable per step) | `details` 2 → 3 → 4 → `delay_s` 10 → 40 → 80 s → `interference` 0 → 1. At the interference level, a similar but different message "for your neighbour" is heard between learning and recall. |
| Scoring | Right detail = an information unit. "I don't remember" = omission. Choosing the similar message's detail = intrusion, but only when that message was actually heard; otherwise it counts as an added detail. Any other wrong detail = added detail. |
| Measures | `information_units`, `omissions`, `added_details`, `intrusions_from_similar_message`. |
| Strategy prompt (proposed) | "Did asking yourself 'what day, what time, where' help you remember?" |
| Transfer | Someone leaves a short pretend voicemail; listen once, wait, write the key details, then replay to check. |

## 4.C Learn Names and Roles · `d4_names_roles`

| Field | Specification |
| --- | --- |
| Primary target | Verbal associative learning |
| Secondary demands | Reading short names and job words (also spoken) |
| Scenario | Meeting new people and remembering who does which job. |
| Trial structure | Study (each pair spoken as "Meena is the gardener" and shown for 3.2 s) → test → study again → test again → filler → delayed test. Each test asks once per name in a new order: 3 × pairs trials per block. |
| Response | The name stays visible (client design boundary). Choose the role from every studied role, plus unused roles up to four options. |
| Difficulty (one variable per step) | `pairs` 3 → 4 → 5 → `delay_s` 20 → 60 s → `roles` distinct → similar. Distinct roles are gardener, driver, tailor and so on; similar roles all come from one workplace (nurse, doctor, pharmacist, lab technician, ward assistant…). |
| Measures | `test_1_accuracy`, `test_2_accuracy`, `learning_trials_needed` (first all-correct test: 1, 2, or 3 = not yet), `delayed_accuracy` (correct associations), `pair_confusions` (chose another studied person's role), `other_errors`. |
| Strategy prompt (proposed) | "Did making a picture or a link for each person help you?" |
| Transfer | Pick three people in a group session or a TV serial, say each name with its role, and later recall roles from names. |
