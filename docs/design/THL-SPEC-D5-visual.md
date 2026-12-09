# THL-SPEC-D5 · Domain 5, Visual learning and memory: task specifications

| | |
| --- | --- |
| Source | Client document, 1 Dec 2026, §5 (`docs/client/`) |
| Rules applied | THL-DES-001 C1–C13; ADR-0008; ADR-0009 |
| Status | Built, SDK 1.1, module version 1.0.0 |
| Claims | Training prototypes. Not validated assessments, not MCCB tests (in particular not the BVMT-R), no efficacy claim. |

The client's design principle for this domain is to remove the visual material before retrieval; otherwise the task may mainly measure visual search. In all three tasks the scene disappears before the patient answers.

Each item is learned or tested twice, so learning across repetitions is measured inside the block. Delays are filled with the non-verbal bubble tap. Study time is self-paced, with a 3 s minimum.

The client gives no strategy prompts for this domain; Thelivu's proposals are marked "proposed" (CLIENT?-5).

---

## 5.A Where Did I Put It? · `d5_where_put_it`

| Field | Specification |
| --- | --- |
| Primary target | Object–location learning |
| Secondary demands | Recognising pictured objects; two-tap placement (object, then place) |
| Scenario | A bedroom cupboard (keys, glasses, wallet, medicine strip, watch…) or a kitchen shelf. |
| Trial structure | Each arrangement: study → placement right away (2 s gap) → filler → placement again. Three arrangements per block, 6 trials. |
| Response | The empty cupboard plus a tray of the objects. Tap an object, then a compartment; objects can be moved again; Done when all are placed. |
| Difficulty (one variable per step) | `objects` 3 → 4 → 5 → 6 in a 3 × 3 cupboard → `delay_s` 10 → 30 → 60 s → `locations` distinct → similar. Distinct compartments each have their own colour and corner mark; similar ones all look alike, so only position remains ("visually similar locations"). |
| Trial success | At least 75% placed correctly. |
| Measures | `immediate_accuracy`, `delayed_accuracy`, `retention` (delayed minus immediate), `location_swaps` (two objects each in the other's place). |
| Strategy prompt (proposed) | "Did linking each thing to something next to it help you?" |
| Transfer | Choose fixed places for keys, glasses and wallet; use them for a week; each evening, say where each one is before looking. |

## 5.B Remember the Route · `d5_remember_route`

| Field | Specification |
| --- | --- |
| Primary target | Visual–spatial sequence learning |
| Secondary demands | Recognising landmark pictures; tapping neighbouring junctions |
| Scenario | Hospital corridors or an office building. A 4 × 4 plan of junctions, the entrance marked with a door. |
| Trial structure | Each route: a guide dot walks it from the door (0.9 s per junction, the trail visible) → delay → the patient walks it. Then the same route again. Three routes per block, 6 trials. |
| Response | Only junctions next to the current one can be tapped, so the patient never plans a route; the target is remembering the demonstrated one (client design boundary). A wrong step is marked, and the walk continues from the right junction, so later segments are still scored. |
| Routes | Self-avoiding, starting on the plan's edge, one junction per step. |
| Difficulty (one variable per step) | `steps` 3 → 4 → 5 → 6 → 7 → `delay_s` 2 → 20 → 45 s (filler activity at 10 s or more) → `landmarks` distinct → similar. Distinct means 16 different landmarks, one per junction; similar means all junctions look the same ("more similar-looking junctions"). |
| Measures | Correct route segments on the first and second walk; `learning_gain` (gain with repeated learning); `sequence_errors`. |
| Strategy prompt (proposed) | "Did naming the turns and landmarks help you remember the route?" |
| Transfer | Walk a short route in a familiar building with someone you trust, notice landmarks, later say the route and walk it again to check. |

## 5.C Pack From Memory · `d5_pack_from_memory`

| Field | Specification |
| --- | --- |
| Primary target | Visual item learning and recognition |
| Secondary demands | Telling apart similar pictures (top level); colour vision at the top level |
| Scenario | A bag packed for a day out: umbrella, tiffin box, sunglasses, camera, keys… |
| Trial structure | Each bag: study → pick (2 s gap) → study again → filler → pick. Three bags per block, 6 trials. |
| Response | Recognition grid (`PickGrid`) with pictures only, no written labels (client design boundary). |
| Difficulty (one variable per step) | `items` 3 → 4 → 6 → 8 → `delay_s` 10 → 30 → 60 s → `alternatives` distinct → similar. Distinct lures are other objects; similar lures are the packed objects in another colour ("similar-looking alternatives"). |
| Trial success | At least 75% of the bag found, with at most one false recognition. |
| Measures | `hits_first_presentation`, `hits_second_presentation`, `learning_gain`, `false_recognitions`, `omissions`. |
| Strategy prompt (proposed) | "Did looking at each thing in order, and noticing its colour, help you?" |
| Transfer | Photograph a packed bag, unpack it, repack it later from memory, and check against the photo. |
| Note | The second pick follows both a second study and the delay. So `learning_gain` shows the combined effect of repetition and delay; the immediate pick is the comparison point. |
