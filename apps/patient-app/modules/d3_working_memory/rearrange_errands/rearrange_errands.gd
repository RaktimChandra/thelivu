## Task 3.B · Rearrange the Errands (client spec 1 Dec 2026, Working memory).
## Primary target: verbal working-memory manipulation.
##
## A short sequence of errands is spoken (and shown, one at a time), then hidden.
## One instruction follows, such as "Move the last errand to the beginning". The
## patient taps the errands in the new order. Holding the sequence AND reordering
## it in mind is the skill.
##
## The rule is fixed for the whole block (client design boundary: frequent rule
## changes add executive demand). Each block uses one of two single-move rules of
## equal difficulty: last-to-first or first-to-last.
##
## Difficulty, one variable: `length` 2 -> 3 -> 4 -> 5 -> 6 errands
## ("two errands" -> "three or four" -> "a longer sequence, same rule").
## No speed pressure: there is no answer time limit.
extends GameModule

const SHOW_S := 2.4
const RULES := ["last_to_first", "first_to_last"]

var _pool: Array = []
var _rule := ""
var _title: Label
var _area: VBoxContainer
var _seq: Array = []
var _target: Array = []
var _placed: Array = []
var _cards := {}
var _undo: Button
var _done: Button
var _pos_errors := 0


func _build() -> void:
	_pool = ctx.theme.get_value("errands", [])
	_rule = str(ctx.pick(RULES))
	set_prompt("")
	_title = Ui.label("", Ui.SIZE_L, Ui.INK, true, HORIZONTAL_ALIGNMENT_CENTER)
	stage.add_child(_title)
	var rule := Ui.label(ctx.t("rule_" + _rule), Ui.SIZE_M, Ui.TEAL_DARK, true, HORIZONTAL_ALIGNMENT_CENTER)
	rule.add_theme_stylebox_override("normal", Ui.box(Ui.TEAL_SOFT, 16, Color.TRANSPARENT, 0, 12))
	stage.add_child(rule)
	_area = Ui.vbox(14)
	_area.size_flags_vertical = SIZE_EXPAND_FILL
	_area.alignment = BoxContainer.ALIGNMENT_CENTER
	stage.add_child(_area)


func _clear() -> void:
	for c in _area.get_children():
		c.queue_free()


func _present_trial(_lv: int, p: Dictionary, _i: int) -> void:
	_seq = pick_errands(ctx.rng, _pool.size(), int(p.length))
	_target = apply_rule(_seq, _rule)
	_placed = []
	_clear()
	_title.text = ctx.t("listen")
	var ready := Ui.button(ctx.t("start"), "primary", Ui.SIZE_L, 120, "speaker")
	ready.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	ready.pressed.connect(func():
		ready.queue_free()
		_say_errand(0))
	_area.add_child(ready)
	demo_tap(ready, 1.2)


func _phrase(idx: int) -> String:
	return ctx.theme.localized(_pool[idx].name)


func _card(idx: int, side: int) -> PanelContainer:
	var c := PanelContainer.new()
	c.add_theme_stylebox_override("panel", Ui.box(Ui.PAPER, 18, Ui.LINE, 2, 12))
	var h := Ui.hbox(14)
	c.add_child(h)
	var t := TextureRect.new()
	t.custom_minimum_size = Vector2(side, side)
	t.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	t.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	t.texture = ctx.theme.texture(str(_pool[idx].id))
	t.mouse_filter = MOUSE_FILTER_IGNORE
	h.add_child(t)
	var l := Ui.label(_phrase(idx), Ui.SIZE_M, Ui.INK, true)
	l.size_flags_horizontal = SIZE_EXPAND_FILL
	l.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	l.mouse_filter = MOUSE_FILTER_IGNORE
	h.add_child(l)
	return c


func _say_errand(k: int) -> void:
	_clear()
	if k >= _seq.size():
		_title.text = ctx.t("now_rearrange")
		if not demo:
			Voice.call_out(ctx.t("rule_" + _rule))
		after(SHOW_S, _ask)
		return
	_title.text = ctx.t("errand_n", {"n": k + 1, "total": _seq.size()})
	var c := _card(int(_seq[k]), Ui.s(150))
	_area.add_child(c)
	if not demo:
		Voice.call_out(_phrase(int(_seq[k])))
	after(SHOW_S * ctx.goal_scale, _say_errand.bind(k + 1))


func _ask() -> void:
	_clear()
	_title.text = ctx.t("tap_in_order")
	_cards = {}
	var order := ctx.shuffled(_seq)
	for idx in order:
		var b := Button.new()
		b.custom_minimum_size = Vector2(0, Ui.s(124) if _seq.size() <= 4 else Ui.s(104))
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		for st in ["normal", "hover", "pressed", "disabled", "focus"]:
			b.add_theme_stylebox_override(st, StyleBoxEmpty.new())
		var c := _card(int(idx), Ui.s(96) if _seq.size() <= 4 else Ui.s(78))
		c.mouse_filter = MOUSE_FILTER_IGNORE
		Ui.fill(c)
		b.add_child(c)
		var badge := Ui.label("", Ui.SIZE_L, Color.WHITE, true, HORIZONTAL_ALIGNMENT_CENTER, false)
		badge.add_theme_stylebox_override("normal", Ui.box(Ui.TEAL, 99, Color.TRANSPARENT, 0, 8))
		badge.custom_minimum_size = Vector2(Ui.s(64), Ui.s(64))
		badge.visible = false
		badge.mouse_filter = MOUSE_FILTER_IGNORE
		(c.get_child(0) as HBoxContainer).add_child(badge)
		b.pressed.connect(_on_pick.bind(int(idx)))
		_area.add_child(b)
		_cards[int(idx)] = {"btn": b, "badge": badge, "panel": c}
	var row := Ui.hbox(14)
	_undo = Ui.button(I18n.t("common.undo"), "ghost", Ui.SIZE_M, 96, "back")
	_undo.size_flags_horizontal = SIZE_EXPAND_FILL
	_undo.disabled = true
	_undo.pressed.connect(_on_undo)
	_done = Ui.button(ctx.t("done"), "primary", Ui.SIZE_M, 96, "check")
	_done.size_flags_horizontal = SIZE_EXPAND_FILL
	_done.disabled = true
	_done.pressed.connect(_on_done)
	for b in [_undo, _done]:
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		row.add_child(b)
	_area.add_child(row)
	mark_onset()
	if demo:
		var d := 0.8
		for idx in _target:
			after(d, func(): demo_tap(_cards[int(idx)].btn, 0.0))
			d += 1.0
		after(d, func(): demo_tap(_done, 0.0))


func _on_pick(idx: int) -> void:
	if _busy or idx in _placed:
		return
	_placed.append(idx)
	var c: Dictionary = _cards[idx]
	c.badge.text = str(_placed.size())
	c.badge.visible = true
	c.panel.add_theme_stylebox_override("panel", Ui.box(Ui.TEAL_SOFT, 18, Ui.TEAL, 3, 12))
	_undo.disabled = false
	_done.disabled = _placed.size() < _seq.size()


func _on_undo() -> void:
	if _busy or _placed.is_empty():
		return
	var idx: int = _placed.pop_back()
	var c: Dictionary = _cards[idx]
	c.badge.visible = false
	c.panel.add_theme_stylebox_override("panel", Ui.box(Ui.PAPER, 18, Ui.LINE, 2, 12))
	_undo.disabled = _placed.is_empty()
	_done.disabled = true


func _on_done() -> void:
	if _busy or _placed.size() < _seq.size():
		return
	var rt := rt_ms()
	var wrong := positions_wrong(_target, _placed)
	_pos_errors += wrong
	var ok := wrong == 0
	_undo.disabled = true
	_done.disabled = true
	for idx in _cards:
		var c: Dictionary = _cards[idx]
		c.btn.disabled = true
		var right_pos: int = _target.find(idx)
		c.badge.text = str(right_pos + 1)
		var good: bool = _placed.find(idx) == right_pos
		c.badge.add_theme_stylebox_override("normal", Ui.box(Ui.GOOD if good else Ui.SLATE, 99, Color.TRANSPARENT, 0, 8))
	complete_trial({"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt,
		"stimulus": {"sequence": _seq.map(func(x): return _pool[x].id), "rule": _rule, "target": _target.map(func(x): return _pool[x].id)},
		"response": {"order": _placed.map(func(x): return _pool[x].id), "positions_wrong": wrong},
		"msg": I18n.t("fb.correct") if ok else ctx.t("fb_order"), "wait": 1.4 if ok else 3.0})


func _measures() -> Dictionary:
	return {"sequencing_errors": _pos_errors, "rule": _rule}


# ------------------------------------------------------------------ pure logic (unit-tested)
static func pick_errands(rng: RandomNumberGenerator, pool: int, n: int) -> Array:
	var idx := range(pool)
	for i in range(idx.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = idx[i]
		idx[i] = idx[j]
		idx[j] = tmp
	return idx.slice(0, n)


static func apply_rule(seq: Array, rule: String) -> Array:
	var out := seq.duplicate()
	if out.size() < 2:
		return out
	if rule == "last_to_first":
		out.push_front(out.pop_back())
	else:
		out.push_back(out.pop_front())
	return out


## Number of positions where the answer differs from the target order.
static func positions_wrong(target: Array, answer: Array) -> int:
	var n := 0
	for i in target.size():
		if i >= answer.size() or answer[i] != target[i]:
			n += 1
	return n
