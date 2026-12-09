## Task 4.A · Remember the Shopping List (client spec 1 Dec 2026, Verbal learning).
## Primary target: learning and delayed recall of verbal material.
##
## Each list goes through three trials:
##   1. hear the list, then pick the items from a set   (learning trial 1)
##   2. hear the same list again, pick again              (learning trial 2)
##   3. a short unrelated activity, then pick again       (delayed retrieval)
## A block has two lists (6 trials). Items are spoken by the phone voice and shown
## as words, one at a time; pictures are added only when the readiness check turned
## on reading support. Lists mix two categories so grouping is possible (the
## client's strategy prompt asks about grouping).
##
## Difficulty, one variable per step (order in module.json):
##   length   4 -> 6 -> 8 items                      ("short list" -> "longer list")
##   delay_s  20 -> 45 -> 90 s of filler activity    ("longer delay")
##   lures    "unrelated" -> "related"               ("related distractor items at recognition")
extends GameModule

const SHOW_S := 1.8
const N_LURES := 4
const CATS := ["fruit", "veg", "staples", "household"]

var _pool: Dictionary = {}       # category -> [item]
var _other: Array = []           # unrelated objects (never on a list)
var _title: Label
var _area: VBoxContainer
var _list: Array = []            # item ids
var _cats: Array = []
var _phase := 0                  # 0, 1 = learning trials; 2 = delayed
var _grid: PickGrid
var _options: Array = []
var _st := {"l1": [], "l2": [], "delayed": [], "intrusions": 0, "related_picks": 0}


func _build() -> void:
	for it in ctx.theme.get_value("items", []):
		var c := str(it.cat)
		if c == "other":
			_other.append(it)
		else:
			if not _pool.has(c):
				_pool[c] = []
			_pool[c].append(it)
	set_prompt("")
	_title = Ui.label("", Ui.SIZE_L, Ui.INK, true, HORIZONTAL_ALIGNMENT_CENTER)
	stage.add_child(_title)
	_area = Ui.vbox(16)
	_area.size_flags_vertical = SIZE_EXPAND_FILL
	_area.alignment = BoxContainer.ALIGNMENT_CENTER
	stage.add_child(_area)


func _clear() -> void:
	for c in _area.get_children():
		c.queue_free()


func _item(id: String) -> Dictionary:
	for c in _pool:
		for it in _pool[c]:
			if str(it.id) == id:
				return it
	for it in _other:
		if str(it.id) == id:
			return it
	return {}


func _word(id: String) -> String:
	return ctx.theme.localized(_item(id).name)


func _present_trial(_lv: int, p: Dictionary, i: int) -> void:
	_phase = i % 3
	if _phase == 0:
		var made := make_list(ctx.rng, _ids_by_cat(), int(p.length))
		_list = made.list
		_cats = made.cats
	_clear()
	if _phase < 2:
		_title.text = ctx.t("learn_n", {"n": _phase + 1})
		var go := Ui.button(ctx.t("listen"), "primary", Ui.SIZE_L, 120, "speaker")
		go.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		go.pressed.connect(func():
			go.queue_free()
			_speak_item(0))
		_area.add_child(go)
		demo_tap(go, 1.2)
	else:
		_title.text = ctx.t("break_first")
		var filler := FillerTask.new()
		filler.seconds = 4.0 if (ctx.practice or demo) else float(p.delay_s)
		filler.demo = demo
		filler.size_flags_vertical = SIZE_EXPAND_FILL
		filler.finished.connect(func(_t, _s): _ask(p))
		_area.add_child(filler)


func _ids_by_cat() -> Dictionary:
	var out := {}
	for c in _pool:
		out[c] = _pool[c].map(func(it): return str(it.id))
	return out


func _speak_item(k: int) -> void:
	_clear()
	if k >= _list.size():
		after(0.6, _ask.bind(ctx.params(level())))
		return
	var id: String = _list[k]
	var card := Ui.card(Ui.PAPER, 26, 24, Ui.LINE)
	var v := Ui.vbox(8)
	card.add_child(v)
	if ctx.reading_support:
		var t := TextureRect.new()
		t.texture = ctx.theme.texture(id)
		t.custom_minimum_size = Vector2(Ui.s(160), Ui.s(160))
		t.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
		t.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
		v.add_child(t)
	v.add_child(Ui.label(_word(id), Ui.SIZE_XXL, Ui.INK, true, HORIZONTAL_ALIGNMENT_CENTER))
	_area.add_child(card)
	if not demo:
		Voice.call_out(_word(id), 0.85)
	after(SHOW_S, _speak_item.bind(k + 1))


func _ask(p: Dictionary) -> void:
	_clear()
	_title.text = ctx.t("which_items")
	_options = recognition_set(ctx.rng, _list, _cats, _ids_by_cat(), _other.map(func(it): return str(it.id)), str(p.lures), N_LURES)
	_grid = PickGrid.new()
	_grid.columns = 3
	_grid.cell = 150 if ctx.reading_support else 180
	var items := []
	for id in _options:
		var d := {"id": id, "text": _word(id)}
		if ctx.reading_support:
			d["texture"] = ctx.theme.texture(id)
		items.append(d)
	_grid.setup(items, I18n.t("common.done"))
	_grid.set_demo(demo)
	_grid.submitted.connect(_on_submit)
	_area.add_child(_grid)
	mark_onset()
	if demo:
		var d := 0.8
		for id in _list:
			after(d, func(): demo_tap(_grid.button(id), 0.0))
			d += 0.8
		after(d, func(): demo_tap(_grid.done_button(), 0.0))


func _on_submit(chosen: Array) -> void:
	if _busy:
		return
	var rt := rt_ms()
	var sc := score(_list, chosen, _cats, _ids_by_cat())
	_st[["l1", "l2", "delayed"][_phase]].append(sc.hits)
	_st.intrusions += sc.false_picks
	_st.related_picks += sc.related_picks
	_grid.reveal(_list)
	var ok: bool = sc.hits >= ceili(_list.size() * 0.75) and sc.false_picks <= 1
	complete_trial({"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt,
		"n": _list.size(), "n_correct": sc.hits,
		"stimulus": {"list": _list, "phase": ["learn_1", "learn_2", "delayed"][_phase], "options": _options},
		"response": {"chosen": chosen, "hits": sc.hits, "false_picks": sc.false_picks, "related_picks": sc.related_picks},
		"msg": ctx.t("fb_hits", {"n": sc.hits, "total": _list.size()}), "quiet": false,
		"wait": 2.4})


func _measures() -> Dictionary:
	return {"learning_1_hits_mean": _mean(_st.l1), "learning_2_hits_mean": _mean(_st.l2),
		"learning_gain": snappedf(_mean(_st.l2) - _mean(_st.l1), 0.01), "delayed_hits_mean": _mean(_st.delayed),
		"intrusions": _st.intrusions, "related_lure_picks": _st.related_picks}


static func _mean(a: Array) -> float:
	if a.is_empty():
		return 0.0
	var s := 0.0
	for x in a:
		s += float(x)
	return snappedf(s / a.size(), 0.01)


# ------------------------------------------------------------------ pure logic (unit-tested)
## A list of `length` items from two categories, split as evenly as possible.
static func make_list(rng: RandomNumberGenerator, by_cat: Dictionary, length: int) -> Dictionary:
	var cats: Array = by_cat.keys()
	for i in range(cats.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = cats[i]
		cats[i] = cats[j]
		cats[j] = tmp
	cats = cats.slice(0, 2)
	var out := []
	for k in 2:
		var take := length / 2 + (length % 2 if k == 0 else 0)
		var pool: Array = by_cat[cats[k]].duplicate()
		for i in range(pool.size() - 1, 0, -1):
			var j := rng.randi_range(0, i)
			var tmp = pool[i]
			pool[i] = pool[j]
			pool[j] = tmp
		out += pool.slice(0, take)
	for i in range(out.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = out[i]
		out[i] = out[j]
		out[j] = tmp
	return {"list": out, "cats": cats}


## The list plus `n_lures` distractors, shuffled. "related" lures come from the list's
## own categories; "unrelated" lures are objects that never belong on a shopping list.
static func recognition_set(rng: RandomNumberGenerator, list: Array, cats: Array, by_cat: Dictionary, other: Array, mode: String, n_lures: int) -> Array:
	var cand := []
	if mode == "related":
		for c in cats:
			for id in by_cat[c]:
				if not (id in list):
					cand.append(id)
	else:
		cand = other.duplicate()
	for i in range(cand.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = cand[i]
		cand[i] = cand[j]
		cand[j] = tmp
	var opts: Array = list + cand.slice(0, n_lures)
	for i in range(opts.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = opts[i]
		opts[i] = opts[j]
		opts[j] = tmp
	return opts


## {hits, false_picks, related_picks}
static func score(list: Array, chosen: Array, cats: Array, by_cat: Dictionary) -> Dictionary:
	var hits := chosen.filter(func(x): return x in list).size()
	var wrong := chosen.filter(func(x): return not (x in list))
	var related := wrong.filter(func(x): return cats.any(func(c): return x in by_cat[c])).size()
	return {"hits": hits, "false_picks": wrong.size(), "related_picks": related}
