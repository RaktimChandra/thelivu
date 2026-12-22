## Readiness check (client C8, C9): vision, hearing, touch and motor speed,
## reading and scenario familiarity. About two minutes, first run and on request.
## Results adapt text size, captions, reading support and time limits, and are
## shown to the clinician, so a sensory or motor difficulty is not mistaken for
## a cognitive one.
extends Screen

const DOTS := 12

var _step := 0
var _r := {}
var _rts: Array = []
var _offsets: Array = []
var _misses := 0
var _dot: Button
var _dot_area: Control
var _dot_n := 0
var _dot_shown_us := 0


func build() -> void:
	_show_step()


## Opened again from Settings it can be left at any step (Back on the first step
## returns to Settings); the first-time check cannot be skipped.
func on_back() -> void:
	if _step > 0:
		_step -= 1
		_show_step()
	elif _optional():
		App.go("settings")


func _optional() -> bool:
	return str(params.get("from", "")) == "settings"


func _clear() -> void:
	for c in get_children():
		c.queue_free()


func _frame(title_key: String) -> VBoxContainer:
	_clear()
	var b := page(I18n.t("readiness.title"), (_step > 0 or _optional()) and _step <= 5)   # back goes one step back
	var bar := ProgressBar.new()
	bar.show_percentage = false
	bar.max_value = 6
	bar.value = _step
	bar.custom_minimum_size.y = Ui.s(10)
	b.add_child(bar)
	b.add_child(Ui.title(I18n.t(title_key), Ui.SIZE_L))
	return b


func _show_step() -> void:
	match _step:
		0: _intro()
		1: _vision()
		2: _hearing()
		3: _touch()
		4: _reading()
		5: _familiarity()
		_: _done()


func _next_step() -> void:
	Sfx.tick()
	_step += 1
	_show_step()


func _intro() -> void:
	var b := _frame("readiness.intro_title")
	b.add_child(Ui.label(I18n.t("readiness.intro"), Ui.SIZE_M, Ui.INK))
	var go := Ui.button(I18n.t("readiness.start"), "primary", Ui.SIZE_L, 120)
	go.pressed.connect(_next_step)
	b.add_child(go)
	Ui.focus(go)


func _vision() -> void:
	var b := _frame("readiness.vision_title")
	b.add_child(Ui.label(I18n.t("readiness.vision"), Ui.SIZE_S, Ui.MUTED))
	for opt in [[1.0, Ui.SIZE_M], [1.15, Ui.SIZE_L], [1.3, Ui.SIZE_XL]]:
		var scale_v: float = opt[0]
		# The button and its sample text are stacked in one container, which grows with
		# the text: the largest size wraps to two lines in Tamil, and inside a plain
		# button the second line spilled out of the box.
		var stack := MarginContainer.new()
		var btn := Button.new()
		btn.custom_minimum_size.y = Ui.s(140)
		btn.add_theme_stylebox_override("normal", Ui.box(Ui.PAPER, 20, Ui.LINE, 2))
		btn.add_theme_stylebox_override("hover", Ui.box(Ui.TEAL_SOFT, 20, Ui.TEAL, 3))
		btn.add_theme_stylebox_override("pressed", Ui.box(Ui.TEAL_SOFT, 20, Ui.TEAL, 4))
		btn.add_theme_stylebox_override("focus", Ui.box(Color.TRANSPARENT, 20, Ui.TURMERIC, 4))
		if "accessibility_name" in btn:   # what TalkBack reads: the sample sentence
			btn.accessibility_name = I18n.t("readiness.sample")
		stack.add_child(btn)
		var pad := MarginContainer.new()
		pad.mouse_filter = MOUSE_FILTER_IGNORE
		for side in ["left", "right", "top", "bottom"]:
			pad.add_theme_constant_override("margin_" + side, Ui.s(18))
		var l := Ui.label(I18n.t("readiness.sample"), int(opt[1]), Ui.INK, false, HORIZONTAL_ALIGNMENT_CENTER)
		l.mouse_filter = MOUSE_FILTER_IGNORE
		l.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		l.size_flags_vertical = SIZE_EXPAND_FILL
		pad.add_child(l)
		stack.add_child(pad)
		btn.pressed.connect(func():
			_r["text_scale"] = scale_v
			_next_step())
		b.add_child(stack)


func _hearing() -> void:
	var b := _frame("readiness.hearing_title")
	b.add_child(Ui.label(I18n.t("readiness.hearing"), Ui.SIZE_M, Ui.INK))
	var play := Ui.button(I18n.t("readiness.play"), "soft", Ui.SIZE_L, 120, "speaker")
	play.pressed.connect(func():
		Sfx.good()
		Voice.speak(PackedStringArray([I18n.t("readiness.voice_word")]), "", ""))
	b.add_child(play)
	b.add_child(Ui.label(I18n.t("readiness.heard_q"), Ui.SIZE_M, Ui.INK, true))
	var row := Ui.hbox(12)
	b.add_child(row)
	for a in [["yes", true], ["no", false]]:
		var heard: bool = a[1]
		# Both answers look the same: a check must not suggest which answer is wanted.
		var btn := Ui.button(I18n.t("common." + str(a[0])), "ghost", Ui.SIZE_M, 104)
		btn.size_flags_horizontal = SIZE_EXPAND_FILL
		btn.pressed.connect(func():
			_r["heard_voice"] = heard
			_r["tts_available"] = Voice.available()
			_next_step())
		row.add_child(btn)
	b.add_child(Ui.label(I18n.t("readiness.hearing_note"), Ui.SIZE_XS, Ui.MUTED))
	if not Voice.available():
		var warn := Ui.card(Ui.TURMERIC_SOFT, 20, 16, Color.TRANSPARENT)
		warn.add_child(Ui.label(I18n.t("readiness.no_voice", {"lang": I18n.NATIVE_NAMES[I18n.lang]}), Ui.SIZE_S, Color("6a4a0e")))
		b.add_child(warn)


func _touch() -> void:
	var b := _frame("readiness.touch_title")
	b.add_child(Ui.label(I18n.t("readiness.touch"), Ui.SIZE_M, Ui.INK))
	_rts.clear()
	_offsets.clear()
	_misses = 0
	_dot_n = 0
	_dot_area = Control.new()
	_dot_area.custom_minimum_size.y = Ui.s(720)
	_dot_area.mouse_filter = MOUSE_FILTER_STOP
	_dot_area.gui_input.connect(func(ev):
		if ev is InputEventMouseButton and ev.pressed:
			_misses += 1)
	var bg := Panel.new()
	bg.add_theme_stylebox_override("panel", Ui.box(Ui.PAPER, 24, Ui.LINE, 2))
	bg.mouse_filter = MOUSE_FILTER_IGNORE
	Ui.fill(bg)
	_dot_area.add_child(bg)
	b.add_child(_dot_area)
	_dot = Button.new()
	_dot.custom_minimum_size = Vector2(Ui.s(110), Ui.s(110))
	_dot.size = _dot.custom_minimum_size
	for st in ["normal", "hover", "pressed", "focus"]:
		_dot.add_theme_stylebox_override(st, Ui.box(Ui.TURMERIC, 999))
	_dot.visible = false
	_dot.gui_input.connect(_on_dot_input)
	_dot_area.add_child(_dot)
	get_tree().create_timer(0.8).timeout.connect(_place_dot)


func _place_dot() -> void:
	if not is_instance_valid(_dot_area) or _dot_area.size.x <= 0:
		return
	var s := _dot.size
	_dot.position = Vector2(randf_range(Ui.s(10), _dot_area.size.x - s.x - Ui.s(10)), randf_range(Ui.s(10), _dot_area.size.y - s.y - Ui.s(10)))
	_dot.visible = true
	_dot_shown_us = Time.get_ticks_usec()


func _on_dot_input(ev: InputEvent) -> void:
	if not (ev is InputEventMouseButton and ev.pressed) or not _dot.visible:
		return
	_rts.append(int((Time.get_ticks_usec() - _dot_shown_us) / 1000))
	_offsets.append((ev.position - _dot.size / 2.0).length() / (_dot.size.x / 2.0))
	_dot.visible = false
	_dot_n += 1
	Sfx.tick()
	if _dot_n >= DOTS:
		var rs := _rts.duplicate()
		rs.sort()
		_r["motor_median_ms"] = rs[rs.size() / 2]
		var off := 0.0
		for o in _offsets:
			off += o
		_r["touch_offset"] = snappedf(off / _offsets.size(), 0.01)
		_r["touch_misses"] = _misses
		_next_step()
	else:
		get_tree().create_timer(randf_range(0.35, 0.8)).timeout.connect(_place_dot)


func _reading() -> void:
	var b := _frame("readiness.reading_title")
	var card := Ui.card(Ui.PAPER, 22, 24)
	card.add_child(Ui.label(I18n.t("readiness.reading_sample"), Ui.SIZE_L, Ui.INK, false, HORIZONTAL_ALIGNMENT_CENTER))
	b.add_child(card)
	b.add_child(Ui.label(I18n.t("readiness.reading_q"), Ui.SIZE_M, Ui.INK, true))
	for a in [["easy", true], ["some", true], ["hard", false]]:
		var ok: bool = a[1]
		var key: String = a[0]
		var btn := Ui.button(I18n.t("readiness.reading_" + key), "ghost", Ui.SIZE_M, 96)
		btn.pressed.connect(func():
			_r["reads_comfortably"] = ok
			_r["reading"] = key
			_next_step())
		b.add_child(btn)


func _familiarity() -> void:
	var b := _frame("readiness.familiar_title")
	b.add_child(Ui.label(I18n.t("readiness.familiar"), Ui.SIZE_S, Ui.MUTED))
	var answers := {}
	_r["familiarity"] = answers
	var done := Ui.button(I18n.t("readiness.finish"), "primary", Ui.SIZE_L, 120)
	done.disabled = true
	for topic in ["bus", "shop", "clinic"]:
		var key: String = topic
		b.add_child(Ui.label(I18n.t("readiness.familiar_" + key), Ui.SIZE_M, Ui.INK, true))
		var row := Ui.hbox(10)
		b.add_child(row)
		var buttons: Array[Button] = []
		for f in ["often", "sometimes", "rarely"]:
			var val: String = f
			var btn := Ui.button(I18n.t("readiness." + val), "ghost", Ui.SIZE_S, 84)
			btn.size_flags_horizontal = SIZE_EXPAND_FILL
			buttons.append(btn)
			btn.pressed.connect(func():
				answers[key] = val
				for o in buttons:
					o.add_theme_stylebox_override("normal", Ui.box(Ui.TEAL if o == btn else Ui.PAPER, Ui.RADIUS, Ui.LINE, 2))
					o.add_theme_color_override("font_color", Color.WHITE if o == btn else Ui.INK)
				done.disabled = answers.size() < 3)
			row.add_child(btn)
	done.pressed.connect(_next_step)
	b.add_child(done)


func _done() -> void:
	App.save_readiness(_r)
	var b := _frame("readiness.done_title")
	b.add_child(Ui.label(I18n.t("readiness.done"), Ui.SIZE_M, Ui.INK))
	var go := Ui.button(I18n.t("done.home"), "primary", Ui.SIZE_L, 120)
	go.pressed.connect(func(): App.go("home"))
	b.add_child(go)
	Ui.focus(go)
