# THL-SPEC-D3 · Domain 3, Working memory: task specifications

| | |
| --- | --- |
| Source | Client document, 1 Dec 2026, §3 (`docs/client/`) |
| Rules applied | THL-DES-001 C1–C13; ADR-0008; ADR-0009 |
| Status | Built, SDK 1.1 (3.A and 3.B new, version 1.0.0; 3.C reworked, version 2.0.0) |
| Claims | Training prototypes. Not validated assessments, not MCCB tests, no efficacy claim. |

The client's design principle for this domain is that every task requires temporary retention **plus** manipulation or updating, rather than delayed recall alone.

The three tasks split the domain three ways:

- **3.A:** updating content.
- **3.B:** reordering a verbal sequence.
- **3.C:** updating a spatial location.

None of the three has a response time limit. Working memory, not processing speed, is the demand. Strategy prompts are proposed by Thelivu (the client gives none for this domain; CLIENT?-5 now covers Domains 2 and 3).

---

## 3.A Update the Basket · `d3_update_basket`

| Field | Specification |
| --- | --- |
| Primary target | Updating information in working memory |
| Secondary demands | Recognising pictured grocery items; names are shown, but the pictures carry the meaning |
| Scenario | A kirana shop or vegetable market list that changes as plans change. |
| Trial structure | Study: the list appears; the patient taps "I've got it" (at least 1.5 s). Updates: each change card shows for 2.6 s (stretched by the motor factor), then a blank "keep it in mind" interval. Answer: pick everything in the basket now, then tap Done. Practice 2, block 8. |
| Changes | Remove (never empties the basket), add (a new item), replace X with Y. An item that left the basket never comes back, so persistence errors are unambiguous. |
| Difficulty (one variable per step) | `items` 2 → 3 → 4 → `changes` 1 → 2 → 3 → `interval_s` 1 → 3 → 5 s (longer intervals between updates). |
| Answer choices | Every basket item, every item that left the basket (persistence lures), and never-listed items, to 6–9 choices. |
| Measures | Final-list accuracy (exact), `omitted_items`, `persisted_removed_items` (the client's "persistence of items that should have been removed"), `intrusions`. |
| Strategy prompt (proposed) | "Did saying the new list to yourself after each change help you?" |
| Transfer | Write three errands, hear one change of plan, say the new list from memory, then check it against the written version. |
| Accessibility | Pictures and names, no reading required, no time limit on study or answer. |

## 3.B Rearrange the Errands · `d3_rearrange_errands`

| Field | Specification |
| --- | --- |
| Primary target | Verbal working-memory manipulation |
| Secondary demands | Listening to short spoken phrases (also shown with a picture and words) |
| Scenario | Errands in town (bank, pharmacy, tailor, electricity bill…) or jobs at home (sweep, cook, water the plants…). |
| Trial structure | The patient taps "Play the errands". Each errand is spoken and shown for 2.4 s, then hidden. The rule is spoken again. Answer: tap the errands in the new order, with Undo; Done when all are placed. Practice 2, block 8. |
| Rule | Fixed for the whole block and always on screen: either "move the last errand to the beginning" or "move the first errand to the end" (equal difficulty, chosen per block). This follows the client's design boundary on rule changes. |
| Difficulty (one variable) | `length` 2 → 3 → 4 → 5 → 6 errands (client: two; three or four; a longer sequence with the same rule). |
| Measures | Correct final order (accuracy), `sequencing_errors` (positions wrong). |
| Strategy prompt (proposed) | "Did picturing the errands in a row help you move the right one?" |
| Transfer | Say today's plan in order, imagine one appointment moves to first, say the new order, then write it down to check. |
| Accessibility | Phone voice plus words plus picture for every errand; no time limit; Undo. |

## 3.C Track the Delivery Van · `d3_track_van`

| Field | Specification |
| --- | --- |
| Primary target | Visuospatial working-memory updating |
| Secondary demands | Reading direction arrows |
| Scenario | A delivery van on town streets, or an auto-rickshaw in village lanes. |
| Trial structure | The van is shown on its start cell. The patient taps "Next move" to hide it and see each arrow (one cell per arrow, self-paced), then taps where the van is now. In the practice block the van stays visible and moves with each arrow (the client's "visible practice"). Practice 3, block 10. |
| Paths | One-cell moves; never off the grid; never an immediate undo of the previous move; never ends on the start cell. |
| Difficulty (one variable per step) | `moves` 2 → 3 → 4 → 5 (longer movement sequences) → `grid` 3 → 4 → 5 cells per side (a larger grid). |
| Measures | Final-location accuracy, `error_distance_mean` (cells), `errors_one_cell`. |
| Strategy prompt (proposed) | "Did picturing the van and moving it one square at a time help you?" |
| Transfer | On a simple floor plan, start in one room, say two or three moves, work out where you end up, then check on the plan or by walking it. |
| Accessibility | No speed pressure anywhere (client design boundary). Cells 100–170 px. |
| Changed from earlier build | Was "Vector Shifting" (`d3_vector_shift`): timed arrows, two-step arrows and several variables per level were removed. |
