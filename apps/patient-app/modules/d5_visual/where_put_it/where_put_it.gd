## Task 5.A · Where Did I Put It? (client spec 1 Dec 2026, Visual learning).
## Primary target: object-location learning.
##
## Household objects sit in the compartments of a cupboard. The patient studies the
## scene, it disappears (client design principle: remove the material before
## retrieval), and they put every object back in its place: tap an object, then a
## compartment. Objects can be moved again before Done.
##
## Each arrangement is tested twice: right after study (a short 2 s gap) and after
## the level's delay. Three arrangements per block = 6 trials. Retention after delay
## is the delayed score compared with the immediate one.
##
## Difficulty, one variable per step (order in module.json):
##   objects    3 -> 4 -> 5 -> 6 in a 3 x 3 cupboard   ("more object-location associations")
##   delay_s    10 -> 30 -> 60 s of filler              ("longer delay")
##   locations  "distinct" -> "similar"                  (compartments with their own colour
##              and mark -> all compartments look the same: "visually similar locations")
extends GameModule

const COLS := 3
const N_CELLS := 9
const MIN_STUDY_S := 3.0
const CELL_COLOURS := ["#f4d6cc", "#d6e9d4", "#d4e3f2", "#f6ecc4", "#e6d8f0", "#f2dbe7", "#d9efef", "#efe0cf", "#e2e6d2"]
const MARKS := ["circle", "triangle", "square", "star", "diamond", "plus", "ring", "bar", "dot2"]

var _pool: Array = []
var _title: Label
var _area: VBoxContainer
var _arr: Dictionary = {}        # cell -> object id
var _cells: Array = []
var _placed := {}                # object id -> cell
var _holding := ""
var _tray := {}
var _phase := 0                  # 0 immediate, 1 delayed
var _done_btn: Button
var _st := {"imm": [], "del": [], "swaps": 0}


## A cupboard compartment; draws its own background and identifying mark.
class Cell:
	extends Button
	var bg := Color("efe4d0")
	var mark := ""
	var distinct := true

	func _draw() -> void:
		if not distinct or mark == "":
			return
		var c := Vector2(size.x * 0.12, size.y * 0.12)
		var r := size.x * 0.06
		var col := Color(0.2, 0.2, 0.2, 0.55)
		match mark:
			"circle": draw_circle(c, r, col)
			"square": draw_rect(Rect2(c - Vector2(r, r), Vector2(r, r) * 2.0), col)
			"triangle": draw_colored_polygon(PackedVector2Array([c + Vector2(0, -r), c + Vector2(r, r), c + Vector2(-r, r)]), col)
			"diamond": draw_colored_polygon(PackedVector2Array([c + Vector2(0, -r), c + Vector2(r, 0), c + Vector2(0, r), c + Vector2(-r, 0)]), col)
			"plus":
				draw_rect(Rect2(c - Vector2(r, r * 0.3), Vector2(r * 2, r * 0.6)), col)
				draw_rect(Rect2(c - Vector2(r * 0.3, r), Vector2(r * 0.6, r * 2)), col)
			"ring": draw_arc(c, r, 0, TAU, 24, col, r * 0.5)
			"bar": draw_rect(Rect2(c - Vector2(r * 1.2, r * 0.35), Vector2(r * 2.4, r * 0.7)), col)
			"dot2":
				draw_circle(c - Vector2(r * 0.6, 0), r * 0.5, col)
				draw_circle(c + Vector2(r * 0.6, 0), r * 0.5, col)
			_:
				var pts := PackedVector2Array()
				for i in 10:
					var a := -PI / 2 + i * PI / 5
					pts.append(c + Vector2(cos(a), sin(a)) * (r * 1.2 if i % 2 == 0 else r * 0.5))
				draw_colored_polygon(pts, col)


func _build() -> void:
	_pool = ctx.theme.get_value("objects", [])
	set_prompt("")
	_title = prompt   # the shared heading row: same place and style in every game
	_area = Ui.vbox(14)
	_area.size_flags_vertical = SIZE_EXPAND_FILL
	_area.alignment = BoxContainer.ALIGNMENT_CENTER
	stage.add_child(_area)


func _clear() -> void:
	for c in _area.get_children():
		c.queue_free()


func _present_trial(_lv: int, p: Dictionary, i: int) -> void:
	_phase = i % 2
	if _phase == 0:
		_arr = make_arrangement(ctx.rng, _pool.map(func(o): return str(o)), int(p.objects), N_CELLS)
		_study(p)
	else:
		_clear()
		_title.text = ctx.t("break_first")
		var f := FillerTask.new()
		f.seconds = 4.0 if (ctx.practice or demo) else float(p.delay_s)
		f.demo = demo
		f.size_flags_vertical = SIZE_EXPAND_FILL
		f.finished.connect(func(_a, _b): _ask(p))
		_area.add_child(f)


func _cupboard(p: Dictionary, show: bool) -> GridContainer:
	var distinct := str(p.locations) == "distinct"
	var g := GridContainer.new()
	g.columns = COLS
	g.add_theme_constant_override("h_separation", Ui.s(10))
	g.add_theme_constant_override("v_separation", Ui.s(10))
	_cells = []
	for k in N_CELLS:
		var b := Cell.new()
		var cw := Ui.fit(176, COLS, 10, 24)   # inside the cupboard frame
		b.custom_minimum_size = Vector2(cw, int(cw * 150.0 / 176.0))
		b.distinct = distinct
		b.mark = MARKS[k]
		b.bg = Color(CELL_COLOURS[k]) if distinct else Color("efe4d0")
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		b.expand_icon = true
		b.icon_alignment = HORIZONTAL_ALIGNMENT_CENTER
		b.add_theme_constant_override("icon_max_width", Ui.s(96))
		b.add_theme_color_override("icon_disabled_color", Color.WHITE)
		_style_cell(b, false)
		if show and _arr.has(k):
			b.icon = ctx.theme.texture(_arr[k])
		b.pressed.connect(_on_cell.bind(k))
		g.add_child(b)
		_cells.append(b)
	return g


func _style_cell(b: Cell, hot: bool) -> void:
	var edge := Ui.TURMERIC if hot else Color("a1764b")
	for st in ["normal", "hover", "pressed", "disabled"]:
		b.add_theme_stylebox_override(st, Ui.box(b.bg, 12, edge, 4 if hot else 3))
	b.add_theme_stylebox_override("focus", Ui.box(Color.TRANSPARENT, 12, Ui.TURMERIC, 4))


func _study(p: Dictionary) -> void:
	_clear()
	_title.text = ctx.t("study")
	var frame := _frame()
	frame.get_child(0).add_child(_cupboard(p, true))
	_area.add_child(frame)
	for b in _cells:
		b.disabled = true
	var ready := Ui.button(ctx.t("got_it"), "primary", Ui.SIZE_L, 110)
	ready.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	ready.disabled = true
	after(MIN_STUDY_S, func(): ready.disabled = false)
	ready.pressed.connect(func():
		_clear()
		_title.text = ctx.t("keep_in_mind")
		after(2.0, func(): _ask(p)))
	_area.add_child(ready)
	demo_tap(ready, MIN_STUDY_S + 0.6)


func _frame() -> PanelContainer:
	var f := PanelContainer.new()
	f.add_theme_stylebox_override("panel", Ui.box(Color(str(ctx.theme.get_value("wood", "#8d6240"))), 16, Color.TRANSPARENT, 0, 12))
	var cc := CenterContainer.new()
	f.add_child(cc)
	return f


func _ask(p: Dictionary) -> void:
	_clear()
	_placed = {}
	_holding = ""
	_title.text = ctx.t("put_back")
	var frame := _frame()
	frame.get_child(0).add_child(_cupboard(p, false))
	_area.add_child(frame)
	var tray := HFlowContainer.new()
	tray.alignment = FlowContainer.ALIGNMENT_CENTER
	tray.add_theme_constant_override("h_separation", Ui.s(10))
	tray.add_theme_constant_override("v_separation", Ui.s(10))
	_area.add_child(tray)
	_tray = {}
	for id in ctx.shuffled(_arr.values()):
		var b := Button.new()
		b.custom_minimum_size = Vector2(Ui.s(112), Ui.s(112))
		b.icon = ctx.theme.texture(id)
		b.expand_icon = true
		b.icon_alignment = HORIZONTAL_ALIGNMENT_CENTER
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		_style_tray(b, false)
		b.pressed.connect(_on_tray.bind(str(id)))
		tray.add_child(b)
		_tray[str(id)] = b
	_done_btn = Ui.button(I18n.t("common.done"), "primary", Ui.SIZE_M, 100, "check")
	_done_btn.disabled = true
	_done_btn.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	_done_btn.pressed.connect(_on_done)
	_area.add_child(_done_btn)
	mark_onset()
	if demo:
		var d := 0.8
		for cell in _arr:
			var id: String = _arr[cell]
			after(d, func(): demo_tap(_tray[id], 0.0))
			after(d + 0.7, func(): demo_tap(_cells[int(cell)], 0.0))
			d += 1.5
		after(d, func(): demo_tap(_done_btn, 0.0))


func _style_tray(b: Button, held: bool) -> void:
	var edge := Ui.TURMERIC if held else Ui.LINE
	for st in ["normal", "hover", "pressed", "disabled"]:
		b.add_theme_stylebox_override(st, Ui.box(Ui.PAPER, 16, edge, 5 if held else 2, 10))
	b.add_theme_stylebox_override("focus", Ui.box(Color.TRANSPARENT, 16, Ui.TURMERIC, 4))


func _on_tray(id: String) -> void:
	if _busy:
		return
	_holding = id
	for k in _tray:
		_style_tray(_tray[k], k == id)


func _on_cell(k: int) -> void:
	if _busy or _holding == "":
		return
	for oid in _placed.keys():
		if int(_placed[oid]) == k:
			_placed.erase(oid)
			_tray[oid].visible = true
	if _placed.has(_holding):
		_cells[int(_placed[_holding])].icon = null
	_placed[_holding] = k
	_cells[k].icon = ctx.theme.texture(_holding)
	_tray[_holding].visible = false
	_holding = ""
	for t in _tray:
		_style_tray(_tray[t], false)
	_done_btn.disabled = _placed.size() < _arr.size()


func _on_done() -> void:
	if _busy:
		return
	var rt := rt_ms()
	var sc := score(_arr, _placed)
	(_st.imm if _phase == 0 else _st.del).append(float(sc.correct) / _arr.size())
	_st.swaps += sc.swaps
	_done_btn.disabled = true
	for k in N_CELLS:
		var b: Cell = _cells[k]
		b.disabled = true
		if _arr.has(k):
			b.icon = ctx.theme.texture(_arr[k])
			var right: bool = _placed.get(_arr[k], -1) == k
			for st in ["disabled"]:
				b.add_theme_stylebox_override(st, Ui.box(b.bg, 12, Ui.GOOD if right else Ui.SLATE, 6))
	var n: int = _arr.size()
	var ok: bool = sc.correct >= ceili(n * 0.75)
	complete_trial({"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt, "n": n, "n_correct": sc.correct,
		"stimulus": {"arrangement": _arr, "phase": "immediate" if _phase == 0 else "delayed"},
		"response": {"placed": _placed, "swaps": sc.swaps},
		"msg": ctx.t("fb_placed", {"n": sc.correct, "total": n}), "quiet": false, "wait": 2.6})


func _measures() -> Dictionary:
	var m := func(a: Array) -> float:
		if a.is_empty():
			return 0.0
		var s := 0.0
		for x in a:
			s += float(x)
		return snappedf(s / a.size(), 0.01)
	return {"immediate_accuracy": m.call(_st.imm), "delayed_accuracy": m.call(_st.del),
		"retention": snappedf(m.call(_st.del) - m.call(_st.imm), 0.01), "location_swaps": _st.swaps}


# ------------------------------------------------------------------ pure logic (unit-tested)
## {cell index: object id} for n objects in distinct cells of an n_cells cupboard.
static func make_arrangement(rng: RandomNumberGenerator, objects: Array, n: int, n_cells: int) -> Dictionary:
	var objs := objects.duplicate()
	var cells := range(n_cells)
	for arr in [objs, cells]:
		for i in range(arr.size() - 1, 0, -1):
			var j := rng.randi_range(0, i)
			var tmp = arr[i]
			arr[i] = arr[j]
			arr[j] = tmp
	var out := {}
	for k in n:
		out[cells[k]] = objs[k]
	return out


## {correct, swaps}: a swap is two objects each placed in the other's cell.
static func score(arr: Dictionary, placed: Dictionary) -> Dictionary:
	var correct := 0
	var home := {}
	for cell in arr:
		home[arr[cell]] = int(cell)
	for id in placed:
		if home.get(id, -1) == int(placed[id]):
			correct += 1
	var swaps := 0
	var ids := placed.keys()
	for a in ids.size():
		for b in range(a + 1, ids.size()):
			var x = ids[a]
			var y = ids[b]
			if int(placed[x]) == home.get(y, -2) and int(placed[y]) == home.get(x, -2):
				swaps += 1
	return {"correct": correct, "swaps": swaps}
