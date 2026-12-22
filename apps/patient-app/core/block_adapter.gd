## Block-based difficulty decisions (ADR-0008; client rules C5 and C7).
##
## The level never changes inside a block. After each counted block:
##   up      accuracy >= up_accuracy in the last `stable_blocks` blocks at this level, no fatigue,
##           and (speed second) speed >= up_speed in those blocks when speed is recorded
##   down    accuracy < down_accuracy in the last block, or < hold_floor in the last two
##   stay    otherwise
##   rest    fatigue signal: never move up; the app offers a break
## Clinician overrides (floor, ceiling, lock) always win.
## Pure logic: no scene tree, no I/O. Tested in tests/test_block_adapter.gd.
class_name BlockAdapter
extends RefCounted


## history: blocks at any level, oldest first: [{level, accuracy, speed?, scored, fatigue}]
## accuracy = correct share of scored trials; speed = share that were correct within the soft goal.
## Returns {level, decision: "up"|"down"|"stay"|"locked", reason, fatigue}; a
## "consolidating" stay also says one_more: true when one more round like the last
## would move the level up.
static func decide(history: Array, level: int, n_levels: int, override: Dictionary = {}, cfg: Dictionary = {}) -> Dictionary:
	var c := AppConfig.ADAPT.duplicate()
	c.merge(cfg, true)
	var lo := clampi(int(override.get("floor", 1)), 1, n_levels)
	var hi := clampi(int(override.get("ceiling", n_levels)), lo, n_levels)
	if bool(override.get("locked", false)):
		var fixed := clampi(int(override.get("level", level)), lo, hi)
		return {"level": fixed, "decision": "locked", "reason": "clinician_lock", "fatigue": _last_fatigue(history)}
	level = clampi(level, lo, hi)
	var here := history.filter(func(b): return int(b.level) == level and int(b.get("scored", 0)) >= int(c.min_scored_trials))
	if here.is_empty():
		return {"level": level, "decision": "stay", "reason": "not_enough_data", "fatigue": _last_fatigue(history)}
	var last: Dictionary = here[-1]
	var fatigue := bool(last.get("fatigue", false))
	var acc := float(last.accuracy)
	if acc < float(c.down_accuracy):
		return {"level": maxi(lo, level - 1), "decision": "down" if level > lo else "stay", "reason": "low_accuracy", "fatigue": fatigue}
	if here.size() >= 2 and acc < float(c.hold_floor) and float(here[-2].accuracy) < float(c.hold_floor):
		return {"level": maxi(lo, level - 1), "decision": "down" if level > lo else "stay", "reason": "two_blocks_below_floor", "fatigue": fatigue}
	if fatigue:
		return {"level": level, "decision": "stay", "reason": "fatigue", "fatigue": true}
	var need := int(c.stable_blocks)
	if here.size() >= need:
		var recent := here.slice(here.size() - need)
		if recent.all(func(b): return float(b.accuracy) >= float(c.up_accuracy) and not bool(b.get("fatigue", false))):
			if not recent.all(func(b): return float(b.get("speed", 1.0)) >= float(c.up_speed)):
				return {"level": level, "decision": "stay", "reason": "accurate_not_yet_quick", "fatigue": false}
			if level < hi:
				return {"level": level + 1, "decision": "up", "reason": "stable_high_accuracy", "fatigue": false}
			return {"level": level, "decision": "stay", "reason": "at_ceiling", "fatigue": false}
	# One more round like this one and the level goes up: say so (the review screen).
	var ok := func(b): return float(b.accuracy) >= float(c.up_accuracy) and float(b.get("speed", 1.0)) >= float(c.up_speed) and not bool(b.get("fatigue", false))
	var streak := 0
	for i in range(here.size() - 1, -1, -1):
		if not ok.call(here[i]):
			break
		streak += 1
	return {"level": level, "decision": "stay", "reason": "consolidating", "fatigue": false, "one_more": level < hi and streak == need - 1}


## Fatigue signal from the per-trial success sequence of one block (1 = success).
static func fatigue_signal(seq: Array, cfg: Dictionary = {}) -> bool:
	var c := AppConfig.ADAPT.duplicate()
	c.merge(cfg, true)
	if seq.size() < 6:
		return false
	var tail := 0
	for i in range(seq.size() - 1, -1, -1):
		if int(seq[i]) == 0:
			tail += 1
		else:
			break
	if tail >= int(c.fatigue_tail_errors):
		return true
	var half := seq.size() / 2
	var a := _mean(seq.slice(0, half))
	var b := _mean(seq.slice(half))
	return a - b >= float(c.fatigue_drop)


static func _mean(a: Array) -> float:
	if a.is_empty():
		return 0.0
	var s := 0.0
	for v in a:
		s += float(v)
	return s / a.size()


static func _last_fatigue(history: Array) -> bool:
	return not history.is_empty() and bool(history[-1].get("fatigue", false))
