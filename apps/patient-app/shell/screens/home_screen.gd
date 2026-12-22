## Home: today's session at a glance (R2, R3, R13), one big start button,
## the week's sign-in streak and the "not feeling well" button.
extends Screen


func build() -> void:
	if Privacy.needed() and not (Store.get_value("privacy.notice", {}) as Dictionary).is_empty():
		# A new notice arrived at the last sync: show it before anything else.
		App.go.call_deferred("privacy")
	var b := page("", false, true)
	var d := Store.day()
	var s := Store.settings()
	if Api.update_required() != "" or Telemetry.backlog_large():
		var note := Ui.card(Color("fbe9c8"), 22, 18, Color("e2b35c"))
		note.add_child(Ui.label(I18n.t("home.update" if Api.update_required() != "" else "settings.queue_full"), Ui.SIZE_S, Color("6a4a0e")))
		b.add_child(note)
	b.add_child(Ui.label(I18n.t("home.hello", {"name": App.display_name()}), Ui.SIZE_M, Ui.MUTED))
	b.add_child(Ui.title(I18n.t("home.done_today") if d.complete else I18n.t("home.ready"), Ui.SIZE_XL))

	# Today card -------------------------------------------------------------
	var card := Ui.card(Ui.NIGHT, 30, 28, Color.TRANSPARENT)
	var v := Ui.vbox(18)
	card.add_child(v)
	var row := Ui.hbox(24)
	v.add_child(row)
	var ring := RingProgress.new()
	ring.value = today_progress(d, s)
	ring.caption = "%d" % roundi(float(d.minutes))
	ring.sub = I18n.t("common.min")
	ring.custom_minimum_size = Vector2(Ui.s(190), Ui.s(190))
	row.add_child(ring)
	var info := Ui.vbox(8)
	info.size_flags_horizontal = SIZE_EXPAND_FILL
	info.alignment = BoxContainer.ALIGNMENT_CENTER
	row.add_child(info)
	info.add_child(Ui.label(I18n.t("home.today"), Ui.SIZE_S, Color("a9c6d8"), true))
	info.add_child(Ui.label(I18n.t("home.games_played", {"n": int(d.games)}), Ui.SIZE_M, Color.WHITE))
	var focus := _focus_domain()
	if focus != "":
		info.add_child(Ui.label(I18n.t("home.focus", {"domain": I18n.t("domain.%s.name" % focus)}), Ui.SIZE_S, Color("f6e7c8")))
	var start := Ui.button(I18n.t("home.continue") if int(d.games) > 0 else I18n.t("home.start"), "warm", Ui.SIZE_L, 120)
	start.pressed.connect(App.start_session)
	v.add_child(start)
	v.add_child(Ui.label(I18n.t("home.session_hint", {"min": int(s.session_budget_min)}), Ui.SIZE_XS, Color("a9c6d8"), false, HORIZONTAL_ALIGNMENT_CENTER))
	b.add_child(card)
	Ui.focus(start)

	# Week streak --------------------------------------------------------------
	var wk := Ui.card()
	var wv := Ui.vbox(14)
	wk.add_child(wv)
	wv.add_child(Ui.label(I18n.t("home.this_week"), Ui.SIZE_S, Ui.MUTED, true))
	# Seven days share the card's width: at the largest text size a fixed width per
	# day would be wider than a phone and push the whole screen sideways.
	var dots := Ui.hbox(6)
	dots.alignment = BoxContainer.ALIGNMENT_CENTER
	wv.add_child(dots)
	var days: Dictionary = Store.get_value("days", {})
	var weekdays := I18n.list("common.weekdays")
	for i in range(6, -1, -1):
		var key := Store.local_date(i)
		var info_d: Dictionary = days.get(key, {})
		var dot := DayDot.new()
		dot.state = "complete" if info_d.get("complete", false) else ("signed_in" if info_d.get("signed_in", false) else "none")
		dot.today = i == 0
		dot.letter = str(weekdays[Store.local_weekday(i)]) if weekdays.size() == 7 else ""
		dot.custom_minimum_size = Vector2(Ui.s(40), Ui.s(96))
		dot.size_flags_horizontal = SIZE_EXPAND_FILL
		dots.add_child(dot)
	# What the two kinds of day mean, so a ring is not read as a missed day.
	var key_row := HFlowContainer.new()   # wraps onto two lines when the words are long
	key_row.alignment = FlowContainer.ALIGNMENT_CENTER
	key_row.add_theme_constant_override("h_separation", Ui.s(18))
	key_row.add_theme_constant_override("v_separation", Ui.s(6))
	for k in [["complete", "home.legend_trained"], ["signed_in", "home.legend_opened"]]:
		var item := Ui.hbox(8)
		var kd := DayDot.new()
		kd.state = k[0]
		kd.custom_minimum_size = Vector2(Ui.s(30), Ui.s(26))
		item.add_child(kd)
		var kl := Ui.label(I18n.t(k[1]), Ui.SIZE_XS, Ui.MUTED, false, HORIZONTAL_ALIGNMENT_LEFT, false)
		kl.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		item.add_child(kl)
		key_row.add_child(item)
	wv.add_child(key_row)
	b.add_child(wk)

	if not App.transfer_candidates().is_empty():
		var dl := Ui.card(Ui.TEAL_SOFT, Ui.RADIUS, 22, Color.TRANSPARENT)
		var dv := Ui.vbox(10)
		dl.add_child(dv)
		dv.add_child(Ui.label(I18n.t("daily.home_title"), Ui.SIZE_M, Ui.TEAL_DARK, true))
		dv.add_child(Ui.label(I18n.t("daily.home_sub"), Ui.SIZE_S, Ui.INK))
		var open := Ui.button(I18n.t("daily.open"), "primary", Ui.SIZE_S, 84)
		open.pressed.connect(func(): App.go("daily_life"))
		dv.add_child(open)
		b.add_child(dl)
	b.add_child(not_well_button("home"))
	if OS.is_debug_build() and not Modules.errors().is_empty():
		b.add_child(Ui.label("Module errors: " + ", ".join(Modules.errors()), Ui.SIZE_XS, Ui.SLATE))


func _focus_domain() -> String:
	var e := App.build_engine()
	return e.weakest_domain()


var _back_at := -10000


## Android Back on the home screen: a second press within 2 s closes the app, so a
## stray press never ends training by surprise.
func on_back() -> void:
	var now := Time.get_ticks_msec()
	if now - _back_at < 2000:
		get_tree().quit()
		return
	_back_at = now
	var hint := Ui.card(Ui.NIGHT, 18, 14, Color.TRANSPARENT)
	hint.add_child(Ui.label(I18n.t("home.back_again"), Ui.SIZE_S, Color.WHITE, true))
	hint.set_anchors_preset(Control.PRESET_BOTTOM_WIDE)
	hint.offset_left = Ui.s(60)
	hint.offset_right = -Ui.s(60)
	hint.offset_top = -Ui.s(300)
	hint.offset_bottom = -Ui.s(210)
	add_child(hint)
	# Connected to the label itself: if the screen goes first, the connection goes with it.
	get_tree().create_timer(2.0).timeout.connect(hint.queue_free)


## How far today's practice is toward "done", which is either enough minutes or
## enough games, whichever comes first; so the ring is full whenever Home says done.
static func today_progress(d: Dictionary, s: Dictionary) -> float:
	var by_minutes := float(d.get("minutes", 0.0)) / maxf(1.0, float(s.get("complete_min_minutes", 45)))
	var by_games := float(d.get("games", 0)) / maxf(1.0, float(s.get("complete_min_games", 3)))
	return 1.0 if bool(d.get("complete", false)) else clampf(maxf(by_minutes, by_games), 0.0, 1.0)
