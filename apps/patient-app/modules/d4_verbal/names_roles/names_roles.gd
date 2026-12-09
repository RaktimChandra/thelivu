## Task 4.C · Learn Names and Roles (client spec 1 Dec 2026, Verbal learning).
## Primary target: verbal associative learning.
##
## Learn pairs such as "Meena is the gardener". Later, the name cues recall of the
## role. The name stays visible at retrieval, because the target is the association,
## not recalling the name itself (client design boundary).
##
## Block structure (fixed, so the block length is known in advance):
##   study 1 -> test 1 -> study 2 -> test 2 -> filler (delay) -> delayed test
## Each test asks once per name, in a new order, so a block has 3 x pairs trials.
## "Learning trials needed" = the first test with every pair right (1, 2, or 3 = not yet).
##
## Difficulty, one variable per step (order in module.json):
##   pairs    3 -> 4 -> 5                       ("few pairs" -> "more pairs")
##   delay_s  20 -> 60 s of filler activity     ("longer delay")
##   roles    "distinct" -> "similar"           ("pairs with more similar roles": all from one workplace)
extends GameModule

const STUDY_S := 3.2

var _title: Label
var _area: VBoxContainer
var _pairs: Array = []          # [{name, role}] indices
var _role_pool: Array = []
var _names: Array = []
var _tests: Array = []          # [[pair index order] x 3]
var _test_k := -1
var _q := 0
var _perfect := [true, true, true]
var _st := {"t": [0, 0, 0], "n": [0, 0, 0], "confusions": 0, "other_errors": 0}


func _build() -> void:
	var p := ctx.params(level())
	_names = ctx.theme.get_value("names", [])
	_role_pool = ctx.theme.get_value("roles_" + str(p.roles), [])
	var n := int(p.pairs) if not ctx.practice else 2
	_pairs = make_pairs(ctx.rng, _names.size(), _role_pool.size(), n)
	for k in 3:
		_tests.append(ctx.shuffled(range(n)))
	if not demo:
		ctx.n_trials = 3 * n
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


func _name(i: int) -> String:
	return ctx.theme.localized(_names[i])


func _role(i: int) -> String:
	return ctx.theme.localized(_role_pool[i])


func _present_trial(_lv: int, p: Dictionary, i: int) -> void:
	var n := _pairs.size()
	var test := (i / n) % 3
	_q = i % n
	if _q == 0 and test != _test_k:
		_test_k = test
		if test < 2:
			_study(0, test, p)
		else:
			_clear()
			_title.text = ctx.t("break_first")
			var filler := FillerTask.new()
			filler.seconds = 4.0 if (ctx.practice or demo) else float(p.delay_s)
			filler.demo = demo
			filler.size_flags_vertical = SIZE_EXPAND_FILL
			filler.finished.connect(func(_a, _b): _ask())
			_area.add_child(filler)
		return
	_ask()


func _study(k: int, test: int, p: Dictionary) -> void:
	_clear()
	if k >= _pairs.size():
		_ask()
		return
	_title.text = ctx.t("meet_n", {"n": test + 1})
	var pr: Dictionary = _pairs[k]
	var card := Ui.card(Ui.PAPER, 28, 24, Ui.LINE)
	var v := Ui.vbox(10)
	card.add_child(v)
	v.add_child(Ui.label(_name(pr.name), Ui.SIZE_XXL, Ui.INK, true, HORIZONTAL_ALIGNMENT_CENTER))
	v.add_child(Ui.label(_role(pr.role), Ui.SIZE_XL, Ui.TEAL_DARK, true, HORIZONTAL_ALIGNMENT_CENTER))
	_area.add_child(card)
	if not demo:
		Voice.call_out(ctx.t("sentence", {"name": _name(pr.name), "role": _role(pr.role)}), 0.85)
	after(STUDY_S * ctx.goal_scale, _study.bind(k + 1, test, p))


func _ask() -> void:
	_clear()
	var pi: int = _tests[_test_k][_q]
	var pr: Dictionary = _pairs[pi]
	_title.text = ctx.t("test_title_" + str(_test_k))
	var card := Ui.card(Ui.NIGHT, 22, 24, Color.TRANSPARENT)
	card.add_child(Ui.label(ctx.t("question", {"name": _name(pr.name)}), Ui.SIZE_XL, Color.WHITE, true, HORIZONTAL_ALIGNMENT_CENTER))
	_area.add_child(card)
	var opts := role_options(ctx.rng, _pairs, _role_pool.size(), 4)
	var grid := GridContainer.new()
	grid.columns = 2
	grid.add_theme_constant_override("h_separation", Ui.s(12))
	grid.add_theme_constant_override("v_separation", Ui.s(12))
	_area.add_child(grid)
	var btns := {}
	for r in opts:
		var b := Ui.button(_role(r), "soft", Ui.SIZE_M, 110)
		b.size_flags_horizontal = SIZE_EXPAND_FILL
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		b.pressed.connect(_on_answer.bind(int(r), pi, btns))
		grid.add_child(b)
		btns[int(r)] = b
	mark_onset()
	demo_tap(btns[int(pr.role)], 1.4)


func _on_answer(r: int, pi: int, btns: Dictionary) -> void:
	if _busy:
		return
	var rt := rt_ms()
	var pr: Dictionary = _pairs[pi]
	var ok := r == int(pr.role)
	var confusion := not ok and _pairs.any(func(x): return int(x.role) == r)
	_st.n[_test_k] += 1
	if ok:
		_st.t[_test_k] += 1
	else:
		_perfect[_test_k] = false
		if confusion:
			_st.confusions += 1
		else:
			_st.other_errors += 1
	for k in btns:
		btns[k].disabled = true
	btns[int(pr.role)].add_theme_stylebox_override("disabled", Ui.box(Color(Ui.GOOD, 0.18), 22, Ui.GOOD, 4))
	if not ok:
		btns[r].add_theme_stylebox_override("disabled", Ui.box(Ui.SLATE_SOFT, 22, Ui.SLATE, 3))
	complete_trial({"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt,
		"stimulus": {"name": _names[pr.name].en, "role": _role_pool[pr.role].en, "test": ["test_1", "test_2", "delayed"][_test_k]},
		"response": {"role": _role_pool[r].en, "pair_confusion": confusion},
		"msg": I18n.t("fb.correct") if ok else ctx.t("fb_pair", {"name": _name(pr.name), "role": _role(pr.role)}),
		"wait": 1.0 if ok else 2.4})


func _measures() -> Dictionary:
	var acc := func(k): return snappedf(float(_st.t[k]) / _st.n[k], 0.01) if _st.n[k] > 0 else 0.0
	var needed := 1 if _perfect[0] and _st.n[0] > 0 else (2 if _perfect[1] and _st.n[1] > 0 else 3)
	return {"test_1_accuracy": acc.call(0), "test_2_accuracy": acc.call(1), "delayed_accuracy": acc.call(2),
		"learning_trials_needed": needed, "pair_confusions": _st.confusions, "other_errors": _st.other_errors}


# ------------------------------------------------------------------ pure logic (unit-tested)
## n pairs with distinct names and distinct roles.
static func make_pairs(rng: RandomNumberGenerator, n_names: int, n_roles: int, n: int) -> Array:
	var names := range(n_names)
	var roles := range(n_roles)
	for arr in [names, roles]:
		for i in range(arr.size() - 1, 0, -1):
			var j := rng.randi_range(0, i)
			var tmp = arr[i]
			arr[i] = arr[j]
			arr[j] = tmp
	var out := []
	for k in n:
		out.append({"name": names[k], "role": roles[k]})
	return out


## Answer options: every studied role, plus unused roles from the same pool up to
## `min_opts`, shuffled.
static func role_options(rng: RandomNumberGenerator, pairs: Array, n_roles: int, min_opts: int) -> Array:
	var opts: Array = pairs.map(func(p): return int(p.role))
	var spare := range(n_roles).filter(func(r): return not (r in opts))
	while opts.size() < min_opts and not spare.is_empty():
		opts.append(spare.pop_at(rng.randi_range(0, spare.size() - 1)))
	for i in range(opts.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = opts[i]
		opts[i] = opts[j]
		opts[j] = tmp
	return opts
