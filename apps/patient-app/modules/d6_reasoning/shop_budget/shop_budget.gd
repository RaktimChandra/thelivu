## Task 6.B · Shop Within a Budget (client spec 1 Dec 2026, Reasoning and problem solving).
## Primary target: comparing options and making decisions under constraints.
##
## The shopping need and the budget stay on screen. Tap products to put them in
## the basket; a money bar shows the running total against the budget, so mental
## arithmetic does not dominate (client design boundary: "provide a calculator or
## visual money display"). Pay checks the basket: every need met, within budget.
## Afterwards the patient says why they chose that way (logged for the clinician:
## the client's "quality of the participant's explanation").
##
## Difficulty, one variable per step (order in module.json):
##   alternatives  1 -> 3 products per need   ("alternative products": sizes and prices differ)
##   needs         1 -> 2 -> 3                ("several requirements")
##   change        0 -> 1  after a good basket, the budget shrinks or the chosen item runs
##                         out, and the basket must be revised ("a changed budget")
## Level 1 is "simple prices and one requirement". Prices are round numbers.
extends GameModule

const MAX_REVISIONS := 2

var _cats: Array = []
var _extras: Array = []
var _title: Label
var _area: VBoxContainer
var _pz: Dictionary = {}          # {needs: [cat], products: [{id, cat, size, price}], budget}
var _basket: Array = []           # product indices
var _btns := {}
var _bar: ProgressBar
var _total_lbl: Label
var _pay: Button
var _fails := 0
var _changed := false
var _st := {"met": 0, "needs": 0, "over": 0, "extras": 0, "fails": 0, "first_ok": 0, "why": {}}


func _build() -> void:
	_cats = ctx.theme.get_value("needs", [])
	_extras = ctx.theme.get_value("extras", [])
	set_prompt("")
	_title = prompt   # the shared heading row: same place and style in every game
	_area = Ui.vbox(12)
	_area.size_flags_vertical = SIZE_EXPAND_FILL
	stage.add_child(_area)


func _cat_name(id: String) -> String:
	for c in _cats + _extras:
		if str(c.id) == id:
			return ctx.theme.localized(c.name)
	return id


func _size_name(s: String) -> String:
	return ctx.t("size_" + s)


func _present_trial(_lv: int, p: Dictionary, _i: int) -> void:
	_pz = make_shop(ctx.rng, _cats.map(func(c): return {"id": str(c.id), "base": int(c.base)}),
		_extras.map(func(c): return {"id": str(c.id), "base": int(c.base)}), int(p.needs), int(p.alternatives))
	_basket = []
	_fails = 0
	_changed = false
	for c in _area.get_children():
		c.queue_free()
	_title.text = ctx.t("title")
	var need_card := Ui.card(Ui.NIGHT, 16, 18, Color.TRANSPARENT)
	var nv := Ui.vbox(8)
	need_card.add_child(nv)
	nv.add_child(Ui.label(ctx.t("you_need"), Ui.SIZE_XS, Color("c9d6e3"), true))
	var nf := HFlowContainer.new()
	nf.add_theme_constant_override("h_separation", Ui.s(10))
	for n in _pz.needs:
		var chip := Ui.label(_cat_name(n), Ui.SIZE_M, Color.WHITE, true, HORIZONTAL_ALIGNMENT_LEFT, false)
		chip.add_theme_stylebox_override("normal", Ui.box(Color("2c4a66"), 12, Color.TRANSPARENT, 0, 8))
		nf.add_child(chip)
	nv.add_child(nf)
	_total_lbl = Ui.label("", Ui.SIZE_M, Color.WHITE, true)
	nv.add_child(_total_lbl)
	_bar = ProgressBar.new()
	_bar.show_percentage = false
	_bar.custom_minimum_size.y = Ui.s(22)
	_bar.add_theme_stylebox_override("background", Ui.box(Color("2c4a66"), 10))
	nv.add_child(_bar)
	_area.add_child(need_card)
	var grid := GridContainer.new()
	grid.columns = 3
	grid.add_theme_constant_override("h_separation", Ui.s(10))
	grid.add_theme_constant_override("v_separation", Ui.s(10))
	var sc := ScrollContainer.new()
	sc.size_flags_vertical = SIZE_EXPAND_FILL
	sc.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	var cc := CenterContainer.new()
	cc.size_flags_horizontal = SIZE_EXPAND_FILL
	cc.add_child(grid)
	sc.add_child(cc)
	_area.add_child(sc)
	var compact: bool = _pz.products.size() > 9
	_btns = {}
	for k in _pz.products.size():
		var pr: Dictionary = _pz.products[k]
		var b := Button.new()
		b.custom_minimum_size = Vector2(Ui.fit(196, 3, 10, 12), Ui.s(140) if compact else Ui.s(170))
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		var v := Ui.vbox(2)
		Ui.fill(v)
		v.alignment = BoxContainer.ALIGNMENT_CENTER
		v.mouse_filter = MOUSE_FILTER_IGNORE
		var t := TextureRect.new()
		t.texture = ctx.theme.texture(str(pr.cat))
		t.custom_minimum_size = Vector2(0, Ui.s(52 if compact else 64) * (0.8 + 0.2 * ["small", "medium", "large"].find(str(pr.size))))
		t.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
		t.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
		t.mouse_filter = MOUSE_FILTER_IGNORE
		v.add_child(t)
		var nm := Ui.label("%s · %s" % [_cat_name(pr.cat), _size_name(pr.size)], Ui.SIZE_XS, Ui.INK, true, HORIZONTAL_ALIGNMENT_CENTER)
		nm.mouse_filter = MOUSE_FILTER_IGNORE
		v.add_child(nm)
		var price := Ui.label("₹%d" % int(pr.price), Ui.SIZE_M, Ui.TEAL_DARK, true, HORIZONTAL_ALIGNMENT_CENTER)
		price.mouse_filter = MOUSE_FILTER_IGNORE
		v.add_child(price)
		b.add_child(v)
		b.pressed.connect(_on_product.bind(k))
		grid.add_child(b)
		_btns[k] = b
	_pay = Ui.button(ctx.t("pay"), "primary", Ui.SIZE_L, 110, "check")
	_pay.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	_pay.pressed.connect(_on_pay)
	_area.add_child(_pay)
	_refresh()
	mark_onset()
	if demo:
		var best := cheapest_basket(_pz)
		var d := 1.0
		for k in best:
			after(d, func(): demo_tap(_btns[k], 0.0))
			d += 1.0
		after(d, func(): demo_tap(_pay, 0.0))


func _total() -> int:
	var s := 0
	for k in _basket:
		s += int(_pz.products[k].price)
	return s


func _refresh() -> void:
	var tot := _total()
	_total_lbl.text = ctx.t("spent", {"x": "₹%d" % tot, "b": "₹%d" % int(_pz.budget)})
	_bar.max_value = maxf(float(_pz.budget), float(tot))
	_bar.value = tot
	_bar.add_theme_stylebox_override("fill", Ui.box(Ui.TURMERIC if tot > int(_pz.budget) else Ui.TEAL, 10))
	for k in _btns:
		var on: bool = k in _basket
		var out: bool = bool(_pz.products[k].get("out", false))
		var b: Button = _btns[k]
		b.disabled = out
		var edge := Ui.TEAL if on else Ui.LINE
		var look := Ui.box(Color(Ui.TEAL, 0.14) if on else (Ui.MIST if out else Ui.PAPER), 16, edge, 5 if on else 2)
		for st in ["normal", "hover", "disabled"]:
			b.add_theme_stylebox_override(st, look)
		b.add_theme_stylebox_override("pressed", Ui.pressed_box(look))
		b.add_theme_stylebox_override("focus", Ui.box(Color.TRANSPARENT, 16, Ui.TURMERIC, 4))
		b.modulate.a = 0.45 if out else 1.0


func _on_product(k: int) -> void:
	if _busy:
		return
	if k in _basket:
		_basket.erase(k)
	else:
		_basket.append(k)
	_refresh()


func _on_pay() -> void:
	if _busy:
		return
	var r := check(_pz, _basket)
	if r.ok:
		if int(ctx.params(level()).change) == 1 and not _changed and not ctx.practice:
			_apply_change()
			return
		_explain(true)
		return
	_fails += 1
	_st.fails += 1
	var msg := ctx.t("over_by", {"x": "₹%d" % int(r.over)}) if r.over > 0 else ctx.t("missing", {"x": ", ".join(r.missing.map(_cat_name))})
	if _fails > MAX_REVISIONS:
		_basket = cheapest_basket(_pz)
		_refresh()
		_explain(false)
		return
	say(msg, Ui.SLATE)


func _apply_change() -> void:
	_changed = true
	var ch := make_change(ctx.rng, _pz, _basket)
	if ch.is_empty():
		_explain(true)
		return
	_fails = 0
	var msg := ""
	if ch.type == "budget":
		_pz.budget = int(ch.budget)
		msg = ctx.t("change_budget", {"b": "₹%d" % int(ch.budget)})
	else:
		_pz.products[int(ch.product)]["out"] = true
		_basket.erase(int(ch.product))
		msg = ctx.t("change_out", {"x": "%s · %s" % [_cat_name(_pz.products[int(ch.product)].cat), _size_name(_pz.products[int(ch.product)].size)]})
	_title.text = msg
	say(msg, Ui.TURMERIC_DARK)
	_refresh()


## The patient's reason for the basket (logged; not scored).
func _explain(ok: bool) -> void:
	_pay.disabled = true
	for b in _btns.values():
		b.disabled = true
	var r := check(_pz, _basket)
	_st.needs += _pz.needs.size()
	_st.met += _pz.needs.size() - r.missing.size()
	if r.over > 0:
		_st.over += 1
	_st.extras += r.extras
	if ok and _fails == 0:
		_st.first_ok += 1
	_title.text = ctx.t("good_basket") if ok else ctx.t("one_way")
	var box := Ui.card(Ui.TEAL_SOFT, 18, 20, Color.TRANSPARENT)
	var v := Ui.vbox(10)
	box.add_child(v)
	v.add_child(Ui.label(ctx.t("why_q"), Ui.SIZE_M, Ui.INK, true))
	var flow := HFlowContainer.new()
	flow.add_theme_constant_override("h_separation", Ui.s(10))
	flow.add_theme_constant_override("v_separation", Ui.s(10))
	v.add_child(flow)
	var first: Button = null
	for why in ["cheapest", "value", "needed", "liked", "other"]:
		var b := Ui.button(ctx.t("why_" + why), "ghost", Ui.SIZE_S, 80)
		b.autowrap_mode = TextServer.AUTOWRAP_OFF
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		var w: String = why
		b.pressed.connect(func(): _done(ok, w))
		flow.add_child(b)
		if first == null:
			first = b
	_area.add_child(box)
	demo_tap(first, 1.0)


func _done(ok: bool, why: String) -> void:
	if _busy:
		return
	_st.why[why] = int(_st.why.get(why, 0)) + 1
	var r := check(_pz, _basket)
	complete_trial({"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt_ms(), "success": ok and _fails == 0,
		"stimulus": {"needs": _pz.needs, "budget": _pz.budget, "products": _pz.products, "changed": _changed},
		"response": {"basket": _basket.map(func(k): return _pz.products[k]), "total": _total(), "failed_checks": _fails,
			"over": r.over, "missing": r.missing, "extras": r.extras, "explanation": why},
		"msg": I18n.t("fb.correct") if ok else ctx.t("one_way"), "quiet": true, "wait": 0.8})


func _measures() -> Dictionary:
	return {"requirements_met_share": snappedf(float(_st.met) / _st.needs, 0.01) if _st.needs > 0 else 0.0,
		"budget_violations": _st.over, "extra_items": _st.extras, "revisions_needed": _st.fails,
		"baskets_right_first_try": _st.first_ok, "explanations": _st.why}


# ------------------------------------------------------------------ pure logic (unit-tested)
## A shop: `needs` categories, each with `alts` products (small/medium/large; bigger
## costs more in total but less per unit), plus two tempting extras. The budget always
## allows the cheapest basket, and with alternatives it never allows the dearest one.
static func make_shop(rng: RandomNumberGenerator, cats: Array, extras: Array, needs: int, alts: int) -> Dictionary:
	var c := cats.duplicate()
	for i in range(c.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = c[i]
		c[i] = c[j]
		c[j] = tmp
	var chosen := c.slice(0, needs)
	var products := []
	var sizes := ["small", "medium", "large"]
	var mult := [1.0, 1.8, 2.6]
	for cat in chosen:
		var start := 0 if alts > 1 else rng.randi_range(0, 2)
		for a in alts:
			var s := (start + a) % 3 if alts == 1 else a
			products.append({"id": "%s_%s" % [cat.id, sizes[s]], "cat": cat.id, "size": sizes[s], "price": int(roundf(cat.base * mult[s] / 5.0)) * 5})
	for e in extras.slice(0, 2):
		products.append({"id": e.id, "cat": e.id, "size": "medium", "price": int(e.base)})
	for i in range(products.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = products[i]
		products[i] = products[j]
		products[j] = tmp
	var pz := {"needs": chosen.map(func(x): return x.id), "products": products, "budget": 0}
	var lo := _basket_total(pz, cheapest_basket(pz))
	var hi := 0
	for n in pz.needs:
		var best := 0
		for p in products:
			if p.cat == n:
				best = maxi(best, int(p.price))
		hi += best
	if alts > 1:
		pz.budget = int(ceilf(lerpf(float(lo), float(hi), rng.randf_range(0.25, 0.6)) / 10.0)) * 10
		pz.budget = clampi(pz.budget, lo, hi - 5)
	else:
		pz.budget = int(ceilf((lo + rng.randi_range(10, 30)) / 10.0)) * 10
	return pz


static func _basket_total(pz: Dictionary, basket: Array) -> int:
	var s := 0
	for k in basket:
		s += int(pz.products[k].price)
	return s


## Cheapest product for every need (indices), skipping products marked out of stock.
static func cheapest_basket(pz: Dictionary) -> Array:
	var out := []
	for n in pz.needs:
		var best := -1
		for k in pz.products.size():
			var p: Dictionary = pz.products[k]
			if p.cat == n and not bool(p.get("out", false)) and (best < 0 or int(p.price) < int(pz.products[best].price)):
				best = k
		if best >= 0:
			out.append(best)
	return out


## {ok, missing: [cat], over: rupees over budget, extras: items not on the need list}
static func check(pz: Dictionary, basket: Array) -> Dictionary:
	var have := {}
	var extras := 0
	for k in basket:
		var cat: String = pz.products[k].cat
		if cat in pz.needs:
			have[cat] = true
		else:
			extras += 1
	var missing: Array = pz.needs.filter(func(n): return not have.has(n))
	var over := maxi(0, _basket_total(pz, basket) - int(pz.budget))
	return {"ok": missing.is_empty() and over == 0, "missing": missing, "over": over, "extras": extras}


## A change that makes the current basket fail but keeps the shop solvable:
## a smaller budget when the basket costs more than the cheapest basket, otherwise
## the chosen product of one need runs out (another size remains).
static func make_change(rng: RandomNumberGenerator, pz: Dictionary, basket: Array) -> Dictionary:
	var lo := _basket_total(pz, cheapest_basket(pz))
	var tot := _basket_total(pz, basket)
	if tot > lo:
		var nb := int(ceilf(lerpf(float(lo), float(tot), 0.4) / 5.0)) * 5
		nb = clampi(nb, lo, tot - 5)
		return {"type": "budget", "budget": nb}
	var opts := basket.filter(func(k): return pz.products.filter(func(p): return p.cat == pz.products[k].cat).size() > 1 and pz.products[k].cat in pz.needs)
	if opts.is_empty():
		return {}
	var k: int = opts[rng.randi_range(0, opts.size() - 1)]
	var trial := pz.duplicate(true)
	trial.products[k]["out"] = true
	if _basket_total(trial, cheapest_basket(trial)) > int(pz.budget):
		return {}
	return {"type": "out", "product": k}
