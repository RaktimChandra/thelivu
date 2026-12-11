class_name ErrorLog
extends Logger
## Catches the app's own errors so the team hears about a broken game or screen
## without waiting for a patient to tell the clinic (GAP G-006).
##
## Godot calls _log_error from whichever thread hit the error, so everything here
## is behind a mutex and does no file or network work: Api drains the list on the
## main thread, keeps it on the device until it is sent, and sends it with the
## next sync. Identical errors are counted, not stored twice. Warnings are ignored.
## A hard crash of the engine itself (not a script error) is not caught here.

const MAX_KINDS := 30

var _mutex := Mutex.new()
var _items := {}   # key -> {message, place, count}


func _log_error(function: String, file: String, line: int, code: String, rationale: String,
		_editor_notify: bool, error_type: int, script_backtraces: Array[ScriptBacktrace]) -> void:
	if error_type == ERROR_TYPE_WARNING:
		return
	var message := (code + (" — " + rationale if rationale != "" else "")).strip_edges()
	var place := "%s:%d %s" % [file, line, function]
	for b in script_backtraces:   # the game script, when the error came from engine code it called
		if b != null and b.get_frame_count() > 0:
			place = "%s:%d %s" % [b.get_frame_file(0), b.get_frame_line(0), b.get_frame_function(0)]
			break
	add(message, place, 1)


func _log_message(_message: String, _error: bool) -> void:
	pass


## Also used for errors the app notices itself (a game that fails to load).
func add(message: String, place: String, count: int) -> void:
	if message == "":
		return
	message = message.left(500)
	place = place.left(200)
	var key := place + "\n" + message
	_mutex.lock()
	if _items.has(key):
		_items[key].count += count
	elif _items.size() < MAX_KINDS:
		_items[key] = {"message": message, "place": place, "count": count}
	_mutex.unlock()


## Everything caught so far, emptied.
func drain() -> Array:
	_mutex.lock()
	var out := _items.values()
	_items = {}
	_mutex.unlock()
	return out


## Adds caught errors to those kept from earlier (newest kinds dropped past the cap).
static func merge(kept: Array, fresh: Array) -> Array:
	var by_key := {}
	var out: Array = []
	for e in kept + fresh:
		if typeof(e) != TYPE_DICTIONARY or str(e.get("message", "")) == "":
			continue
		var key := str(e.get("place", "")) + "\n" + str(e.message)
		if by_key.has(key):
			by_key[key].count = mini(int(by_key[key].count) + int(e.get("count", 1)), 1000)
		elif out.size() < MAX_KINDS:
			var item := {"message": str(e.message), "place": str(e.get("place", "")), "count": clampi(int(e.get("count", 1)), 1, 1000)}
			by_key[key] = item
			out.append(item)
	return out
