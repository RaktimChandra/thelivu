## Task 2.C · Find the Sign (client spec 1 Dec 2026, Speed of processing).
## Primary target: rapid visual scanning.
##
## A noticeboard of destination signs. The sign to find stays visible at the top;
## tap the same sign on the board. Signs are plain pictograms from one fixed set
## per block, so distractors stay simple and stable (client design boundary).
##
## Difficulty, one variable per step (order in module.json):
##   array    4 -> 6 -> 9 -> 12 signs             ("small array" -> "larger array")
##   layout   "fixed" -> "shuffled"                ("less predictable target position")
##            fixed: the board keeps its layout for the whole block, only the target changes;
##            shuffled: the board is rearranged before every trial.
##   limit_s  0 (no limit) -> 8 -> 4.5 s           ("faster scanning within a fixed array size")
## Touch accuracy is reported separately: a wrong tap next to the target counts as a
## near miss (likely motor), a wrong tap further away as a search error.
extends GameModule

const COLS := 3          # 2 columns for boards of 4
const IDLE_S := 30.0

var _target_icon: TextureRect
var _target_name: Label
var _grid: GridContainer
var _cells: Array = []          # Buttons, in board order
var _board: Array = []          # sign ids, in board order
var _pool: Array = []           # this block's sign set
var _target := -1               # board index of the target
var _layout_key := ""
var _near_miss := 0
var _search_err := 0


func _build() -> void:
	set_prompt(ctx.t("prompt"))
	var card := Ui.card(Ui.NIGHT, 20, 22, Color.TRANSPARENT)
	var h := Ui.hbox(20)
	card.add_child(h)
	var lbl := Ui.vbox(2)
	lbl.size_flags_horizontal = SIZE_EXPAND_FILL
	lbl.alignment = BoxContainer.ALIGNMENT_CENTER
	lbl.add_child(Ui.label(ctx.t("find"), Ui.SIZE_XS, Color("c9d6e3"), true))
	_target_name = Ui.label("", Ui.SIZE_L, Color.WHITE, true)
	lbl.add_child(_target_name)
	h.add_child(lbl)
	var bg := PanelContainer.new()
	bg.add_theme_stylebox_override("panel", Ui.box(Color.WHITE, 18, Color.TRANSPARENT, 0, 10))
	_target_icon = TextureRect.new()
	_target_icon.custom_minimum_size = Vector2(Ui.s(110), Ui.s(110))
	_target_icon.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	_target_icon.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	bg.add_child(_target_icon)
	h.add_child(bg)
	stage.add_child(card)
	var board := PanelContainer.new()
	board.size_flags_vertical = SIZE_EXPAND_FILL
	board.add_theme_stylebox_override("panel", Ui.box(Color("e9dcc4"), 24, Color("c6b393"), 4, 16))
	stage.add_child(board)
	var cc := CenterContainer.new()
	board.add_child(cc)
	_grid = GridContainer.new()
	_grid.columns = COLS
	_grid.add_theme_constant_override("h_separation", Ui.s(14))
	_grid.add_theme_constant_override("v_separation", Ui.s(14))
	cc.add_child(_grid)


func _present_trial(_lv: int, p: Dictionary, i: int) -> void:
	var n := int(p.array)
	var key := "%d" % n
	if key != _layout_key or i == 0:
		_layout_key = key
		_pool = ctx.shuffled(ctx.theme.get_value("signs", []).map(func(s): return str(s.id))).slice(0, n)
		_board = _pool.duplicate()
		_make_cells(n)
	elif str(p.layout) == "shuffled":
		_board = ctx.shuffled(_board)
	_target = next_target(ctx.rng, n, _target)
	for k in n:
		var b: Button = _cells[k]
		(b.get_child(0) as TextureRect).texture = ctx.theme.texture(_board[k])
		b.disabled = false
		b.add_theme_stylebox_override("normal", Ui.box(Ui.PAPER, 18, Ui.LINE, 3))
		b.add_theme_stylebox_override("disabled", Ui.box(Ui.PAPER, 18, Ui.LINE, 3))
	var tid: String = _board[_target]
	_target_icon.texture = ctx.theme.texture(tid)
	_target_name.text = _sign_name(tid)
	mark_onset()
	var limit := scaled_s(p, "limit_s", 0.0)
	after(limit if limit > 0.0 else IDLE_S, _on_timeout)
	demo_tap(_cells[_target], 1.3 if limit <= 0.0 else minf(1.3, limit * 0.5))


func _make_cells(n: int) -> void:
	for c in _cells:
		c.queue_free()
	_cells.clear()
	_grid.columns = 2 if n <= 4 else COLS
	var side := Ui.s(196) if n <= 9 else Ui.s(150)   # 4 rows must fit a short phone
	for k in n:
		var b := Button.new()
		b.custom_minimum_size = Vector2(side, side)
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		b.accessibility_name = item_name(k + 1)
		for st in ["hover", "pressed"]:
			b.add_theme_stylebox_override(st, Ui.box(Ui.PAPER, 18, Ui.TEAL, 3))
		b.add_theme_stylebox_override("focus", Ui.box(Color.TRANSPARENT, 18, Ui.TURMERIC, 5))
		var t := TextureRect.new()
		Ui.fill(t)
		t.offset_left = side * 0.16
		t.offset_top = side * 0.16
		t.offset_right = -side * 0.16
		t.offset_bottom = -side * 0.16
		t.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
		t.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
		t.mouse_filter = MOUSE_FILTER_IGNORE
		b.add_child(t)
		b.pressed.connect(_on_cell.bind(k))
		_grid.add_child(b)
		_cells.append(b)


func _sign_name(id: String) -> String:
	for s in ctx.theme.get_value("signs", []):
		if str(s.id) == id:
			return ctx.theme.localized(s.name)
	return id


## Soft goal without a limit: 1.5 s plus 0.15 s per sign on the board.
func _goal(p: Dictionary) -> int:
	if float(p.get("limit_s", 0.0)) > 0.0:
		return goal_ms(p, "limit_s")
	return int((1.5 + 0.15 * int(p.array)) * 1000.0 * ctx.goal_scale)


func _on_cell(k: int) -> void:
	if _busy:
		return
	var rt := rt_ms()
	var p := ctx.params(level())
	var ok := k == _target
	var near := false
	if not ok:
		near = adjacent(k, _target, _grid.columns)
		if near:
			_near_miss += 1
		else:
			_search_err += 1
	for c in _cells:
		c.disabled = true
	_cells[_target].add_theme_stylebox_override("disabled", Ui.box(Ui.PAPER, 18, Ui.GOOD, 6))
	if not ok:
		_cells[k].add_theme_stylebox_override("disabled", Ui.box(Ui.PAPER, 18, Ui.SLATE, 4))
	complete_trial({
		"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt, "success": ok and rt <= _goal(p),
		"stimulus": {"target": _board[_target], "pos": _target, "array": int(p.array), "layout": str(p.layout)},
		"response": {"pos": k, "sign": _board[k], "near_miss": near},
		"msg": I18n.t("fb.correct") if ok else ctx.t("here_it_is"),
		"wait": 0.6 if ok else 1.5,
	})


func _on_timeout() -> void:
	if _busy:
		return
	var p := ctx.params(level())
	for c in _cells:
		c.disabled = true
	_cells[_target].add_theme_stylebox_override("disabled", Ui.box(Ui.PAPER, 18, Ui.GOOD, 6))
	complete_trial({"correct": false, "kind": "omission", "rt_ms": -1,
		"stimulus": {"target": _board[_target], "pos": _target, "array": int(p.array), "layout": str(p.layout)},
		"response": {"reason": "time"}, "msg": ctx.t("here_it_is"), "wait": 1.5})


func _measures() -> Dictionary:
	return {"near_misses": _near_miss, "search_errors": _search_err}


# ------------------------------------------------------------------ pure logic (unit-tested)
## Board index of the next target; never the same position twice running.
static func next_target(rng: RandomNumberGenerator, n: int, prev: int) -> int:
	var k := rng.randi_range(0, n - 1)
	if k == prev and n > 1:
		k = (k + rng.randi_range(1, n - 1)) % n
	return k


## True when two board cells touch (including diagonally) in a grid `cols` wide.
static func adjacent(a: int, b: int, cols: int) -> bool:
	return a != b and absi(a / cols - b / cols) <= 1 and absi(a % cols - b % cols) <= 1
