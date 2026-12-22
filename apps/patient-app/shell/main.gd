## App shell: background, safe-area margins, animated screen transitions and the
## Android back button. Screens are plain scripts registered in SCREENS.
extends Control

const SCREENS := {
	"language": preload("res://shell/screens/language_screen.gd"),
	"signin": preload("res://shell/screens/signin_screen.gd"),
	"home": preload("res://shell/screens/home_screen.gd"),
	"library": preload("res://shell/screens/library_screen.gd"),
	"progress": preload("res://shell/screens/progress_screen.gd"),
	"settings": preload("res://shell/screens/settings_screen.gd"),
	"credits": preload("res://shell/screens/credits_screen.gd"),
	"game": preload("res://shell/screens/game_screen.gd"),
	"rest": preload("res://shell/screens/rest_screen.gd"),
	"session_done": preload("res://shell/screens/session_done_screen.gd"),
	"safety": preload("res://shell/screens/safety_screen.gd"),
	"readiness": preload("res://shell/screens/readiness_screen.gd"),
	"daily_life": preload("res://shell/screens/daily_life_screen.gd"),
	"privacy": preload("res://shell/screens/privacy_screen.gd"),
}

var _holder: Control
var _current: Screen


func _ready() -> void:
	process_mode = Node.PROCESS_MODE_ALWAYS
	var bg := ColorRect.new()
	bg.color = Ui.MIST
	Ui.fill(bg)
	add_child(bg)
	_holder = Control.new()
	Ui.fill(_holder)
	add_child(_holder)
	_apply_safe_area()
	get_tree().root.size_changed.connect(_apply_safe_area)
	Bus.navigate.connect(_show)
	get_tree().node_added.connect(_let_drag_scroll)
	Bus.safety_requested.connect(func(ctx): _show("safety", {"context": ctx}))
	_show_initial.call_deferred()


## Deep links for demos and visual QA (web build): #screen=home&lang=ta,
## #game=<id> (instructions), #play=<id>&level=6, #review=<id>&dec=up|down|stay|tired.
func _show_initial() -> void:
	var q := {}
	if OS.has_feature("web"):
		var h := str(JavaScriptBridge.eval("location.hash.replace('#','')", true))
		for part in h.split("&", false):
			var kv := part.split("=")
			q[kv[0]] = kv[1] if kv.size() > 1 else ""
	if q.is_empty():
		_show(App.first_screen(), {})
		return
	App.prepare_demo_profile(str(q.get("lang", "en")))
	if q.has("text"):   # screenshots at a text size: 1, 1.15 or 1.3
		Store.settings()["text_scale"] = clampf(float(q.text), 1.0, 1.3)
		Bus.settings_changed.emit()
	if q.has("game"):
		_show("game", {"module_id": q.game, "session": false})
	elif q.has("play"):
		if q.has("level"):
			Store.module_state(q.play)["level"] = int(q.level)
		_show("game", {"module_id": q.play, "session": false, "autostart": true})
	elif q.has("review"):
		var dec := str(q.get("dec", "stay"))
		var tired := dec == "tired"
		var r := {"module_id": q.review, "practice": false, "success_rate": 0.82, "accuracy": 0.82, "scored_accuracy": 0.82, "rt_median_ms": 2400,
			"level": 3, "level_start": 3, "level_end": 4 if dec == "up" else (2 if dec == "down" else 3), "level_max": 8,
			"active_ms": 240000, "fatigue": tired, "decision": {"decision": "stay" if tired else dec, "fatigue": tired, "reason": "demo"}}
		_show("game", {"module_id": q.review, "session": false, "review": r})
	elif q.has("screen") and SCREENS.has(q.screen):
		_show(q.screen, {})
	else:
		_show(App.first_screen(), {})


func _show(name: String, params: Dictionary) -> void:
	if not SCREENS.has(name):
		push_error("Unknown screen %s" % name)
		return
	get_tree().paused = false
	Voice.stop()
	var next: Screen = SCREENS[name].new()
	next.screen_name = name
	next.params = params
	Ui.fill(next)
	next.modulate.a = 0.0
	_holder.add_child(next)
	next.build()
	Access.label_buttons(next)   # names for screen readers (GAP G-016)
	var old := _current
	_current = next
	var tw := create_tween().set_parallel(true)
	tw.tween_property(next, "modulate:a", 1.0, 0.22)
	next.position.y = 24
	tw.tween_property(next, "position:y", 0.0, 0.26).set_trans(Tween.TRANS_CUBIC).set_ease(Tween.EASE_OUT)
	if old:
		old.leave()
		var t2 := create_tween()
		t2.tween_property(old, "modulate:a", 0.0, 0.12)
		t2.tween_callback(old.queue_free)


## Touch hides the keyboard focus ring; a key, D-pad or controller press brings it
## back. After a tap, a button lets go of focus (Godot gives it focus on press), so
## no ring stays on it. Text fields keep focus: they need it to type.
## A finger also leaves Godot's pointer resting where it lifted, so the button just
## tapped would stay "hovered", and its hover look would hide whether it is now
## picked. After a real finger lifts, the pointer is moved off the screen.
func _input(event: InputEvent) -> void:
	if (event is InputEventScreenTouch or (event is InputEventMouseButton and event.button_index == MOUSE_BUTTON_LEFT)):
		if event.pressed and not _finger_down and stop_glide():
			_finger_down = true
			get_viewport().set_input_as_handled()
			return
		_finger_down = event.pressed
	if event is InputEventScreenTouch or event is InputEventMouseButton:
		if Ui.keyboard_nav:
			Ui.keyboard_nav = false
		if not event.pressed:
			_drop_button_focus.call_deferred()
			if event is InputEventScreenTouch and event.device != InputEvent.DEVICE_ID_EMULATION:
				_lift_pointer.call_deferred()
	elif (event is InputEventKey or event is InputEventJoypadButton) and event.pressed:
		if not Ui.keyboard_nav and (event.is_action("ui_focus_next") or event.is_action("ui_focus_prev") or event.is_action("ui_up")
				or event.is_action("ui_down") or event.is_action("ui_left") or event.is_action("ui_right")):
			Ui.keyboard_nav = true
			var first := _first_focusable(_holder)
			if first and get_viewport().gui_get_focus_owner() == null:
				first.grab_focus()
				get_viewport().set_input_as_handled()


var pointer_lifts := 0
## A flicked page keeps gliding for a second or two after the finger lifts. A tap on
## a gliding page only stops it, as on Android; it must not also press whatever
## button happens to be passing under the finger.
const GLIDE_GRACE_MS := 100
var taps_that_stopped_a_glide := 0   # (tests)
var _scrolls: Array[WeakRef] = []
var _scroll_last := {}               # instance id -> last scroll value
var _glide_until_ms := 0
var _finger_down := false   # how many times the pointer was moved off after a finger (tests)


## A finger that lands on a button or a card and drags must still scroll the page.
## Godot hands a touch to the parent ScrollContainer only if the control under the
## finger lets it pass, and buttons and cards stop it by default; so every control
## inside a scrolling page passes it on (it still gets its own tap). Sliders and
## text fields keep theirs: they need the drag or the keyboard. Every scrolling area
## also gets a touch slop, so a tap that wobbles is still a tap.
func _let_drag_scroll(n: Node) -> void:
	if n is ScrollContainer:
		_scrolls.append(weakref(n))
		if (n as ScrollContainer).scroll_deadzone == 0:
			(n as ScrollContainer).scroll_deadzone = Ui.TOUCH_SLOP   # a wobbly tap is still a tap
	if n is Control and not (n is ScrollBar or n is Range or n is LineEdit or n is TextEdit):
		_pass_if_scrolled.call_deferred(n)


func _pass_if_scrolled(c: Control) -> void:
	if not is_instance_valid(c) or c.mouse_filter != Control.MOUSE_FILTER_STOP or c is ScrollContainer:
		return
	var p := c.get_parent()
	while p and p != self:
		if p is ScrollContainer:
			c.mouse_filter = Control.MOUSE_FILTER_PASS
			return
		p = p.get_parent()


func _process(_delta: float) -> void:
	_keep_size_while_typing()
	var now := Time.get_ticks_msec()
	var alive: Array[WeakRef] = []
	for w in _scrolls:
		var sc := w.get_ref() as ScrollContainer
		if sc == null:
			continue
		alive.append(w)
		var v := sc.scroll_vertical
		var id := sc.get_instance_id()
		if _scroll_last.has(id) and _scroll_last[id] != v and not _finger_down and sc.is_visible_in_tree():
			_glide_until_ms = now + GLIDE_GRACE_MS
		_scroll_last[id] = v
	_scrolls = alive


## The app scales a 720 x 1280 design canvas to the phone and lets the height
## follow ("expand"). Godot 4.5 shrinks its window above Android's keyboard on many
## phones; a window shorter than 720 x 1280's shape would then be scaled by its
## height, drawing everything about a third smaller while the patient types. While
## the keyboard is up the design height follows the window, so the scale stays the
## width's: text keeps its size and the page is just shorter. On a phone whose
## window does not shrink, nothing changes.
const DESIGN := Vector2i(720, 1280)


func _keep_size_while_typing() -> void:
	var f := get_viewport().gui_get_focus_owner()
	var want := DESIGN
	var win := get_window().size
	if (f is LineEdit or f is TextEdit) and Screen.keyboard_is_up() and win.x > 0:
		want.y = clampi(int(win.y * DESIGN.x / float(win.x)), 320, DESIGN.y)
	if get_window().content_scale_size != want:
		get_window().content_scale_size = want


## If a page is gliding, stop it and say so (the press that stopped it goes no further).
func stop_glide() -> bool:
	if Time.get_ticks_msec() > _glide_until_ms:
		return false
	for w in _scrolls:
		var sc := w.get_ref() as ScrollContainer
		if sc:
			sc.scroll_vertical = sc.scroll_vertical   # setting it stops Godot's glide
			_scroll_last[sc.get_instance_id()] = sc.scroll_vertical
	_glide_until_ms = 0
	taps_that_stopped_a_glide += 1
	return true


func _lift_pointer() -> void:
	pointer_lifts += 1
	var away := InputEventMouseMotion.new()
	away.position = Vector2(-4096, -4096)
	away.global_position = away.position
	get_viewport().push_input(away)


func _drop_button_focus() -> void:
	var f := get_viewport().gui_get_focus_owner()
	if f is BaseButton and not Ui.keyboard_nav:
		f.release_focus()


func _first_focusable(n: Node) -> Control:
	for c in n.get_children():
		if c is Control and (c as Control).is_visible_in_tree():
			if (c as Control).focus_mode == Control.FOCUS_ALL:
				return c
			var deeper := _first_focusable(c)
			if deeper:
				return deeper
	return null


func _notification(what: int) -> void:
	if what == NOTIFICATION_WM_GO_BACK_REQUEST and _current:
		_current.on_back()
	elif what == NOTIFICATION_APPLICATION_PAUSED or what == NOTIFICATION_APPLICATION_FOCUS_OUT:
		# Android may stop the app while it is in the background: pause timed work and
		# save now, and try to upload whatever is queued.
		if _current:
			_current.on_app_paused()
		Store.save()
		Api.sync_now()


func _apply_safe_area() -> void:
	var win := DisplayServer.window_get_size()
	var safe := DisplayServer.get_display_safe_area()
	var vp := get_viewport_rect().size
	if win.x <= 0 or safe.size.x <= 0 or OS.has_feature("web") or OS.has_feature("pc"):
		_holder.offset_top = 0
		_holder.offset_bottom = 0
		return
	var k := vp.y / float(win.y)
	_holder.offset_top = maxf(0.0, safe.position.y * k)
	_holder.offset_bottom = -maxf(0.0, (win.y - safe.end.y) * k)
