## Task 1.B · Find It on the Shelf (client spec 1 Dec 2026, Attention / vigilance).
## Primary target: selective attention, finding what is relevant and ignoring the rest.
##
## The item to buy stays visible at the top. Tap the same item on the shelf. Items
## are drawn in code (no brands, no labels to read): a container shape, a colour and
## a symbol on the label. The display stays until the patient answers; time
## pressure is not part of this table (the client keeps it as a separate option).
##
## Difficulty, one variable per step (order in module.json):
##   items    4 -> 6 -> 9                ("more items, similarity unchanged")
##   similar  0 -> 0.5 -> 1              ("similar-looking distractors": share of distractors
##                                        with the target's container and colour, differing
##                                        only in the label symbol; at most 5, one per symbol)
##   clutter  0 -> 1                     ("irrelevant promotional signs or background movement")
## A Hint button lights the shelf row that holds the item; hinted trials are logged
## and left out of block accuracy, so hints never push the level up.
extends GameModule

const SHAPES := ["jar", "bottle", "box", "packet", "tin", "cup"]
const SYMBOLS := ["circle", "triangle", "square", "star", "diamond", "plus"]
const COLOURS := ["#d1495b", "#2e86ab", "#3c9d5d", "#e8a33d", "#7a5ea8", "#8d6e63"]
const COLS := 3
const IDLE_S := 45.0

var _target_view: Product
var _shelf: VBoxContainer
var _rows: Array = []          # HBoxContainers, one per shelf
var _cells: Array = []         # Buttons
var _items: Array = []         # [{shape, colour, symbol}] in shelf order
var _target := -1
var _hinted := false
var _hint_btn: Button
var _promo: Array = []
var _distractor_picks := 0
var _n_items := 0


## One unbranded product, drawn in code.
class Product:
	extends Control
	var shape := "jar"
	var colour := Color("d1495b")
	var symbol := "circle"

	func _draw() -> void:
		var w := size.x
		var h := size.y
		var body: Rect2
		match shape:
			"jar":
				draw_style_box(Ui.box(colour.darkened(0.25), 8), Rect2(Vector2(w * 0.28, h * 0.06), Vector2(w * 0.44, h * 0.14)))
				body = Rect2(Vector2(w * 0.18, h * 0.18), Vector2(w * 0.64, h * 0.76))
				draw_style_box(Ui.box(colour, int(w * 0.14)), body)
			"bottle":
				draw_rect(Rect2(Vector2(w * 0.4, h * 0.04), Vector2(w * 0.2, h * 0.2)), colour.darkened(0.25))
				body = Rect2(Vector2(w * 0.26, h * 0.22), Vector2(w * 0.48, h * 0.72))
				draw_style_box(Ui.box(colour, int(w * 0.12)), body)
			"box":
				body = Rect2(Vector2(w * 0.14, h * 0.12), Vector2(w * 0.72, h * 0.82))
				draw_style_box(Ui.box(colour, 6), body)
				draw_line(body.position + Vector2(0, h * 0.12), body.position + Vector2(body.size.x, h * 0.12), colour.darkened(0.25), 3.0)
			"packet":
				var pts := PackedVector2Array([Vector2(w * 0.2, h * 0.1), Vector2(w * 0.8, h * 0.1), Vector2(w * 0.86, h * 0.94), Vector2(w * 0.14, h * 0.94)])
				draw_colored_polygon(pts, colour)
				for i in 6:
					draw_line(Vector2(w * (0.22 + i * 0.1), h * 0.1), Vector2(w * (0.27 + i * 0.1), h * 0.16), colour.darkened(0.3), 3.0)
				body = Rect2(Vector2(w * 0.2, h * 0.16), Vector2(w * 0.6, h * 0.76))
			"tin":
				body = Rect2(Vector2(w * 0.16, h * 0.24), Vector2(w * 0.68, h * 0.66))
				draw_style_box(Ui.box(colour, 10), body)
				for y in [h * 0.24, h * 0.9]:
					draw_line(Vector2(w * 0.16, y), Vector2(w * 0.84, y), colour.darkened(0.35), 5.0)
			_:
				var pts := PackedVector2Array([Vector2(w * 0.16, h * 0.2), Vector2(w * 0.84, h * 0.2), Vector2(w * 0.74, h * 0.94), Vector2(w * 0.26, h * 0.94)])
				draw_colored_polygon(pts, colour)
				draw_rect(Rect2(Vector2(w * 0.12, h * 0.14), Vector2(w * 0.76, h * 0.08)), colour.darkened(0.25))
				body = Rect2(Vector2(w * 0.24, h * 0.22), Vector2(w * 0.52, h * 0.7))
		var lab := Rect2(body.position + Vector2(body.size.x * 0.12, body.size.y * 0.28), Vector2(body.size.x * 0.76, body.size.y * 0.44))
		draw_style_box(Ui.box(Color("fffaf0"), 8), lab)
		_symbol(lab.get_center(), minf(lab.size.x, lab.size.y) * 0.34, Color("263238"))

	func _symbol(c: Vector2, r: float, col: Color) -> void:
		match symbol:
			"circle":
				draw_circle(c, r, col)
			"square":
				draw_rect(Rect2(c - Vector2(r, r) * 0.85, Vector2(r, r) * 1.7), col)
			"triangle":
				draw_colored_polygon(PackedVector2Array([c + Vector2(0, -r), c + Vector2(r, r * 0.8), c + Vector2(-r, r * 0.8)]), col)
			"diamond":
				draw_colored_polygon(PackedVector2Array([c + Vector2(0, -r), c + Vector2(r * 0.8, 0), c + Vector2(0, r), c + Vector2(-r * 0.8, 0)]), col)
			"plus":
				draw_rect(Rect2(c - Vector2(r, r * 0.3), Vector2(r * 2.0, r * 0.6)), col)
				draw_rect(Rect2(c - Vector2(r * 0.3, r), Vector2(r * 0.6, r * 2.0)), col)
			_:
				var pts := PackedVector2Array()
				for i in 10:
					var a := -PI / 2 + i * PI / 5
					pts.append(c + Vector2(cos(a), sin(a)) * (r * 1.1 if i % 2 == 0 else r * 0.46))
				draw_colored_polygon(pts, col)


func _build() -> void:
	set_prompt("")
	var top := Ui.card(Ui.NIGHT, 16, 22, Color.TRANSPARENT)
	var h := Ui.hbox(18)
	top.add_child(h)
	var l := Ui.vbox(2)
	l.size_flags_horizontal = SIZE_EXPAND_FILL
	l.alignment = BoxContainer.ALIGNMENT_CENTER
	l.add_child(Ui.label(ctx.theme.text("list_word"), Ui.SIZE_XS, Color("c9d6e3"), true))
	l.add_child(Ui.label(ctx.t("find_this"), Ui.SIZE_L, Color.WHITE, true))
	h.add_child(l)
	var bg := PanelContainer.new()
	bg.add_theme_stylebox_override("panel", Ui.box(Color.WHITE, 18, Color.TRANSPARENT, 0, 8))
	_target_view = Product.new()
	_target_view.custom_minimum_size = Vector2(Ui.s(120), Ui.s(120))
	bg.add_child(_target_view)
	h.add_child(bg)
	stage.add_child(top)
	var shelf_panel := PanelContainer.new()
	shelf_panel.size_flags_vertical = SIZE_EXPAND_FILL
	shelf_panel.add_theme_stylebox_override("panel", Ui.box(Color(str(ctx.theme.get_value("back", "#efe4d0"))), 20, Color(str(ctx.theme.get_value("wood", "#a1764b"))), 6, 12))
	stage.add_child(shelf_panel)
	_shelf = VBoxContainer.new()
	_shelf.alignment = BoxContainer.ALIGNMENT_CENTER
	_shelf.add_theme_constant_override("separation", Ui.s(10))
	shelf_panel.add_child(_shelf)
	_hint_btn = Ui.button(ctx.t("hint"), "ghost", Ui.SIZE_S, 84, "bulb")
	_hint_btn.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	_hint_btn.pressed.connect(_on_hint)
	stage.add_child(_hint_btn)


func _present_trial(_lv: int, p: Dictionary, _i: int) -> void:
	var n := int(p.items)
	if n != _n_items:
		_n_items = n
		_make_shelf(n)
	var made := make_set(ctx.rng, n, float(p.similar), SHAPES.size(), COLOURS.size(), SYMBOLS.size())
	_items = made.items
	_target = made.target
	for k in n:
		var it: Dictionary = _items[k]
		var pv: Product = _cells[k].get_child(0)
		pv.shape = SHAPES[it.shape]
		pv.colour = Color(COLOURS[it.colour])
		pv.symbol = SYMBOLS[it.symbol]
		pv.queue_redraw()
		_cells[k].disabled = false
		_style(_cells[k], Ui.PAPER, Color.TRANSPARENT)
	var t: Dictionary = _items[_target]
	_target_view.shape = SHAPES[t.shape]
	_target_view.colour = Color(COLOURS[t.colour])
	_target_view.symbol = SYMBOLS[t.symbol]
	_target_view.queue_redraw()
	for r in _rows:
		r.modulate.a = 1.0
	_hinted = false
	_hint_btn.disabled = false
	_set_clutter(int(p.get("clutter", 0)) == 1)
	mark_onset()
	after(IDLE_S, _on_idle)
	demo_tap(_cells[_target], 1.5)


func _make_shelf(n: int) -> void:
	for r in _rows:
		r.queue_free()
	_rows.clear()
	_cells.clear()
	_promo.clear()
	var cols := 2 if n <= 4 else COLS
	var side := Ui.s(200) if n <= 4 else (Ui.s(176) if n <= 6 else Ui.s(150))
	var k := 0
	while k < n:
		var row := HBoxContainer.new()
		row.alignment = BoxContainer.ALIGNMENT_CENTER
		row.add_theme_constant_override("separation", Ui.s(16) if n > 4 else Ui.s(56))
		var plank := Ui.vbox(0)
		plank.add_child(row)
		var wood := ColorRect.new()
		wood.color = Color(str(ctx.theme.get_value("wood", "#a1764b")))
		wood.custom_minimum_size.y = Ui.s(10)
		plank.add_child(wood)
		_shelf.add_child(plank)
		_rows.append(plank)
		for c in cols:
			if k >= n:
				break
			var b := Button.new()
			b.custom_minimum_size = Vector2(side, side)
			b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
			b.accessibility_name = item_name(k + 1)
			var pv := Product.new()
			Ui.fill(pv)
			pv.offset_left = side * 0.08
			pv.offset_right = -side * 0.08
			pv.offset_top = side * 0.06
			pv.offset_bottom = -side * 0.04
			pv.mouse_filter = MOUSE_FILTER_IGNORE
			b.add_child(pv)
			b.pressed.connect(_on_pick.bind(k))
			row.add_child(b)
			_cells.append(b)
			k += 1


func _style(b: Button, bg: Color, edge: Color) -> void:
	for st in ["normal", "disabled"]:
		b.add_theme_stylebox_override(st, Ui.box(bg if edge.a > 0.0 else Color.TRANSPARENT, 16, edge, 4 if edge.a > 0.0 else 0))
	b.add_theme_stylebox_override("hover", Ui.box(Color(1, 1, 1, 0.35), 16, Ui.TEAL, 3))
	b.add_theme_stylebox_override("pressed", Ui.box(Color(1, 1, 1, 0.5), 16, Ui.TEAL, 4))
	b.add_theme_stylebox_override("focus", Ui.box(Color.TRANSPARENT, 16, Ui.TURMERIC, 4))


## Promotional signs and a gently swaying banner: irrelevant, never tappable, slow
## (well under 3 Hz), and the matching rule does not change.
func _set_clutter(on: bool) -> void:
	for p in _promo:
		if is_instance_valid(p):
			p.queue_free()
	_promo.clear()
	if not on:
		return
	var words: Array = [ctx.t("promo_offer"), ctx.t("promo_new"), ctx.t("promo_sale")]
	for r in _rows:
		var tag := Ui.label(str(ctx.pick(words)), Ui.SIZE_XS, Color.WHITE, true, HORIZONTAL_ALIGNMENT_CENTER, false)
		tag.add_theme_stylebox_override("normal", Ui.box(Color("c0392b") if ctx.rng.randf() < 0.5 else Color("e67e22"), 10, Color.TRANSPARENT, 0, 6))
		tag.mouse_filter = MOUSE_FILTER_IGNORE
		tag.top_level = false
		(r as VBoxContainer).get_child(0).add_child(tag)
		(r as VBoxContainer).get_child(0).move_child(tag, ctx.rng.randi_range(0, (r as VBoxContainer).get_child(0).get_child_count() - 1))
		tag.pivot_offset = Vector2(Ui.s(40), 0)
		var tw := create_tween().set_loops()
		tw.tween_property(tag, "rotation", 0.12, 1.2).set_trans(Tween.TRANS_SINE)
		tw.tween_property(tag, "rotation", -0.12, 1.2).set_trans(Tween.TRANS_SINE)
		_promo.append(tag)


func _on_hint() -> void:
	if _busy or _hinted:
		return
	_hinted = true
	_hint_btn.disabled = true
	record_hint("row")
	var row := _row_of(_target)
	for i in _rows.size():
		_rows[i].modulate.a = 1.0 if i == row else 0.35


func _row_of(k: int) -> int:
	var cols := 2 if _n_items <= 4 else COLS
	return k / cols


func _on_pick(k: int) -> void:
	if _busy:
		return
	var rt := rt_ms()
	var ok := k == _target
	if not ok:
		_distractor_picks += 1
	for c in _cells:
		c.disabled = true
	_style(_cells[_target], Color(Ui.GOOD, 0.15), Ui.GOOD)
	if not ok:
		_style(_cells[k], Color(Ui.SLATE, 0.15), Ui.SLATE)
	var p := ctx.params(level())
	complete_trial({
		"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt,
		"success": ok and not _hinted and rt <= _goal(p), "unscored": _hinted,
		"stimulus": {"items": int(p.items), "similar": float(p.similar), "clutter": int(p.get("clutter", 0)), "target": _items[_target]},
		"response": {"pos": k, "picked": _items[k], "hinted": _hinted},
		"msg": I18n.t("fb.correct") if ok else ctx.t("here_it_is"),
		"wait": 0.7 if ok else 1.6,
	})


func _on_idle() -> void:
	if _busy:
		return
	for c in _cells:
		c.disabled = true
	_style(_cells[_target], Color(Ui.GOOD, 0.15), Ui.GOOD)
	complete_trial({"correct": false, "kind": "omission", "rt_ms": -1, "unscored": _hinted,
		"stimulus": {"target": _items[_target]}, "response": {"reason": "idle"}, "msg": ctx.t("here_it_is"), "wait": 1.6})


## Soft goal for the speed criterion: 2 s plus 0.25 s per item on the shelf.
func _goal(p: Dictionary) -> int:
	return int((2.0 + 0.25 * int(p.items)) * 1000.0 * ctx.goal_scale)


func _measures() -> Dictionary:
	return {"distractor_selections": _distractor_picks}


# ------------------------------------------------------------------ pure logic (unit-tested)
## n distinct items and the target's index. A `similar` share of the distractors
## shares the target's shape and colour and differs only in the label symbol; the
## rest differ from the target in shape AND colour (clearly different).
static func make_set(rng: RandomNumberGenerator, n: int, similar: float, n_shape: int, n_colour: int, n_symbol: int) -> Dictionary:
	var t := {"shape": rng.randi_range(0, n_shape - 1), "colour": rng.randi_range(0, n_colour - 1), "symbol": rng.randi_range(0, n_symbol - 1)}
	var n_sim := mini(roundi((n - 1) * similar), n_symbol - 1)
	var items := [t]
	var seen := {_key(t): true}
	var syms := range(n_symbol).filter(func(s): return s != t.symbol)
	for i in range(syms.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = syms[i]
		syms[i] = syms[j]
		syms[j] = tmp
	for i in n_sim:
		var it := {"shape": t.shape, "colour": t.colour, "symbol": syms[i]}
		items.append(it)
		seen[_key(it)] = true
	var guard := 0
	while items.size() < n and guard < 2000:
		guard += 1
		var it := {"shape": rng.randi_range(0, n_shape - 1), "colour": rng.randi_range(0, n_colour - 1), "symbol": rng.randi_range(0, n_symbol - 1)}
		if it.shape == t.shape or it.colour == t.colour or seen.has(_key(it)):
			continue
		items.append(it)
		seen[_key(it)] = true
	for i in range(items.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = items[i]
		items[i] = items[j]
		items[j] = tmp
	var tk := _key(t)
	var ti := 0
	for i in items.size():
		if _key(items[i]) == tk:
			ti = i
	return {"items": items, "target": ti}


static func _key(it: Dictionary) -> String:
	return "%d-%d-%d" % [it.shape, it.colour, it.symbol]
