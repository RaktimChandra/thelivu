## Module contract tests: registry health, manifests, level tables, themes, and the
## client-spec rules that apply to every official task (THL-DES-001):
##   C1 distinct primary targets · C5 one difficulty variable per level step ·
##   C11 strategy prompt · C4 transfer activity · C13 common specification fields.
extends Node

const SPEC_FIELDS := ["primary_target", "secondary_demands", "measures", "difficulty_variable_order", "accessibility"]


func _official() -> Array:
	return Modules.all().filter(func(m): return m.get("status", "official") != "archived")


func test_registry_healthy(t) -> void:
	t.check(Modules.errors().is_empty(), "registry errors: %s" % str(Modules.errors()))
	t.check(Modules.all(true).size() >= Modules.all().size(), "archived modules load too")
	for m in Modules.all(true):
		if m.get("status") == "archived":
			t.check(not (m in Modules.all()), "%s hidden from patients" % m.id)


func test_levels_and_themes(t) -> void:
	for m in Modules.all(true):
		var lv := Modules.levels(m.id)
		t.check(lv.size() >= 3, "%s has at least 3 levels" % m.id)
		var keys := _keys(lv[0]) if not lv.is_empty() else []
		for row in lv:
			t.eq(_keys(row), keys, "%s: every level row has the same fields" % m.id)
		for th in m.themes:
			var tp := Modules.theme_pack(m.id, th)
			t.check(tp.data.has("name"), "%s theme %s has a name" % [m.id, th])
		t.check(Modules.instantiate(m.id) != null, "%s instantiates" % m.id)


## Client rule C5: change one difficulty variable at a time.
func test_one_variable_per_level(t) -> void:
	for m in _official():
		if not m.has("difficulty_variable_order"):
			continue
		var lv := Modules.levels(m.id)
		for i in range(1, lv.size()):
			var changed := _keys(lv[i]).filter(func(k): return lv[i][k] != lv[i - 1][k])
			t.eq(changed.size(), 1, "%s level %d -> %d changes %s" % [m.id, i, i + 1, str(changed)])


## Client rules C1, C4, C11, C13 for every official task that follows the 2026-12 spec.
func test_client_spec_fields(t) -> void:
	var targets := {}
	for m in _official():
		if not m.has("primary_target"):
			continue
		for f in SPEC_FIELDS:
			t.check(m.has(f), "%s manifest has %s" % [m.id, f])
		t.check(not targets.has(m.primary_target), "%s primary target is distinct (C1)" % m.id)
		targets[m.primary_target] = m.id
		for code in ["en", "ta", "hi"]:
			var d: Variant = JSON.parse_string(FileAccess.get_file_as_string("%s/i18n/%s.json" % [m.dir, code]))
			for k in ["strategy", "transfer_title", "transfer_steps"]:
				t.check(typeof(d) == TYPE_DICTIONARY and d.has(k), "%s/%s has %s" % [m.id, code, k])


## Interface difficulty must never be a level variable (client rule C2).
func test_no_interface_difficulty(t) -> void:
	for m in _official():
		if not m.has("primary_target"):
			continue
		var lv := Modules.levels(m.id)
		if lv.is_empty():
			continue
		for k in _keys(lv[0]):
			t.check(not (k in ["font", "font_size", "target_size", "button_size", "text_size"]), "%s varies '%s' (interface, not cognition)" % [m.id, k])


func _keys(row: Dictionary) -> Array:
	var k := row.keys().filter(func(x): return not str(x).begins_with("_"))
	k.sort()
	return k


## The client's 21 tasks: exactly one official module per task, 1.A to 7.C, each with
## the full specification fields.
func test_all_21_client_tasks(t) -> void:
	var seen := {}
	for m in _official():
		t.check(m.has("client_task"), "%s names its client task" % m.id)
		t.check(m.has("primary_target"), "%s follows the 2026-12 spec" % m.id)
		t.check(not seen.has(m.get("client_task", "")), "%s: one module per client task" % m.id)
		seen[m.get("client_task", "")] = m.id
	for d in range(1, 8):
		for letter in ["A", "B", "C"]:
			t.check(seen.has("%d.%s" % [d, letter]), "client task %d.%s is built" % [d, letter])
	t.eq(_official().size(), 21, "21 official tasks")
