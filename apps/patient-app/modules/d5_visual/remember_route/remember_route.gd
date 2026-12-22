## Task 5.B · Remember the Route (client spec 1 Dec 2026, Visual learning).
## Primary target: visual-spatial sequence learning.
##
## A simple building plan: corridors meet at junctions. A guide dot walks a route
## from the entrance; then the route disappears and the patient walks it again by
## tapping each next junction. Only neighbouring junctions can be tapped, so the
## task is remembering the demonstrated route, not planning one (client design
## boundary). A wrong step is shown and the walk continues from the right junction.
##
## Each route is learned twice (demonstrate -> delay -> reproduce, twice), so the
## gain with repeated learning is measured. Three routes per block = 6 trials.
##
## Difficulty, one variable per step (order in module.json):
##   steps      3 -> 4 -> 5 -> 6 -> 7 segments          ("few turns" -> "longer route")
##   delay_s    2 -> 20 -> 45 s (filler when 10 s or more) ("longer delay")
##   landmarks  "distinct" -> "similar"                  (each junction has its own landmark
##              -> every junction looks the same: "more similar-looking junctions")
extends GameModule

const N := 4
const STEP_S := 0.9

var _title: Label
var _area: VBoxContainer
var _plan: Plan
var _nodes: Array = []           # Buttons
var _route: Array = []           # [Vector2i]
var _landmarks: Array = []
var _k := 0
var _pos := Vector2i.ZERO
var _correct_steps := 0
var _cycle := 0
var _st := {"c1": [], "c2": [], "seq_err": 0}


## Corridors and the walked trail.
class Plan:
	extends Control
	var n := 4
	var trail: Array = []
	var gap := 150.0
	var origin := Vector2.ZERO

	func node_pos(v: Vector2i) -> Vector2:
		return origin + Vector2(v.x, v.y) * gap

	func _draw() -> void:
		for y in n:
			for x in n:
				if x < n - 1:
					draw_line(node_pos(Vector2i(x, y)), node_pos(Vector2i(x + 1, y)), Color("cdd8d4"), 22.0)
				if y < n - 1:
					draw_line(node_pos(Vector2i(x, y)), node_pos(Vector2i(x, y + 1)), Color("cdd8d4"), 22.0)
		for i in range(1, trail.size()):
			draw_line(node_pos(trail[i - 1]), node_pos(trail[i]), Color(Ui.TEAL, 0.85), 12.0)


func _build() -> void:
	set_prompt("")
	_title = prompt   # the shared heading row: same place and style in every game
	_area = Ui.vbox(14)
	_area.size_flags_vertical = SIZE_EXPAND_FILL
	_area.alignment = BoxContainer.ALIGNMENT_CENTER
	stage.add_child(_area)
	_plan = Plan.new()
	_plan.n = N
	# The plan keeps its shape and stops at the phone's width; k scales its parts.
	var side := Ui.fit(620)
	var k := float(side) / 620.0
	_plan.custom_minimum_size = Vector2(side, side)
	var cc := CenterContainer.new()
	cc.add_child(_plan)
	_area.add_child(cc)
	_plan.gap = int(170 * k)
	_plan.origin = Vector2(55, 55) * k
	for y in N:
		for x in N:
			var b := Button.new()
			b.custom_minimum_size = Vector2(96, 96) * k
			b.size = b.custom_minimum_size
			b.position = _plan.node_pos(Vector2i(x, y)) - b.size / 2.0
			b.expand_icon = true
			b.icon_alignment = HORIZONTAL_ALIGNMENT_CENTER
			b.add_theme_constant_override("icon_max_width", Ui.s(58))
			b.add_theme_color_override("icon_disabled_color", Color.WHITE)
			b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
			b.pressed.connect(_on_node.bind(Vector2i(x, y)))
			_plan.add_child(b)
			_nodes.append(b)


func _node(v: Vector2i) -> Button:
	return _nodes[v.y * N + v.x]


func _style(v: Vector2i, kind: String) -> void:
	var b := _node(v)
	var bg := Ui.PAPER
	var edge := Ui.LINE
	var w := 3
	match kind:
		"start":
			bg = Ui.TURMERIC_SOFT
			edge = Ui.TURMERIC
			w = 5
		"here":
			bg = Color(Ui.TEAL, 0.2)
			edge = Ui.TEAL
			w = 6
		"wrong":
			bg = Ui.SLATE_SOFT
			edge = Ui.SLATE
			w = 5
		"walked":
			bg = Color(Ui.TEAL, 0.08)
			edge = Ui.TEAL
	for st in ["normal", "hover", "pressed", "disabled"]:
		b.add_theme_stylebox_override(st, Ui.box(bg, 999, edge, w))
	b.add_theme_stylebox_override("focus", Ui.box(Color.TRANSPARENT, 999, Ui.TURMERIC, 4))


func _present_trial(_lv: int, p: Dictionary, i: int) -> void:
	_cycle = i % 2
	if _cycle == 0:
		_route = make_route(ctx.rng, N, int(p.steps))
		var lm: Array = ctx.theme.get_value("landmarks", [])
		_landmarks = []
		for k in N * N:
			_landmarks.append(str(lm[k % lm.size()]))
		_landmarks = ctx.shuffled(_landmarks)
	_reset_plan(p)
	_title.text = ctx.t("watch_route") if _cycle == 0 else ctx.t("watch_again")
	var go := Ui.button(ctx.t("show_route"), "primary", Ui.SIZE_M, 100, "play")
	go.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	go.pressed.connect(func():
		go.queue_free()
		_demonstrate(1, p))
	_area.add_child(go)
	demo_tap(go, 1.0)


func _reset_plan(p: Dictionary) -> void:
	_plan.trail = []
	_plan.queue_redraw()
	var distinct := str(p.landmarks) == "distinct"
	for y in N:
		for x in N:
			var v := Vector2i(x, y)
			var b := _node(v)
			b.disabled = true
			b.icon = ctx.theme.texture(_landmarks[y * N + x]) if distinct else null
			_style(v, "start" if v == _route[0] else "")
	_node(_route[0]).icon = ctx.theme.texture("door")


func _demonstrate(k: int, p: Dictionary) -> void:
	if k == 1:
		_plan.trail = [_route[0]]
	if k >= _route.size():
		after(1.0, func(): _hide_and_wait(p))
		return
	_plan.trail.append(_route[k])
	_plan.queue_redraw()
	_style(_route[k], "here")
	if k > 1:
		_style(_route[k - 1], "walked")
	Sfx.tick()
	after(STEP_S, _demonstrate.bind(k + 1, p))


func _hide_and_wait(p: Dictionary) -> void:
	_reset_plan(p)
	var d := float(p.delay_s)
	if ctx.practice or demo:
		d = 2.0
	if d >= 10.0:
		_plan.visible = false
		_title.text = ctx.t("break_first")
		var f := FillerTask.new()
		f.seconds = d
		f.size_flags_vertical = SIZE_EXPAND_FILL
		f.finished.connect(func(_a, _b):
			f.queue_free()
			_plan.visible = true
			_walk(p))
		_area.add_child(f)
	else:
		_title.text = ctx.t("picture_route")
		after(d, func(): _walk(p))


func _walk(p: Dictionary) -> void:
	_title.text = ctx.t("walk_it")
	_k = 1
	_pos = _route[0]
	_correct_steps = 0
	_plan.trail = [_pos]
	_plan.queue_redraw()
	_style(_pos, "here")
	_enable_neighbours()
	mark_onset()
	demo_tap(_node(_route[1]), 0.9)


func _enable_neighbours() -> void:
	for y in N:
		for x in N:
			var v := Vector2i(x, y)
			_node(v).disabled = absi(v.x - _pos.x) + absi(v.y - _pos.y) != 1


func _on_node(v: Vector2i) -> void:
	if _busy or _k >= _route.size() or absi(v.x - _pos.x) + absi(v.y - _pos.y) != 1:
		return
	var want: Vector2i = _route[_k]
	if v == want:
		_correct_steps += 1
		Sfx.tick()
	else:
		_st.seq_err += 1
		_style(v, "wrong")
		var wrong_v := v
		get_tree().create_timer(0.8, false).timeout.connect(func():
			if is_inside_tree() and not _plan.trail.has(wrong_v):
				_style(wrong_v, ""))
	_style(_pos, "walked" if _k > 1 else "start")
	_pos = want
	_plan.trail.append(_pos)
	_plan.queue_redraw()
	_style(_pos, "here")
	_k += 1
	if _k >= _route.size():
		_finish_walk()
		return
	_enable_neighbours()
	demo_tap(_node(_route[_k]), 0.8)


func _finish_walk() -> void:
	for b in _nodes:
		b.disabled = true
	var rt := rt_ms()
	var n := _route.size() - 1
	(_st.c1 if _cycle == 0 else _st.c2).append(float(_correct_steps) / n)
	var ok := _correct_steps == n
	complete_trial({"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt, "n": n, "n_correct": _correct_steps,
		"stimulus": {"route": _route.map(func(v): return [v.x, v.y]), "cycle": _cycle + 1},
		"response": {"correct_segments": _correct_steps},
		"msg": ctx.t("fb_steps", {"n": _correct_steps, "total": n}), "quiet": false, "wait": 2.2})


func _measures() -> Dictionary:
	var m := func(a: Array) -> float:
		if a.is_empty():
			return 0.0
		var s := 0.0
		for x in a:
			s += float(x)
		return snappedf(s / a.size(), 0.01)
	return {"first_walk_segments": m.call(_st.c1), "second_walk_segments": m.call(_st.c2),
		"learning_gain": snappedf(m.call(_st.c2) - m.call(_st.c1), 0.01), "sequence_errors": _st.seq_err}


# ------------------------------------------------------------------ pure logic (unit-tested)
## A self-avoiding route of `steps` one-junction moves on an n x n plan, starting on
## the plan's edge (the entrance), never revisiting a junction.
static func make_route(rng: RandomNumberGenerator, n: int, steps: int) -> Array:
	var dirs := [Vector2i(1, 0), Vector2i(-1, 0), Vector2i(0, 1), Vector2i(0, -1)]
	for _attempt in 500:
		var edge := []
		for y in n:
			for x in n:
				if x == 0 or y == 0 or x == n - 1 or y == n - 1:
					edge.append(Vector2i(x, y))
		var route: Array = [edge[rng.randi_range(0, edge.size() - 1)]]
		var ok := true
		for s in steps:
			var here: Vector2i = route[-1]
			var opts := []
			for d in dirs:
				var nv: Vector2i = here + d
				if nv.x >= 0 and nv.y >= 0 and nv.x < n and nv.y < n and not (nv in route):
					opts.append(nv)
			if opts.is_empty():
				ok = false
				break
			route.append(opts[rng.randi_range(0, opts.size() - 1)])
		if ok:
			return route
	return [Vector2i(0, 0), Vector2i(1, 0), Vector2i(2, 0), Vector2i(3, 0)]
