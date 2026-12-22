## Thelivu API client (contracts/openapi.yaml, v2).
##
## Base URL: the project setting "thelivu/api_base" (set per build; empty = offline
## demo build). Only a build without one takes an address typed by clinic staff in
## Settings (store key settings.api_base).
## Everything the patient does works offline first; this client only signs in and
## then, whenever there is a network, uploads queued trials and events, pending
## "not feeling well" alerts and the app's own error reports (scrubbed, no
## identity: ErrorLog), and fetches clinician difficulty overrides.
##
## The access token is kept in the app's private storage (user://), never logged.
extends Node

signal login_finished(ok: bool, reason: String)
signal synced(ok: bool)

const SYNC_EVERY_S := 120.0

var _timer: Timer
var _busy := false
var errors := ErrorLog.new()


func _ready() -> void:
	OS.add_logger(errors)
	_timer = Timer.new()
	_timer.wait_time = SYNC_EVERY_S
	_timer.autostart = true
	_timer.timeout.connect(sync_now)
	add_child(_timer)
	sync_now.call_deferred()


func base_url() -> String:
	var b := built_in_base()
	if b == "":
		b = str(Store.get_value("settings.api_base", ""))
	return b.strip_edges().trim_suffix("/")


## The server address built into this build ("" in the offline demo build). When a
## build has one it always wins: an address typed on the phone is used only by a
## build without one, so nobody holding a patient's phone can point it, and its
## sign-in token, at another server.
func built_in_base() -> String:
	return str(ProjectSettings.get_setting("thelivu/api_base", "")).strip_edges()


## Clinic staff may type the server address only in a build without one, and only
## while no one is signed in to a server (to change server, sign out first).
func address_editable() -> bool:
	return built_in_base() == "" and token() == ""


## Save a typed server address. Any sign-in token is dropped with it: a token is
## only ever sent to the server that issued it.
func set_typed_base(address: String) -> void:
	Store.set_value("settings.api_base", address.strip_edges(), false)
	Store.set_value("auth.token", "", false)
	Store.set_value("auth.expires_at", 0)


## Headers every request carries: the app version, so the server can ask an old app
## to update (GAP G-005), and the phone's clock, so it can correct trial times when
## the phone's clock is wrong (GAP G-010).
static func headers(token_value := "") -> PackedStringArray:
	var h := PackedStringArray(["Content-Type: application/json", "X-Thelivu-App: " + AppConfig.APP_VERSION,
		"X-Thelivu-Device-Time: " + Time.get_datetime_string_from_system(true) + "Z"])
	if token_value != "":
		h.append("Authorization: Bearer " + token_value)
	return h


## The server said this app is too old (HTTP 426): the lowest version it serves, or "".
func update_required() -> String:
	return str(Store.get_value("update.min_version", ""))


## Remember (or, on any other answer, forget) that the server wants a newer app.
func note_version_answer(code: int, body: Variant) -> void:
	if code == 426:
		var min_v := str(body.get("min_app_version", "")) if typeof(body) == TYPE_DICTIONARY else ""
		Store.set_value("update.min_version", min_v if min_v != "" else "?")
	elif code >= 200 and code < 500 and update_required() != "":
		Store.set_value("update.min_version", "")


func online_enabled() -> bool:
	return base_url() != ""


func token() -> String:
	var exp := int(Store.get_value("auth.expires_at", 0))
	if exp > 0 and Time.get_unix_time_from_system() > exp:
		return ""
	return str(Store.get_value("auth.token", ""))


func device_id() -> String:
	var d := str(Store.get_value("auth.device_id", ""))
	if d == "":
		d = Telemetry._uuid()
		Store.set_value("auth.device_id", d)
	return d


## Sign in with Thelivu ID and PIN. Emits login_finished(ok, reason):
## reason is "" | "wrong" | "locked" | "offline" | "server".
func login(thelivu_id: String, pin: String) -> void:
	var req := HTTPRequest.new()
	req.timeout = 15.0
	add_child(req)
	req.request_completed.connect(func(result: int, code: int, _h: PackedStringArray, body: PackedByteArray):
		req.queue_free()
		if result != HTTPRequest.RESULT_SUCCESS:
			login_finished.emit(false, "offline")
			return
		note_version_answer(code, JSON.parse_string(body.get_string_from_utf8()) if body.size() > 0 else null)
		if code == 426:
			login_finished.emit(false, "update")
			return
		if code == 200:
			var j: Variant = JSON.parse_string(body.get_string_from_utf8())
			if typeof(j) != TYPE_DICTIONARY or str(j.get("access_token", "")) == "":
				login_finished.emit(false, "server")
				return
			var new_id := str(j.get("patient_id", ""))
			var prev_id := str(Store.get_value("profile.server_patient_id", ""))
			var local_lang := str(Store.get_value("profile.language", ""))
			if prev_id != new_id:
				_start_fresh_for(new_id)
			Store.set_value("auth.token", str(j.access_token), false)
			Store.set_value("auth.expires_at", int(Time.get_unix_time_from_system()) + 29 * 86400, false)
			if str(j.get("display_name", "")) != "":
				Store.set_value("profile.display_name", str(j.display_name), false)
			var lang := language_after_sign_in(prev_id, new_id, local_lang, str(j.get("language", "")))
			if lang != "":
				I18n.set_language(lang)
			Store.save()
			login_finished.emit(true, "")
			sync_now()
		elif code == 401:
			login_finished.emit(false, "wrong")
		elif code == 423 or code == 429:
			login_finished.emit(false, "locked")
		else:
			login_finished.emit(false, "server"))
	var body := JSON.stringify({"thelivu_id": thelivu_id.strip_edges(), "pin": pin, "device_id": device_id()})
	var err := req.request(base_url() + "/v1/auth/patient/login", headers(), HTTPClient.METHOD_POST, body)
	if err != OK:
		req.queue_free()
		login_finished.emit(false, "offline")


## A different person is signing in on this phone (shared phones are common), or the
## phone was used in demo mode before. Their unsent rows must never be uploaded under
## the new account, so they are set aside on the phone (not sent, not deleted) and the
## local profile starts fresh. The clinic address and device id are kept.
## Which language to show after signing in. The patient's own choice on this phone
## wins (the sign-in screen and Settings let them change it); the language recorded
## at enrolment is used only when the phone now belongs to a different patient, or
## when nothing was chosen on the phone yet.
static func language_after_sign_in(prev_id: String, new_id: String, local_lang: String, server_lang: String) -> String:
	var ok := ["en", "ta", "hi"]
	var other_patient := prev_id != "" and prev_id != new_id
	if not other_patient and local_lang in ok:
		return local_lang
	return server_lang if server_lang in ok else (local_lang if local_lang in ok else "")


func _start_fresh_for(new_id: String) -> void:
	var stamp := str(int(Time.get_unix_time_from_system()))
	for path in [Telemetry.QUEUE_PATH, Telemetry.EVENTS_PATH]:
		if not FileAccess.file_exists(path):
			continue
		if FileAccess.get_file_as_string(path).strip_edges() == "":
			DirAccess.remove_absolute(path)
		else:
			DirAccess.rename_absolute(path, path.replace(".jsonl", "_set_aside_%s.jsonl" % stamp))
	var keep := {"settings.api_base": Store.get_value("settings.api_base", ""), "auth.device_id": device_id()}
	Store.reset()
	for k in keep:
		Store.set_value(k, keep[k], false)
	Store.set_value("profile.server_patient_id", new_id, false)
	Store.save()


func sign_out() -> void:
	Store.set_value("auth.token", "", false)
	Store.set_value("auth.expires_at", 0)


## Upload queues, pending alerts; fetch overrides. Safe to call any time.
func sync_now() -> void:
	if _busy or not online_enabled() or token() == "":
		return
	_busy = true
	Telemetry.sync(base_url(), token())
	_send_sessions()
	_send_alerts()
	_send_privacy()
	_send_errors()
	_fetch_overrides()
	fetch_legal(func(_ok: bool, _notice: Dictionary): pass)
	get_tree().create_timer(5.0).timeout.connect(func():
		_busy = false
		synced.emit(true))


## Session records (minutes, games, completion) for the clinic. A record is resent
## whenever it changed; clean records older than two days are dropped.
func _send_sessions() -> void:
	var all: Dictionary = Store.get_value("sessions_out", {})
	var cutoff := Time.get_unix_time_from_system() - 2 * 86400
	for sid in all.keys():
		var rec: Dictionary = all[sid]
		if not bool(rec.get("dirty", false)):
			if Time.get_unix_time_from_datetime_string(str(rec.get("ended_at", ""))) < cutoff:
				all.erase(sid)
			continue
		var body := {"started_at": rec.started_at, "ended_at": rec.get("ended_at"), "minutes": float(rec.minutes),
			"games": int(rec.games), "complete": bool(rec.get("complete", false)), "focus_domain": str(rec.get("focus_domain", ""))}
		_request_method("PUT", "/v1/me/sessions/" + str(sid), body, func(code: int, _j):
			if code == 204:
				rec["dirty"] = false
				Store.save()
			elif code == 400 or code == 422:
				all.erase(sid)   # can never be stored; do not retry forever
				Store.save())
	Store.set_value("sessions_out", all, false)


func _send_alerts() -> void:
	var alerts: Array = Store.get_value("alerts", [])
	for a in alerts:
		if bool(a.get("synced", false)):
			continue
		_request("POST", "/v1/me/alerts", {"kind": "not_well", "context": str(a.get("context", "")).left(120)}, func(code: int, _j):
			if code == 201:
				a["synced"] = true
				Store.save())


## Errors caught since the last sync, kept on the device until the server has them.
## No token is sent: the report carries no identity (see services/api clienterrors.go).
func keep_errors() -> void:
	var fresh := errors.drain()
	if not fresh.is_empty():
		Store.set_value("errors.unsent", ErrorLog.merge(Store.get_value("errors.unsent", []), fresh), false)
		Store.save()


func _send_errors() -> void:
	keep_errors()
	var unsent: Array = Store.get_value("errors.unsent", [])
	if unsent.is_empty():
		return
	var body := {"source": "app", "platform": (OS.get_name() + " " + OS.get_version()).left(40), "errors": unsent}
	var req := HTTPRequest.new()
	req.timeout = 15.0
	add_child(req)
	req.request_completed.connect(func(result: int, code: int, _h: PackedStringArray, _b: PackedByteArray):
		req.queue_free()
		if result == HTTPRequest.RESULT_SUCCESS and (code == 204 or code == 422):
			Store.set_value("errors.unsent", [], false)   # 422: never storable; do not retry forever
			Store.save())
	if req.request(base_url() + "/v1/client-errors", headers(), HTTPClient.METHOD_POST, JSON.stringify(body)) != OK:
		req.queue_free()


func _notification(what: int) -> void:
	# The app may be closed for good after this: keep what was caught.
	if what == NOTIFICATION_APPLICATION_PAUSED or what == NOTIFICATION_WM_CLOSE_REQUEST:
		keep_errors()


## The patient's notice and choices. done(ok, notice_to_show): ok is false when the
## server could not be reached; notice_to_show is {} when nothing needs showing.
func fetch_legal(done: Callable) -> void:
	if not online_enabled() or token() == "":
		done.call(false, {})
		return
	var answered := [false]
	_request("GET", "/v1/me/legal", null, func(code: int, j):
		answered[0] = true
		var shown: Dictionary = Privacy.apply_server_state(j) if code == 200 and typeof(j) == TYPE_DICTIONARY else {}
		if done.is_valid():   # the screen that asked may have closed meanwhile
			done.call(code == 200, shown))
	# _request does not call back on network failure: answer after its timeout.
	get_tree().create_timer(16.0).timeout.connect(func():
		if not answered[0] and done.is_valid():
			done.call(false, {}))


## The acknowledgement and choices made in the app, kept until the server has them.
func _send_privacy() -> void:
	var u: Dictionary = Store.get_value("privacy.unsent", {})
	if u.is_empty():
		return
	_request("POST", "/v1/me/legal/accept", u, func(code: int, _j):
		if code == 204 or code == 404 or code == 422:
			# 404: that version was replaced meanwhile; the new one will be shown.
			Store.set_value("privacy.unsent", {}, false)
			if code == 404:
				Store.set_value("privacy.ok", false, false)
			Store.save())


func _fetch_overrides() -> void:
	_request("GET", "/v1/me/overrides", null, func(code: int, j):
		if code != 200 or typeof(j) != TYPE_DICTIONARY or typeof(j.get("overrides")) != TYPE_DICTIONARY:
			return
		for m in j.overrides:
			var o: Dictionary = j.overrides[m]
			var clean := {}
			for k in ["level", "locked", "floor", "ceiling", "goal_scale"]:
				if o.has(k) and o[k] != null:
					clean[k] = float(o[k]) if k == "goal_scale" else (bool(o[k]) if k == "locked" else int(o[k]))
			Store.apply_override(str(m), clean))


func _request_method(method: String, path: String, body: Variant, done: Callable) -> void:
	_request(method, path, body, done)


func _request(method: String, path: String, body: Variant, done: Callable) -> void:
	var req := HTTPRequest.new()
	req.timeout = 15.0
	add_child(req)
	req.request_completed.connect(func(result: int, code: int, _h: PackedStringArray, b: PackedByteArray):
		req.queue_free()
		if result != HTTPRequest.RESULT_SUCCESS:
			return
		var j: Variant = JSON.parse_string(b.get_string_from_utf8()) if b.size() > 0 else null
		note_version_answer(code, j)
		if code == 401:
			sign_out()   # token revoked or expired: the patient signs in again next time
			return
		if code == 426:
			return   # too old: everything stays queued until the app is updated
		done.call(code, j))
	var m: int = {"GET": HTTPClient.METHOD_GET, "PUT": HTTPClient.METHOD_PUT}.get(method, HTTPClient.METHOD_POST)
	var err := req.request(base_url() + path, headers(token()), m,
		JSON.stringify(body) if body != null else "")
	if err != OK:
		req.queue_free()
