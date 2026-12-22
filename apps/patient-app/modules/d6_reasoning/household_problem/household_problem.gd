## Task 6.C · Solve the Household Problem (client spec 1 Dec 2026, Reasoning).
## Primary target: generating, evaluating and revising solutions.
##
## A low-risk everyday problem (missed bus, no tamarind for the sambar, phone battery
## low…). The patient chooses a way forward, or writes their own ("Something else").
## Several options are defensible; only an option that does not solve the problem, or
## breaks a stated condition, is not (client design boundary: accept multiple
## defensible solutions rather than one correct personal choice). Content:
## tools/content/build_household_problem.py (8 problems, en/ta/hi).
##
## Difficulty, one variable (`stage`), each step adds one element:
##   clear       the problem and three options (two that work, one that does not);
##               what happens is shown after choosing          ("clear problem, few options")
##   compare     all five options, each with what would happen  ("competing advantages")
##   constraint  plus a condition that rules some options out   ("additional constraints")
##   revise      plus news after the choice; if it breaks the plan, choose again
##                                                              ("new information requiring revision")
## "Something else" (own idea, typed) is logged for the clinician and not scored
## (CLIENT?-4).
extends GameModule

var _problems: Array = []
var _title: Label
var _area: VBoxContainer
var _pr: Dictionary = {}
var _stage := ""
var _ruled := []
var _first := ""
var _news_shown := false
var _st := {"feasible": 0, "scored": 0, "violations": 0, "revise_needed": 0, "revise_ok": 0, "own_ideas": 0}


func _build() -> void:
	_problems = ctx.shuffled(ctx.theme.get_value("problems", []))
	set_prompt("")
	_title = prompt   # the shared heading row: same place and style in every game
	var sc := ScrollContainer.new()
	sc.size_flags_vertical = SIZE_EXPAND_FILL
	sc.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	stage.add_child(sc)
	_area = Ui.vbox(12)
	_area.size_flags_horizontal = SIZE_EXPAND_FILL
	sc.add_child(_area)


func _L(d: Variant) -> String:
	return ctx.theme.localized(d)


func _present_trial(_lv: int, p: Dictionary, i: int) -> void:
	_pr = _problems[i % _problems.size()]
	_stage = str(p.stage)
	_ruled = []
	_first = ""
	_news_shown = false
	if _stage in ["constraint", "revise"]:
		_ruled = _pr.constraint.rules_out.duplicate()
	_show_problem()


func _show_problem() -> void:
	for c in _area.get_children():
		c.queue_free()
	_title.text = ctx.t("title")
	var card := Ui.card(Ui.NIGHT, 20, 22, Color.TRANSPARENT)
	card.add_child(Ui.label(_L(_pr.text), Ui.SIZE_L, Color.WHITE, true))
	_area.add_child(card)
	if _stage in ["constraint", "revise"]:
		_area.add_child(_note(ctx.t("condition"), _L(_pr.constraint.text), Ui.TURMERIC_SOFT))
	if _news_shown:
		_area.add_child(_note(ctx.t("news"), _L(_pr.news.text), Ui.TURMERIC_SOFT))
	_area.add_child(Ui.label(ctx.t("what_do"), Ui.SIZE_M, Ui.INK, true))
	var opts := visible_options(ctx.rng, _pr.options, _stage)
	var target: Button = null
	for o in opts:
		if o.id == _first:
			continue
		var oc := _option_button(o)
		_area.add_child(oc)
		if target == null and bool(o.ok) and not (o.id in _ruled) and not (o.id in _news_rules()):
			target = oc.get_meta("button")
	var own := Ui.button(ctx.t("own_idea"), "ghost", Ui.SIZE_S, 84, "bulb")
	own.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	own.alignment = HORIZONTAL_ALIGNMENT_LEFT   # lines up with the option cards above it
	own.pressed.connect(_own_idea)
	_area.add_child(own)
	mark_onset()
	if target:
		demo_tap(target, 1.6)


func _news_rules() -> Array:
	return _pr.news.rules_out if _news_shown else []


func _note(head: String, text: String, bg: Color) -> Control:
	var c := Ui.card(bg, 16, 18, Color.TRANSPARENT)
	var v := Ui.vbox(4)
	c.add_child(v)
	v.add_child(Ui.label(head, Ui.SIZE_XS, Ui.MUTED, true))
	v.add_child(Ui.label(text, Ui.SIZE_M, Ui.INK, true))
	return c


## An option card: wrapped text (and what would happen), with a flat button laid over
## the whole card so it is one large touch target.
func _option_button(o: Dictionary) -> Control:
	var card := PanelContainer.new()
	card.add_theme_stylebox_override("panel", Ui.box(Ui.PAPER, 18, Ui.LINE, 2, 16))
	card.custom_minimum_size.y = Ui.s(Ui.MIN_TAP)
	var v := Ui.vbox(4)
	v.mouse_filter = MOUSE_FILTER_IGNORE
	card.add_child(v)
	var t := Ui.label(_L(o.text), Ui.SIZE_M, Ui.INK, true)
	t.mouse_filter = MOUSE_FILTER_IGNORE
	v.add_child(t)
	if _stage != "clear":
		var th := Ui.label(ctx.t("then", {"x": _L(o.then)}), Ui.SIZE_S, Ui.MUTED, false)
		th.mouse_filter = MOUSE_FILTER_IGNORE
		v.add_child(th)
	var b := Button.new()
	b.flat = true
	b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	b.accessibility_name = _L(o.text)
	b.add_theme_stylebox_override("hover", Ui.box(Color(Ui.TEAL, 0.06), 18, Ui.TEAL, 2))
	b.add_theme_stylebox_override("pressed", Ui.box(Color(Ui.TEAL, 0.12), 18, Ui.TEAL, 3))
	b.add_theme_stylebox_override("focus", Ui.box(Color.TRANSPARENT, 18, Ui.TURMERIC, 4))
	b.pressed.connect(_choose.bind(str(o.id)))
	# the button lies over the whole card, padding included, so a tap anywhere on
	# the card counts (inside the card it would cover only the text)
	var stack := MarginContainer.new()
	stack.add_child(card)
	stack.add_child(b)
	stack.set_meta("button", b)
	stack.set_meta("card", card)
	return stack


func _option(id: String) -> Dictionary:
	for o in _pr.options:
		if o.id == id:
			return o
	return {}


func _choose(id: String) -> void:
	if _busy:
		return
	var o := _option(id)
	var verdict := judge(o, _ruled, _news_rules())
	if _stage == "revise" and not _news_shown and verdict == "works":
		_first = id
		_news_shown = true
		if id in _pr.news.rules_out:
			_st.revise_needed += 1
			_show_problem()
			say(ctx.t("news_breaks"), Ui.TURMERIC_DARK)
		else:
			_still_works(id)
		return
	_finish_choice(id, verdict)


## News arrived but did not affect the plan: does the patient see that it still works?
func _still_works(id: String) -> void:
	for c in _area.get_children():
		c.queue_free()
	_area.add_child(_note(ctx.t("news"), _L(_pr.news.text), Ui.TURMERIC_SOFT))
	_area.add_child(_note(ctx.t("your_plan"), _L(_option(id).text), Ui.TEAL_SOFT))
	_area.add_child(Ui.label(ctx.t("still_works_q"), Ui.SIZE_M, Ui.INK, true))
	var yes := Ui.button(ctx.t("still_yes"), "primary", Ui.SIZE_M, 96)
	var change := Ui.button(ctx.t("still_change"), "ghost", Ui.SIZE_M, 96)
	for b in [yes, change]:
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		_area.add_child(b)
	yes.pressed.connect(func(): _finish_choice(id, "works"))
	change.pressed.connect(func():
		_first = ""
		_show_problem())
	demo_tap(yes, 1.2)


func _finish_choice(id: String, verdict: String) -> void:
	var rt := rt_ms()
	var o := _option(id)
	var ok := verdict == "works"
	_st.scored += 1
	if ok:
		_st.feasible += 1
		if _first != "" and _first != id:
			_st.revise_ok += 1
	elif verdict == "breaks_condition":
		_st.violations += 1
	for c in _area.get_children():
		c.queue_free()
	_area.add_child(_note(ctx.t("you_chose"), _L(o.text), Ui.TEAL_SOFT if ok else Ui.SLATE_SOFT))
	_area.add_child(_note(ctx.t("what_happens"), _L(o.then), Ui.PAPER))
	var msg := ctx.t("fb_" + verdict)
	complete_trial({"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt,
		"stimulus": {"problem": _pr.id, "stage": _stage, "ruled_out": _ruled + _news_rules()},
		"response": {"choice": id, "first_choice": _first, "verdict": verdict},
		"msg": msg, "wait": 3.2})


func _own_idea() -> void:
	if _busy:
		return
	for c in _area.get_children():
		c.queue_free()
	_area.add_child(Ui.label(ctx.t("own_prompt"), Ui.SIZE_M, Ui.INK, true))
	var le := TextEdit.new()
	le.custom_minimum_size = Vector2(0, Ui.s(200))
	le.wrap_mode = TextEdit.LINE_WRAPPING_BOUNDARY
	le.add_theme_font_size_override("font_size", Ui.s(Ui.SIZE_M))
	_area.add_child(le)
	var save := Ui.button(ctx.t("save_idea"), "primary", Ui.SIZE_M, 96, "check")
	save.pressed.connect(func():
		_st.own_ideas += 1
		complete_trial({"correct": true, "kind": "correct", "unscored": true, "rt_ms": rt_ms(),
			"stimulus": {"problem": _pr.id, "stage": _stage},
			"response": {"own_idea": le.text.strip_edges().left(400)},
			"msg": ctx.t("idea_saved"), "wait": 1.8}))
	_area.add_child(save)
	var back := Ui.button(I18n.t("common.back"), "ghost", Ui.SIZE_S, 80, "back")
	back.pressed.connect(_show_problem)
	_area.add_child(back)
	le.grab_focus.call_deferred()


func _measures() -> Dictionary:
	return {"workable_choices": _st.feasible, "choices_scored": _st.scored, "conditions_ignored": _st.violations,
		"revisions_needed": _st.revise_needed, "revisions_successful": _st.revise_ok, "own_ideas": _st.own_ideas}


# ------------------------------------------------------------------ pure logic (unit-tested)
## Options shown at a stage: "clear" shows two that work and the one that does not;
## other stages show all five. Order is shuffled.
static func visible_options(rng: RandomNumberGenerator, options: Array, stage: String) -> Array:
	var good := options.filter(func(o): return bool(o.ok))
	var bad := options.filter(func(o): return not bool(o.ok))
	var out := []
	if stage == "clear":
		for i in range(good.size() - 1, 0, -1):
			var j := rng.randi_range(0, i)
			var tmp = good[i]
			good[i] = good[j]
			good[j] = tmp
		out = good.slice(0, 2) + bad
	else:
		out = options.duplicate()
	for i in range(out.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = out[i]
		out[i] = out[j]
		out[j] = tmp
	return out


## "works" | "does_not_solve" | "breaks_condition"
static func judge(option: Dictionary, ruled_by_condition: Array, ruled_by_news: Array) -> String:
	if not bool(option.ok):
		return "does_not_solve"
	if option.id in ruled_by_condition or option.id in ruled_by_news:
		return "breaks_condition"
	return "works"
