## Task 1.A · Catch Your Bus (client spec 1 Dec 2026, Attention / vigilance).
## Primary target: sustained attention, keeping ready to detect an infrequent target.
##
## Buses pull in to the stop one at a time. Tap "My bus" only when the bus shows
## your route number; let every other bus go. Your number stays on screen the
## whole time, so the task does not become a memory task (client design boundary).
##
## One trial = one bus. Hits and misses are scored, false alarms are scored as
## errors, and correctly ignored buses are logged but not scored, so a block of
## mostly non-target buses cannot look accurate just by doing nothing.
##
## Difficulty, one variable per step (order in module.json):
##   trials      24 -> 36 -> 48 buses           ("longer block"; same display and window)
##   target_p    0.33 -> 0.25 -> 0.18           ("less frequent targets")
##   jitter      0 -> 0.5 -> 0.9                 ("more variable gaps between buses")
##   background  0 -> 1                           ("occasional irrelevant background activity")
##   trials      48 -> 60                         ("longer monitoring")
## The response window (2.6 s at the stop, stretched by the readiness motor factor) never
## changes with level.
extends GameModule

const WINDOW_S := 2.6
const GAP_S := 1.6
const ENTER_S := 0.7
const LEAVE_S := 0.6
const BACKGROUND := ["auto", "walker", "dog", "bird", "cycle", "cow"]

var _scene: Control
var _bus: BusView
var _btn: Button
var _schedule: Array = []
var _routes: Array = []
var _mine := ""
var _is_target := false
var _responded := false
var _hits := 0
var _misses := 0
var _fas := 0
var _bg_on := false


## A bus drawn in code: body, windows, wheels and a lit route display.
class BusView:
	extends Control
	var body := Color("2f8f5b")
	var stripe := Color("f2c14e")
	var route := ""

	func _draw() -> void:
		var w := size.x
		var h := size.y
		var r := Rect2(Vector2(0, h * 0.06), Vector2(w, h * 0.78))
		draw_style_box(Ui.box(body, int(h * 0.12)), r)
		draw_rect(Rect2(Vector2(0, h * 0.62), Vector2(w, h * 0.07)), stripe)
		var disp := Rect2(Vector2(w * 0.06, h * 0.12), Vector2(w * 0.5, h * 0.2))
		draw_style_box(Ui.box(Color("1b1b1b"), 10), disp)
		var f: Font = Ui.body_bold if Ui.body_bold else get_theme_default_font()
		var fs := int(h * 0.17)
		var tw := f.get_string_size(route, HORIZONTAL_ALIGNMENT_LEFT, -1, fs).x
		draw_string(f, Vector2(disp.position.x + (disp.size.x - tw) / 2.0, disp.position.y + disp.size.y * 0.5 + fs * 0.36), route, HORIZONTAL_ALIGNMENT_LEFT, -1, fs, Color("ffb238"))
		for i in 4:
			var x := w * 0.06 + i * w * 0.225
			draw_style_box(Ui.box(Color("cfe6f2"), 8), Rect2(Vector2(x, h * 0.36), Vector2(w * 0.19, h * 0.22)))
		draw_style_box(Ui.box(Color("cfe6f2"), 8), Rect2(Vector2(w * 0.64, h * 0.12), Vector2(w * 0.3, h * 0.2)))
		for x in [w * 0.2, w * 0.8]:
			draw_circle(Vector2(x, h * 0.86), h * 0.11, Color("263238"))
			draw_circle(Vector2(x, h * 0.86), h * 0.05, Color("b0bec5"))


func _build() -> void:
	_routes = ctx.theme.get_value("routes", ["21G", "47A", "5C", "12B", "29C", "70", "18K", "45B"])
	_mine = str(ctx.pick(_routes))
	_bg_on = int(ctx.params(level()).get("background", 0)) == 1
	set_prompt("")
	var card := Ui.card(Ui.NIGHT, 18, 22, Color.TRANSPARENT)
	var h := Ui.hbox(16)
	card.add_child(h)
	var l := Ui.label(ctx.t("my_bus"), Ui.SIZE_M, Color("c9d6e3"), true)
	l.size_flags_horizontal = SIZE_EXPAND_FILL
	l.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	h.add_child(l)
	var num := Ui.label(_mine, Ui.SIZE_XXL, Color("ffb238"), true, HORIZONTAL_ALIGNMENT_RIGHT, false)
	h.add_child(num)
	stage.add_child(card)
	_scene = Control.new()
	_scene.size_flags_vertical = SIZE_EXPAND_FILL
	_scene.clip_contents = true
	_scene.draw.connect(_draw_scene)
	stage.add_child(_scene)
	_bus = BusView.new()
	_bus.body = Color(str(ctx.theme.get_value("bus_colour", "#2f8f5b")))
	_bus.stripe = Color(str(ctx.theme.get_value("stripe_colour", "#f2c14e")))
	_bus.mouse_filter = MOUSE_FILTER_IGNORE
	_bus.visible = false
	_scene.add_child(_bus)
	_btn = Ui.button(ctx.t("tap_my_bus"), "primary", Ui.SIZE_XL, 170)
	_btn.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	_btn.pressed.connect(_on_tap)
	stage.add_child(_btn)
	var p := ctx.params(level())
	_schedule = make_schedule(ctx.rng, ctx.n_trials if not demo else 400, float(p.target_p))
	if _bg_on:
		_background_loop()


func _draw_scene() -> void:
	var s := _scene.size
	_scene.draw_rect(Rect2(Vector2(0, s.y * 0.78), Vector2(s.x, s.y * 0.22)), Color("9aa5a8"))
	_scene.draw_rect(Rect2(Vector2(0, s.y * 0.76), Vector2(s.x, s.y * 0.03)), Color("d9dcd6"))
	var pole := Vector2(s.x * 0.86, s.y * 0.2)
	_scene.draw_rect(Rect2(pole, Vector2(8, s.y * 0.56)), Color("6b7b7f"))
	_scene.draw_style_box(Ui.box(Ui.TEAL, 10), Rect2(pole + Vector2(-34, -10), Vector2(76, 46)))


func _present_trial(_lv: int, p: Dictionary, i: int) -> void:
	if _scene.size.x < 1.0:
		await get_tree().process_frame
		await get_tree().process_frame
	_is_target = bool(_schedule[i % _schedule.size()])
	_responded = false
	_bus.route = _mine if _is_target else distractor(ctx.rng, _routes, _mine)
	var bw := minf(_scene.size.x * 0.78, Ui.s(520))
	_bus.size = Vector2(bw, bw * 0.46)
	_bus.position = Vector2(_scene.size.x + 20, _scene.size.y * 0.78 - _bus.size.y * 0.92)
	_bus.visible = true
	_bus.queue_redraw()
	var tw := create_tween()
	tw.tween_property(_bus, "position:x", (_scene.size.x - bw) / 2.0 - Ui.s(30), ENTER_S).set_ease(Tween.EASE_OUT).set_trans(Tween.TRANS_CUBIC)
	_btn.disabled = false
	mark_onset()
	after(ENTER_S + WINDOW_S * ctx.goal_scale, _on_window_closed)
	if _is_target:
		demo_tap(_btn, ENTER_S + 0.5)


func _gap(p: Dictionary) -> float:
	var j := float(p.get("jitter", 0.0))
	return GAP_S * (1.0 + ctx.rng.randf_range(-j, j)) if j > 0.0 else GAP_S


func _on_tap() -> void:
	if _busy or _responded:
		return
	_responded = true
	var rt := rt_ms()
	var p := ctx.params(level())
	_btn.disabled = true
	_leave()
	if _is_target:
		_hits += 1
		complete_trial({"correct": true, "kind": "hit", "rt_ms": rt, "success": true,
			"stimulus": {"route": _bus.route, "target": true}, "response": {"tap": true},
			"msg": ctx.t("yes_yours"), "wait": LEAVE_S + _gap(p)})
	else:
		_fas += 1
		complete_trial({"correct": false, "kind": "false_alarm", "rt_ms": rt,
			"stimulus": {"route": _bus.route, "target": false}, "response": {"tap": true},
			"msg": ctx.t("not_yours"), "wait": LEAVE_S + _gap(p) + 0.4})


func _on_window_closed() -> void:
	if _busy or _responded:
		return
	_responded = true
	var p := ctx.params(level())
	_btn.disabled = true
	_leave()
	if _is_target:
		_misses += 1
		complete_trial({"correct": false, "kind": "miss", "rt_ms": -1,
			"stimulus": {"route": _bus.route, "target": true}, "response": {"tap": false},
			"msg": ctx.t("that_was_yours"), "wait": LEAVE_S + _gap(p) + 0.4})
	else:
		complete_trial({"correct": true, "kind": "correct_reject", "rt_ms": -1, "unscored": true, "quiet": true,
			"stimulus": {"route": _bus.route, "target": false}, "response": {"tap": false},
			"wait": LEAVE_S + _gap(p)})


func _leave() -> void:
	var tw := create_tween()
	tw.tween_property(_bus, "position:x", -_bus.size.x - 20.0, LEAVE_S).set_ease(Tween.EASE_IN).set_trans(Tween.TRANS_CUBIC)


## Occasional irrelevant movement behind the stop (advanced levels only). It cannot be
## tapped. Timers are pausable, so nothing moves while the game is paused.
func _background_loop() -> void:
	get_tree().create_timer(ctx.rng.randf_range(5.0, 9.0), false).timeout.connect(func():
		if not is_inside_tree() or _finished:
			return
		var t := TextureRect.new()
		t.texture = Media.load_texture("%s/assets/%s" % [ctx.dir, str(ctx.pick(BACKGROUND))])
		t.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
		t.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
		t.mouse_filter = MOUSE_FILTER_IGNORE
		var sz := Ui.s(90)
		t.size = Vector2(sz, sz)
		var from_left := ctx.rng.randf() < 0.5
		t.position = Vector2(-sz if from_left else _scene.size.x, _scene.size.y * ctx.rng.randf_range(0.05, 0.3))
		t.flip_h = from_left
		_scene.add_child(t)
		_scene.move_child(t, 0)
		var tw := create_tween()
		tw.tween_property(t, "position:x", _scene.size.x if from_left else -sz, 6.0)
		tw.tween_callback(t.queue_free)
		_background_loop())


func _measures() -> Dictionary:
	var targets := _hits + _misses
	return {"hits": _hits, "misses": _misses, "false_alarms": _fas,
		"hit_rate": snappedf(float(_hits) / targets, 0.01) if targets > 0 else 0.0}


# ------------------------------------------------------------------ pure logic (unit-tested)
## Exactly round(n * p) targets (at least 1), shuffled, never on the first bus and
## never three in a row.
static func make_schedule(rng: RandomNumberGenerator, n: int, p: float) -> Array:
	var k := clampi(roundi(n * p), 1, n - 1)
	for _attempt in 200:
		var s := []
		for i in n:
			s.append(i < k)
		for i in range(n - 1, 0, -1):
			var j := rng.randi_range(0, i)
			var tmp: bool = s[i]
			s[i] = s[j]
			s[j] = tmp
		if s[0]:
			continue
		var ok := true
		for i in range(2, n):
			if s[i] and s[i - 1] and s[i - 2]:
				ok = false
				break
		if ok:
			return s
	var out := []
	for i in n:
		out.append(i % maxi(2, roundi(1.0 / maxf(p, 0.01))) == 1)
	return out


## Any route other than mine.
static func distractor(rng: RandomNumberGenerator, routes: Array, mine: String) -> String:
	var others := routes.filter(func(r): return str(r) != mine)
	return str(others[rng.randi_range(0, others.size() - 1)])
