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
	# 1. wrong PIN must fail
	api.login(OS.get_environment("E2E_ID"), "0000")
	var r: Array = await api.login_finished
	print("RESULT wrong_pin ", r[0] == false and r[1] == "wrong")
	# 2. right PIN
	api.login(OS.get_environment("E2E_ID"), OS.get_environment("E2E_PIN"))
	r = await api.login_finished
	print("RESULT login ", r[0], " token=", api.token() != "")
	# 3. queue trials + an event, an alert, then sync
	tel.new_session()
	for i in 2:
		tel.record({"module_id": "d2_sort_deliveries", "module_version": "1.0.0", "theme_id": "post", "level": 2,
			"index": i, "practice": false, "outcome": "correct" if i == 0 else "wrong", "correct": i == 0,
			"rt_ms": 900 + i * 100, "t_onset_ms": 1000 * i, "soft_goal_ms": 2500, "stair_success": i == 0,
			"scored": true, "n": 1, "n_correct": 1 - i, "stimulus": {"parcel": "red"}, "response": {"bin": "a"}})
	tel.event("block", {"module_id": "d2_sort_deliveries", "level": 2, "next_level": 2, "decision": "stay",
		"reason": "hold", "fatigue": false, "accuracy": 0.5, "success_rate": 0.5, "scored": 2})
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
