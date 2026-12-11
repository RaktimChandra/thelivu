## Daily reminder settings (GAP G-007). The Android add-on itself is compiled in CI
## (android/reminders); here: the time arithmetic, the saved choice, and that a build
## without the add-on still works and says so.
extends Node


func test_time_parsing_and_steps(t) -> void:
	t.eq(Reminders.parse("18:00"), [18, 0], "a valid time")
	t.eq(Reminders.parse("24:00"), [], "hour out of range")
	t.eq(Reminders.parse("7:5x"), [], "not a number")
	t.eq(Reminders.shifted("18:00", -15), "17:45", "earlier by 15 minutes")
	t.eq(Reminders.shifted("23:45", 15), "00:00", "wraps round midnight")
	t.eq(Reminders.shifted("00:00", -15), "23:45", "and backwards")
	t.eq(Reminders.shifted("09:07", 15), "09:15", "snaps to a 15-minute step")
	t.eq(Reminders.shifted("junk", 0), "18:00", "a broken value falls back to the default")


func test_choice_is_saved_and_off_by_default(t) -> void:
	var s := Store.settings()
	var saved := [s.get("reminder_on"), s.get("reminder_time")]
	s.erase("reminder_on")
	s.erase("reminder_time")
	t.check(not Reminders.is_on(), "off until the patient turns it on")
	t.eq(Reminders.time_text(), "18:00", "default time")
	Reminders.set_reminder(true, "07:30")
	t.check(Reminders.is_on(), "turned on")
	t.eq(Reminders.time_text(), "07:30", "time kept")
	Reminders.set_reminder(true, "99:99")
	t.eq(Reminders.time_text(), "07:30", "an invalid time is ignored")
	t.check(not Reminders.available(), "no Android add-on in the test build")
	t.check(Reminders.allowed(), "and nothing is reported as blocked")
	s["reminder_on"] = saved[0] if saved[0] != null else false
	s["reminder_time"] = saved[1] if saved[1] != null else "18:00"
	Store.save()


func test_words_exist_in_every_language(t) -> void:
	for code in I18n.SUPPORTED:
		var d: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://locales/%s.json" % code))
		for k in ["reminder.title", "reminder.body", "reminder.channel", "settings.reminder", "settings.reminder_time"]:
			t.check(d.has(k) and str(d[k]) != "", "%s has %s" % [code, k])
		t.check(not str(d.get("reminder.body", "")).to_lower().contains("schizo"), "the lock-screen text never names an illness (%s)" % code)


func test_battery_saver_guidance(t) -> void:
	t.check(Reminders.battery_ok(), "nothing to warn about without the add-on")
	t.check(not Reminders.open_battery_settings(), "and nothing to open")
	t.check(Reminders.maker_hint_key().begins_with("battery.maker."), "a hint for the phone's maker")
	for code in I18n.SUPPORTED:
		var d: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://locales/%s.json" % code))
		for k in ["battery.note", "battery.open", "battery.maker.xiaomi", "battery.maker.vivo", "battery.maker.oppo", "battery.maker.samsung", "battery.maker.other"]:
			t.check(d.has(k), "%s has %s" % [code, k])
