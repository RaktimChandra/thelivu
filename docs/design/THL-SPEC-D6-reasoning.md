# THL-SPEC-D6 · Domain 6, Reasoning and problem solving: task specifications

| | |
| --- | --- |
| Source | Client document, 1 Dec 2026, §6 (`docs/client/`) |
| Rules applied | THL-DES-001 C1–C13; ADR-0008; ADR-0009 |
| Status | Built, SDK 1.1, module version 1.0.0 |
| Claims | Training prototypes. Not validated assessments, not MCCB tests (in particular not NAB Mazes), no efficacy claim. |

The client's design principle for this domain is to resemble everyday problem solving and to keep all relevant information visible, so that memory does not drive performance. In all three tasks the conditions stay on screen for the whole trial.

There is no time limit in any of the three tasks. Several answers are accepted wherever several are defensible.

Each task has an advanced level where the situation changes after the patient has committed to a plan, and the plan must be revised. This is the client's "revise" step.

The client gives no strategy prompts for this domain; Thelivu's proposals are marked "proposed" (CLIENT?-5).

---

## 6.A Plan the Errands · `d6_plan_errands`

| Field | Specification |
| --- | --- |
| Primary target | Planning under constraints |
| Secondary demands | Reading place names and times (icons help); simple time arithmetic (one hour per stop) |
| Scenario | A morning of errands in town: bank, post office, pharmacy, ration shop, tailor and others. |
| Trial structure | One plan per trial, 6 per block. Start at 9:00; each stop takes one hour. The info card shows each place's hours ("Opens at 11:00", "Closes at 12:00", "Open all day") and any order rule ("Go to the bank before the market"). The patient taps places into the timeline, with Undo, then taps "Check my plan". |
| Feedback | Each slot turns green, or slate with the reason (closed by then, not open yet, order rule). Up to two revisions are allowed; after that, one working plan is shown. |
| Puzzle generation | Brute force over all orders. Every puzzle is solvable, and no puzzle can be solved by every order. When two conditions interact, at most a third of orders work. |
| Difficulty (one variable per step) | `stops` 2 → 3 → 4 → `constraints` 1 → 2 (interacting) → `change` 0 → 1. At the change level, after a working plan, one place's hours change so that the plan breaks but the puzzle stays solvable. |
| Trial success | A valid plan within one failed check. Speed criterion: valid at the first check. |
| Measures | `constraints_satisfied_first_try` (share of conditions met by the first plan), `plans_valid_first_try`, `revisions_needed`, `unnecessary_steps_undos`. |
| Strategy prompt (proposed) | "Did starting with the strictest time help you plan?" |
| Transfer | Pick two or three real errands; write opening times and order rules; order them and check with someone before going. |

## 6.B Shop Within a Budget · `d6_shop_budget`

| Field | Specification |
| --- | --- |
| Primary target | Comparing options and making decisions under constraints |
| Secondary demands | Reading round prices; resisting tempting extras |
| Scenario | A kirana shop: soap, rice, cooking oil, tea powder, dal… plus chocolate, cake and ice cream as extras. |
| Trial structure | One basket per trial, 6 per block. The need list, the budget and a money bar with a running total stay on top; this is the client's "visual money display", so no mental arithmetic is needed. Tap products in or out of the basket, then Pay. Afterwards: "Why did you choose these?" (cheapest / best size for the money / only what I need / I like these / something else). The answer is logged for the clinician; this is the client's "quality of explanation" measure. |
| Shop generation | Sizes small, medium and large at about 1×, 1.8× and 2.6× the base price, rounded to ₹5. The budget always allows the cheapest basket. With alternatives, it never allows the dearest one, so comparing matters. |
| Difficulty (one variable per step) | `alternatives` 1 → 3 per need → `needs` 1 → 2 → 3 → `change` 0 → 1. At the change level, the budget shrinks below the basket, or the chosen item runs out; either way the shop stays solvable. |
| Measures | `requirements_met_share`, `budget_violations`, `extra_items`, `revisions_needed`, `baskets_right_first_try`, `explanations`. |
| Strategy prompt (proposed) | "Did picking the needed things first, then comparing prices, help you?" |
| Transfer | Choose two or three needed items and an amount of money; list prices; choose before going; compare with the actual spend. |

## 6.C Solve the Household Problem · `d6_household_problem`

| Field | Specification |
| --- | --- |
| Primary target | Generating, evaluating and revising solutions |
| Secondary demands | Reading short sentences; weighing consequences |
| Scenario | Eight low-risk problems: a missed bus, no tamarind for the sambar, phone battery low, rain with no umbrella, a lost key, the gas running out, a time clash, the TV failing. Content source: `tools/content/build_household_problem.py`, in English, Tamil and Hindi. |
| Options | Five per problem: four defensible and one that does not solve the problem. Each option has "what happens" text. There is also "Something else: my own idea", typed and saved for the clinician, not scored (CLIENT?-4). |
| Difficulty (one variable, each step adds one element) | `stage`: **clear** (two that work plus one that does not; consequence shown after choosing) → **compare** (all five, each with its consequence) → **constraint** (plus a condition that rules some out) → **revise** (plus news after the choice: if it breaks the plan, choose again; if not, confirm the plan still works). |
| Scoring | "Works" means the option solves the problem and breaks no stated condition. The content test guarantees at least two working answers after both the condition and the news. |
| Measures | `workable_choices`, `conditions_ignored` (constraints considered), `revisions_needed` / `revisions_successful`, `own_ideas`. |
| Strategy prompt (proposed) | "Did thinking 'what happens next?' before choosing help you?" |
| Transfer | Write a small real problem, two or three options with consequences, choose, try, review. |
| Privacy note | Own ideas are free text written by the patient. They are stored with the trial (at most 400 characters) and synced like other research data under the study consent. The portal shows them only to the patient's own clinic (row-level security). |
