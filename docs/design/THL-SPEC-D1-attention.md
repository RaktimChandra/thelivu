# THL-SPEC-D1 · Domain 1, Attention / vigilance: task specifications

| | |
| --- | --- |
| Source | Client document, 1 Dec 2026, §1 (`docs/client/`) |
| Rules applied | THL-DES-001 C1–C13; ADR-0008 (block adaptation, accuracy then speed); ADR-0009 (strategy and transfer) |
| Status | Built, SDK 1.1, module version 1.0.0 |
| Claims | Training prototypes. Not validated assessments, not MCCB tests, no efficacy claim. |

The client's design principle for this domain is three different attentional demands:

- maintaining attention (1.A);
- selecting relevant information (1.B);
- distributing attention across streams (1.C).

The client notes that selective and divided attention also recruit other domains, so none of these tasks is process-pure.

All three keep the target cue on screen for the whole block, so that the progression does not become a memory task. The client asks for this explicitly in 1.A and 1.C. Strategy prompts are the client's own wording.

---

## 1.A Catch Your Bus · `d1_catch_your_bus`

| Field | Specification |
| --- | --- |
| Primary target | Sustained attention: maintaining readiness to detect an infrequent target |
| Secondary demands | Simple discrimination of route numbers; withholding a response to other buses |
| Scenario | A bus stop. City look (green city buses, routes such as 21G) or town look (red mofussil buses, routes such as 519). |
| Trial structure | One bus per trial. The bus pulls in (0.7 s), waits at the stop (2.6 s response window), leaves (0.6 s), then a 1.6 s gap. Practice 8 buses; block length is a level variable. |
| Instructions | Demo plus voice: "When your bus comes, tap My bus. When another bus comes, do nothing." |
| Response | One very large button, My bus. Your route number stays in the top bar for the whole block. |
| Stimuli | Exactly round(buses × target_p) of your buses per block, shuffled. The first bus is never yours, and yours never comes three times running. Distractor routes come from the same theme list. |
| Difficulty (one variable per step) | `trials` 24 → 36 → 48 buses (longer block, same display and window) → `target_p` 0.33 → 0.25 → 0.18 (less frequent targets) → `jitter` 0 → 0.5 → 0.9 (gap varies ± that share: more variable gaps) → `background` 0 → 1 (people, animals or a cycle pass behind the stop every 5–9 s) → `trials` 48 → 60 (longer monitoring). The response window never changes. |
| Scoring | Hits and misses are scored; false alarms count as errors; correctly ignored buses are logged but not scored. A block of mostly non-target buses therefore cannot look accurate by doing nothing. |
| Feedback | Quiet and short: "Yes, that's your bus", "Not your bus. Let it go.", "That was your bus. Keep watching." Ignored buses get no feedback. |
| Measures | `hits`, `misses`, `false_alarms`, `hit_rate`, `rt_cv` (response-time variability on hits), first-half vs second-half accuracy (change across the session). |
| Strategy prompt (client) | "What helped you stay ready during the quiet periods?" |
| Transfer | With someone you trust, watch a bus or station display in a calm, safe place and say "mine" only when your service appears. |
| Accessibility | No reading beyond the route number. Window stretched by the readiness motor factor. Background movement is slow and never tappable. |
| Fatigue | Built for it: the block summary's halves and end-of-block error run feed the fatigue signal and the break offer. |

## 1.B Find It on the Shelf · `d1_find_on_shelf`

| Field | Specification |
| --- | --- |
| Primary target | Selective attention: finding relevant information while ignoring competing items |
| Secondary demands | Visual search; fine discrimination at the similar-distractor levels |
| Scenario | Grocery shop shelf ("on your list") or medical shop shelf ("on your prescription"). |
| Trial structure | One search per trial; the display stays until a response (45 s idle safety). Practice 5, block 20. |
| Instructions | Demo plus voice: "Find the same item on the shelf and tap it. Some items look alike: check the shape, the colour and the sign on the label." |
| Response | Tap an item (150–200 px). A Hint button lights the shelf that holds the item. |
| Stimuli | Unbranded products drawn in code: 6 container shapes × 6 colours × 6 label symbols. No reading at any level, as the client asks. |
| Difficulty (one variable per step) | `items` 4 → 6 → 9 (more items, similarity unchanged; distractors differ from the target in shape and colour) → `similar` 0 → 0.5 → 1 (that share of distractors has the target's container and colour and differs only in the label symbol, up to five: "containers with different symbols") → `clutter` 0 → 1 (OFFER / NEW / SALE signs swaying slowly between items; the matching rule is unchanged). |
| Time pressure | Not in this table. The client lists it as a separate, optional progression; the clinic can add it later with the time-scale override. |
| Hints | Logged (`hint` event) and left out of block accuracy, so a block that relied on hints cannot raise the level. |
| Measures | Correct selections (accuracy), `distractor_selections`, search time on correct trials, `hints`. |
| Strategy prompt (client) | "Did scanning in a consistent order help you avoid distracting items?" |
| Transfer | Find a named or pictured item in your own cupboard: first a tidy shelf, then a fuller one. |
| Accessibility | No reading, no time limit, large targets, no flashing. |

## 1.C Watch the Door, Listen for Your Name · `d1_watch_the_door`

| Field | Specification |
| --- | --- |
| Primary target | Divided attention: monitoring a visual and an auditory stream |
| Secondary demands | Hearing the called names; a two-button mapping that never changes |
| Scenario | Clinic waiting room ("Now serving") or bank counter token display. |
| Trial structure | One event per trial (3.4 s at the start). Each event changes the display (visual), calls a name (auditory: a two-note chime, then the name), or both. About 30% of events in each stream are yours. Every combined block starts with 6 visual-only and 6 audio-only events, then 24 combined events. |
| Instructions | Demo plus voice: "When the display shows your token, tap My token. When a voice calls your name, tap My name. First each on its own, then both together." |
| Response | Two buttons that never swap: My token (eye icon) and My name (speaker icon). Your token and name stay on screen. |
| Difficulty (one variable per step) | `mode` single (each stream on its own, slow) → spaced (combined, strictly alternating, never overlapping) → mixed (combined, unpredictable order) → overlap (as mixed, about one event in five is simultaneous) → then `event_s` 3.4 → 3.0 → 2.6 s. |
| Scoring | An event is correct when the presses match the targets exactly. Events with no target and no press are logged but not scored. A simultaneous pair counts as two items. |
| Feedback | Visual only ("Got it", "That was your name"), with no sounds, so that feedback never competes with the auditory stream. |
| Measures | Per stream: hits, misses, false alarms, median response time. `simultaneous_missed`. `single_stream_accuracy`, `dual_stream_accuracy` and `dual_cost`: the drop from single-stream to dual-stream practice, measured inside each block. |
| Strategy prompt (client) | "Did focusing on one stream make you miss the other?" |
| Transfer | In a real waiting room, sit where the token display is visible, watch it and listen to the announcements; notice which one you miss. The client asks to avoid safety-critical activities, so there are no traffic or road settings. |
| Accessibility | Audio uses the phone's text-to-speech voice (recorded voices: CLIENT?-2). When captions are on (readiness hearing check) or no voice is available, the called name is shown as a caption; the task is then no longer cross-modal, and this is logged with each trial (`captions`). |
| Known limitation | Text-to-speech start-up delay varies by phone (about 0.1–0.3 s), so name response times are approximate until recorded clips replace it. |
