## Everything a game module may use. Modules never reach into the app directly,
## which is what keeps them swappable and testable (ADR-0002).
class_name GameContext
extends RefCounted

var manifest: Dictionary
var module_id := ""
var module_version := ""
var dir := ""
var levels: Array = []
var practice := false
var n_trials := 10
var theme: ThemePack
## Fixed for the whole block (ADR-0008). The app decides the next level after the block.
var level := 1
var rng := RandomNumberGenerator.new()
## Scales every time limit: clinician setting (R16) x motor baseline from the readiness check (C9).
var goal_scale := 1.0
## Captions for spoken material (readiness check: hearing).
var captions := false
## Picture-and-voice first where a task allows (readiness check: reading).
var reading_support := false


static func create(id: String, practice_mode: bool, theme_id := "", start_level := -1) -> GameContext:
	var c := GameContext.new()
	c.manifest = Modules.get_manifest(id)
	c.module_id = id
	c.module_version = str(c.manifest.version)
	c.dir = c.manifest.dir
	c.levels = Modules.levels(id)
	c.practice = practice_mode
	c.n_trials = int(c.manifest.trials.practice if practice_mode else c.manifest.trials.main)
	c.theme = Modules.theme_pack(id, theme_id)
	var n := maxi(1, c.levels.size())
	var lvl := start_level if start_level >= 1 else int(c.manifest.get("start_level", 1))
	var o := Store.override_for(id)
	if practice_mode:
		lvl = clampi(mini(lvl, int(c.manifest.get("practice_level", 1))), 1, n)
	else:
		var lo := clampi(int(o.get("floor", 1)), 1, n)
		var hi := clampi(int(o.get("ceiling", n)), lo, n)
		lvl = clampi(int(o.level) if bool(o.get("locked", false)) and o.has("level") else lvl, lo, hi)
	c.level = lvl
	# A task whose block length is itself a difficulty variable puts "trials" in its level rows.
	if not practice_mode and c.params().has("trials"):
		c.n_trials = int(c.params().trials)
	var motor := float(Store.get_value("profile.readiness.motor_factor", 1.0))
	c.goal_scale = float(o.get("goal_scale", 1.0)) * clampf(motor, 1.0, 1.6)
	c.captions = bool(Store.settings().get("captions", false))
	c.reading_support = bool(Store.settings().get("reading_support", false))
	c.rng.randomize()
	return c


func params(lv: int = -1) -> Dictionary:
	if levels.is_empty():
		return {}
	return levels[clampi((level if lv < 1 else lv) - 1, 0, levels.size() - 1)]


## Module string: "<module_id>.<key>", falling back to a global key.
func t(key: String, vars: Dictionary = {}) -> String:
	var k := "%s.%s" % [module_id, key]
	return I18n.t(k, vars) if I18n.has(k) else I18n.t(key, vars)


func list(key: String) -> Array:
	var k := "%s.%s" % [module_id, key]
	var v := I18n.list(k)
	return v if not v.is_empty() else I18n.list(key)


func pick(arr: Array) -> Variant:
	return arr[rng.randi_range(0, arr.size() - 1)]


func shuffled(arr: Array) -> Array:
	var a := arr.duplicate()
	for i in range(a.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp: Variant = a[i]
		a[i] = a[j]
		a[j] = tmp
	return a
