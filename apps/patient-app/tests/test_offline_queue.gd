## Offline queue limits (GAP G-009), the update-required notice (G-005), the
## request headers (G-005, G-010) and the credits screen (G-025).
extends Node


func _swap_out(paths: Array) -> Dictionary:
	var saved := {}
	for p in paths:
		saved[p] = FileAccess.get_file_as_string(p) if FileAccess.file_exists(p) else null
		if FileAccess.file_exists(p):
			DirAccess.remove_absolute(p)
	return saved


func _restore(saved: Dictionary) -> void:
	for p in saved:
		if saved[p] == null:
			if FileAccess.file_exists(p):
				DirAccess.remove_absolute(p)
		else:
			var f := FileAccess.open(p, FileAccess.WRITE)
			f.store_string(saved[p])
			f.close()


func _clear_archives() -> void:
	if DirAccess.dir_exists_absolute(Telemetry.ARCHIVE_DIR):
		for f in DirAccess.get_files_at(Telemetry.ARCHIVE_DIR):
			DirAccess.remove_absolute(Telemetry.ARCHIVE_DIR + "/" + f)


func test_overflow_is_archived_and_restored_in_order(t) -> void:
	var saved := _swap_out([Telemetry.QUEUE_PATH, Telemetry.EVENTS_PATH])
	_clear_archives()
	var f := FileAccess.open(Telemetry.QUEUE_PATH, FileAccess.WRITE)
	for i in 250:
		f.store_line(JSON.stringify({"event_id": "e%03d" % i, "n": i}))
	f.close()
	t.eq(Telemetry.archive_overflow(Telemetry.QUEUE_PATH, 100), 150, "the oldest rows beyond the limit move out")
	t.eq(Telemetry.pending_count(), 100, "the live queue keeps the newest 100")
	t.eq(Telemetry.archived_count(), 150, "nothing is lost: 150 rows in the archive")
	t.check(Telemetry.backlog_large(), "an archive means the patient is asked to get online")
	var first: Variant = JSON.parse_string(FileAccess.get_file_as_string(Telemetry.QUEUE_PATH).split("\n")[0])
	t.eq(int(first.n), 150, "the live queue starts after the archived rows")
	t.check(not Telemetry.restore_archive(), "an archive waits until the live queue is sent")
	f = FileAccess.open(Telemetry.QUEUE_PATH, FileAccess.WRITE)   # the live queue was sent
	f.close()
	t.check(Telemetry.restore_archive(), "then the archive comes back")
	var back := FileAccess.get_file_as_string(Telemetry.QUEUE_PATH).split("\n", false)
	t.eq(back.size(), 150, "all archived rows are back in the queue")
	t.eq(int(JSON.parse_string(back[0]).n), 0, "in their original order")
	t.eq(Telemetry.archived_count(), 0, "and the archive file is gone")
	t.check(not Telemetry.backlog_large(), "no warning once the backlog is small")
	t.eq(Telemetry.archive_overflow(Telemetry.QUEUE_PATH, 1000), 0, "nothing moves below the limit")
	_clear_archives()
	_restore(saved)


func test_update_notice(t) -> void:
	Store.set_value("update.min_version", "", false)
	Api.note_version_answer(426, {"min_app_version": "0.3.9"})
	t.eq(Api.update_required(), "0.3.9", "a 426 answer is remembered")
	Api.note_version_answer(500, null)
	t.eq(Api.update_required(), "0.3.9", "a server error says nothing about the version")
	Api.note_version_answer(200, {})
	t.eq(Api.update_required(), "", "any normal answer clears it (the minimum was lowered, or the app updated)")
	t.check(I18n.t("signin.update") != "signin.update", "the sign-in screen has words for it")


func test_headers_carry_version_and_clock(t) -> void:
	var h := Api.headers("tok")
	var joined := "\n".join(h)
	t.check(joined.contains("X-Thelivu-App: " + AppConfig.APP_VERSION), "app version")
	t.check(joined.contains("Authorization: Bearer tok"), "token")
	var clock := ""
	for line in h:
		if line.begins_with("X-Thelivu-Device-Time: "):
			clock = line.trim_prefix("X-Thelivu-Device-Time: ")
	t.check(clock.ends_with("Z") and abs(Time.get_unix_time_from_datetime_string(clock) - Time.get_unix_time_from_system()) < 5, "phone clock in UTC")
	t.check(not "\n".join(Api.headers()).contains("Authorization"), "no token header when signed out")


func test_credits_name_every_licence(t) -> void:
	var text := ""
	for k in ["credits.pictures", "credits.fonts", "credits.engine"]:
		text += I18n.t(k)
	for must in ["Twemoji", "CC-BY 4.0", "SIL Open Font License", "Godot", "MIT"]:
		t.check(text.contains(must), "credits mention " + must)
	t.check(Engine.get_license_text().contains("Permission is hereby granted"), "the engine's own notice is available to show")
