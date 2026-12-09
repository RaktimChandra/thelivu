# THL-DES-001 · Reconciliation with the client task-design document (1 Dec 2026)

| Field | Value |
| --- | --- |
| Version | 1.0 · 9 Dec 2026 |
| Source | `docs/client/2026-12-01-matrics-crt-task-design-discussion.docx` ("MATRICS-aligned task concepts, graded difficulty and everyday transfer") |
| Supersedes | The game list in the earlier intervention document (Nov 2026) and the Domain 1–3 game choices in THL-RES-001 |
| Status | Accepted by engineering. Items marked **CLIENT?** need client confirmation; none blocks the build |

## 1. What the client document changes

The client consolidated the design discussion into **21 candidate training tasks**, 3 per MATRICS domain. It also set rules that apply to every task. The document states that the tasks are training prototypes: they are not validated assessments, not reproductions of MCCB tests, and carry no efficacy claim. Thelivu's documentation and app text follow that framing.

| # | Cross-cutting rule from the client document | Where it lands in Thelivu |
| --- | --- | --- |
| C1 | Each task has a **distinct primary cognitive target**; three different-looking games must not train the same process | One manifest field `primary_target` per module; the 21 targets are listed in §3 and checked for duplicates by a unit test |
| C2 | Increase **cognitive demand**, never instruction difficulty, touch-target size or clutter | Level tables may only change task variables; touch targets have a fixed minimum (`Ui` 96 px); a test rejects any level field named after UI size |
| C3 | The same everyday scenario may repeat across domains if the operation differs | Shared scenario assets (shop, bus, clinic, home) live in `assets/scenes`; each module states its operation |
| C4 | Both **in-game everyday scenarios** and **separate transfer practice** | Every module has an everyday scene; every module declares a `transfer` activity shown in the app's "Practise in daily life" area and logged separately |
| C5 | **Change one difficulty variable at a time** | Level tables are ordered so each row differs from the previous one in exactly one variable; enforced by `tests/test_modules.gd::test_one_variable_per_level` |
| C6 | Instructions, demonstrations and practice first; brief adjustable blocks; supportive feedback, no penalties | Self-playing demo and voice instructions (existing), practice block (existing), block length per clinic setting, no point loss for errors |
| C7 | **Adapt from accuracy and error patterns first, speed second; progress after stable performance across blocks; reduce difficulty or offer a break when errors or fatigue increase** | New block-based adapter (ADR-0008) replaces the per-trial staircase |
| C8 | Check vision, hearing, motor speed, literacy, language and scenario familiarity | New first-run **Readiness check** (§5); its results adjust text size, captions and response windows, and are shown to clinicians |
| C9 | Assess single-stream or simpler-task performance before interpreting complex tasks; separate motor and interface problems from cognitive difficulty | Readiness check provides the motor baseline; dual-stream tasks record single-stream practice blocks; RT reported both raw and motor-adjusted |
| C10 | Transfer exercises low-risk; no game outcome substitutes for clinical assessment | Transfer cards are worded as optional, supervised practice; app and portal carry the disclaimer |
| C11 | **Strategy prompt** before or after practice for each task | Manifest `strategy` field; a strategy card after the first counted block of a session, with a 4-choice answer that is logged |
| C12 | Track **three outcomes separately**: game improvement, strategy use, transfer to everyday functioning | Three event streams (trials, strategy responses, transfer logs), three tables on the server, three tabs in the portal |
| C13 | Common specification for each prototype (target, secondary demands, trial structure, instructions, response, one-variable difficulty, measures, strategy, transfer, accessibility and fatigue) | `docs/design/THL-SPEC-*.md`, one per domain, in that exact structure; `module.json` carries the same fields |

## 2. Domain numbering

The client numbers the domains: **1 Attention / vigilance · 2 Speed of processing · 3 Working memory · 4 Verbal learning · 5 Visual learning · 6 Reasoning and problem solving · 7 Social cognition.** Thelivu now uses this order everywhere: module IDs (`d1_…` = attention), the library, the session planner's tie-break order, the portal and the 3D model. The earlier code numbered Speed as Domain 1. That numbering is retired (ADR-0007).

## 3. The 21 tasks and how existing work maps onto them

| Domain | Client task | Primary target | Module ID | Source |
| --- | --- | --- | --- | --- |
| 1 Attention | A. Catch Your Bus | Sustained attention | `d1_catch_your_bus` | **New**. Reuses the driving-scene renderer idea from the archived Constant Driver |
| 1 Attention | B. Find It on the Shelf | Selective attention | `d1_find_on_shelf` | **New** |
| 1 Attention | C. Watch the Door, Listen for Your Name | Divided attention (visual + auditory) | `d1_watch_the_door` | **New** |
| 2 Speed | A. Sort the Deliveries | Rapid discrimination and categorisation | `d2_sort_deliveries` | **Reworked** from Sort It: rule switching removed (it adds executive demand the client excludes); key always visible; presentation interval is the only progression |
| 2 Speed | B. Check the Price Tags | Speeded visual comparison | `d2_check_price_tags` | **Reworked** from Number Plate Check: same same/different engine, re-themed to shelf tag vs shopping slip; symbols before numbers |
| 2 Speed | C. Find the Sign | Rapid visual scanning | `d2_find_the_sign` | **Reworked** from Quick Find: symbol noticeboard array instead of text rows; target always visible |
| 3 Working memory | A. Update the Basket | Updating | `d3_update_basket` | **New** |
| 3 Working memory | B. Rearrange the Errands | Verbal WM manipulation | `d3_rearrange_errands` | **New** (spoken errands) |
| 3 Working memory | C. Track the Delivery Van | Visuospatial WM updating | `d3_track_van` | **Reworked** from Vector Shifting: self-paced cues (no speed pressure), visible practice, one variable per level |
| 4 Verbal | A. Remember the Shopping List | List learning + delayed recall | `d4_shopping_list` | **New** |
| 4 Verbal | B. Pass On the Message | Memory for meaningful spoken information | `d4_pass_message` | **New** |
| 4 Verbal | C. Learn Names and Roles | Verbal associative learning | `d4_names_roles` | **New** |
| 5 Visual | A. Where Did I Put It? | Object–location learning | `d5_where_put_it` | **New** |
| 5 Visual | B. Remember the Route | Visual–spatial sequence learning | `d5_remember_route` | **New** |
| 5 Visual | C. Pack From Memory | Visual item learning and recognition | `d5_pack_from_memory` | **New** |
| 6 Reasoning | A. Plan the Errands | Planning under constraints | `d6_plan_errands` | **New** |
| 6 Reasoning | B. Shop Within a Budget | Decisions under constraints | `d6_shop_budget` | **New** |
| 6 Reasoning | C. Solve the Household Problem | Generating, evaluating, revising solutions | `d6_household_problem` | **New** |
| 7 Social | A. Read the Emotion in Context | Emotion perception and understanding | `d7_emotion_context` | **New** (real-photo faces, THL-RES-002) |
| 7 Social | B. What Might They Mean? | Intentions and nonliteral communication | `d7_what_they_mean` | **New** |
| 7 Social | C. Consider Another Explanation | Flexible social attribution | `d7_another_explanation` | **New** |

### Archived (kept in `modules/_archive`, hidden from patients and sessions)

| Earlier game | Why archived |
| --- | --- |
| Same as Before (n-back) | Not selected; n-back also trains working memory rather than processing speed |
| The Clock Test | Not selected; Catch Your Bus covers sustained attention with an everyday scene |
| The Constant Driver | Not selected; driving scenes raise safety-transfer concerns the client explicitly avoids (C10) |
| Alphanumeric Shift | Not selected; task switching is executive, outside the client's 21 |
| The Echo Eraser | Not selected; Update the Basket covers updating with an everyday scene |
| Number–Letter Churn | Not selected; too close to the MCCB Letter-Number Span |

Archived modules still compile and their tests still run, so they can return if the client asks.

## 4. Platform changes required

1. **Domain order and IDs**: config, registry, library, session planner, portal, 3D model (ADR-0007).
2. **Block-based adaptation**: level fixed within a block; decision after the block from accuracy, then error pattern, then speed; stability over two blocks; step down and offer a break on error or fatigue rise (ADR-0008).
3. **One variable per level row**: validated by test.
4. **Strategy prompts and transfer activities**: manifest fields, screens, events, storage, portal (ADR-0009).
5. **Readiness check**: vision (text size), hearing (tone and voice), touch accuracy and motor speed, reading support, language; results stored and shown to clinicians.
6. **Audio stimuli**: spoken lists, messages and names, from recorded clips when present, otherwise the phone's text-to-speech, with captions when the readiness check shows a hearing difficulty.
7. **Hints**: tasks that the client says count "hints requested" get a hint button and a logged hint event.
8. **Measures**: each module reports the client's listed measures in its block summary (for example vigilance decrement, distractor selections, intrusions, swap errors, constraint violations).

## 5. Readiness check (first run, repeatable from Settings)

| Check | How | What it changes |
| --- | --- | --- |
| Vision | Same sentence at three sizes; the patient taps the most comfortable | Text size |
| Hearing | A tone and a short spoken word at two volumes; "Did you hear it?" | Captions on for audio tasks if not heard; reminder to raise volume |
| Touch and motor speed | Tap 12 large dots that appear one at a time | Touch-accuracy flag; median motor time stretches response windows for slow responders so the motor component doesn't drive difficulty (C9) |
| Reading | "Can you read this word comfortably?" | Reading support: picture and voice-first presentation where a task allows |
| Scenario familiarity | "Do you use buses / shops / clinics?" (yes / sometimes / no) | Shown to clinicians to interpret results (C8) |

## 6. Questions for the client (not blocking)

- **CLIENT?-1** Stability thresholds for level change: we start at "≥ 80% on two consecutive blocks to go up; < 60% on one block, or < 70% on two, to go down". The document says thresholds must be defined and tested; these are configurable per clinic.
- **CLIENT?-2** Spoken material: recorded human voices are preferable to text-to-speech for verbal-learning tasks. Will the clinical team record about 300 short clips in Tamil, Hindi and English? Otherwise we'll generate them with an open speech model and the team validates them.
- **CLIENT?-3** "Read the Emotion in Context" uses validated photographs. For the trial, may we request the IIM Indore Indian Face Database or AIIMS AFTER (THL-RES-002)? Until then the module runs with locally generated, clinician-reviewed faces.
- **CLIENT?-5** The document gives strategy prompts for some tasks only (all of Domain 1, and 4.A, 5.x and 7.x where stated) and none for Domain 2, Domain 3, 4.B or 4.C. C11 asks for one per task, so Thelivu proposes the missing ones in each `THL-SPEC-D*.md`, marked "proposed". Please confirm or rewrite.
- **CLIENT?-4** "Generate alternatives" levels (Social C, Reasoning C) ask for free generation. In a phone app we offer choice lists plus "something else" with free text or voice. Is choosing from options acceptable at the lower levels?
