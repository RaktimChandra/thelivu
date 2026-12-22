## End-to-end: boot the shell, visit every screen, and let every module play
## itself through a full block (fast-forwarded) to prove the loop never stalls.
extends Node

signal done
var _async := {"test_every_module_completes": true, "test_shell_screens": true}


func is_async(name: String) -> bool:
	return _async.has(name)


func test_shell_screens(t) -> void:
	var main: Control = load("res://shell/boot.tscn").instantiate()
	get_tree().root.add_child(main)
	await get_tree().process_frame
	for s in ["language", "signin", "home", "library", "progress", "settings", "safety", "session_done", "readiness", "daily_life", "privacy"]:
		App.go(s)
		await get_tree().process_frame
		await get_tree().process_frame
		t.check(main.get("_current") != null and main._current.screen_name == s, "screen %s shown" % s)
	# Android Back: never closes the app by itself; on home the first press only shows a hint
	t.check(not bool(ProjectSettings.get_setting("application/config/quit_on_go_back", true)), "Back does not quit the app directly")
	App.go("home")
	await get_tree().process_frame
	await get_tree().process_frame
	var before: int = main._current.get_child_count()
	main._current.on_back()
	t.check(main._current.get_child_count() == before + 1 and main._current.screen_name == "home", "first Back on home shows the hint and stays")
	# Going to the background during play pauses the game once (no double overlay)
	App.go("game", {"module_id": "d2_sort_deliveries", "level": 1})
	for i in 4:
		await get_tree().process_frame
	var g = main._current
	if g.get("_phase") != "play" and g.has_method("_begin"):
		g._begin(false)
		for i in 3:
			await get_tree().process_frame
	if g.get("_phase") == "play":
		main._notification(NOTIFICATION_APPLICATION_PAUSED)
		main._notification(NOTIFICATION_APPLICATION_FOCUS_OUT)
		t.check(get_tree().paused and g.get("_pause_layer") != null, "backgrounding pauses the game")
		g._pause(false)
		t.check(not get_tree().paused, "resume after backgrounding")
	else:
		t.check(false, "game reached play phase for the background test (phase %s)" % str(g.get("_phase")))
	main.queue_free()
	await get_tree().process_frame
	done.emit()


func test_every_module_completes(t) -> void:
	Engine.time_scale = 20.0
	for m in Modules.all(true):
		var g := Modules.instantiate(m.id)
		var holder := Control.new()
		holder.size = Vector2(720, 1100)
		get_tree().root.add_child(holder)
		holder.add_child(g)
		var ctx := GameContext.create(m.id, false)
		g.setup(ctx)
		g.play_demo(holder)        # self-play
		g.ctx.n_trials = 12
		var finished := false
		var start := Time.get_ticks_msec()
		while Time.get_ticks_msec() - start < 60000:   # generous: a busy machine gives fewer frames
			await get_tree().process_frame
			if g._index >= 12:
				finished = true
				break
		t.check(finished, "%s self-played 12 trials (got %d)" % [m.id, g._index])
		var r := g.result()
		t.check(r.trials >= 12, "%s result counted trials" % m.id)
		holder.queue_free()
	Engine.time_scale = 1.0
	t.check(Media.missing.is_empty(), "every picture asked for while playing exists: missing %s" % str(Media.missing))
	done.emit()


func test_session_flow(t) -> void:
	_async["test_session_flow"] = true
	Store.reset()
	App.prepare_demo_profile("en")
	var main: Control = load("res://shell/boot.tscn").instantiate()
	get_tree().root.add_child(main)
	await get_tree().process_frame
	App.start_session()
	await get_tree().process_frame
	await get_tree().process_frame
	t.check(App.in_session, "session started")
	t.eq(main._current.screen_name, "game", "session opens the first game")
	var first: String = main._current.module_id
	var plays_before := int(Store.module_state(first).plays)   # the demo profile has history
	t.eq(Modules.get_manifest(first).domain, App.engine.focus_domain, "first game is in the focus domain")
	# Finish the game with a fake on-target result and continue.
	var r := {"module_id": first, "domain": "speed", "practice": false, "trials": 16, "correct": 12, "omissions": 1,
		"commissions": 3, "accuracy": 0.75, "rt_median_ms": 3200, "success_rate": 0.78, "level": 2, "level_start": 2,
		"level_end": 2, "level_max": 10, "active_ms": 300000, "seq": [], "theme_id": "bus", "module_version": "1.0.0",
		"scored": 16, "scored_accuracy": 0.8, "fatigue": false, "first_half": 0.8, "second_half": 0.75, "measures": {}}
	Bus.game_finished.emit(first, r)
	App.continue_session(r)
	await get_tree().process_frame
	await get_tree().process_frame
	t.eq(main._current.screen_name, "rest", "rest between games")
	var nxt: String = main._current.params.get("next", "")
	t.check(Modules.has(nxt), "rest knows the next game (%s)" % nxt)
	t.check(int(Store.module_state(first).plays) == plays_before + 1, "play counted")
	t.check(float(Store.day().minutes) >= 5.0, "minutes added to today")
	main._current._go()
	await get_tree().process_frame
	await get_tree().process_frame
	t.eq(main._current.screen_name, "game", "next game opens after rest")
	App.finish_session()
	await get_tree().process_frame
	await get_tree().process_frame
	t.eq(main._current.screen_name, "session_done", "session done screen")
	main.queue_free()
	await get_tree().process_frame
	done.emit()
