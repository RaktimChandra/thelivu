## Task 3.A · Update the Basket (client spec 1 Dec 2026, Working memory).
## Primary target: updating information in working memory.
##
## A short shopping list is shown, then hidden. Changes follow one at a time
## ("remove bread", "replace apples with oranges", "add milk"). At the end the
## patient picks everything that is in the basket now. Holding the list AND
## applying each change is the skill; plain recall of the first list is not enough.
##
## No speed pressure: the patient decides when the list has been learnt; changes
## show for a fixed, generous time; there is no answer time limit.
##
## Difficulty, one variable per step (order in module.json):
##   items       2 -> 3 -> 4      ("more items")
##   changes     1 -> 2 -> 3      ("multiple changes")
##   interval_s  1.0 -> 3.0 -> 5.0 s of blank screen between updates ("longer intervals")
extends GameModule

const CHANGE_S := 2.6
const MIN_STUDY_S := 1.5

var _pool: Array = []
var _area: VBoxContainer
var _title: Label
var _trial: Dictionary = {}
var _options: Array = []
var _chosen := {}
var _done_btn: Button
var _opt_btns := {}
var _st := {"omitted": 0, "persisted": 0, "intrusions": 0}


func _build() -> void:
	_pool = ctx.theme.get_value("items", [])
	set_prompt("")
	_title = prompt   # the shared heading row: same place and style in every game
	_area = Ui.vbox(16)
	_area.size_flags_vertical = SIZE_EXPAND_FILL
	_area.alignment = BoxContainer.ALIGNMENT_CENTER
	stage.add_child(_area)


func _clear_area() -> void:
	for c in _area.get_children():
		c.queue_free()


func _present_trial(_lv: int, p: Dictionary, _i: int) -> void:
	_trial = make_trial(ctx.rng, _pool.size(), int(p.items), int(p.changes))
	_chosen = {}
	_clear_area()
	_title.text = ctx.t("your_list")
	var flow := _item_row(_trial.list, Ui.s(150))
	_area.add_child(flow)
	var ready := Ui.button(ctx.t("got_it"), "primary", Ui.SIZE_L, 120)
	ready.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	ready.disabled = true
	_area.add_child(ready)
	after(MIN_STUDY_S, func(): ready.disabled = false)
	ready.pressed.connect(func():
		ready.disabled = true
		_show_change(0, p))
	demo_tap(ready, 2.4)


## Items in even rows (4 as 2 + 2, 5 as 3 + 2), never one left alone on a row.
func _item_row(ids: Array, side: int) -> Control:
	var center := CenterContainer.new()
	var grid := GridContainer.new()
	grid.columns = Ui.balanced_columns(ids.size(), 3)
	grid.add_theme_constant_override("h_separation", Ui.s(14))
	grid.add_theme_constant_override("v_separation", Ui.s(14))
	center.add_child(grid)
	for id in ids:
		grid.add_child(_item_card(int(id), side))
	return center


func _item_card(idx: int, side: int, bg := Ui.PAPER) -> Control:
	var c := PanelContainer.new()
	c.custom_minimum_size.x = side * 1.25
	c.add_theme_stylebox_override("panel", Ui.box(bg, 18, Ui.LINE, 2, 10))
	var v := Ui.vbox(4)
	c.add_child(v)
	var t := TextureRect.new()
	t.custom_minimum_size = Vector2(side, side * 0.72)
	t.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	t.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	t.texture = ctx.theme.texture(str(_pool[idx].id))
	v.add_child(t)
	v.add_child(Ui.label(ctx.theme.localized(_pool[idx].name), Ui.SIZE_S, Ui.INK, true, HORIZONTAL_ALIGNMENT_CENTER))
	return c


func _show_change(k: int, p: Dictionary) -> void:
	_clear_area()
	if k >= _trial.changes.size():
		_ask()
		return
	var ch: Dictionary = _trial.changes[k]
	_title.text = ctx.t("change_n", {"n": k + 1, "total": _trial.changes.size()})
	var card := Ui.card(Ui.TURMERIC_SOFT, 22, 24, Color.TRANSPARENT)
	var v := Ui.vbox(14)
	card.add_child(v)
	v.add_child(Ui.label(ctx.t("change_" + str(ch.type)), Ui.SIZE_XL, Ui.INK, true, HORIZONTAL_ALIGNMENT_CENTER))
	var row := Ui.hbox(18)
	row.alignment = BoxContainer.ALIGNMENT_CENTER
	if ch.type == "replace":
		row.add_child(_item_card(int(ch.item), Ui.s(150)))
		row.add_child(Ui.label(ctx.t("with"), Ui.SIZE_L, Ui.MUTED, true, HORIZONTAL_ALIGNMENT_CENTER, false))
		row.add_child(_item_card(int(ch.new), Ui.s(150)))
	else:
		row.add_child(_item_card(int(ch.item), Ui.s(170)))
	v.add_child(row)
	_area.add_child(card)
	Sfx.tick()
	after(CHANGE_S * ctx.goal_scale, func():
		_clear_area()
		_title.text = ctx.t("keep_in_mind")
		after(float(p.interval_s), _show_change.bind(k + 1, p)))


func _ask() -> void:
	_title.text = ctx.t("whats_in_basket")
	_options = answer_options(ctx.rng, _trial, _pool.size())
	_opt_btns = {}
	var grid := GridContainer.new()
	grid.columns = 3
	grid.add_theme_constant_override("h_separation", Ui.s(12))
	grid.add_theme_constant_override("v_separation", Ui.s(12))
	var cc := CenterContainer.new()
	cc.add_child(grid)
	_area.add_child(cc)
	for id in _options:
		var b := Button.new()
		b.custom_minimum_size = Vector2(Ui.s(196), Ui.s(196))
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		b.toggle_mode = true
		_style_opt(b, false)
		var card := _item_card(int(id), Ui.s(130), Color.TRANSPARENT)
		card.mouse_filter = MOUSE_FILTER_IGNORE
		for ch in card.get_children():
			_ignore(ch)
		Ui.fill(card)
		b.add_child(card)
		b.toggled.connect(func(on: bool):
			_chosen[int(id)] = on
			_style_opt(b, on))
		grid.add_child(b)
		_opt_btns[int(id)] = b
	_done_btn = Ui.button(ctx.t("done"), "primary", Ui.SIZE_L, 120, "check")
	_done_btn.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	_done_btn.pressed.connect(_on_done)
	_area.add_child(_done_btn)
	mark_onset()
	if demo:
		var d := 0.9
		for id in _trial.final:
			after(d, func(): demo_tap(_opt_btns[int(id)], 0.0))
			d += 1.0
		after(d, func(): demo_tap(_done_btn, 0.0))


func _ignore(n: Node) -> void:
	if n is Control:
		(n as Control).mouse_filter = MOUSE_FILTER_IGNORE
	for c in n.get_children():
		_ignore(c)


func _style_opt(b: Button, on: bool) -> void:
	var bg := Color(Ui.TEAL, 0.14) if on else Ui.PAPER
	var edge := Ui.TEAL if on else Ui.LINE
	for st in ["normal", "hover", "pressed", "hover_pressed", "disabled"]:
		b.add_theme_stylebox_override(st, Ui.box(bg, 18, edge, 5 if on else 2))
	b.add_theme_stylebox_override("focus", Ui.box(Color.TRANSPARENT, 18, Ui.TURMERIC, 4))


func _on_done() -> void:
	if _busy:
		return
	var rt := rt_ms()
	var picked := []
	for id in _chosen:
		if _chosen[id]:
			picked.append(int(id))
	var sc := score(_trial, picked)
	_st.omitted += sc.omitted
	_st.persisted += sc.persisted
	_st.intrusions += sc.intrusions
	_done_btn.disabled = true
	for id in _opt_btns:
		var b: Button = _opt_btns[id]
		b.disabled = true
		if int(id) in _trial.final:
			for st in ["normal", "disabled", "pressed", "hover_pressed"]:
				b.add_theme_stylebox_override(st, Ui.box(Color(Ui.GOOD, 0.15), 18, Ui.GOOD, 5))
	var msg := I18n.t("fb.correct")
	if not sc.correct:
		msg = ctx.t("fb_persisted") if sc.persisted > 0 else (ctx.t("fb_omitted") if sc.omitted > 0 else ctx.t("fb_check"))
	complete_trial({"correct": sc.correct, "kind": "correct" if sc.correct else "wrong", "rt_ms": rt,
		"stimulus": {"list": _trial.list.map(func(x): return _pool[x].id), "changes": _trial.changes.map(func(c): return {"type": c.type, "item": _pool[c.item].id, "new": _pool[c.new].id if c.has("new") else ""}),
			"final": _trial.final.map(func(x): return _pool[x].id)},
		"response": {"picked": picked.map(func(x): return _pool[x].id), "omitted": sc.omitted, "persisted": sc.persisted, "intrusions": sc.intrusions},
		"msg": msg, "wait": 1.4 if sc.correct else 2.6})


func _measures() -> Dictionary:
	return {"omitted_items": _st.omitted, "persisted_removed_items": _st.persisted, "intrusions": _st.intrusions}


# ------------------------------------------------------------------ pure logic (unit-tested)
## Returns {list, changes: [{type: remove|add|replace, item, new?}], final}. Indices into
## the item pool. Items are distinct; an item that left the basket never comes back,
## and the basket never becomes empty.
static func make_trial(rng: RandomNumberGenerator, pool: int, items: int, changes: int) -> Dictionary:
	var order := range(pool)
	for i in range(order.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = order[i]
		order[i] = order[j]
		order[j] = tmp
	var list: Array = order.slice(0, items)
	var fresh: Array = order.slice(items)
	var basket := list.duplicate()
	var out := []
	for k in changes:
		var types := ["add", "replace"]
		if basket.size() > 1:
			types.append("remove")
		if basket.size() >= items + 1:
			types.erase("add")
		var tp: String = types[rng.randi_range(0, types.size() - 1)]
		if k == 0 and changes == 1 and items == 2:
			tp = ["remove", "replace"][rng.randi_range(0, 1)]
		match tp:
			"remove":
				var it: int = basket[rng.randi_range(0, basket.size() - 1)]
				basket.erase(it)
				out.append({"type": "remove", "item": it})
			"add":
				var nw: int = fresh.pop_back()
				basket.append(nw)
				out.append({"type": "add", "item": nw})
			_:
				var it: int = basket[rng.randi_range(0, basket.size() - 1)]
				var nw: int = fresh.pop_back()
				basket[basket.find(it)] = nw
				out.append({"type": "replace", "item": it, "new": nw})
	return {"list": list, "changes": out, "final": basket, "unused": fresh}


## Answer choices: everything in the basket, every item that left it (to measure
## persistence), then never-listed items up to at least 6 and at most 9 choices.
static func answer_options(rng: RandomNumberGenerator, trial: Dictionary, pool: int) -> Array:
	var opts: Array = trial.final.duplicate()
	for it in trial.list:
		if not (it in opts):
			opts.append(it)
	for c in trial.changes:
		if not (c.item in opts):
			opts.append(c.item)
	var spare: Array = trial.unused.duplicate()
	var want := clampi(opts.size() + 2, 6, 9)
	while opts.size() < want and not spare.is_empty():
		opts.append(spare.pop_front())
	for i in range(opts.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = opts[i]
		opts[i] = opts[j]
		opts[j] = tmp
	return opts


## {correct, omitted, persisted, intrusions} for the items picked.
static func score(trial: Dictionary, picked: Array) -> Dictionary:
	var final: Array = trial.final
	var left := []
	for it in trial.list:
		if not (it in final):
			left.append(it)
	for c in trial.changes:
		if c.type != "remove" and c.type != "replace":
			continue
		if not (c.item in final) and not (c.item in left):
			left.append(c.item)
	var omitted := final.filter(func(x): return not (x in picked)).size()
	var persisted := picked.filter(func(x): return x in left).size()
	var intrusions := picked.filter(func(x): return not (x in final) and not (x in left)).size()
	return {"correct": omitted == 0 and persisted == 0 and intrusions == 0, "omitted": omitted, "persisted": persisted, "intrusions": intrusions}
