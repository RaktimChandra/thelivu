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
## Offline queue limits (GAP G-009). A phone offline for weeks keeps everything: once
## a queue passes QUEUE_LIMIT rows, its oldest rows move into compressed archive files
## (about a tenth of the size) that are sent once the live queues are empty.
const QUEUE_LIMIT := 30000
const ARCHIVE_DIR := "user://archive"
## Above this many rows waiting, the app asks the patient to get online.
const BACKLOG_WARN := 20000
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
		var big := f.get_length() > QUEUE_LIMIT * 300   # cheap size check before counting lines
		f.close()
		if big:
			archive_overflow(path)


## Move a queue's oldest rows, beyond QUEUE_LIMIT, into a compressed archive file.
## Returns how many rows were moved. Nothing is ever deleted here.
func archive_overflow(path: String, limit := QUEUE_LIMIT) -> int:
	if not FileAccess.file_exists(path):
		return 0
	var lines := FileAccess.get_file_as_string(path).split("\n", false)
	if lines.size() <= limit:
		return 0
	var n := lines.size() - limit
	DirAccess.make_dir_recursive_absolute(ARCHIVE_DIR)
	var kind := "events" if path == EVENTS_PATH else "trials"
	# kind_time_random_rows: the row count in the name lets archived_count() skip decompressing
	var name := "%s/%s_%d_%s_%d.jsonl.gz" % [ARCHIVE_DIR, kind, int(Time.get_unix_time_from_system()), _uuid().left(8), n]
	var gz := FileAccess.open_compressed(name, FileAccess.WRITE, FileAccess.COMPRESSION_GZIP)
	if gz == null:
		return 0   # cannot write (storage full): keep the queue as it is
	gz.store_string("\n".join(lines.slice(0, n)) + "\n")
	gz.close()
	var f := FileAccess.open(path, FileAccess.WRITE)
	f.store_string("\n".join(lines.slice(n)) + "\n")
	f.close()
	return n


## Rows waiting in archive files. Each archive's count is in its file name
## (written when it is made), so nothing is decompressed to count.
func archived_count() -> int:
	var n := 0
	for name in _archives():
		var parts := name.get_file().trim_suffix(".jsonl.gz").split("_")
		n += int(parts[parts.size() - 1]) if parts.size() >= 4 else 0
	return n


## Cheap enough for every home-screen visit: looks at file sizes (about 300 bytes
## a row), never reads the queues.
func backlog_large() -> bool:
	return not _archives().is_empty() or _size(QUEUE_PATH) + _size(EVENTS_PATH) > BACKLOG_WARN * 300


func _size(path: String) -> int:
	if not FileAccess.file_exists(path):
		return 0
	var f := FileAccess.open(path, FileAccess.READ)
	return f.get_length() if f else 0


func _archives() -> PackedStringArray:
	var out := PackedStringArray()
	if not DirAccess.dir_exists_absolute(ARCHIVE_DIR):
		return out
	for f in DirAccess.get_files_at(ARCHIVE_DIR):
		if f.ends_with(".jsonl.gz"):
			out.append(ARCHIVE_DIR + "/" + f)
	out.sort()   # oldest first (the name starts with the time)
	return out


## Once the live queues are empty, put the oldest archive back in front of its
## queue so the normal upload sends it. Returns true if one was restored.
func restore_archive() -> bool:
	var names := _archives()
	if names.is_empty() or pending_count() > 0 or pending_events() > 0:
		return false
	var name := names[0]
	var gz := FileAccess.open_compressed(name, FileAccess.READ, FileAccess.COMPRESSION_GZIP)
	if gz == null:
		return false
	var text := gz.get_as_text()
	gz.close()
	var path := EVENTS_PATH if name.get_file().begins_with("events_") else QUEUE_PATH
	var f := FileAccess.open(path, FileAccess.WRITE)
	f.store_string(text)
	f.close()
	DirAccess.remove_absolute(name)
	return true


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
	restore_archive()
	for q in [[QUEUE_PATH, "/v1/telemetry/trials:batch", "trials"], [EVENTS_PATH, "/v1/events:batch", "events"]]:
		var batch := _read_batch(q[0])
		if batch.is_empty():
			continue
		_sending = true
		var headers := Api.headers(token)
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
	Api.note_version_answer(code, JSON.parse_string(_body.get_string_from_utf8()) if _body.size() > 0 else null)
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
	if args.size() == 2 and (pending_count() > 0 or pending_events() > 0 or not _archives().is_empty()):
		sync.call_deferred(args[0], args[1])


static func _uuid() -> String:
	var b := Crypto.new().generate_random_bytes(16)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	var h := b.hex_encode()
	return "%s-%s-%s-%s-%s" % [h.substr(0, 8), h.substr(8, 4), h.substr(12, 4), h.substr(16, 4), h.substr(20, 12)]
