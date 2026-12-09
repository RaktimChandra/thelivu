## Platform-wide constants. Clinic-level values arrive from the server and
## override the defaults kept in Store (see Store.settings()).
class_name AppConfig
extends RefCounted

const APP_VERSION := "0.3.1"
const SDK_VERSION := "1.1"
const SCHEMA_VERSION := "1.0"

## Block-based adaptation (ADR-0008). Starting hypotheses, per the client
## document: "specific thresholds still need to be defined and tested".
## Clinics can override any key through Store.settings().adapt.
const ADAPT := {
	"up_accuracy": 0.80,      # go up after this accuracy ...
	"up_speed": 0.70,         # ... and, second, this share of trials within the soft time goal
	"stable_blocks": 2,       # ... in this many consecutive blocks at the level
	"down_accuracy": 0.60,    # go down after one block below this
	"hold_floor": 0.70,       # or after two consecutive blocks below this
	"fatigue_tail_errors": 3, # consecutive errors at the end of a block
	"fatigue_drop": 0.25,     # second-half accuracy this much below the first half
	"min_scored_trials": 6,   # fewer scored trials than this = no decision
}
## Target success band for monitoring (protocol: 75–80%).
const TARGET_BAND_LOW := 0.75
const TARGET_BAND_HIGH := 0.80
## Rolling window for success-rate monitoring, in items.
const SUCCESS_WINDOW := 20

## Session defaults (startup requirement R18; clinic may override).
const SESSION_BUDGET_MIN := 45
const SESSION_BLOCK_GAMES := 3
const REST_SECONDS := 120
const COMPLETE_MIN_MINUTES := 30
const COMPLETE_MIN_GAMES := 3

## Responses faster than this are anticipations, not reactions (metrics dictionary).
const MIN_VALID_RT_MS := 150

## Client numbering (1 Dec 2026 design document; ADR-0007).
const DOMAINS := ["attention", "speed", "working_memory", "verbal", "visual", "reasoning", "social"]
