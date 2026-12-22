## Local persistent state (offline-first). One JSON document, written atomically.
##
## Production note: on Android the encryption key moves to the Android Keystore
## through a plugin (ADR-0007). Here the file is encrypted with a per-install key
## so data is not readable as plain text on the device.
extends Node

const STATE_PATH := "user://thelivu_state.dat"
const KEY_PATH := "user://thelivu_key.dat"
## v2 (Dec 2026): block-based adaptation, readiness, strategy and transfer logs.
const STATE_VERSION := 2

var _state: Dictionary = {}
var _key := ""


func _ready() -> void:
	_key = _load_or_create_key()
	_state = _read()
	if _state.is_empty() or int(_state.get("version", 0)) != STATE_VERSION:
		_state = _defaults()
		save()


func _defaults() -> Dictionary:
	return {
		"version": STATE_VERSION,
		"profile": {"patient_id": "", "display_name": "", "language": "", "clinic_id": "", "signed_in": false,
			"readiness": {}},
		"settings": {
			"text_scale": 1.0, "high_contrast": false, "sound": true, "voice": true,
			"captions": false, "reading_support": false,
			"reminder_on": false, "reminder_time": "18:00", "read_aloud": false,
			"adapt": {},     # clinic overrides of AppConfig.ADAPT (ADR-0008)
			"session_budget_min": AppConfig.SESSION_BUDGET_MIN,
			"block_games": AppConfig.SESSION_BLOCK_GAMES,
			"rest_seconds": AppConfig.REST_SECONDS,
			"complete_min_minutes": AppConfig.COMPLETE_MIN_MINUTES,
			"complete_min_games": AppConfig.COMPLETE_MIN_GAMES,
		},
		"modules": {},       # module_id -> {level, theme, blocks:[...], plays, last_result, last_decision}
		"overrides": {},     # module_id -> clinician difficulty override (see apply_override)
		"days": {},          # "YYYY-MM-DD" -> {signed_in, minutes, games, complete}
		"domain_minutes": {},# "YYYY-MM-DD" -> {domain: minutes} (older saves: "YYYY-Www")
		"session": {},       # in-progress session (resumable)
		"alerts": [],
		"strategy": [],      # [{module_id, answer, at}]  (client C11, ADR-0009)
		"transfer": [],      # [{module_id, rating, at}]  (client C4/C12, ADR-0009)
	}


# ---------------------------------------------------------------- access
func get_value(path: String, default: Variant = null) -> Variant:
	var node: Variant = _state
	for part in path.split("."):
		if typeof(node) != TYPE_DICTIONARY or not (node as Dictionary).has(part):
			return default
		node = node[part]
	return node


func set_value(path: String, value: Variant, persist := true) -> void:
	var parts := path.split(".")
	var node: Dictionary = _state
	for i in parts.size() - 1:
		if not node.has(parts[i]) or typeof(node[parts[i]]) != TYPE_DICTIONARY:
			node[parts[i]] = {}
		node = node[parts[i]]
	node[parts[-1]] = value
	if persist:
		save()


func settings() -> Dictionary:
	return _state["settings"]


func module_state(module_id: String) -> Dictionary:
	var mods: Dictionary = _state["modules"]
	if not mods.has(module_id):
		mods[module_id] = {"level": -1, "theme": "", "blocks": [], "plays": 0, "last_result": {}, "last_decision": {}}
	return mods[module_id]


## Clinician override (startup requirement R16). Keys: level, locked, floor, ceiling, goal_scale.
func override_for(module_id: String) -> Dictionary:
	return (_state["overrides"] as Dictionary).get(module_id, {})


func apply_override(module_id: String, override: Dictionary) -> void:
	(_state["overrides"] as Dictionary)[module_id] = override
	if override.has("level"):
		module_state(module_id)["level"] = int(override["level"])
	save()


# ---------------------------------------------------------------- daily tracking
static func today_key() -> String:
	return Time.get_date_string_from_system()


## The phone's local calendar date `days_ago` days back ("YYYY-MM-DD"). Days are
## always counted in local time: Time.get_date_string_from_unix_time() alone is
## UTC, which in India is still "yesterday" until 05:30.
static func local_date(days_ago := 0) -> String:
	return Time.get_date_string_from_unix_time(_local_unix() - days_ago * 86400)


## 0 = Sunday … 6 = Saturday, local time, `days_ago` days back.
static func local_weekday(days_ago := 0) -> int:
	return int(Time.get_date_dict_from_unix_time(_local_unix() - days_ago * 86400).weekday)


static func _local_unix() -> int:
	return int(Time.get_unix_time_from_system()) + int(Time.get_time_zone_from_system().get("bias", 0)) * 60


func day() -> Dictionary:
	var days: Dictionary = _state["days"]
	var k := today_key()
	if not days.has(k):
		days[k] = {"signed_in": false, "minutes": 0.0, "games": 0, "complete": false}
	return days[k]


func add_domain_minutes(domain: String, minutes: float, date_key := "") -> void:
	var all: Dictionary = _state["domain_minutes"]
	var k := date_key if date_key != "" else today_key()
	if not all.has(k):
		all[k] = {}
	all[k][domain] = float(all[k].get(domain, 0.0)) + minutes
	# Keep about two months of daily totals; older days are not shown anywhere.
	if all.size() > 70:
		var keys := all.keys()
		keys.sort()
		for old_key in keys.slice(0, keys.size() - 70):
			all.erase(old_key)
	save()


## Minutes per domain over the last 7 days, today included: the same "this week"
## as the day dots on Home, so the two never disagree.
func week_domain_minutes() -> Dictionary:
	var all: Dictionary = _state["domain_minutes"]
	var out := {}
	for i in 7:
		var day_mins: Dictionary = all.get(local_date(i), {})
		for d in day_mins:
			out[d] = float(out.get(d, 0.0)) + float(day_mins[d])
	return out


# ---------------------------------------------------------------- persistence
func save() -> void:
	var tmp := STATE_PATH + ".tmp"
	var f := FileAccess.open_encrypted_with_pass(tmp, FileAccess.WRITE, _key)
	if f == null:
		push_error("Store: cannot write state (%s)" % FileAccess.get_open_error())
		return
	f.store_string(JSON.stringify(_state))
	f.close()
	DirAccess.rename_absolute(ProjectSettings.globalize_path(tmp), ProjectSettings.globalize_path(STATE_PATH))


func reset() -> void:
	_state = _defaults()
	save()


func _read() -> Dictionary:
	if not FileAccess.file_exists(STATE_PATH):
		return {}
	var f := FileAccess.open_encrypted_with_pass(STATE_PATH, FileAccess.READ, _key)
	if f == null:
		push_warning("Store: state unreadable, starting fresh")
		return {}
	var parsed: Variant = JSON.parse_string(f.get_as_text())
	return parsed if typeof(parsed) == TYPE_DICTIONARY else {}


func _load_or_create_key() -> String:
	if FileAccess.file_exists(KEY_PATH):
		var f := FileAccess.open(KEY_PATH, FileAccess.READ)
		if f:
			return f.get_as_text()
	var crypto := Crypto.new()
	var key := crypto.generate_random_bytes(32).hex_encode()
	var w := FileAccess.open(KEY_PATH, FileAccess.WRITE)
	if w:
		w.store_string(key)
	return key
