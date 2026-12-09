## Task 7.B · What Might They Mean? (client spec 1 Dec 2026, Social cognition).
## Primary target: understanding intentions and nonliteral communication.
##
## A short everyday exchange: a request, an offer or a polite refusal. First, what
## does the person mean? Then, which words tell you? (cue identification). At the
## top level more than one meaning is possible, and the patient marks every possible
## one, with "I would ask them" available (recognition of ambiguity; the transfer
## practises asking clarifying questions). No sarcasm at any level (client boundary).
## Content: tools/content/build_what_they_mean.py (19 exchanges, en/ta/hi).
##
## Difficulty, one variable (`kind`):
##   explicit -> indirect -> context (meaning depends on the situation) -> multiple
extends GameModule

var _items: Array = []
var _title: Label
var _area: VBoxContainer
var _it: Dictionary = {}
var _chosen := {}
var _ask := false
var _first_ok := false
var _rt := 0
var _st := {"ok": 0, "n": 0, "cue_hits": 0, "cue_n": 0, "asked": 0, "multi_n": 0}


func _build() -> void:
	set_prompt("")
	_title = Ui.label("", Ui.SIZE_M, Ui.MUTED, true, HORIZONTAL_ALIGNMENT_CENTER)
	stage.add_child(_title)
	var sc := ScrollContainer.new()
	sc.size_flags_vertical = SIZE_EXPAND_FILL
	sc.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	stage.add_child(sc)
	_area = Ui.vbox(12)
	_area.size_flags_horizontal = SIZE_EXPAND_FILL
	sc.add_child(_area)


func _L(d: Variant) -> String:
	return ctx.theme.localized(d)


func _line_text() -> String:
	return " ".join(_it.line.map(_L))


func _present_trial(_lv: int, p: Dictionary, i: int) -> void:
	if _items.is_empty() or i == 0:
		_items = ctx.shuffled(ctx.theme.get_value("items", []).filter(func(x): return x.kind == str(p.kind)))
	_it = _items[i % _items.size()]
	_chosen = {}
	_ask = false
	_show_exchange()
	_area.add_child(Ui.label(_L(_it.q), Ui.SIZE_M, Ui.INK, true))
	var opts := ctx.shuffled(range(_it.options.size()))
	var multi: bool = _it.kind == "multiple"
	var target: Button = null
	var btns := {}
	for k in opts:
		var o: Dictionary = _it.options[k]
		var b := Ui.button(_L(o.text), "soft", Ui.SIZE_M, 96)
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		if multi:
			b.toggle_mode = true
			b.toggled.connect(func(on): _chosen[k] = on; _mark(b, on))
		else:
			b.pressed.connect(_answer_single.bind(int(k)))
		_area.add_child(b)
		btns[k] = b
		if target == null and bool(o.ok):
			target = b
	if multi:
		var ask := Ui.button(ctx.t("would_ask"), "ghost", Ui.SIZE_S, 84, "bulb")
		ask.toggle_mode = true
		ask.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		ask.toggled.connect(func(on): _ask = on; _mark(ask, on))
		_area.add_child(ask)
		var done := Ui.button(I18n.t("common.done"), "primary", Ui.SIZE_M, 96, "check")
		done.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		done.pressed.connect(_answer_multi)
		_area.add_child(done)
		if demo:
			var d := 1.4
			for k in btns:
				if bool(_it.options[k].ok):
					after(d, func(): demo_tap(btns[k], 0.0))
					d += 1.0
			after(d, func(): demo_tap(done, 0.0))
	mark_onset()
	if not multi:
		demo_tap(target, 2.0)


func _mark(b: Button, on: bool) -> void:
	for st in ["normal", "hover", "pressed", "hover_pressed"]:
		b.add_theme_stylebox_override(st, Ui.box(Color(Ui.TEAL, 0.18) if on else Ui.TEAL_SOFT, 22, Ui.TEAL if on else Color.TRANSPARENT, 4 if on else 0, 10))


func _show_exchange() -> void:
	for c in _area.get_children():
		c.queue_free()
	_title.text = ctx.t("title")
	var card := Ui.card(Ui.NIGHT, 16, 18, Color.TRANSPARENT)
	card.add_child(Ui.label(_L(_it.ctx), Ui.SIZE_M, Color.WHITE, true))
	_area.add_child(card)
	_area.add_child(Ui.label(ctx.t("says", {"who": _L(_it.who)}), Ui.SIZE_XS, Ui.MUTED, true))
	var bubble := Ui.label("“%s”" % _line_text(), Ui.SIZE_L, Ui.INK, true)
	bubble.add_theme_stylebox_override("normal", Ui.box(Ui.PAPER, 18, Ui.LINE, 2, 14))
	_area.add_child(bubble)
	if not demo and Voice.available() and not ctx.captions:
		Voice.call_out(_line_text(), 0.9)


func _answer_single(k: int) -> void:
	if _busy:
		return
	_rt = rt_ms()
	_first_ok = bool(_it.options[k].ok)
	_chosen = {k: true}
	_cue_step()


func _answer_multi() -> void:
	if _busy:
		return
	_rt = rt_ms()
	var picked := []
	for k in _chosen:
		if _chosen[k]:
			picked.append(int(k))
	_first_ok = multi_correct(_it.options, picked)
	_cue_step()


## Second step: tap the words that tell you.
func _cue_step() -> void:
	_show_exchange()
	_area.add_child(Ui.label(ctx.t("which_words"), Ui.SIZE_M, Ui.INK, true))
	var flow := HFlowContainer.new()
	flow.add_theme_constant_override("h_separation", Ui.s(10))
	flow.add_theme_constant_override("v_separation", Ui.s(10))
	_area.add_child(flow)
	var picked := {}
	var chunk_btns := []
	for j in _it.line.size():
		var b := Ui.button(_L(_it.line[j]), "soft", Ui.SIZE_M, 88)
		b.autowrap_mode = TextServer.AUTOWRAP_OFF
		b.toggle_mode = true
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		b.toggled.connect(func(on): picked[j] = on; _mark(b, on))
		flow.add_child(b)
		chunk_btns.append(b)
	var done := Ui.button(I18n.t("common.done"), "primary", Ui.SIZE_M, 96, "check")
	done.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	done.pressed.connect(func(): _finish_item(picked))
	_area.add_child(done)
	if demo:
		var d := 0.9
		for c in _it.cue:
			after(d, func(): demo_tap(chunk_btns[int(c)], 0.0))
			d += 0.9
		after(d, func(): demo_tap(done, 0.0))


func _finish_item(picked: Dictionary) -> void:
	if _busy:
		return
	var sel := []
	for j in picked:
		if picked[j]:
			sel.append(int(j))
	var cue_ok := cue_correct(_it.cue, sel)
	_st.n += 1
	_st.cue_n += 1
	if _first_ok:
		_st.ok += 1
	if cue_ok:
		_st.cue_hits += 1
	if _it.kind == "multiple":
		_st.multi_n += 1
		if _ask:
			_st.asked += 1
	var supported: Array = []
	for o in _it.options:
		if bool(o.ok):
			supported.append(_L(o.text))
	var cue_words: Array = _it.cue.map(func(c): return "“%s”" % _L(_it.line[int(c)]))
	var msg := (ctx.t("fb_ok") if _first_ok else ctx.t("fb_meaning", {"x": " / ".join(supported)})) + " " + ctx.t("fb_cue", {"x": ", ".join(cue_words)})
	complete_trial({"correct": _first_ok, "kind": "correct" if _first_ok else "wrong", "rt_ms": _rt,
		"stimulus": {"item": _it.id, "kind": _it.kind},
		"response": {"options": _chosen.keys().filter(func(k): return _chosen[k]), "cue_chunks": sel, "cue_ok": cue_ok, "would_ask": _ask},
		"msg": msg, "wait": 3.4})


func _measures() -> Dictionary:
	return {"interpretation_accuracy": snappedf(float(_st.ok) / _st.n, 0.01) if _st.n > 0 else 0.0,
		"cue_identification": snappedf(float(_st.cue_hits) / _st.cue_n, 0.01) if _st.cue_n > 0 else 0.0,
		"recognised_ambiguity_would_ask": _st.asked, "ambiguous_items": _st.multi_n}


# ------------------------------------------------------------------ pure logic (unit-tested)
## Several-meanings items: every supported meaning chosen and no unsupported one.
static func multi_correct(options: Array, picked: Array) -> bool:
	for k in options.size():
		if bool(options[k].ok) != (k in picked):
			return false
	return true


## Cue step: at least one cue chunk chosen and no chunk that is not a cue.
static func cue_correct(cue: Array, picked: Array) -> bool:
	var hits := picked.filter(func(j): return j in cue).size()
	return hits > 0 and hits == picked.size()
