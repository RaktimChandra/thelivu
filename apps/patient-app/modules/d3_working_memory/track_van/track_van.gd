## Task 3.C · Track the Delivery Van (client spec 1 Dec 2026, Working memory).
## Primary target: visuospatial working-memory updating.
##
## The van is shown at its start, then hidden. Movement cues appear one at a time;
## the patient moves the van in their mind and finally taps where it is now.
## Holding and updating one location is the skill; nothing is tapped in sequence.
##
## No speed pressure (client design boundary): each cue stays until the patient
## taps "Next move", and there is no answer time limit. In the practice block the
## van stays visible and moves with each cue ("visible practice").
##
## Difficulty, one variable per step (order in module.json):
##   moves  2 -> 5 hidden movements   ("longer movement sequences")
##   grid   3 -> 5 cells per side      ("a larger grid")
extends GameModule

const DIRS := {"up": Vector2i(0, -1), "down": Vector2i(0, 1), "left": Vector2i(-1, 0), "right": Vector2i(1, 0)}

var _arrow: ArrowView
var _next_btn: Button
var _grid: GridContainer
var _cells: Array[Button] = []
var _n := 3
var _start := Vector2i.ZERO
var _end := Vector2i.ZERO
var _pos := Vector2i.ZERO
var _path: Array = []
var _step := 0
var _token_tex: Texture2D
var _answering := false
var _err_dist: Array = []


func _build() -> void:
	_token_tex = ctx.theme.texture("token")
	set_prompt("")
	_arrow = ArrowView.new()
	_arrow.custom_minimum_size.y = Ui.s(190)
	_arrow.color = Color(str(ctx.theme.get_value("accent", "#1e7568")))
	stage.add_child(_arrow)
	var c := CenterContainer.new()
	c.size_flags_vertical = SIZE_EXPAND_FILL
	stage.add_child(c)
	_grid = GridContainer.new()
	_grid.add_theme_constant_override("h_separation", Ui.s(8))
	_grid.add_theme_constant_override("v_separation", Ui.s(8))
	c.add_child(_grid)
	_next_btn = Ui.button(ctx.t("next_move"), "primary", Ui.SIZE_L, 120)
	_next_btn.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	_next_btn.pressed.connect(_on_next)
	stage.add_child(_next_btn)


func _present_trial(_lv: int, p: Dictionary, _i: int) -> void:
	_answering = false
	var n := int(p.grid)
	if n != _n or _cells.is_empty():
		_n = n
		_make_grid()
	var plan := make_path(ctx.rng, _n, int(p.moves))
	_start = plan.start
	_path = plan.moves
	_end = plan.end
	_pos = _start
	_step = 0
	_clear_cells()
	_cell(_start).icon = _token_tex
	set_prompt(ctx.t("start_here"))
	_arrow.show_text("")
	_next_btn.text = ctx.t("hide_van") if not ctx.practice else ctx.t("next_move")
	_next_btn.visible = true
	_next_btn.disabled = false
	demo_tap(_next_btn, 1.4)


## Each press shows the next cue (self-paced). In practice the van moves visibly.
func _on_next() -> void:
	if _busy or _answering:
		return
	if not ctx.practice:
		_cell(_start).icon = null
	if _step >= _path.size():
		_ask()
		return
	var m: Dictionary = _path[_step]
	if ctx.practice:
		_cell(_pos).icon = null
		_pos += DIRS[m.dir]
		_cell(_pos).icon = _token_tex
	_step += 1
	set_prompt(ctx.t("follow"))
	_arrow.show_arrow(m.dir, _step, _path.size())
	Sfx.tick()
	_next_btn.text = ctx.t("next_move") if _step < _path.size() else ctx.t("done_moves")
	demo_tap(_next_btn, 1.1)


func _ask() -> void:
	_next_btn.visible = false
	if ctx.practice:
		_cell(_pos).icon = null
	set_prompt(ctx.t("where_now"))
	_arrow.show_text("")
	_answering = true
	for b in _cells:
		b.disabled = false
	mark_onset()
	demo_tap(_cell(_end), 1.2)


func _on_cell(pos: Vector2i) -> void:
	if not _answering or _busy:
		return
	_answering = false
	var rt := rt_ms()
	var ok := pos == _end
	for b in _cells:
		b.disabled = true
	_cell(_end).icon = _token_tex
	_paint(_end, Ui.GOOD)
	var dist := absi(pos.x - _end.x) + absi(pos.y - _end.y)
	if not ok:
		_paint(pos, Ui.SLATE)
		_err_dist.append(dist)
	complete_trial({
		"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt,
		"stimulus": {"grid": _n, "start": [_start.x, _start.y], "moves": _path.map(func(m): return m.dir), "end": [_end.x, _end.y]},
		"response": {"cell": [pos.x, pos.y], "distance": dist},
		"msg": I18n.t("fb.correct") if ok else (ctx.t("close") if dist == 1 else ctx.t("here_it_was")),
		"wait": 1.3 if ok else 2.2,
	})


func _measures() -> Dictionary:
	var mean := 0.0
	for d in _err_dist:
		mean += float(d)
	return {"error_distance_mean": snappedf(mean / _err_dist.size(), 0.01) if not _err_dist.is_empty() else 0.0,
		"errors_one_cell": _err_dist.count(1)}


func _make_grid() -> void:
	for b in _cells:
		b.queue_free()
	_cells.clear()
	_grid.columns = _n
	var size := Ui.fit(clampi(560 / _n, 100, 170), _n, 8)
	for y in _n:
		for x in _n:
			var b := Button.new()
			b.custom_minimum_size = Vector2(size, size)
			b.expand_icon = true
			b.icon_alignment = HORIZONTAL_ALIGNMENT_CENTER
			b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
			b.add_theme_constant_override("icon_max_width", int(size * 0.7))
			b.add_theme_color_override("icon_disabled_color", Color.WHITE)
			b.pressed.connect(_on_cell.bind(Vector2i(x, y)))
			_grid.add_child(b)
			_cells.append(b)


func _clear_cells() -> void:
	for b in _cells:
		b.icon = null
		b.disabled = true
		_style(b, Color(str(ctx.theme.get_value("cell", "#fbfcfb"))), Color(str(ctx.theme.get_value("line", "#d2deda"))))


func _paint(pos: Vector2i, col: Color) -> void:
	_style(_cell(pos), Color(col, 0.18), col)


func _style(b: Button, bg: Color, edge: Color) -> void:
	for st in ["normal", "disabled"]:
		b.add_theme_stylebox_override(st, Ui.box(bg, 14, edge, 3))
	b.add_theme_stylebox_override("hover", Ui.box(bg.darkened(0.05), 14, Ui.TEAL, 3))
	b.add_theme_stylebox_override("pressed", Ui.box(Ui.TEAL_SOFT, 14, Ui.TEAL, 4))
	b.add_theme_stylebox_override("focus", Ui.box(Color.TRANSPARENT, 14, Ui.TURMERIC, 4))


func _cell(p: Vector2i) -> Button:
	return _cells[p.y * _n + p.x]


# ------------------------------------------------------------------ pure logic (unit-tested)
## Returns {start: Vector2i, moves: [{dir}], end: Vector2i}. One-cell moves only; the
## van never leaves the grid, never simply undoes the previous move, and ends
## somewhere other than its start.
static func make_path(rng: RandomNumberGenerator, n: int, moves: int) -> Dictionary:
	for _attempt in 300:
		var start := Vector2i(rng.randi_range(0, n - 1), rng.randi_range(0, n - 1))
		var pos := start
		var out := []
		var prev := ""
		var ok := true
		for i in moves:
			var opts := []
			for d in DIRS:
				var np: Vector2i = pos + DIRS[d]
				if np.x < 0 or np.y < 0 or np.x >= n or np.y >= n:
					continue
				if prev != "" and DIRS[d] == -DIRS[prev]:
					continue
				opts.append(d)
			if opts.is_empty():
				ok = false
				break
			var d: String = opts[rng.randi_range(0, opts.size() - 1)]
			pos += DIRS[d]
			prev = d
			out.append({"dir": d})
		if ok and pos != start:
			return {"start": start, "moves": out, "end": pos}
	return {"start": Vector2i.ZERO, "moves": [{"dir": "right"}], "end": Vector2i(1, 0)}


## Big drawn arrow (no font glyphs needed) and a move counter.
class ArrowView extends Control:
	var color := Ui.TEAL
	var _dir := ""
	var _text := ""
	var _count := ""
	var _a := 1.0

	func show_arrow(d: String, i: int, total: int) -> void:
		_dir = d
		_text = ""
		_count = "%d / %d" % [i, total]
		_a = 0.0
		create_tween().tween_method(func(v): _a = v; queue_redraw(), 0.0, 1.0, 0.15)

	func show_text(t: String) -> void:
		_dir = ""
		_text = t
		_count = ""
		queue_redraw()

	func _draw() -> void:
		var c := size / 2.0
		var f: Font = Ui.body_bold if Ui.body_bold else get_theme_default_font()
		if _dir == "":
			var fs := Ui.s(Ui.SIZE_L)
			var w := f.get_string_size(_text, HORIZONTAL_ALIGNMENT_LEFT, -1, fs).x
			draw_string(f, Vector2(c.x - w / 2.0, c.y + fs * 0.35), _text, HORIZONTAL_ALIGNMENT_LEFT, -1, fs, Ui.INK)
			return
		var ang: float = {"right": 0.0, "down": PI / 2, "left": PI, "up": -PI / 2}[_dir]
		var L := minf(size.y * 0.42, 110.0)
		var pts := PackedVector2Array([Vector2(-L, -L * 0.18), Vector2(L * 0.25, -L * 0.18), Vector2(L * 0.25, -L * 0.48),
			Vector2(L, 0), Vector2(L * 0.25, L * 0.48), Vector2(L * 0.25, L * 0.18), Vector2(-L, L * 0.18)])
		draw_colored_polygon(Transform2D(ang, c) * pts, Color(color, _a))
		var cs := Ui.s(Ui.SIZE_S)
		draw_string(f, Vector2(8, cs + 4), _count, HORIZONTAL_ALIGNMENT_LEFT, -1, cs, Ui.MUTED)
