# ADR-0009 · Strategy prompts and everyday transfer as first-class, separately tracked outcomes

- Status: accepted · 2026-12-09
- Context: The client asks for a strategy prompt and a separate everyday transfer activity for every task, and to track three outcomes separately: game improvement, strategy use and transfer to everyday functioning.
- Decision:
  - Each manifest declares `strategy` (prompt key and timing) and `transfer` (activity key, setting, supervision level).
  - The app shows the strategy card after the first counted block of a task in a session. The patient answers "It helped / A little / Not really / I did something else". This is stored as a `strategy_response` event.
  - The app's "Practise in daily life" area lists the transfer activity for each task played. The patient can mark one done and rate it easy / OK / hard, stored as a `transfer_log` event. Clinicians can also record supervised transfer sessions in the portal.
  - On the server these are separate tables. The portal shows Game, Strategy and Transfer as three tabs, never merged into one score.
- Consequences:
  - No single "improvement" number exists anywhere, by design.
  - Transfer activities are worded as optional and low-risk; none involves safety-critical tasks (client C10).
