## Task 4.B · Pass On the Message (client spec 1 Dec 2026, Verbal learning).
## Primary target: memory for meaningful spoken information.
##
## A short, fictional, low-stakes voice message ("Your library book has arrived.
## Collect it on Friday. Come after 4 o'clock."). After a short unrelated activity,
## the patient reports its essential details, one question per detail.
## Messages are never about real medication or real appointments (client design boundary).
##
## Each question offers: the right detail, the detail from the similar message (a
## plausible lure at every level, and the interference intrusion at the top level),
## one more wrong detail, and "I don't remember" (counted as an omission, not an error
## the patient guessed into).
##
## Difficulty, one variable per step (order in module.json):
##   details       2 -> 3 -> 4                      ("two details" -> "more details")
##   delay_s       10 -> 40 -> 80 s of filler       ("longer delay")
##   interference  0 -> 1  a similar but different message for someone else is heard
##                         between learning and recall
## A block has two messages; one trial per detail question.
extends GameModule

const LINE_S := 2.8

var _msgs: Array = []
var _title: Label
var _area: VBoxContainer
var _msg: Dictionary = {}
var _k := 0
var _voice := false
var _show_text := false
var _st := {"units": 0, "omissions": 0, "intrusions": 0, "added": 0}


func _build() -> void:
	_msgs = ctx.shuffled(ctx.theme.get_value("messages", []))
	_voice = Voice.available() and not demo
	_show_text = ctx.captions or not _voice
	var p := ctx.params(level())
	if not demo:
		ctx.n_trials = (1 if ctx.practice else 2) * int(p.details)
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


func _L(d: Variant) -> String:
	return ctx.theme.localized(d)


func _present_trial(_lv: int, p: Dictionary, i: int) -> void:
	var n := int(p.details)
	_k = i % n
	if _k == 0:
		_msg = _msgs[(i / n) % _msgs.size()]
		_intro(p)
	else:
		_ask(p)


func _intro(p: Dictionary) -> void:
	_clear()
	_title.text = ctx.t("new_message")
	var card := Ui.card(Ui.NIGHT, 26, 24, Color.TRANSPARENT)
	var v := Ui.vbox(8)
	card.add_child(v)
	v.add_child(Ui.label(ctx.t("from"), Ui.SIZE_XS, Color("c9d6e3"), true))
	v.add_child(Ui.label(_L(_msg.who), Ui.SIZE_XL, Color.WHITE, true))
	_area.add_child(card)
	var play := Ui.button(ctx.t("play"), "primary", Ui.SIZE_L, 130, "play")
	play.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
	play.pressed.connect(func():
		play.queue_free()
		_play(message_lines(_msg, int(p.details), false).map(_L), func(): _after_message(p)))
	_area.add_child(play)
	demo_tap(play, 1.2)


func _after_message(p: Dictionary) -> void:
	if int(p.interference) == 1 and not ctx.practice:
		_clear()
		_title.text = ctx.t("other_message")
		after(1.6, func():
			_play(message_lines(_msg, int(p.details), true).map(_L), func(): _filler(p)))
	else:
		_filler(p)


func _filler(p: Dictionary) -> void:
	_clear()
	_title.text = ctx.t("break_first")
	var f := FillerTask.new()
	f.seconds = 4.0 if (ctx.practice or demo) else float(p.delay_s)
	f.demo = demo
	f.size_flags_vertical = SIZE_EXPAND_FILL
	f.finished.connect(func(_a, _b): _ask(p))
	_area.add_child(f)


## Speak the lines (phone voice), showing them as text when captions are needed.
func _play(lines: Array, done: Callable) -> void:
	_clear()
	_title.text = ctx.t("listening")
	var box := Ui.card(Ui.PAPER, 24, 24, Ui.LINE)
	var v := Ui.vbox(10)
	box.add_child(v)
	_area.add_child(box)
	var bars := _wave()
	v.add_child(bars)
	if _voice:
		Voice.call_out(" ".join(lines), 0.9)
	var per := LINE_S * ctx.goal_scale
	for j in lines.size():
		after(per * j, func():
			if _show_text:
				v.add_child(Ui.label(str(lines[j]), Ui.SIZE_M, Ui.INK, false)))
	var total := per * lines.size() + 0.8
	after(total, func(): _wait_voice(done, 0))


## Wait until the phone voice has finished (at most 12 s more), then continue.
func _wait_voice(done: Callable, tries: int) -> void:
	if _voice and DisplayServer.tts_is_speaking() and tries < 48:
		after(0.25, func(): _wait_voice(done, tries + 1))
		return
	done.call()


func _wave() -> Control:
	var c := Control.new()
	c.custom_minimum_size = Vector2(0, Ui.s(80))
	var t := [0.0]
	c.draw.connect(func():
		var n := 18
		var w := c.size.x / float(n)
		for i in n:
			var h := (0.3 + 0.7 * absf(sin(t[0] * 3.0 + i * 0.7))) * c.size.y * 0.8
			c.draw_style_box(Ui.box(Ui.TEAL, 6), Rect2(Vector2(i * w + w * 0.25, (c.size.y - h) / 2.0), Vector2(w * 0.5, h))))
	var tw := c.create_tween().set_loops()
	tw.tween_method(func(x): t[0] = x; c.queue_redraw(), 0.0, TAU, 2.4)
	return c


func _ask(p: Dictionary) -> void:
	_clear()
	var d: Dictionary = _msg.details[_k]
	_title.text = ctx.t("question_n", {"n": _k + 1, "total": int(p.details)})
	var card := Ui.card(Ui.NIGHT, 22, 24, Color.TRANSPARENT)
	card.add_child(Ui.label(_L(d.q), Ui.SIZE_XL, Color.WHITE, true, HORIZONTAL_ALIGNMENT_CENTER))
	_area.add_child(card)
	var opts := ctx.shuffled(["a", "b", "c"]) + ["none"]
	var btns := {}
	for o in opts:
		var txt := ctx.t("dont_remember") if o == "none" else _L(d[o])
		var b := Ui.button(txt, "ghost" if o == "none" else "soft", Ui.SIZE_M, 104)
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		b.pressed.connect(_on_answer.bind(o, btns))
		_area.add_child(b)
		btns[o] = b
	mark_onset()
	demo_tap(btns["a"], 1.5)


func _on_answer(o: String, btns: Dictionary) -> void:
	if _busy:
		return
	var rt := rt_ms()
	var d: Dictionary = _msg.details[_k]
	var kind := classify(o, int(ctx.params(level()).interference) == 1 and not ctx.practice)
	match kind:
		"correct":
			_st.units += 1
		"omission":
			_st.omissions += 1
		"intrusion":
			_st.intrusions += 1
		_:
			_st.added += 1
	for k in btns:
		btns[k].disabled = true
	btns["a"].add_theme_stylebox_override("disabled", Ui.box(Color(Ui.GOOD, 0.18), 22, Ui.GOOD, 4))
	if o != "a":
		btns[o].add_theme_stylebox_override("disabled", Ui.box(Ui.SLATE_SOFT, 22, Ui.SLATE, 3))
	var ok := kind == "correct"
	complete_trial({"correct": ok, "kind": "correct" if ok else ("omission" if kind == "omission" else "wrong"), "rt_ms": rt,
		"stimulus": {"message": _msg.id, "detail": _k, "answer": d.a.en},
		"response": {"choice": o, "type": kind},
		"msg": I18n.t("fb.correct") if ok else ctx.t("fb_was", {"x": _L(d.a)}), "wait": 1.0 if ok else 2.2})


func _measures() -> Dictionary:
	return {"information_units": _st.units, "omissions": _st.omissions,
		"intrusions_from_similar_message": _st.intrusions, "added_details": _st.added}


# ------------------------------------------------------------------ pure logic (unit-tested)
## The sentences of a message: the topic, then the first `details` clauses
## (the alternative clauses for the similar message).
static func message_lines(msg: Dictionary, details: int, alt: bool) -> Array:
	var out := [msg.topic]
	for j in mini(details, msg.details.size()):
		out.append(msg.details[j]["alt" if alt else "s"])
	return out


## a = right detail; b = the similar message's detail (an intrusion only when that
## message was actually heard); c = another wrong detail; none = "I don't remember".
static func classify(choice: String, heard_similar: bool) -> String:
	match choice:
		"a":
			return "correct"
		"b":
			return "intrusion" if heard_similar else "added"
		"none":
			return "omission"
	return "added"
