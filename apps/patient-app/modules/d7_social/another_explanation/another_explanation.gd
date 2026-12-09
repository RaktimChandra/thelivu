## Task 7.C · Consider Another Explanation (client spec 1 Dec 2026, Social cognition).
## Primary target: flexible social attribution.
##
## A fictional person does not wave back, replies briefly, laughs, does not turn up…
## The patient considers what could explain it, tells what was seen from what is a
## guess, thinks of ways to find out more, and updates when new information arrives.
##
## Design boundaries (client): situations are emotionally safe; scoring never rewards
## agreeing with a predetermined benign answer, and unwelcome explanations ("he is
## upset with me") stay possible unless a fact rules them out. What is scored is
## considering more than one explanation, using the facts, and updating on news.
## Content: tools/content/build_another_explanation.py (6 situations, en/ta/hi).
##
## Difficulty, one variable (`step`):
##   choose    choose every explanation that could be true        ("choose between provided explanations")
##   generate  a first thought, then at least two more             ("generate alternatives")
##   weigh     sort what was seen from guesses; ways to find out   ("weigh supporting evidence")
##   update    choose, then news arrives: which explanations fit now? ("update after new information")
extends GameModule

var _sits: Array = []
var _title: Label
var _area: VBoxContainer
var _s: Dictionary = {}
var _step := ""
var _first := ""
var _rt := 0
var _st := {"alts": 0, "trials": 0, "contradicted_picked": 0, "sorted_right": 0, "sorted_n": 0,
	"useful_found": 0, "unhelpful_picked": 0, "updates_ok": 0, "updates_n": 0, "own_ideas": 0}


func _build() -> void:
	_sits = ctx.shuffled(ctx.theme.get_value("situations", []))
	set_prompt("")
	_title = Ui.label("", Ui.SIZE_M, Ui.MUTED, true, HORIZONTAL_ALIGNMENT_CENTER)
	stage.add_child(_title)
	var sc := ScrollContainer.new()
	sc.size_flags_vertical = SIZE_EXPAND_FILL
	sc.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	stage.add_child(sc)
	_area = Ui.vbox(10)
	_area.size_flags_horizontal = SIZE_EXPAND_FILL
	sc.add_child(_area)


func _L(d: Variant) -> String:
	return ctx.theme.localized(d)


func _present_trial(_lv: int, p: Dictionary, i: int) -> void:
	_s = _sits[i % _sits.size()]
	_step = str(p.step)
	_first = ""
	mark_onset()
	match _step:
		"generate":
			_first_thought()
		"weigh":
			_sort_statements()
		_:
			_choose_all(_step == "update")


func _header(show_news := false) -> void:
	for c in _area.get_children():
		c.queue_free()
	_title.text = ctx.t("title")
	var card := Ui.card(Ui.NIGHT, 16, 18, Color.TRANSPARENT)
	card.add_child(Ui.label(_L(_s.text), Ui.SIZE_M, Color.WHITE, true))
	_area.add_child(card)
	var facts := Ui.card(Ui.MIST, 14, 16, Color.TRANSPARENT)
	var fv := Ui.vbox(4)
	facts.add_child(fv)
	fv.add_child(Ui.label(ctx.t("facts"), Ui.SIZE_XS, Ui.MUTED, true))
	for f in _s.facts:
		fv.add_child(Ui.label("• " + _L(f), Ui.SIZE_S, Ui.INK, false))
	_area.add_child(facts)
	if show_news:
		var n := Ui.card(Ui.TURMERIC_SOFT, 14, 16, Color.TRANSPARENT)
		var nv := Ui.vbox(4)
		n.add_child(nv)
		nv.add_child(Ui.label(ctx.t("news"), Ui.SIZE_XS, Ui.MUTED, true))
		nv.add_child(Ui.label(_L(_s.news.text), Ui.SIZE_S, Ui.INK, true))
		_area.add_child(n)


## A list of toggle buttons; returns {id: Button}. `chosen` receives id -> bool.
func _toggles(items: Array, chosen: Dictionary, text_of: Callable) -> Dictionary:
	var out := {}
	for it in items:
		var b := Ui.button(text_of.call(it), "soft", Ui.SIZE_S, 84)
		b.toggle_mode = true
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		var key = it.id if it.has("id") else _L(it.text)
		b.toggled.connect(func(on): chosen[key] = on; _mark(b, on))
		_area.add_child(b)
		out[key] = b
	return out


func _mark(b: Button, on: bool) -> void:
	for st in ["normal", "hover", "pressed", "hover_pressed"]:
		b.add_theme_stylebox_override(st, Ui.box(Color(Ui.TEAL, 0.18) if on else Ui.TEAL_SOFT, 22, Ui.TEAL if on else Color.TRANSPARENT, 4 if on else 0, 10))


func _done_button(cb: Callable) -> Button:
	var d := Ui.button(I18n.t("common.done"), "primary", Ui.SIZE_M, 96, "check")
	d.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	d.pressed.connect(cb)
	_area.add_child(d)
	return d


func _demo_pick(btns: Dictionary, ids: Array, done: Button) -> void:
	if not demo:
		return
	var d := 1.4
	for id in ids:
		if btns.has(id):
			after(d, func(): demo_tap(btns[id], 0.0))
			d += 0.9
	after(d, func(): demo_tap(done, 0.0))


func _fitting_ids() -> Array:
	return _s.explanations.filter(func(e): return bool(e.fits)).map(func(e): return str(e.id))


# ------------------------------------------------------------------ choose / update
func _choose_all(then_update: bool) -> void:
	_header()
	_area.add_child(Ui.label(ctx.t("q_choose"), Ui.SIZE_M, Ui.INK, true))
	var chosen := {}
	var btns := _toggles(ctx.shuffled(_s.explanations), chosen, func(e): return _L(e.text))
	var done := _done_button(func():
		var picked := _picked(chosen)
		_rt = rt_ms()
		if then_update:
			_update_step(picked)
		else:
			var sc := score_alternatives(_s.explanations, picked, 2)
			_record_alts(sc)
			_end(sc.ok, {"picked": picked}, _alt_msg(sc)))
	_demo_pick(btns, _fitting_ids().slice(0, 3), done)


func _picked(chosen: Dictionary) -> Array:
	var out := []
	for k in chosen:
		if chosen[k]:
			out.append(k)
	return out


func _record_alts(sc: Dictionary) -> void:
	_st.alts += int(sc.fitting)
	_st.contradicted_picked += int(sc.contradicted)


func _alt_msg(sc: Dictionary) -> String:
	var m := ctx.t("fb_many") if sc.ok else ctx.t("fb_more")
	if int(sc.contradicted) > 0:
		m += " " + ctx.t("fb_fact")
	return m


func _update_step(first_pick: Array) -> void:
	var sc := score_alternatives(_s.explanations, first_pick, 2)
	_record_alts(sc)
	_header(true)
	_area.add_child(Ui.label(ctx.t("q_update"), Ui.SIZE_M, Ui.INK, true))
	var chosen := {}
	var btns := _toggles(ctx.shuffled(_s.explanations), chosen, func(e): return _L(e.text))
	var done := _done_button(func():
		var picked := _picked(chosen)
		var ok := score_update(_s, picked)
		_st.updates_n += 1
		if ok:
			_st.updates_ok += 1
		_end(ok, {"first": first_pick, "after_news": picked}, ctx.t("fb_update_ok") if ok else ctx.t("fb_update")))
	_demo_pick(btns, _s.news.fits_after, done)


# ------------------------------------------------------------------ generate
func _first_thought() -> void:
	_header()
	_area.add_child(Ui.label(ctx.t("q_first"), Ui.SIZE_M, Ui.INK, true))
	var target: Button = null
	for e in ctx.shuffled(_s.explanations):
		var b := Ui.button(_L(e.text), "soft", Ui.SIZE_S, 84)
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		var id := str(e.id)
		b.pressed.connect(func():
			_first = id
			_more_ideas())
		_area.add_child(b)
		if target == null and bool(e.fits):
			target = b
	demo_tap(target, 1.6)


func _more_ideas() -> void:
	_header()
	_area.add_child(_note(ctx.t("first_was"), _L(_s.explanations.filter(func(e): return e.id == _first)[0].text)))
	_area.add_child(Ui.label(ctx.t("q_more"), Ui.SIZE_M, Ui.INK, true))
	var chosen := {}
	var rest: Array = _s.explanations.filter(func(e): return e.id != _first)
	var btns := _toggles(ctx.shuffled(rest), chosen, func(e): return _L(e.text))
	var own := LineEdit.new()
	own.placeholder_text = ctx.t("own_placeholder")
	own.custom_minimum_size.y = Ui.s(80)
	own.add_theme_font_size_override("font_size", Ui.s(Ui.SIZE_S))
	_area.add_child(own)
	var done := _done_button(func():
		var picked := [_first] + _picked(chosen)
		var idea := own.text.strip_edges().left(300)
		var need := 3 if idea == "" else 2
		var sc := score_alternatives(_s.explanations, picked, need)
		if idea != "":
			_st.own_ideas += 1
		_rt = rt_ms()
		_record_alts(sc)
		_end(sc.ok, {"first": _first, "picked": picked, "own_idea": idea}, _alt_msg(sc)))
	_demo_pick(btns, _fitting_ids().filter(func(x): return x != _first).slice(0, 2), done)


func _note(head: String, text: String) -> Control:
	var c := Ui.card(Ui.TEAL_SOFT, 14, 16, Color.TRANSPARENT)
	var v := Ui.vbox(4)
	c.add_child(v)
	v.add_child(Ui.label(head, Ui.SIZE_XS, Ui.MUTED, true))
	v.add_child(Ui.label(text, Ui.SIZE_S, Ui.INK, true))
	return c


# ------------------------------------------------------------------ weigh
func _sort_statements() -> void:
	_header()
	_area.add_child(Ui.label(ctx.t("q_sort"), Ui.SIZE_M, Ui.INK, true))
	var answers := {}
	var rows := []
	var stmts := ctx.shuffled(_s.statements)
	for k in stmts.size():
		var stmt: Dictionary = stmts[k]
		var card := Ui.card(Ui.PAPER, 14, 14, Ui.LINE)
		var v := Ui.vbox(8)
		card.add_child(v)
		v.add_child(Ui.label(_L(stmt.text), Ui.SIZE_S, Ui.INK, true))
		var h := Ui.hbox(8)
		var seen := Ui.button(ctx.t("seen"), "soft", Ui.SIZE_XS, 72)
		var guess := Ui.button(ctx.t("guess"), "soft", Ui.SIZE_XS, 72)
		for b in [seen, guess]:
			b.size_flags_horizontal = SIZE_EXPAND_FILL
			b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
			h.add_child(b)
		var kk: int = k
		seen.pressed.connect(func(): answers[kk] = true; _mark(seen, true); _mark(guess, false))
		guess.pressed.connect(func(): answers[kk] = false; _mark(guess, true); _mark(seen, false))
		v.add_child(h)
		_area.add_child(card)
		rows.append({"seen": seen, "guess": guess, "fact": bool(stmt.fact)})
	var done := _done_button(func():
		var right := 0
		for k in stmts.size():
			if answers.has(k) and answers[k] == bool(stmts[k].fact):
				right += 1
		_st.sorted_right += right
		_st.sorted_n += stmts.size()
		_rt = rt_ms()
		_find_out(right, stmts.size()))
	if demo:
		var d := 1.2
		for r in rows:
			var b: Button = r.seen if r.fact else r.guess
			after(d, func(): demo_tap(b, 0.0))
			d += 0.8
		after(d, func(): demo_tap(done, 0.0))


func _find_out(right: int, n: int) -> void:
	_header()
	_area.add_child(Ui.label(ctx.t("q_find_out"), Ui.SIZE_M, Ui.INK, true))
	var chosen := {}
	var opts := ctx.shuffled(_s.find_out)
	var btns := _toggles(opts, chosen, func(o): return _L(o.text))
	var done := _done_button(func():
		var useful := 0
		var unhelpful := 0
		for o in opts:
			if chosen.get(_L(o.text), false):
				if bool(o.useful):
					useful += 1
				else:
					unhelpful += 1
		_st.useful_found += useful
		_st.unhelpful_picked += unhelpful
		var ok := right == n
		_end(ok, {"sorted_right": right, "sorted_n": n, "useful_found": useful, "unhelpful_picked": unhelpful},
			ctx.t("fb_sort", {"n": right, "total": n})))
	_demo_pick(btns, opts.filter(func(o): return bool(o.useful)).map(func(o): return _L(o.text)), done)


# ------------------------------------------------------------------ end of a situation
func _end(ok: bool, response: Dictionary, msg: String) -> void:
	if _busy:
		return
	_st.trials += 1
	complete_trial({"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": _rt,
		"stimulus": {"situation": _s.id, "step": _step}, "response": response, "msg": msg, "wait": 3.2})


func _measures() -> Dictionary:
	return {"plausible_alternatives_per_situation": snappedf(float(_st.alts) / _st.trials, 0.01) if _st.trials > 0 else 0.0,
		"explanations_against_the_facts": _st.contradicted_picked,
		"fact_vs_guess_accuracy": snappedf(float(_st.sorted_right) / _st.sorted_n, 0.01) if _st.sorted_n > 0 else 0.0,
		"useful_ways_to_find_out": _st.useful_found, "unhelpful_ways_picked": _st.unhelpful_picked,
		"updates_ok": _st.updates_ok, "updates_n": _st.updates_n, "own_ideas": _st.own_ideas}


# ------------------------------------------------------------------ pure logic (unit-tested)
## {ok, fitting, contradicted}: ok when at least `need` explanations that fit the facts
## were chosen and none that a stated fact rules out. Which fitting ones were chosen
## (welcome or unwelcome) does not matter.
static func score_alternatives(explanations: Array, picked: Array, need: int) -> Dictionary:
	var fitting := 0
	var contradicted := 0
	for e in explanations:
		if str(e.id) in picked:
			if bool(e.fits):
				fitting += 1
			else:
				contradicted += 1
	return {"ok": fitting >= need and contradicted == 0, "fitting": fitting, "contradicted": contradicted}


## After the news: at least one explanation that still fits, and none that the facts
## or the news rule out.
static func score_update(sit: Dictionary, picked: Array) -> bool:
	if picked.is_empty():
		return false
	var any_fit := false
	for id in picked:
		if id in sit.news.rules_out:
			return false
		for e in sit.explanations:
			if str(e.id) == str(id) and not bool(e.fits):
				return false
		if id in sit.news.fits_after:
			any_fit = true
	return any_fit
