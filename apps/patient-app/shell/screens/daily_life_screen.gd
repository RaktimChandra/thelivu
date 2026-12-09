## "Practise in daily life" (client C4, C10, C12; ADR-0009).
## One card per task the patient has played: a low-risk everyday activity using
## the same skill, a few plain steps, and "I did it" with an easy / OK / hard
## rating. Logged separately from game scores. Optional, never required.
extends Screen


func build() -> void:
	var b := page(I18n.t("daily.title"), true)
	b.add_child(Ui.label(I18n.t("daily.intro"), Ui.SIZE_M, Ui.INK))
	var safe := Ui.card(Ui.SLATE_SOFT, 20, 18, Color.TRANSPARENT)
	safe.add_child(Ui.label(I18n.t("daily.safety"), Ui.SIZE_S, Ui.SLATE))
	b.add_child(safe)
	var mods := App.transfer_candidates()
	var focus: String = params.get("focus", "")
	mods.sort_custom(func(a, c): return a.id == focus and c.id != focus)
	if mods.is_empty():
		b.add_child(Ui.label(I18n.t("daily.empty"), Ui.SIZE_M, Ui.MUTED))
		return
	for m in mods:
		b.add_child(_card(m))


func _card(m: Dictionary) -> Control:
	var id: String = m.id
	var c := Ui.card(Ui.PAPER, Ui.RADIUS, Ui.PAD, Ui.TEAL if id == params.get("focus", "") else Ui.LINE)
	var v := Ui.vbox(10)
	c.add_child(v)
	v.add_child(Ui.label(I18n.t("%s.name" % id) + " · " + I18n.t("domain.%s.short" % m.domain), Ui.SIZE_XS, Ui.MUTED, true))
	v.add_child(Ui.label(I18n.t("%s.transfer_title" % id), Ui.SIZE_M, Ui.INK, true))
	var steps := I18n.list("%s.transfer_steps" % id)
	for i in steps.size():
		v.add_child(Ui.label("%d.  %s" % [i + 1, steps[i]], Ui.SIZE_S, Ui.INK))
	var n := App.transfer_count(id)
	var status := Ui.label(I18n.t("daily.done_count", {"n": n}) if n > 0 else "", Ui.SIZE_XS, Ui.TEAL_DARK, true)
	v.add_child(status)
	var did := Ui.button(I18n.t("daily.did_it"), "soft", Ui.SIZE_M, 92, "check")
	v.add_child(did)
	var rate := Ui.hbox(10)
	rate.visible = false
	v.add_child(rate)
	did.pressed.connect(func():
		did.visible = false
		rate.visible = true)
	for r in ["easy", "ok", "hard"]:
		var val: String = r
		var btn := Ui.button(I18n.t("daily.rate_" + val), "ghost", Ui.SIZE_S, 84)
		btn.size_flags_horizontal = SIZE_EXPAND_FILL
		btn.pressed.connect(func():
			App.record_transfer(id, val)
			Sfx.good()
			rate.visible = false
			did.visible = true
			status.text = I18n.t("daily.done_count", {"n": App.transfer_count(id)}))
		rate.add_child(btn)
	return c
