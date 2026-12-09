## Telemetry (offline-first). Two queues, both idempotent on event_id:
##  - trials: one row per trial (contracts/schemas/trial-event.schema.json)
##  - events: everything else the client spec asks to track separately (ADR-0009):
##    block results, strategy responses, transfer logs, hints, readiness checks,
##    break offers (contracts/schemas/app-event.schema.json).
extends Node

const QUEUE_PATH := "user://telemetry_queue.jsonl"
const EVENTS_PATH := "user://events_queue.jsonl"
const EVENT_TYPES := ["block", "strategy_response", "transfer_log", "hint", "readiness", "break_offer", "session"]
const BATCH_SIZE := 200
const REQUIRED := ["event_id", "session_id", "module_id", "module_version", "theme_id", "level",
	"index", "practice", "outcome", "correct", "rt_ms", "t_onset_ms", "recorded_at"]

var session_id := ""
var _http: HTTPRequest
var _sending := false
var _count := 0


func _ready() -> void:
	_http = HTTPRequest.new()
	_http.timeout = 15.0
	add_child(_http)
	_http.request_completed.connect(_on_sent)


func new_session() -> String:
	session_id = _uuid()
	return session_id


## Record one trial. Missing required fields are a programming error in a module.
func record(trial: Dictionary) -> Dictionary:
	if session_id == "":
		new_session()   # every row belongs to a session, or the server cannot store it
	trial["event_id"] = _uuid()
	trial["session_id"] = session_id
	trial["recorded_at"] = Time.get_datetime_string_from_system(true) + "Z"
	trial["schema_version"] = AppConfig.SCHEMA_VERSION
	for k in REQUIRED:
		assert(trial.has(k), "Telemetry: trial missing required field '%s'" % k)
	_append(QUEUE_PATH, trial)
	_count += 1
	Bus.trial_recorded.emit(trial)
	return trial


## Record a non-trial event. `type` must be one of EVENT_TYPES.
func event(type: String, data: Dictionary) -> Dictionary:
	assert(type in EVENT_TYPES, "Telemetry: unknown event type '%s'" % type)
	if session_id == "":
		new_session()
	var e := {"event_id": _uuid(), "session_id": session_id, "type": type, "data": data,
		"recorded_at": Time.get_datetime_string_from_system(true) + "Z", "schema_version": AppConfig.SCHEMA_VERSION}
	_append(EVENTS_PATH, e)
	Bus.event_recorded.emit(e)
	return e


func _append(path: String, row: Dictionary) -> void:
	var f := FileAccess.open(path, FileAccess.READ_WRITE if FileAccess.file_exists(path) else FileAccess.WRITE)
	if f:
		f.seek_end()
		f.store_line(JSON.stringify(row))


func pending_events() -> int:
	if not FileAccess.file_exists(EVENTS_PATH):
		return 0
	return FileAccess.get_file_as_string(EVENTS_PATH).count("\n")


func pending_count() -> int:
	if not FileAccess.file_exists(QUEUE_PATH):
		return 0
	return FileAccess.get_file_as_string(QUEUE_PATH).count("\n")


## Upload queued trials, then queued events, to the API (offline-first; safe to call any time).
## One request is in flight at a time; each queue is trimmed only after a 2xx reply, and the
## server ignores duplicate event_ids, so a retry after a lost reply is harmless.
func sync(api_base: String, token: String) -> void:
	if _sending or api_base == "":
		return
	for q in [[QUEUE_PATH, "/v1/telemetry/trials:batch", "trials"], [EVENTS_PATH, "/v1/events:batch", "events"]]:
		var batch := _read_batch(q[0])
		if batch.is_empty():
			continue
		_sending = true
		var headers := ["Content-Type: application/json", "Authorization: Bearer " + token]
		# Send the lines exactly as stored: re-stringifying parsed JSON would turn every
		# integer into a float ("level": 2.0), which the API's typed decoder rejects.
		var body := '{"%s":[%s]}' % [q[2], ",".join(PackedStringArray(batch))]
		var err := _http.request(api_base + q[1], headers, HTTPClient.METHOD_POST, body)
		if err != OK:
			_sending = false
			return
		set_meta("sent_n", get_meta("raw_n", batch.size()))
		set_meta("sent_path", q[0])
		set_meta("sync_args", [api_base, token])
		return


func _read_batch(path: String) -> Array:
	var batch := []
	if not FileAccess.file_exists(path):
		return batch
	var lines := FileAccess.get_file_as_string(path).split("\n", false).slice(0, BATCH_SIZE)
	set_meta("raw_n", lines.size())   # trimmed after a 2xx, malformed rows included
	for l in lines:
		# keep only well-formed rows (a torn last line after a crash is skipped)
		if typeof(JSON.parse_string(l)) == TYPE_DICTIONARY:
			batch.append(l)
	return batch


func _on_sent(_result: int, code: int, _headers: PackedStringArray, _body: PackedByteArray) -> void:
	_sending = false
	# 2xx: sent (the server stores valid rows and reports any it could not).
	# 400/413/422: the batch itself can never be accepted; keep it on the phone in a
	# set-aside file instead of retrying it forever and blocking everything behind it.
	# Anything else (offline, 401, 429, 5xx): keep it queued and try again later.
	var permanent := code == 400 or code == 413 or code == 422
	if (code < 200 or code >= 300) and not permanent:
		return
	var n: int = get_meta("sent_n", 0)
	var path: String = get_meta("sent_path", QUEUE_PATH)
	var lines := FileAccess.get_file_as_string(path).split("\n", false)
	if permanent:
		var bad := FileAccess.open(path.replace(".jsonl", "_rejected.jsonl"), FileAccess.READ_WRITE if FileAccess.file_exists(path.replace(".jsonl", "_rejected.jsonl")) else FileAccess.WRITE)
		if bad:
			bad.seek_end()
			for l in lines.slice(0, n):
				bad.store_line(l)
			bad.close()
	var rest := lines.slice(n)
	var f := FileAccess.open(path, FileAccess.WRITE)
	for l in rest:
		f.store_line(l)
	f.close()
	var args: Array = get_meta("sync_args", [])
	if args.size() == 2 and (pending_count() > 0 or pending_events() > 0):
		sync.call_deferred(args[0], args[1])


static func _uuid() -> String:
	var b := Crypto.new().generate_random_bytes(16)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	var h := b.hex_encode()
	return "%s-%s-%s-%s-%s" % [h.substr(0, 8), h.substr(8, 4), h.substr(12, 4), h.substr(16, 4), h.substr(20, 12)]
