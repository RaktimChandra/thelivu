## Task 5.C · Pack From Memory (client spec 1 Dec 2026, Visual learning).
## Primary target: visual item learning and recognition.
##
## A picture of a bag packed for a day out. Study it, it disappears, then pick the
## same things from a larger set. Pictures only, no written labels (client design
## boundary; patients may still name things to themselves, and that is fine).
##
## Each packed bag is presented twice:
##   study -> pick (right away) -> study again -> filler (delay) -> pick
## so learning across repeated presentations and the effect of the delay are both
## measured. Three bags per block = 6 trials.
##
## Difficulty, one variable per step (order in module.json):
##   items         3 -> 4 -> 6 -> 8 packed things   ("few visually distinct" -> "more items")
##   delay_s       10 -> 30 -> 60 s                  ("longer delay")
##   alternatives  "distinct" -> "similar"           (lures are other objects -> lures are the
##                 same objects in another colour: "similar-looking alternatives")
extends GameModule

const N_LURES := 4
const MIN_STUDY_S := 3.0
const TINTS := [Color(0.55, 0.75, 1.0), Color(1.0, 0.7, 0.55), Color(0.65, 1.0, 0.7), Color(0.9, 0.65, 1.0)]

var _pool: Array = []
var _title: Label
var _area: VBoxContainer
var _set: Array = []
var _phase := 0
var _grid: PickGrid
var _st := {"t1": [], "t2": [], "false_rec": 0, "omit": 0}


func _build() -> void:
	_pool = ctx.theme.get_value("items", [])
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
		_set = ctx.shuffled(_pool.map(func(x): return str(x))).slice(0, int(p.items))
	_study(p)


func _study(p: Dictionary) -> void:
	_clear()
	_title.text = ctx.t("study") if _phase == 0 else ctx.t("study_again")
	var bag := PanelContainer.new()
	bag.add_theme_stylebox_override("panel", Ui.box(Color("c9864b"), 40, Color("8a5428"), 8, 26))
	var flow := HFlowContainer.new()
	flow.alignment = FlowContainer.ALIGNMENT_CENTER
	flow.add_theme_constant_override("h_separation", Ui.s(14))
	flow.add_theme_constant_override("v_separation", Ui.s(14))
	flow.custom_minimum_size = Vector2(mini(Ui.s(560), Ui.PLAY_W - Ui.s(48)), 0)   # inside the bag card's padding
	bag.add_child(flow)
	for id in _set:
		var pc := PanelContainer.new()
		pc.add_theme_stylebox_override("panel", Ui.box(Color("f6ead8"), 18, Color.TRANSPARENT, 0, 10))
		var t := TextureRect.new()
		t.texture = ctx.theme.texture(id)
		t.custom_minimum_size = Vector2(Ui.s(110), Ui.s(110))
		t.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
		t.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
		pc.add_child(t)
		flow.add_child(pc)
	var cc := CenterContainer.new()
	cc.add_child(bag)
	_area.add_child(cc)
	var ready := Ui.button(ctx.t("got_it"), "primary", Ui.SIZE_L, 110)
	ready.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	ready.disabled = true
	after(MIN_STUDY_S, func(): ready.disabled = false)
	ready.pressed.connect(func():
		if _phase == 0:
			_clear()
			_title.text = ctx.t("picture_bag")
			after(2.0, func(): _ask(p))
		else:
			_filler(p))
	_area.add_child(ready)
	demo_tap(ready, MIN_STUDY_S + 0.6)


func _filler(p: Dictionary) -> void:
	_clear()
	_title.text = ctx.t("break_first")
	var f := FillerTask.new()
	f.seconds = 4.0 if (ctx.practice or demo) else float(p.delay_s)
	f.demo = demo
	f.size_flags_vertical = SIZE_EXPAND_FILL
	f.finished.connect(func(_a, _b): _ask(p))
	_area.add_child(f)


func _ask(p: Dictionary) -> void:
	_clear()
	_title.text = ctx.t("which_packed")
	var opts := options(ctx.rng, _set, _pool.map(func(x): return str(x)), str(p.alternatives), N_LURES)
	var items := []
	for o in opts:
		var base := str(o).get_slice("~", 0)
		var d := {"id": o, "texture": ctx.theme.texture(base)}
		if "~" in str(o):
			d["tint"] = TINTS[int(str(o).get_slice("~", 1)) % TINTS.size()]
		items.append(d)
	_grid = PickGrid.new()
	_grid.columns = 4 if opts.size() > 9 else 3
	_grid.cell = 140 if opts.size() > 9 else 170
	_grid.setup(items, I18n.t("common.done"))
	_grid.set_demo(demo)
	_grid.submitted.connect(_on_submit)
	_area.add_child(_grid)
	mark_onset()
	if demo:
		var d := 0.8
		for id in _set:
			after(d, func(): demo_tap(_grid.button(id), 0.0))
			d += 0.7
		after(d, func(): demo_tap(_grid.done_button(), 0.0))


func _on_submit(chosen: Array) -> void:
	if _busy:
		return
	var rt := rt_ms()
	var sc := score(_set, chosen)
	(_st.t1 if _phase == 0 else _st.t2).append(sc.hits)
	_st.false_rec += sc.false_recognitions
	_st.omit += sc.omissions
	_grid.reveal(_set)
	var n := _set.size()
	var ok: bool = sc.hits >= ceili(n * 0.75) and sc.false_recognitions <= 1
	complete_trial({"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt, "n": n, "n_correct": sc.hits,
		"stimulus": {"set": _set, "presentation": _phase + 1},
		"response": {"chosen": chosen, "hits": sc.hits, "false_recognitions": sc.false_recognitions, "omissions": sc.omissions},
		"msg": ctx.t("fb_hits", {"n": sc.hits, "total": n}), "quiet": false, "wait": 2.4})


func _measures() -> Dictionary:
	var m := func(a: Array) -> float:
		if a.is_empty():
			return 0.0
		var s := 0.0
		for x in a:
			s += float(x)
		return snappedf(s / a.size(), 0.01)
	return {"hits_first_presentation": m.call(_st.t1), "hits_second_presentation": m.call(_st.t2),
		"learning_gain": snappedf(m.call(_st.t2) - m.call(_st.t1), 0.01),
		"false_recognitions": _st.false_rec, "omissions": _st.omit}


# ------------------------------------------------------------------ pure logic (unit-tested)
## The packed set plus lures, shuffled. "distinct": other objects. "similar": the
## packed objects in another colour ("id~k"), up to n_lures.
static func options(rng: RandomNumberGenerator, packed: Array, pool: Array, mode: String, n_lures: int) -> Array:
	var lures := []
	if mode == "similar":
		var src := packed.duplicate()
		for i in range(src.size() - 1, 0, -1):
			var j := rng.randi_range(0, i)
			var tmp = src[i]
			src[i] = src[j]
			src[j] = tmp
		for k in mini(n_lures, src.size()):
			lures.append("%s~%d" % [src[k], k])
	else:
		var others := pool.filter(func(x): return not (x in packed))
		for i in range(others.size() - 1, 0, -1):
			var j := rng.randi_range(0, i)
			var tmp = others[i]
			others[i] = others[j]
			others[j] = tmp
		lures = others.slice(0, n_lures)
	var opts: Array = packed + lures
	for i in range(opts.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = opts[i]
		opts[i] = opts[j]
		opts[j] = tmp
	return opts


## {hits, false_recognitions, omissions}
static func score(packed: Array, chosen: Array) -> Dictionary:
	var hits := chosen.filter(func(x): return x in packed).size()
	return {"hits": hits, "false_recognitions": chosen.size() - hits, "omissions": packed.size() - hits}
