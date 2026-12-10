## Credits and licences (GAP G-025). The Twemoji pictures (CC-BY 4.0) need a
## visible credit; the fonts are under the SIL Open Font License; the Godot engine
## (MIT) asks for its notice. Each game's own credits come from its module.json.
extends Screen


func build() -> void:
	var b := page(I18n.t("credits.title"), true)
	b.add_child(Ui.label(I18n.t("credits.intro"), Ui.SIZE_S, Ui.INK))
	for k in ["credits.pictures", "credits.fonts", "credits.engine", "credits.content"]:
		var c := Ui.card(Ui.MIST, 22, 18, Ui.LINE)
		c.add_child(Ui.label(I18n.t(k), Ui.SIZE_XS, Ui.INK))
		b.add_child(c)
	var games := []
	for m in Modules.all():
		var cr := str(m.get("credits", "")).strip_edges()
		if cr != "":
			games.append("%s: %s" % [I18n.t("%s.name" % m.id), cr])
	if not games.is_empty():
		var g := Ui.card(Ui.MIST, 22, 18, Ui.LINE)
		var v := Ui.vbox(6)
		g.add_child(v)
		v.add_child(Ui.label(I18n.t("credits.games"), Ui.SIZE_XS, Ui.MUTED, true))
		v.add_child(Ui.label("\n".join(PackedStringArray(games)), Ui.SIZE_XS, Ui.INK))
		b.add_child(g)
	var lic := Ui.card(Ui.MIST, 22, 18, Ui.LINE)
	lic.add_child(Ui.label(Engine.get_license_text().strip_edges(), Ui.SIZE_XS, Ui.MUTED))
	b.add_child(lic)


func on_back() -> void:
	App.go("settings")
