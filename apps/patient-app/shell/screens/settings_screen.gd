## Settings: language, text size, sound, voice, sign out, about.
extends Screen


func build() -> void:
	var b := page(I18n.t("nav.settings"), false, true)
	var s := Store.settings()

	# Language and text ---------------------------------------------------------
	var look := _section(b, "settings.section_look")
	look.add_child(Ui.label(I18n.t("settings.language"), Ui.SIZE_S, Ui.MUTED, true))
	var lrow := Ui.hbox(12)
	look.add_child(lrow)
	for code in I18n.SUPPORTED:
		var lb := Ui.button(I18n.NATIVE_NAMES[code], "primary" if code == I18n.lang else "ghost", Ui.SIZE_S, 84)
		lb.size_flags_horizontal = SIZE_EXPAND_FILL
		lb.pressed.connect(func():
			I18n.set_language(code)
			Store.set_value("profile.language", code)
			App.go("settings"))
		lrow.add_child(lb)
	look.add_child(Ui.label(I18n.t("settings.text_size"), Ui.SIZE_S, Ui.MUTED, true))
	var trow := Ui.hbox(12)
	look.add_child(trow)
	for opt in [[1.0, "A"], [1.15, "A+"], [1.3, "A++"]]:
		var tb := Ui.button(opt[1], "primary" if is_equal_approx(float(s.text_scale), opt[0]) else "ghost", Ui.SIZE_M, 84)
		tb.size_flags_horizontal = SIZE_EXPAND_FILL
		var val: float = opt[0]
		tb.pressed.connect(func():
			s["text_scale"] = val
			Store.save()
			Bus.settings_changed.emit()
			App.go("settings"))
		trow.add_child(tb)

	# Sound and reminder ---------------------------------------------------------
	var sound := _section(b, "settings.section_sound")
	sound.add_child(_toggle("settings.sound", "sound"))
	sound.add_child(_toggle("settings.voice", "voice"))
	sound.add_child(_toggle("settings.read_aloud", "read_aloud", false))
	sound.add_child(_reminder())

	# More -------------------------------------------------------------------------
	var more := _section(b, "settings.section_more")
	var data := Ui.button(I18n.t("settings.your_data"), "ghost", Ui.SIZE_M)
	data.pressed.connect(func(): App.go("privacy", {"review": true}))
	more.add_child(data)
	var ready := Ui.button(I18n.t("settings.readiness"), "ghost", Ui.SIZE_M)
	ready.pressed.connect(func(): App.go("readiness", {"from": "settings"}))
	more.add_child(ready)
	var credits := Ui.button(I18n.t("settings.credits"), "ghost", Ui.SIZE_M)
	credits.pressed.connect(func(): App.go("credits"))
	more.add_child(credits)

	# Signing out stands apart, so it is never pressed by mistake for "Your data".
	var out := Ui.button(I18n.t("settings.sign_out"), "ghost", Ui.SIZE_M, 96, "back")
	out.add_theme_stylebox_override("normal", Ui.box(Ui.PAPER, Ui.RADIUS, Color("e0b8ae"), 3, 18))
	for st in ["font_color", "font_hover_color", "font_pressed_color", "font_focus_color", "icon_normal_color", "icon_hover_color", "icon_pressed_color"]:
		out.add_theme_color_override(st, Color("8a3b2b"))
	# Asked first: signing back in needs the ID and PIN card, which may be at home.
	var confirm := Ui.card(Color("fbf1ee"), 22, 18, Color("e0b8ae"))
	var cv := Ui.vbox(14)
	confirm.add_child(cv)
	cv.add_child(Ui.label(I18n.t("settings.sign_out_confirm"), Ui.SIZE_M, Ui.INK))
	var yes := Ui.button(I18n.t("settings.sign_out_yes"), "ghost", Ui.SIZE_M, 96)
	yes.add_theme_stylebox_override("normal", Ui.box(Ui.PAPER, Ui.RADIUS, Color("e0b8ae"), 3, 18))
	for st in ["font_color", "font_hover_color", "font_pressed_color", "font_focus_color"]:
		yes.add_theme_color_override(st, Color("8a3b2b"))
	yes.pressed.connect(func():
		App.sign_out()
		App.go("signin"))
	var stay := Ui.button(I18n.t("settings.stay_signed_in"), "primary", Ui.SIZE_M, 96)
	cv.add_child(stay)
	cv.add_child(yes)
	confirm.visible = false
	out.pressed.connect(func():
		out.visible = false
		confirm.visible = true
		Ui.focus(stay))
	stay.pressed.connect(func():
		confirm.visible = false
		out.visible = true
		Ui.focus(out))
	b.add_child(out)
	b.add_child(confirm)

	b.add_child(_clinic_connection())
	var about := Ui.label(I18n.t("settings.about", {"v": AppConfig.APP_VERSION, "sdk": AppConfig.SDK_VERSION}), Ui.SIZE_XS, Ui.MUTED, false, HORIZONTAL_ALIGNMENT_CENTER)
	b.add_child(about)
	if OS.is_debug_build():
		var reset := Ui.button(I18n.t("settings.reset_demo"), "ghost", Ui.SIZE_S, 76)
		reset.pressed.connect(func():
			Store.reset()
			App.go(App.first_screen()))
		b.add_child(reset)


## A titled white card holding one group of settings; returns its content box.
func _section(parent: Control, title_key: String) -> VBoxContainer:
	var card := Ui.card()
	var v := Ui.vbox(16)
	card.add_child(v)
	v.add_child(Ui.label(I18n.t(title_key), Ui.SIZE_M, Ui.INK, true))
	parent.add_child(card)
	return v


func _after_sync(refresh: Callable) -> void:
	refresh.call()


## Daily reminder: on/off and the time, in 15-minute steps (GAP G-007).
func _reminder() -> Control:
	var box := Ui.vbox(10)
	var row := Ui.hbox(12)
	box.add_child(row)
	var l := Ui.label(I18n.t("settings.reminder"), Ui.SIZE_M, Ui.INK)
	l.size_flags_horizontal = SIZE_EXPAND_FILL
	l.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	row.add_child(l)
	var on := Reminders.is_on()
	var t := Ui.button(I18n.t("common.on") if on else I18n.t("common.off"), "primary" if on else "ghost", Ui.SIZE_S, 80)
	t.custom_minimum_size.x = Ui.s(150)
	t.pressed.connect(func():
		Reminders.set_reminder(not on)
		App.go("settings"))
	row.add_child(t)
	if not on:
		return box
	var time_row := Ui.hbox(12)
	box.add_child(time_row)
	for step in [[-15, "settings.reminder_earlier"], [15, "settings.reminder_later"]]:
		var bt := Ui.button(I18n.t(step[1]), "ghost", Ui.SIZE_S, 76)
		var delta: int = step[0]
		bt.pressed.connect(func():
			Reminders.set_reminder(true, Reminders.shifted(Reminders.time_text(), delta))
			App.go("settings"))
		time_row.add_child(bt)
		if delta < 0:
			var at := Ui.label(I18n.t("settings.reminder_time", {"time": Reminders.time_text()}), Ui.SIZE_M, Ui.INK, true, HORIZONTAL_ALIGNMENT_CENTER)
			at.size_flags_horizontal = SIZE_EXPAND_FILL
			at.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
			time_row.add_child(at)
	if not Reminders.available():
		box.add_child(Ui.label(I18n.t("settings.reminder_unavailable"), Ui.SIZE_XS, Ui.MUTED))
	elif not Reminders.allowed():
		box.add_child(Ui.label(I18n.t("settings.reminder_blocked"), Ui.SIZE_XS, Ui.MUTED))
	elif not Reminders.battery_ok():
		# GAP G-008: the phone's battery saver may stop the reminder.
		box.add_child(Ui.label(I18n.t("battery.note") + " " + I18n.t(Reminders.maker_hint_key()), Ui.SIZE_XS, Ui.MUTED))
		var fix := Ui.button(I18n.t("battery.open"), "ghost", Ui.SIZE_S, 76)
		fix.pressed.connect(func(): Reminders.open_battery_settings())
		box.add_child(fix)
	return box


func _toggle(label_key: String, setting: String, default := true) -> Control:
	var s := Store.settings()
	var row := Ui.hbox(12)
	var l := Ui.label(I18n.t(label_key), Ui.SIZE_M, Ui.INK)
	l.size_flags_horizontal = SIZE_EXPAND_FILL
	l.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	row.add_child(l)
	var on: bool = s.get(setting, default)
	var t := Ui.button(I18n.t("common.on") if on else I18n.t("common.off"), "primary" if on else "ghost", Ui.SIZE_S, 80)
	t.custom_minimum_size.x = Ui.s(150)
	t.pressed.connect(func():
		s[setting] = not on
		Store.save()
		App.go("settings"))
	row.add_child(t)
	return row


## For clinic staff at enrolment: the clinic server address (HTTPS) and a sync status line.
## Empty address = offline demo build; everything still works and stays on the phone.
func _clinic_connection() -> Control:
	var c := Ui.card(Ui.MIST, 22, 18, Ui.LINE)
	var v := Ui.vbox(10)
	c.add_child(v)
	v.add_child(Ui.label(I18n.t("settings.clinic"), Ui.SIZE_S, Ui.MUTED, true))
	var status := Ui.label("", Ui.SIZE_XS, Ui.MUTED)
	var refresh := func():
		if not Api.online_enabled():
			status.text = I18n.t("settings.clinic_off")
		else:
			var waiting: int = Telemetry.pending_count() + Telemetry.pending_events() + Telemetry.archived_count()
			status.text = I18n.t("settings.clinic_on" if Api.token() != "" else "settings.clinic_signin", {"host": Api.base_url().replace("https://", ""), "n": waiting})
			if Api.update_required() != "":
				status.text += "\n" + I18n.t("settings.update", {"min": Api.update_required()})
			elif Telemetry.backlog_large():
				status.text += "\n" + I18n.t("settings.queue_full")
	refresh.call()
	v.add_child(status)
	var field := LineEdit.new()
	field.placeholder_text = "https://api.clinic.example"
	field.text = str(Store.get_value("settings.api_base", ""))
	field.custom_minimum_size.y = Ui.s(72)
	field.add_theme_font_size_override("font_size", Ui.s(Ui.SIZE_XS))
	field.text_submitted.connect(func(t: String):
		t = t.strip_edges()
		if t != "" and not t.begins_with("https://") and not OS.is_debug_build():
			status.text = I18n.t("settings.clinic_https")
			return
		Api.set_typed_base(t)
		refresh.call())
	# Only a build without a built-in server, and only before anyone signs in to one.
	field.visible = Api.address_editable()
	v.add_child(field)
	var sync := Ui.button(I18n.t("settings.sync_now"), "ghost", Ui.SIZE_S, 72)
	sync.pressed.connect(func():
		Api.sync_now()
		# Bound to this screen: if it is closed within 3 s the connection goes with it.
		get_tree().create_timer(3.0).timeout.connect(_after_sync.bind(refresh)))
	v.add_child(sync)
	return c
