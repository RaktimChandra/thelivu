## End-to-end client run (tools/e2e/run.sh): the real app autoloads against a real API.
## Signs in with a clinic-issued ID + PIN, records two trials and a block event, raises a
## "not feeling well" alert, syncs, then prints RESULT lines the shell script checks.
extends SceneTree

func _initialize() -> void:
	_run.call_deferred()


func _run() -> void:
	var api: Node = root.get_node("Api")
	var store: Node = root.get_node("Store")
	var tel: Node = root.get_node("Telemetry")
	store.set_value("settings.api_base", OS.get_environment("E2E_API"))
	if OS.get_environment("E2E_MODE") == "switch":
		# Patient 1's phone holds an unsent row; patient 2 signs in on the same phone.
		tel.new_session()
		tel.record({"module_id": "d2_sort_deliveries", "module_version": "1.0.0", "theme_id": "post", "level": 2,
			"index": 9, "practice": false, "outcome": "correct", "correct": true, "rt_ms": 800, "t_onset_ms": 0,
			"soft_goal_ms": 2500, "stair_success": true, "scored": true, "n": 1, "n_correct": 1, "stimulus": {}, "response": {}})
		print("RESULT queued_before ", tel.pending_count())
		api.login(OS.get_environment("E2E_ID2"), "1357")
		var r2: Array = await api.login_finished
		await create_timer(4.0).timeout
		var aside: int = Array(DirAccess.get_files_at("user://")).filter(func(f): return str(f).contains("_set_aside_")).size()
		print("RESULT switch_login ", r2[0], " queued_after=", tel.pending_count(), " set_aside=", aside)
		quit(0)
		return
	if OS.get_environment("E2E_MODE") == "privacy":
		# The owner has just published the notice: the app must show it, then send the choice.
		var got: Array = []
		api.fetch_legal(func(ok: bool, notice: Dictionary): got.append([ok, notice]))
		while got.is_empty():
			await create_timer(0.2).timeout
		var notice: Dictionary = got[0][1]
		print("RESULT privacy_notice ", notice.get("language", ""), " ", Privacy.needed())
		Privacy.accept(notice, {"research": true})
		api._busy = false
		api.sync_now()
		await create_timer(5.0).timeout
		print("RESULT privacy_sent ", (store.get_value("privacy.unsent", {}) as Dictionary).is_empty())
		quit(0)
		return
	if OS.get_environment("E2E_MODE") == "after_revoke":
		# Second run on the same phone storage, after the clinic signed out its devices.
		print("RESULT token_before ", api.token() != "")
		api._busy = false
		api.sync_now()
		await create_timer(5.0).timeout
		print("RESULT token_cleared ", api.token() == "")
		quit(0)
		return
	# 1. wrong PIN must fail
	api.login(OS.get_environment("E2E_ID"), "0000")
	var r: Array = await api.login_finished
	print("RESULT wrong_pin ", r[0] == false and r[1] == "wrong")
	# 2. right PIN
	api.login(OS.get_environment("E2E_ID"), OS.get_environment("E2E_PIN"))
	r = await api.login_finished
	print("RESULT login ", r[0], " token=", api.token() != "")
	# 3. queue trials + an event, an alert, a session record, then sync. The session id
	#    starts empty, as after a fresh launch with free play: the app must fill it in.
	tel.session_id = ""
	for i in 2:
		tel.record({"module_id": "d2_sort_deliveries", "module_version": "1.0.0", "theme_id": "post", "level": 2,
			"index": i, "practice": false, "outcome": "correct" if i == 0 else "wrong", "correct": i == 0,
			"rt_ms": 900 + i * 100, "t_onset_ms": 1000 * i, "soft_goal_ms": 2500, "stair_success": i == 0,
			"scored": true, "n": 1, "n_correct": 1 - i, "stimulus": {"parcel": "red"}, "response": {"bin": "a"}})
	tel.event("block", {"module_id": "d2_sort_deliveries", "level": 2, "next_level": 2, "decision": "stay",
		"reason": "hold", "fatigue": false, "accuracy": 0.5, "success_rate": 0.5, "scored": 2})
	root.get_node("App")._count_in_session(3.5, "speed")
	var alerts: Array = store.get_value("alerts", [])
	alerts.append({"at": Time.get_datetime_string_from_system(true) + "Z", "context": "e2e", "kind": "not_well"})
	store.set_value("alerts", alerts)
	api._busy = false
	api.sync_now()
	await create_timer(6.0).timeout
	print("RESULT queues_empty ", tel.pending_count() == 0)
	print("RESULT alert_synced ", bool((store.get_value("alerts", []) as Array)[-1].get("synced", false)))
	print("RESULT override_level ", store.override_for("d2_sort_deliveries").get("level", -1))
	quit(0)
