class_name Reminders
extends RefCounted
## Daily reminder (GAP G-007): one gentle notification at the time the patient
## chose, skipped on days the session is already done. Off until the patient turns
## it on in Settings; Android 13+ asks for permission at that moment, never at start.
##
## The notification itself comes from the Android add-on "ThelivuReminders"
## (android/reminders, added by addons/thelivu_reminders in a gradle export). In a
## build without it (the current demo APK, the web build, tests) available() is
## false and Settings says so; everything else in the app works the same.
## The notification text says only "time for today's session": nothing about the
## patient, their illness or their results is ever shown on the lock screen.

const SINGLETON := "ThelivuReminders"
const DEFAULT_TIME := "18:00"


static func available() -> bool:
	return Engine.has_singleton(SINGLETON)


static func is_on() -> bool:
	return bool(Store.settings().get("reminder_on", false))


## "HH:MM", the patient's choice (or the clinic's default).
static func time_text() -> String:
	var t := str(Store.settings().get("reminder_time", DEFAULT_TIME))
	return t if parse(t).size() == 2 else DEFAULT_TIME


## [hour, minute], or [] when not a valid time.
static func parse(t: String) -> Array:
	var parts := t.strip_edges().split(":")
	if parts.size() != 2 or not parts[0].is_valid_int() or not parts[1].is_valid_int():
		return []
	var h := int(parts[0])
	var m := int(parts[1])
	return [h, m] if h >= 0 and h <= 23 and m >= 0 and m <= 59 else []


## The time moved by `minutes` (wraps round midnight), in 15-minute steps.
static func shifted(t: String, minutes: int) -> String:
	var hm := parse(t)
	if hm.is_empty():
		hm = parse(DEFAULT_TIME)
	var total := posmod(int(hm[0]) * 60 + int(hm[1]) + minutes, 24 * 60)
	total = int(round(total / 15.0)) * 15 % (24 * 60)
	return "%02d:%02d" % [total / 60, total % 60]


## Saves the choice and sets (or removes) the phone's daily alarm.
static func set_reminder(on: bool, time := "") -> void:
	var s := Store.settings()
	s["reminder_on"] = on
	if time != "" and parse(time).size() == 2:
		s["reminder_time"] = time
	Store.save()
	apply()
	if on and available() and not Engine.get_singleton(SINGLETON).notificationsAllowed():
		Engine.get_singleton(SINGLETON).requestPermission()


## Sends the current choice and today's wording (patient's language) to Android.
static func apply() -> void:
	if not available():
		return
	var hm := parse(time_text())
	Engine.get_singleton(SINGLETON).configure(is_on(), int(hm[0]), int(hm[1]),
		I18n.t("reminder.title"), I18n.t("reminder.body"), I18n.t("reminder.channel"))
	if Store.day().get("complete", false):
		Engine.get_singleton(SINGLETON).markDoneToday()


## Today's session is done: no reminder today.
static func mark_done_today() -> void:
	if available():
		Engine.get_singleton(SINGLETON).markDoneToday()


## Whether Android shows the app's notifications (true where it cannot be checked).
static func allowed() -> bool:
	return not available() or bool(Engine.get_singleton(SINGLETON).notificationsAllowed())


## Battery savers (GAP G-008): Xiaomi, Vivo, Oppo, Realme and others stop the
## alarms of "optimised" apps, so reminders may not arrive. True where it cannot be
## checked (no add-on) or the app is already exempt.
static func battery_ok() -> bool:
	return not available() or bool(Engine.get_singleton(SINGLETON).batteryUnrestricted())


## Opens the phone's list where Thelivu can be exempted. False if it could not.
static func open_battery_settings() -> bool:
	return available() and bool(Engine.get_singleton(SINGLETON).openBatterySettings())


## The words for this phone's maker, if it is one known to stop apps.
static func maker_hint_key() -> String:
	var m := OS.get_model_name().to_lower() + " " + OS.get_name().to_lower()
	for maker in ["xiaomi", "redmi", "poco", "vivo", "iqoo", "oppo", "realme", "oneplus", "samsung", "huawei", "honor"]:
		if m.contains(maker):
			return "battery.maker." + {"redmi": "xiaomi", "poco": "xiaomi", "iqoo": "vivo", "honor": "huawei"}.get(maker, maker)
	return "battery.maker.other"
