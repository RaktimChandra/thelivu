## Screen-reader check (GAP G-016): every button a patient can press on every
## screen, and in every game's instructions and first trial, has a name that can
## be read aloud. Godot 4.5 has no TalkBack support on Android yet, so the app
## reads names itself ("Read buttons aloud"); these names are what it reads.
extends Node

signal done
var _async := {"test_every_screen_button_has_a_name": true, "test_every_game_button_has_a_name": true}


func is_async(name: String) -> bool:
	return _async.has(name)


func _describe(list: Array) -> String:
	return ", ".join(list.map(func(b): return "%s (%s)" % [b.name, b.get_class()]))


func test_every_screen_button_has_a_name(t) -> void:
	var main: Control = load("res://shell/boot.tscn").instantiate()
	get_tree().root.add_child(main)
	await get_tree().process_frame
	for s in ["language", "signin", "home", "library", "progress", "settings", "safety", "session_done", "readiness", "daily_life", "privacy", "credits"]:
		App.go(s)
		await get_tree().process_frame
		await get_tree().process_frame
		var bad := Access.unnamed_buttons(main._current)
		t.check(bad.is_empty(), "screen %s: buttons without a name: %s" % [s, _describe(bad)])
	main.queue_free()
	await get_tree().process_frame
	done.emit()


func test_every_game_button_has_a_name(t) -> void:
	var main: Control = load("res://shell/boot.tscn").instantiate()
	get_tree().root.add_child(main)
	await get_tree().process_frame
	for m in Modules.all(true):
		App.go("game", {"module_id": m.id, "level": 1})
		for i in 3:
			await get_tree().process_frame
		var g: Node = main._current
		var bad := Access.unnamed_buttons(g)
		t.check(bad.is_empty(), "%s instructions: buttons without a name: %s" % [m.id, _describe(bad)])
		if g.has_method("_begin") and str(g.get("_phase")) != "play":
			g._begin(false)
			for i in 3:
				await get_tree().process_frame
			bad = Access.unnamed_buttons(g)
			t.check(bad.is_empty(), "%s first trial: buttons without a name: %s" % [m.id, _describe(bad)])
	App.go("home")
	await get_tree().process_frame
	main.queue_free()
	await get_tree().process_frame
	done.emit()


func test_read_aloud_is_off_by_default_and_names_resolve(t) -> void:
	var s := Store.settings()
	var saved: Variant = s.get("read_aloud")
	s.erase("read_aloud")
	t.check(not bool(Store.settings().get("read_aloud", false)), "read-aloud is off until chosen")
	var b := Button.new()
	b.text = "Start"
	t.eq(Access.name_of(b), "Start", "a button's text is its name")
	var icon := Button.new()
	var l := Label.new()
	l.text = "Next"
	icon.add_child(l)
	t.eq(Access.name_of(icon), "Next", "an icon button is named by the label inside it")
	icon.accessibility_name = "Go on"
	t.eq(Access.name_of(icon), "Go on", "an explicit accessibility name wins")
	b.free()
	icon.free()
	if saved != null:
		s["read_aloud"] = saved
