## "How Thelivu uses your information": the privacy notice in the patient's language,
## and their optional choices. Shown after sign-in and whenever a new version is
## published; also opened from Settings → Your data to review or change choices.
## params.review = true when opened from Settings.
extends Screen

var _review := false
var _notice: Dictionary = {}
var _picked: Dictionary = {}
var _status: Label


func build() -> void:
	_review = bool(params.get("review", false))
	var b := page(I18n.t("privacy.title"), _review, false)
	_status = Ui.label("", Ui.SIZE_S, Ui.MUTED)
	if Privacy.local_only():
		_show(Privacy.demo_notice(I18n.lang))
		return
	var cached: Dictionary = Store.get_value("privacy.notice", {})
	if not cached.is_empty():
		_show(cached)
		return
	b.add_child(Ui.label(I18n.t("privacy.loading"), Ui.SIZE_M, Ui.MUTED))
	Api.fetch_legal(func(ok: bool, notice: Dictionary):
		if not is_inside_tree():
			return
		var current: Dictionary = Store.get_value("privacy.current", {})
		if not notice.is_empty():
			_show(notice)
		elif _review and not current.is_empty():
			_show(current)   # already acknowledged: show it again with the current choices
		elif _review:
			_show_choices_only(ok)
		else:
			# Already acknowledged, nothing published, or offline: carry on; the app asks
			# again at the next sync if a new notice needs reading.
			App.go(App.first_screen_after_privacy()))


func on_back() -> void:
	if _review:
		App.go("settings")
	# First-time notice: Back does nothing; the patient continues with the button.


func _clear() -> void:
	for c in body.get_children():
		c.queue_free()


func _show(notice: Dictionary) -> void:
	_clear()
	_notice = notice
	_picked = Privacy.choices()
	var md := str(notice.get("body", ""))
	# One heading: the notice's own title goes in the top bar, not twice on the page.
	if title_label:
		title_label.text = Privacy.title_of(md)
	else:
		body.add_child(Ui.title(Privacy.title_of(md), Ui.SIZE_L))
	if str(notice.get("id", "")) == "local-demo":
		body.add_child(Ui.label(I18n.t("privacy.demo"), Ui.SIZE_XS, Ui.MUTED))
	body.add_child(Ui.label(I18n.t("privacy.intro"), Ui.SIZE_S, Ui.MUTED))
	if Voice.available():
		var listen := Ui.button(I18n.t("privacy.listen"), "ghost", Ui.SIZE_S, 80, "speaker")
		listen.pressed.connect(func(): Voice.call_out(Privacy.plain(md), 0.9))
		body.add_child(listen)
	var card := Ui.card(Ui.PAPER, 26, 22, Ui.LINE)
	var text := RichTextLabel.new()
	text.bbcode_enabled = true
	text.fit_content = true
	text.scroll_active = false
	text.selection_enabled = false
	text.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	text.add_theme_font_size_override("normal_font_size", Ui.s(Ui.SIZE_S))
	text.add_theme_font_size_override("bold_font_size", Ui.s(Ui.SIZE_S))
	text.add_theme_color_override("default_color", Ui.INK)
	if Ui.body_bold:
		text.add_theme_font_override("bold_font", Ui.body_bold)
	text.add_theme_constant_override("line_separation", Ui.s(2))
	text.text = Privacy.to_bbcode(md)
	card.add_child(text)
	body.add_child(card)
	_add_choices()
	var go := Ui.button(I18n.t("privacy.save" if _review else "privacy.continue"), "primary", Ui.SIZE_M)
	go.pressed.connect(_accept)
	body.add_child(go)
	body.add_child(_status)


func _show_choices_only(reached: bool) -> void:
	_clear()
	body.add_child(Ui.label(I18n.t("privacy.none" if reached else "privacy.offline"), Ui.SIZE_M, Ui.MUTED))


func _add_choices() -> void:
	body.add_child(Ui.title(I18n.t("privacy.choices"), Ui.SIZE_M))
	var care := Ui.card(Ui.MIST, 22, 18, Ui.LINE)
	care.add_child(Ui.label(I18n.t("privacy.care"), Ui.SIZE_S, Ui.MUTED))
	body.add_child(care)
	for k in Privacy.CHOICES:
		body.add_child(_choice_row(k))


func _choice_row(key: String) -> Control:
	var c := Ui.card(Ui.PAPER, 22, 18, Ui.LINE)
	var row := Ui.hbox(14)
	c.add_child(row)
	var v := Ui.vbox(4)
	v.size_flags_horizontal = SIZE_EXPAND_FILL
	v.add_child(Ui.label(I18n.t("privacy.%s" % key), Ui.SIZE_M, Ui.INK, true))
	v.add_child(Ui.label(I18n.t("privacy.%s_what" % key), Ui.SIZE_XS, Ui.MUTED))
	row.add_child(v)
	var t := Ui.button("", "ghost", Ui.SIZE_S, 80)
	t.custom_minimum_size.x = Ui.s(150)
	t.size_flags_vertical = SIZE_SHRINK_CENTER
	t.toggle_mode = true
	var paint := func():
		var on: bool = _picked.get(key, false)
		t.text = I18n.t("privacy.yes") if on else I18n.t("privacy.no")
		t.set_pressed_no_signal(on)
		t.add_theme_stylebox_override("normal", Ui.box(Ui.TEAL if on else Ui.PAPER, Ui.RADIUS, Ui.TEAL if on else Ui.LINE, 2, 12))
		for st in ["font_color", "font_hover_color", "font_pressed_color", "font_focus_color"]:
			t.add_theme_color_override(st, Ui.PAPER if on else Ui.INK)
	t.toggled.connect(func(on: bool):
		_picked[key] = on
		paint.call())
	paint.call()
	row.add_child(t)
	return c


func _accept() -> void:
	Privacy.accept(_notice, _picked)
	Sfx.good()
	if _review:
		_status.text = I18n.t("privacy.saved")
		return
	App.go(App.first_screen_after_privacy())
