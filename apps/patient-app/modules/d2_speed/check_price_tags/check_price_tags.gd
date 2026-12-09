## Task 2.B · Check the Price Tags (client spec 1 Dec 2026, Speed of processing).
## Primary target: speeded visual comparison.
##
## A shelf tag and the patient's shopping slip each show a short code. Same or
## different? Both codes stay on screen, so nothing has to be remembered.
## Codes are simple symbols by default; the "prices" theme uses digits and is
## meant for patients whose readiness check shows comfortable reading.
##
## Difficulty, one variable per step (order in module.json):
##   length   2 -> 4 positions                  ("longer codes")
##   differ   "all" -> "one" position differs  ("codes differing in one position")
##   limit_s  0 (no limit) -> 6 -> 3.2 s        ("faster comparison, complexity constant")
extends GameModule

const SHAPES := ["circle", "triangle", "square", "star", "diamond", "plus"]
const IDLE_S := 30.0

var _tag: Control
var _slip: Control
var _same_btn: Button
var _diff_btn: Button
var _is_same := true
var _missed_mismatch := 0
var _false_mismatch := 0


## Draws a code as a row of symbol or digit cells.
class Code:
	extends Control
	var cells: Array = []
	var digits := false
	var ink := Color("16302b")

	func _draw() -> void:
		var n := cells.size()
		if n == 0:
			return
		var cell := minf(size.y * 0.9, size.x / float(n) * 0.82)
		var gap := (size.x - cell * n) / float(n + 1)
		for i in n:
			var c := Vector2(gap + i * (cell + gap) + cell / 2.0, size.y / 2.0)
			if digits:
				var f := get_theme_default_font()
				var fs := int(cell * 0.95)
				var s := str(cells[i])
				var w := f.get_string_size(s, HORIZONTAL_ALIGNMENT_LEFT, -1, fs).x
				draw_string(f, c + Vector2(-w / 2.0, fs * 0.36), s, HORIZONTAL_ALIGNMENT_LEFT, -1, fs, ink)
			else:
				_shape(str(SHAPES[int(cells[i])]), c, cell * 0.4)

	func _shape(kind: String, c: Vector2, r: float) -> void:
		match kind:
			"circle":
				draw_circle(c, r, ink)
			"square":
				draw_rect(Rect2(c - Vector2(r, r) * 0.88, Vector2(r, r) * 1.76), ink)
			"triangle":
				draw_colored_polygon(PackedVector2Array([c + Vector2(0, -r), c + Vector2(r, r * 0.82), c + Vector2(-r, r * 0.82)]), ink)
			"diamond":
				draw_colored_polygon(PackedVector2Array([c + Vector2(0, -r), c + Vector2(r * 0.8, 0), c + Vector2(0, r), c + Vector2(-r * 0.8, 0)]), ink)
			"plus":
				draw_rect(Rect2(c - Vector2(r, r * 0.3), Vector2(r * 2.0, r * 0.6)), ink)
				draw_rect(Rect2(c - Vector2(r * 0.3, r), Vector2(r * 0.6, r * 2.0)), ink)
			"star":
				var pts := PackedVector2Array()
				for i in 10:
					var a := -PI / 2 + i * PI / 5
					pts.append(c + Vector2(cos(a), sin(a)) * (r * 1.1 if i % 2 == 0 else r * 0.46))
				draw_colored_polygon(pts, ink)


func _build() -> void:
	set_prompt(ctx.t("prompt"))
	var c := VBoxContainer.new()
	c.size_flags_vertical = SIZE_EXPAND_FILL
	c.alignment = BoxContainer.ALIGNMENT_CENTER
	c.add_theme_constant_override("separation", Ui.s(30))
	stage.add_child(c)
	_tag = _make_card(c, ctx.theme.text("tag_label"), Color(str(ctx.theme.get_value("tag_colour", "#f6e7c8"))), Ui.TURMERIC)
	_slip = _make_card(c, ctx.theme.text("slip_label"), Ui.PAPER, Ui.LINE)
	var row := Ui.hbox(18)
	stage.add_child(row)
	_same_btn = Ui.button(ctx.t("same"), "primary", Ui.SIZE_L, 150)
	_diff_btn = Ui.button(ctx.t("different"), "warm", Ui.SIZE_L, 150)
	for b in [_same_btn, _diff_btn]:
		b.size_flags_horizontal = SIZE_EXPAND_FILL
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		row.add_child(b)
	_same_btn.pressed.connect(_answer.bind(true))
	_diff_btn.pressed.connect(_answer.bind(false))


func _make_card(parent: Control, caption: String, bg: Color, border: Color) -> Control:
	var p := PanelContainer.new()
	p.add_theme_stylebox_override("panel", Ui.box(bg, 20, border, 4, 18))
	var v := Ui.vbox(4)
	p.add_child(v)
	v.add_child(Ui.label(caption, Ui.SIZE_XS, Ui.MUTED, true))
	var code := Code.new()
	code.custom_minimum_size = Vector2(0, Ui.s(120))
	code.digits = ctx.theme.get_value("alphabet", "shapes") == "digits"
	v.add_child(code)
	parent.add_child(p)
	return code


func _present_trial(_lv: int, p: Dictionary, _i: int) -> void:
	var n_sym := 10 if _tag.digits else SHAPES.size()
	var a := make_code(ctx.rng, int(p.length), n_sym)
	_is_same = ctx.rng.randf() < 0.5
	var b := a if _is_same else mismatch(ctx.rng, a, str(p.differ), n_sym)
	_tag.cells = a
	_slip.cells = b
	for x in [_tag, _slip]:
		x.queue_redraw()
	for btn in [_same_btn, _diff_btn]:
		btn.disabled = false
	mark_onset()
	var limit := scaled_s(p, "limit_s", 0.0)
	after(limit if limit > 0.0 else IDLE_S, _on_timeout)
	demo_tap(_same_btn if _is_same else _diff_btn, 1.4 if limit <= 0.0 else minf(1.4, limit * 0.5))


## Soft goal: the time limit when there is one; otherwise 1.6 s plus 0.5 s per position.
func _goal(p: Dictionary) -> int:
	if float(p.get("limit_s", 0.0)) > 0.0:
		return goal_ms(p, "limit_s")
	return int((1.6 + 0.5 * int(p.length)) * 1000.0 * ctx.goal_scale)


func _answer(said_same: bool) -> void:
	if _busy:
		return
	var rt := rt_ms()
	var p := ctx.params(level())
	var ok := said_same == _is_same
	if not ok:
		if said_same:
			_missed_mismatch += 1
		else:
			_false_mismatch += 1
	for btn in [_same_btn, _diff_btn]:
		btn.disabled = true
	complete_trial({
		"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt, "success": ok and rt <= _goal(p),
		"stimulus": {"tag": _tag.cells, "slip": _slip.cells, "same": _is_same, "length": int(p.length), "differ": str(p.differ)},
		"response": {"said_same": said_same},
		"msg": I18n.t("fb.correct") if ok else (ctx.t("look_again_diff") if not _is_same else ctx.t("look_again_same")),
		"wait": 0.6 if ok else 1.6,
	})


func _on_timeout() -> void:
	if _busy:
		return
	var p := ctx.params(level())
	for btn in [_same_btn, _diff_btn]:
		btn.disabled = true
	complete_trial({"correct": false, "kind": "omission", "rt_ms": -1,
		"stimulus": {"same": _is_same, "length": int(p.length), "differ": str(p.differ)},
		"response": {"reason": "time"}, "msg": ctx.t("next_one"), "wait": 1.2})


func _measures() -> Dictionary:
	return {"missed_mismatches": _missed_mismatch, "false_mismatches": _false_mismatch}


# ------------------------------------------------------------------ pure logic (unit-tested)
## A code of `length` symbols drawn from 0..n_sym-1, no symbol twice in a row.
static func make_code(rng: RandomNumberGenerator, length: int, n_sym: int) -> Array:
	var out := []
	for i in length:
		var s := rng.randi_range(0, n_sym - 1)
		while i > 0 and s == out[i - 1]:
			s = rng.randi_range(0, n_sym - 1)
		out.append(s)
	return out


## A different code: "all" changes every position; "one" changes exactly one.
static func mismatch(rng: RandomNumberGenerator, code: Array, mode: String, n_sym: int) -> Array:
	var out := code.duplicate()
	var positions := range(code.size()) if mode == "all" else [rng.randi_range(0, code.size() - 1)]
	for i in positions:
		out[i] = (int(code[i]) + rng.randi_range(1, n_sym - 1)) % n_sym
	return out
