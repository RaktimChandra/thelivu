# ADR-0008 · Block-based adaptation: accuracy first, one variable at a time

- Status: accepted · 2026-12-09 · supersedes ADR-0004 (per-trial staircase)
- Context: The client asks to change one difficulty variable at a time, to adapt from accuracy and error patterns first and speed second, to progress only after stable performance across blocks, and to reduce difficulty or offer a break when errors or fatigue increase. The per-trial 3-down/1-up staircase moved difficulty within a block and changed several variables per step, which makes the source of difficulty hard to interpret.
- Decision:
  - **Level is fixed within a block.** A block is one play of a task (practice blocks never count).
  - **Level tables change exactly one variable per row**, enforced by a unit test.
  - After each counted block, `BlockAdapter` decides:
    - **up** if block accuracy ≥ `up_accuracy` (0.80) in the last `stable_blocks` (2) blocks at this level and no fatigue signal;
    - **down** if accuracy < `down_accuracy` (0.60) in the last block, or < `hold_floor` (0.70) in two consecutive blocks;
    - otherwise **stay**.
  - A **fatigue signal** is three consecutive errors at the end of a block, or second-half accuracy at least 25 points below first-half accuracy. It blocks a level-up and triggers a break offer.
  - **Speed comes second** (amended 2026-12-09 during implementation): block accuracy is the share of scored trials answered correctly, and it alone decides *down*. Each trial also records whether it was correct within the soft time goal; *up* additionally needs that speed share ≥ `up_speed` (0.70) in the same stable blocks. An accurate but slow block holds the level with reason `accurate_not_yet_quick`, and the review screen asks the patient to try answering a little sooner. Speed tasks also carry speed as their level variable (pace or limit).
  - All thresholds live in `AppConfig.ADAPT` and can be overridden per clinic. The client document says they still need to be defined and tested; these values are starting hypotheses, with the 75–80% success target (startup R7) as the anchor.
  - Clinician floor, ceiling, lock and time scale still apply.
- Consequences:
  - Difficulty changes are interpretable and logged with a reason (`stable_high_accuracy`, `low_accuracy`, `two_blocks_below_floor`, `fatigue`, `accurate_not_yet_quick`, `consolidating`, `at_ceiling`, `not_enough_data`, `clinician_lock`).
  - Progress is slower than per-trial staircases, which the client prefers.
  - The `Staircase` class was removed; archived modules run on block adaptation too.
