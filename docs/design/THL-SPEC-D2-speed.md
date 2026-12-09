# THL-SPEC-D2 · Domain 2, Speed of processing: task specifications

| | |
| --- | --- |
| Source | Client document, 1 Dec 2026, §2 (`docs/client/`) |
| Rules applied | THL-DES-001 C1–C13; ADR-0008 (block adaptation); ADR-0009 (strategy and transfer) |
| Status | Built, SDK 1.1, module version 2.0.0 |
| Claims | Training prototypes. Not validated assessments, not MCCB tests, no efficacy claim. |

Client design principle for the domain: speed up simple, well-understood operations, without raising memory load, reasoning complexity or motor precision. All three tasks follow it the same way:

- the response mapping or target is always on screen;
- the first level has no time limit;
- speed enters only through a single pace or limit variable.

Accuracy decides the level first; speed is checked second (ADR-0008 as amended on 9 Dec 2026: a block that is accurate but slow holds the level and the review screen says "try to answer a little sooner").

The readiness check's motor factor (1.0–1.6×) stretches every pace and time limit for people with slow movement, so that motor speed does not drive difficulty (C9).

Strategy prompts for this domain are **proposed by Thelivu**. The client document gives none for Domain 2, and C11 requires one per task, so they await client review (THL-DES-001 CLIENT?-5).

---

## 2.A Sort the Deliveries · `d2_sort_deliveries`

| Field | Specification |
| --- | --- |
| Primary target | Rapid visual discrimination and categorisation |
| Secondary demands | Simple motor response; staying engaged across the block |
| Scenario | Post office: parcels arrive on a belt and go to one of four delivery zones. Market look: crates go to one of four stalls. |
| Trial structure | One parcel per trial. Practice 6, block 24. |
| Instructions | Self-playing demo plus voice: "Each parcel has a sticker. Tap the bin with the same sticker. Be accurate first." |
| Response | Tap one of four bins. Each bin shows its sticker; the bins are the key and are always visible. |
| Stimuli | The sticker combines colour and shape (blue circle, orange triangle, green square, pink star), so colour is never the only cue. The object on the parcel varies but never matters. The same zone never appears three times running. |
| Difficulty (one variable) | `pace_s`: 0 (self-paced: the parcel waits) → 3.4 → 3.0 → 2.6 → 2.3 → 2.0 → 1.75 → 1.55 s on the belt. The four zones and their stickers never change. |
| Feedback | Correct bin outlined in green; a wrong choice in slate; "Match the sticker shape". A parcel that passes is shown in its bin, with no penalty. |
| Measures | `correct_per_min`; `wrong_bin`; `missed` (parcels that passed); median time on correct trials; `rt_cv`. |
| Success criterion | Correct (accuracy). Speed: correct and within the pace, or within 3 s when self-paced. |
| Strategy prompt (proposed) | "Did looking only at the sticker's shape help you sort faster?" |
| Transfer | Sort things at home by a rule you can see (spoons here, forks there): first slowly and correctly, then the same pile a little faster. |
| Accessibility | No reading needed (zone names are secondary). Colour-blind safe stickers. Large bins (at least 96 px). |
| Fatigue | Block summary compares first- and second-half accuracy and flags runs of errors at the end; the review offers a break. |
| Changed from earlier build | Was "Sort It" (`d1_speeded_sort`). Rule switching between colour and type was removed: it adds executive demand that the client excludes from this domain. |

## 2.B Check the Price Tags · `d2_check_price_tags`

| Field | Specification |
| --- | --- |
| Primary target | Speeded visual comparison |
| Secondary demands | Reading digits (numbers look only); staying engaged |
| Scenario | Shop shelf: does the code on the shelf tag match the code on your shopping slip? |
| Trial structure | One comparison per trial, 50% matching. Practice 6, block 24. |
| Instructions | Demo plus voice: "If they are exactly the same, tap Same. If anything is different, tap Different." |
| Response | Two large buttons, Same and Different. Both codes stay visible, so nothing is held in memory. |
| Stimuli | Shapes look (default): six simple filled shapes. Numbers look: digits 0–9, for patients whose readiness check shows comfortable reading (the client: "short numeric codes only when appropriate"). No symbol repeats twice in a row inside a code. |
| Difficulty (one variable per step) | `length` 2 → 3 → 4 positions (longer codes, every position differs on mismatches) → `differ` "all" → "one" (codes differing in one position) → `limit_s` 0 → 6 → 5 → 4 → 3.2 s (faster comparison with complexity constant). |
| Feedback | "One part was different. Compare each place." or "These two were the same." |
| Measures | Comparison time (median, correct trials); `missed_mismatches` (said Same to a different pair); `false_mismatches` (said Different to a matching pair); omissions. |
| Success criterion | Correct. Speed: within the limit, or within 1.6 s + 0.5 s per position when there is no limit. |
| Strategy prompt (proposed) | "Did comparing one place at a time, left to right, help you?" |
| Transfer | Write down one detail (a size, a price, an appointment time) and check it against what you see, part by part. |
| Accessibility | Shapes need no reading. Codes are drawn large (120 px row). |
| Changed from earlier build | Was "Number Plate Check" (`d1_plate_check`). Re-themed to the client's shop scenario; symbols come before digits; look-alike characters and transpositions removed (they add perceptual difficulty that is not in the client's progression). |

## 2.C Find the Sign · `d2_find_the_sign`

| Field | Specification |
| --- | --- |
| Primary target | Rapid visual scanning |
| Secondary demands | Selective attention, kept low by simple, stable distractors; touch accuracy (reported separately) |
| Scenario | Town noticeboard (bus stop, pharmacy, bank…) or hospital signboard (X-ray, laboratory, billing…). |
| Trial structure | One search per trial. Practice 5, block 20. |
| Instructions | Demo plus voice: "At the top is the sign you need. Find the same sign on the board and tap it." |
| Response | Tap a sign on the board. The sign to find stays visible at the top, with its picture and name. |
| Stimuli | Distinct pictograms (Twemoji, CC-BY 4.0), one fixed set per block. Board signs are pictures only, so no reading is needed. The target never sits in the same place twice running. |
| Difficulty (one variable per step) | `array` 4 → 6 → 9 → 12 signs → `layout` "fixed" → "shuffled" (less predictable target position: a fixed layout stays the same for the whole block; a shuffled one is rearranged before every trial) → `limit_s` 0 → 8 → 6 → 4.5 s (faster scanning at a fixed array size of 12). |
| Feedback | The target is outlined in green; "Here it is." |
| Measures | Search time (median, correct trials); `search_errors` (wrong sign not next to the target); `near_misses` (wrong sign touching the target: likely touch, not search, as the client asks to check touch accuracy separately); omissions. |
| Success criterion | Correct. Speed: within the limit, or within 1.5 s + 0.15 s per sign when there is no limit. |
| Strategy prompt (proposed) | "Did scanning the board row by row help you find the sign faster?" |
| Transfer | Find one place you need (the pharmacy) on a real directory board, row by row. |
| Accessibility | Cells 170–196 px. Two columns for a board of four. |
| Changed from earlier build | Was "Quick Find" (`d1_clerical_scan`), which used rows of text. The text rows needed reading and changed font size with level; both broke client rules C2 and C5. |
