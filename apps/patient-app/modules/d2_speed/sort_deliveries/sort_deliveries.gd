## Task 2.A · Sort the Deliveries (client spec 1 Dec 2026, Speed of processing).
## Primary target: rapid visual discrimination and categorisation.
##
## Parcels come along a belt one at a time. Each carries a zone sticker (colour AND
## shape, so colour is never the only cue). Tap the bin with the same sticker. The
## bins are the key, so the mapping is always visible and memory load stays flat.
##
## One difficulty variable: `pace_s`, the time a parcel stays on the belt.
## 0 = self-paced (the parcel waits). Categories and mapping never change across
## levels, as the client asks. Themes change the scene, never the timing.
extends GameModule

const Token := preload("sort_token.gd")
## Soft time goal for self-paced blocks (speed is judged second, ADR-0008).
const SELF_PACED_GOAL_S := 3.0
const IDLE_S := 30.0

var _belt: Control
var _parcel: Control
var _bins: Array = []        # [{zone: int, node: Button, token: Control}]
var _zones: Array = []
var _items: Array = []
var _answer := -1
var _zone := 0
var _prev2 := -2
var _move: Tween
var _wrong := 0
var _missed := 0


class Belt:
	extends Control
	var offset := 0.0

	func _draw() -> void:
		var r := Rect2(Vector2(0, size.y * 0.72), Vector2(size.x, size.y * 0.2))
		draw_style_box(Ui.box(Color("c9d3d0"), 14), r)
		var step := 46.0
		var x := fmod(offset, step) - step
		while x < size.x:
			draw_line(Vector2(x, r.position.y + 6), Vector2(x + 18, r.end.y - 6), Color("b3bfbb"), 4.0)
			x += step


func _build() -> void:
	_zones = ctx.theme.get_value("zones", [])
	_items = ctx.theme.get_value("items", [])
	set_prompt(ctx.t("prompt"))
	_belt = Belt.new()
	_belt.custom_minimum_size = Vector2(0, Ui.s(300))
	_belt.size_flags_vertical = SIZE_EXPAND_FILL
	_belt.clip_contents = true
	stage.add_child(_belt)
	_parcel = Token.new()
	_parcel.custom_minimum_size = Vector2(Ui.s(210), Ui.s(210))
	_parcel.size = _parcel.custom_minimum_size
	_parcel.radius = 30
	_parcel.sticker = true
	_parcel.mouse_filter = MOUSE_FILTER_IGNORE
	_belt.add_child(_parcel)
	var row := Ui.hbox(12)
	row.custom_minimum_size.y = Ui.s(230)
	stage.add_child(row)
	for z in _zones.size():
		var b := Button.new()
		b.size_flags_horizontal = SIZE_EXPAND_FILL
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		for st in ["normal", "hover", "disabled"]:
			b.add_theme_stylebox_override(st, Ui.box(Ui.PAPER, 22, Ui.LINE, 2))
		b.add_theme_stylebox_override("pressed", Ui.pressed_box(Ui.box(Ui.PAPER, 22, Ui.LINE, 2)))
		b.add_theme_stylebox_override("focus", Ui.box(Ui.PAPER, 22, Ui.TURMERIC, 4))
		var v := Ui.vbox(6)
		Ui.fill(v)
		v.mouse_filter = MOUSE_FILTER_IGNORE
		v.alignment = BoxContainer.ALIGNMENT_CENTER
		b.add_child(v)
		var m := MarginContainer.new()
		m.mouse_filter = MOUSE_FILTER_IGNORE
		for side in ["left", "right", "top"]:
			m.add_theme_constant_override("margin_" + side, Ui.s(12))
		m.size_flags_vertical = SIZE_EXPAND_FILL
		v.add_child(m)
		var t := Token.new()
		t.mouse_filter = MOUSE_FILTER_IGNORE
		t.colour = Color(str(_zones[z].hex))
		t.glyph = str(_zones[z].glyph)
		m.add_child(t)
		var name := Ui.label(ctx.theme.localized(_zones[z].name), Ui.SIZE_XS, Ui.MUTED, true, HORIZONTAL_ALIGNMENT_CENTER, false)
		name.mouse_filter = MOUSE_FILTER_IGNORE
		name.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
		v.add_child(name)
		b.pressed.connect(_on_bin.bind(z))
		row.add_child(b)
		_bins.append({"zone": z, "node": b, "token": t})
	set_process(true)


func _process(delta: float) -> void:
	if _move and _move.is_running() and _belt:
		(_belt as Belt).offset += delta * 120.0
		_belt.queue_redraw()


func _present_trial(_lv: int, p: Dictionary, _i: int) -> void:
	if _belt.size.x < 1.0:
		await get_tree().process_frame
		await get_tree().process_frame
	var prev := _zone if _i > 0 else -1
	_zone = next_zone(ctx.rng, _zones.size(), prev, _prev2)
	_prev2 = prev
	_answer = _zone
	_parcel.colour = Color(str(_zones[_zone].hex))
	_parcel.glyph = str(_zones[_zone].glyph)
	_parcel.icon = ctx.theme.texture(str(ctx.pick(_items))) if not _items.is_empty() else null
	_parcel.outline = Ui.LINE
	_parcel.modulate.a = 1.0
	_parcel.queue_redraw()
	for b in _bins:
		b.node.disabled = false
		b.token.outline = Ui.LINE
		b.token.queue_redraw()
	var y := (_belt.size.y * 0.72) - _parcel.size.y + Ui.s(14)
	var pace := scaled_s(p, "pace_s", 0.0)
	if _move:
		_move.kill()
	_move = create_tween()
	if pace <= 0.0:
		_parcel.position = Vector2(-_parcel.size.x, y)
		_move.tween_property(_parcel, "position:x", (_belt.size.x - _parcel.size.x) / 2.0, 0.45).set_ease(Tween.EASE_OUT).set_trans(Tween.TRANS_CUBIC)
		after(IDLE_S, _on_missed)
	else:
		# Enter quickly, then glide across; the parcel is reachable the whole time.
		_parcel.position = Vector2(-_parcel.size.x * 0.6, y)
		_move.tween_property(_parcel, "position:x", _belt.size.x - _parcel.size.x * 0.4, pace)
		after(pace, _on_missed)
	mark_onset()
	demo_tap(_bins[_answer].node, 0.9 if pace <= 0.0 or pace > 1.6 else pace * 0.5)


func _goal_ms(p: Dictionary) -> int:
	return goal_ms(p, "pace_s") if float(p.get("pace_s", 0.0)) > 0.0 else int(SELF_PACED_GOAL_S * 1000.0 * ctx.goal_scale)


func _on_bin(z: int) -> void:
	if _busy:
		return
	var rt := rt_ms()
	var p := ctx.params(level())
	var ok := z == _answer
	if _move:
		_move.kill()
	for b in _bins:
		b.node.disabled = true
	_mark(_bins[_answer].token, Ui.GOOD)
	if not ok:
		_wrong += 1
		_mark(_bins[z].token, Ui.SLATE)
	create_tween().tween_property(_parcel, "modulate:a", 0.0, 0.25)
	complete_trial({
		"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt,
		"success": ok and rt <= _goal_ms(p),
		"stimulus": {"zone": _zones[_answer].id, "pace_s": float(p.get("pace_s", 0.0))},
		"response": {"zone": _zones[z].id},
		"msg": I18n.t("fb.correct") if ok else ctx.t("match_sticker"),
		"wait": 0.5 if ok else 1.3,
	})


func _on_missed() -> void:
	if _busy:
		return
	var p := ctx.params(level())
	_missed += 1
	for b in _bins:
		b.node.disabled = true
	_mark(_bins[_answer].token, Ui.GOOD)
	create_tween().tween_property(_parcel, "modulate:a", 0.0, 0.25)
	complete_trial({"correct": false, "kind": "omission", "rt_ms": -1,
		"stimulus": {"zone": _zones[_answer].id, "pace_s": float(p.get("pace_s", 0.0))},
		"response": {"reason": "went_past" if float(p.get("pace_s", 0.0)) > 0.0 else "idle"},
		"msg": ctx.t("went_past"), "wait": 1.2})


func _measures() -> Dictionary:
	var minutes := maxf(elapsed_s() / 60.0, 0.05)
	return {"correct_per_min": snappedf(float(_res.correct) / minutes, 0.1), "wrong_bin": _wrong, "missed": _missed}


func _mark(t: Control, col: Color) -> void:
	t.outline = col
	t.queue_redraw()


# ------------------------------------------------------------------ pure logic (unit-tested)
## Next parcel's zone: uniform over zones, never the same zone three times running
## (long runs let a patient answer without looking).
static func next_zone(rng: RandomNumberGenerator, n: int, prev: int, prev2 := -2) -> int:
	var z := rng.randi_range(0, n - 1)
	if z == prev and prev == prev2:
		z = (z + rng.randi_range(1, n - 1)) % n
	return z
