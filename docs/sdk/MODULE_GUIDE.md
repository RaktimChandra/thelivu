# Building a game module (SDK 1.1)

A module is a folder. The app finds it on launch, validates it and makes it playable: in the library, inside daily sessions, in progress screens and in telemetry. You never edit the shell.

SDK 1.1 (December 2026) follows the client's task-design spec (`docs/client/2026-12-01-…md`, reconciled in `docs/design/THL-DES-001`). The changes from 1.0:

- **Level is fixed for a whole block.** The trial-by-trial staircase is gone (ADR-0008). After each block `core/block_adapter.gd` decides the next block's level from accuracy first, then speed, and only after stable performance across blocks.
- **One difficulty variable per level step** (rule C5). The test suite fails the build if two adjacent rows of `levels.json` differ in more than one field.
- **Strategy and transfer are part of the module** (ADR-0009). Every task ships a strategy question and an everyday transfer activity in all three languages.
- **Interface difficulty is not a level variable** (rule C2). Font size, button size and target size come from the readiness check, never from `levels.json`.

```
apps/patient-app/modules/<domain_pack>/<game>/
  module.json        manifest (identity, domain, spec fields, trials, themes)
  levels.json        difficulty table: level 1 is index 0
  <entry>.gd         script that extends GameModule
  icon.svg           library icon
  themes/<id>/theme.json (+ assets/*.svg|webp|png)   look and words only
  i18n/en.json ta.json hi.json                        name, goal, tip, voice[], strategy, transfer_*, game strings
```

Domain packs are numbered as in the client document: `d1_attention`, `d2_speed`, `d3_working_memory`, `d4_verbal`, `d5_visual`, `d6_reasoning`, `d7_social`. Retired games live in `modules/_archive/` with `x_` ids; they still compile and are tested, but patients never see them.

## 1. Manifest (`module.json`)

| Field | Required | Meaning |
| --- | --- | --- |
| `id` | yes | `d<domain#>_<name>`, globally unique; `x_<name>` when archived |
| `domain` | yes | `attention, speed, working_memory, verbal, visual, reasoning, social` |
| `client_task` | spec | Task number in the client document, for example `"1.2"` |
| `status` | no | `official` (default), `alternative` (library only) or `archived` (needs an `archived` block) |
| `order` | no | Position within the domain |
| `version`, `sdk` | yes | Module semver; SDK major version must match the app (`1.x`) |
| `entry`, `levels` | yes | File names |
| `themes`, `default_theme` | yes | Theme folder ids. Themes change the scenario's look and words, never difficulty |
| `trials` | yes | `{"practice": n, "main": n}` per block |
| `start_level`, `practice_level`, `minutes` | no | First level for new patients; level used for practice; typical block length |
| `primary_target` | spec | The one process the task trains. Must be unique across official tasks (rule C1) |
| `secondary_demands` | spec | Other demands the task makes, so clinicians can read results fairly |
| `measures` | spec | What the block summary reports (for example `accuracy`, `rt_median_ms`, `false_alarms`) |
| `difficulty_variable_order` | spec | The level fields in the order they are raised |
| `accessibility` | spec | `needs_reading`, `needs_audio`, `needs_speed`, `captions`, `notes` |
| `scenario` | recommended | The everyday situation the task is set in |
| `claims` | recommended | Always `"training prototype; not a validated assessment"` |

"spec" means required for every task built to the December 2026 spec; the contract tests enforce it.

## 2. The game script

```gdscript
extends GameModule

func _build() -> void:
    # create persistent UI inside `stage` (a VBoxContainer); set_prompt("...")
    pass

func _present_trial(level: int, p: Dictionary, index: int) -> void:
    # level is the same for every trial in the block; p is that level's row from levels.json
    # show the stimulus, then:
    mark_onset()                        # response time starts now
    demo_tap(correct_button)            # only acts in the self-playing demo
    # ... later, on the patient's answer:
    # complete_trial({"correct": ok, "kind": "correct|wrong|omission|hit|miss|false_alarm|correct_reject",
    #                 "success": ok and rt_ms() <= goal_ms(p), "stimulus": {...}, "response": {...}})

func _measures() -> Dictionary:
    # task-specific numbers for the block summary, e.g. {"false_alarms": _fa}
    return {}
```

The base class handles the trial loop, pause (paused time is excluded from response times), feedback, sounds, telemetry, the block summary (accuracy, median time, first-half and second-half accuracy, fatigue signal, response-time variability, hints) and the self-playing instruction demo.

`complete_trial` keys:
- `correct` (bool) and `kind`: what happened.
- `success`: correct *and* within the soft time goal. Used for speed, the second adaptation criterion.
- `unscored`: true for trials that should not count (for example a catch trial with no response expected).
- `n` / `n_correct`: for trials that contain several responses (a recalled list).
- `stimulus` / `response`: logged as they are, for later analysis.

Helpers:
- `after(sec, fn)`: pause-aware timers that cancel automatically when the trial moves on.
- `goal_ms(p, key)`: the soft time goal, scaled by the readiness motor factor and any clinician setting.
- `scaled_s(p, key, default)`: a display time in seconds with the same scaling.
- `record_hint(detail)`: logs that the patient asked for or was given a hint.
- `set_measure(k, v)`: adds a number to the block summary.
- `ctx.theme.texture(name)`: loads a theme image; a photo wins over an SVG.
- `ctx.t(key)`, `ctx.list(key)`: module strings.
- `ctx.rng`, `ctx.pick()`, `ctx.shuffled()`: seeded randomness.
- `ctx.captions`, `ctx.reading_support`: set by the readiness check. Show words with every sound when `captions` is on; prefer pictures and voice when `reading_support` is on.

## 3. Strings every task needs

In each of `i18n/en.json`, `ta.json`, `hi.json`:

| Key | Use |
| --- | --- |
| `name`, `goal`, `tip`, `voice` | Library card, instruction screen, spoken instructions |
| `strategy` | The strategy question asked after the block (rule C11), for example "Did saying the bus number to yourself help?" |
| `transfer_title`, `transfer_steps` | The everyday activity on the *Practise in daily life* screen (rule C4) |

## 4. Rules every module must follow

1. **One primary target.** The task trains one process; everything else stays easy.
2. **One variable per level step**, in the order listed in `difficulty_variable_order`.
3. **Themes never change difficulty.** Timings, counts and similarity live only in `levels.json`.
4. **No interface difficulty in levels.** No font, button or target size fields.
5. **Every trial is logged** through `complete_trial`; never write telemetry yourself.
6. **No red for errors, no flashing above 3 Hz, no countdown alarms, no surprise sounds.**
7. **Instructions are a demo plus voice;** on screen, keep to one short goal line.
8. **No efficacy claims** anywhere in the module's text.
9. **Put pure logic in `static func`s** (for example, stimulus generation) so it can be unit-tested, and add a logic test in `tests/`.

## 5. Check it

```bash
godot --headless --path apps/patient-app res://tests/runner.tscn
python3 contracts/validate_contracts.py
```

The runner:
- compiles every script;
- validates every manifest, theme and level row;
- checks the spec rules (one variable per step, distinct primary targets, strategy and transfer strings, no interface variables);
- checks that all three languages have your keys;
- lets every module **play itself for 12 trials** to prove the loop never stalls.
