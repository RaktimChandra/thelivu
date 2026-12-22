## Things that must agree with each other on screen: counts read naturally, days are
## local days, "this week" means the same last 7 days everywhere, the demo history
## is coherent, and every game puts its heading in the same place.
extends Node

signal done
var _async := {"test_no_game_is_taller_than_a_short_phone": true, "test_plan_errands_fits_every_puzzle": true}


func is_async(name: String) -> bool:
	return _async.has(name)


func test_counts_choose_the_right_word(t) -> void:
	I18n.set_language("en")
	t.eq(I18n.t("home.games_played", {"n": 1}), "1 game played", "one game")
	t.eq(I18n.t("home.games_played", {"n": 2}), "2 games played", "two games")
	t.eq(I18n.t("home.games_played", {"n": 2.0}), "2 games played", "a whole float prints without .0")
	t.eq(I18n.t("done.summary", {"games": 1, "min": 12}), "1 game · 12 minutes", "two counts in one line")
	t.eq(I18n.t("daily.done_count", {"n": 1}), "Done 1 time", "one time")


func test_days_are_local_days(t) -> void:
	t.eq(Store.local_date(0), Store.today_key(), "today matches the key the day record uses")
	t.check(Store.local_date(1) < Store.local_date(0), "yesterday comes before today")
	t.eq(Store.local_weekday(7), Store.local_weekday(0), "same weekday a week ago")


func test_week_minutes_are_the_last_seven_days(t) -> void:
	Store.reset()
	Store.add_domain_minutes("speed", 10.0)
	Store.add_domain_minutes("speed", 5.0, Store.local_date(6))
	Store.add_domain_minutes("speed", 100.0, Store.local_date(7))   # eight days ago: not this week
	t.eq(float(Store.week_domain_minutes().get("speed", 0.0)), 15.0, "only the last 7 days count")
	Store.reset()


func test_balanced_columns(t) -> void:
	t.eq(Ui.balanced_columns(3, 3), 3, "three in a row")
	t.eq(Ui.balanced_columns(4, 3), 2, "four as 2 + 2")
	t.eq(Ui.balanced_columns(5, 3), 3, "five as 3 + 2")
	t.eq(Ui.balanced_columns(6, 3), 3, "six as 3 + 3")


func test_demo_history_agrees_with_itself(t) -> void:
	Store.reset()
	App.prepare_demo_profile("en")
	var played := Modules.all().filter(func(m): return int(Store.module_state(m.id).plays) > 0)
	t.check(played.size() >= 5, "several games have been played")
	for m in played:
		t.check(App.module_level(m.id) >= 2, "%s is past level 1" % m.id)
		t.check(Store.module_state(m.id).last_result.has("accuracy"), "%s has a last result" % m.id)
	var week := 0.0
	for i in 7:
		week += float((Store.get_value("days", {}) as Dictionary).get(Store.local_date(i), {}).get("minutes", 0.0))
	var by_area := 0.0
	for v in Store.week_domain_minutes().values():
		by_area += float(v)
	t.check(absf(week - by_area) < 0.5, "minutes by area (%.1f) add up to the week's minutes (%.1f)" % [by_area, week])
	t.check(not App.transfer_candidates().is_empty(), "everyday activities are unlocked")
	Store.reset()


func test_games_head_their_screen_in_one_place(t) -> void:
	for m in Modules.all():
		var g: GameModule = Modules.instantiate(m.id)
		g.setup(GameContext.create(m.id, true, App.module_theme(m.id)))
		add_child(g)
		g.size = Vector2(640, 1080)
		g.start()
		for lbl in g.stage.find_children("*", "Label", true, false):
			var l := lbl as Label
			var big := l.get_theme_font_size("font_size") >= Ui.s(Ui.SIZE_L)
			t.check(not (big and l.get_parent() == g.stage and l.horizontal_alignment == HORIZONTAL_ALIGNMENT_CENTER and l == g.stage.get_child(0)),
				"%s: heading is in the shared prompt row, not the stage" % m.id)
		g.queue_free()


## The answers under every strategy question are "Yes, it helped / A little / Not
## really / I did something else", so each question must be a yes-or-no "Did …?".
func test_strategy_questions_fit_their_answers(t) -> void:
	var was := I18n.lang
	I18n.set_language("en")
	for m in Modules.all():
		if m.get("status", "official") != "official":
			continue
		var q := I18n.t("%s.strategy" % m.id)
		t.check(q.begins_with("Did ") and q.ends_with("?"), "%s strategy is a Did …? question: %s" % [m.id, q])
	I18n.set_language(was)


## No screen is ever wider than the phone: at the largest text size, in every
## language, each screen fits 720 design pixels (a 360 dp phone) without sideways
## overflow. Long words must wrap or shrink, never push the page out.
func test_no_screen_is_wider_than_the_phone(t) -> void:
	var main_script: GDScript = load("res://shell/main.gd")
	var screens: Dictionary = main_script.SCREENS
	var was_lang := I18n.lang
	var was_scale: float = Store.settings().get("text_scale", 1.0)
	Store.reset()
	for lang in ["en", "ta", "hi"]:
		App.prepare_demo_profile(lang)
		Store.settings()["text_scale"] = 1.3
		Bus.settings_changed.emit()
		for name in screens:
			var params := {}
			if name == "game":
				params = {"module_id": "d1_watch_the_door", "session": false}
			var holder := Control.new()
			holder.size = Vector2(720, 1440)
			add_child(holder)
			var sc: Screen = screens[name].new()
			sc.screen_name = name
			sc.params = params
			Ui.fill(sc)
			holder.add_child(sc)
			sc.build()
			# The page body (inside the scroll area) is what must fit: a scroll
			# container does not pass its content's width up.
			var probe: Control = sc.body if sc.body else sc
			var w := probe.get_combined_minimum_size().x + (720.0 - _usable_width(sc, probe))
			t.check(w <= 720.0, "%s [%s] at A++ needs %d px of 720" % [name, lang, int(w)])
			holder.queue_free()
	Store.settings()["text_scale"] = was_scale
	Bus.settings_changed.emit()
	I18n.set_language(was_lang)
	Store.reset()


## The width the page leaves its body (the screen width minus the page's side margins).
func _usable_width(sc: Control, body: Control) -> float:
	if body == sc:
		return 720.0
	var margins := 0.0
	var n: Node = body.get_parent()
	while n and n != sc:
		if n is MarginContainer:
			margins += float((n as MarginContainer).get_theme_constant("margin_left") + (n as MarginContainer).get_theme_constant("margin_right"))
		n = n.get_parent()
	return 720.0 - margins


## The same for every game's play area: at A++ in each language, nothing in a game
## is wider than the play area of a 360 dp phone (720 less the page margins).
func test_no_game_is_wider_than_the_phone(t) -> void:
	var was_lang := I18n.lang
	var was_scale: float = Store.settings().get("text_scale", 1.0)
	for lang in ["en", "ta", "hi"]:
		I18n.set_language(lang)
		Store.settings()["text_scale"] = 1.3
		Bus.settings_changed.emit()
		for mv in Modules.all().size() * 4:   # four puzzles each, the same on every run
			var m = Modules.all()[mv / 4]
			var g: GameModule = Modules.instantiate(m.id)
			var cw := GameContext.create(m.id, true, App.module_theme(m.id))
			cw.rng.seed = hash(m.id + lang) + mv % 4
			g.setup(cw)
			add_child(g)
			g.size = Vector2(664, 1100)
			g.start()
			var w := g.get_combined_minimum_size().x
			for c in g.find_children("*", "Container", true, false):
				if c is ScrollContainer:
					continue
				w = maxf(w, (c as Control).get_combined_minimum_size().x)
			t.check(w <= 664.0, "%s [%s] at A++ needs %d px of 664" % [m.id, lang, int(w)])
			g.queue_free()
	Store.settings()["text_scale"] = was_scale
	Bus.settings_changed.emit()
	I18n.set_language(was_lang)



## And in height, on a short 16:9 phone (the play area of 720 x 1280), at each
## game's hardest level, once the first trial is on screen: at normal text size
## every game fits without scrolling; at A++ the stage may scroll, so nothing is
## ever out of reach, but nothing outside the stage may be taller than the phone.
func test_no_game_is_taller_than_a_short_phone(t) -> void:
	var was_lang := I18n.lang
	var was_scale: float = Store.settings().get("text_scale", 1.0)
	for scale in [1.0, 1.3]:
		Store.settings()["text_scale"] = scale
		Bus.settings_changed.emit()
		for lang in ["en", "ta", "hi"]:
			I18n.set_language(lang)
			var games := []
			for m in Modules.all():   # every game laid out at once; one wait serves them all
				for v in 4:   # four puzzles each, the same on every run, here and in CI
					var top := Modules.levels(m.id).size()
					var g: GameModule = Modules.instantiate(m.id)
					var ch := GameContext.create(m.id, false, App.module_theme(m.id), top)
					ch.rng.seed = hash(m.id + lang) + v
					g.setup(ch)
					add_child(g)
					g.size = Vector2(Ui.PLAY_W, Ui.PLAY_H)
					g.start()
					games.append(["%s#%d" % [m.id, v], top, g])
			for i in 40:   # until the first trial is laid out (about 0.7 s)
				await get_tree().process_frame
			for e in games:
				var g: GameModule = e[2]
				var frame := g.prompt.get_combined_minimum_size().y + g.feedback.get_combined_minimum_size().y + Ui.s(16) * 2
				var need := frame + _tallest(g.stage)
				if scale == 1.0:
					t.check(need <= Ui.PLAY_H, "%s [%s] level %d needs %d px of %d: it must fit without scrolling" % [e[0], lang, e[1], int(need), Ui.PLAY_H])
				else:
					t.check(frame < Ui.PLAY_H * 0.4, "%s [%s] at A++: heading and feedback leave room to play" % [e[0], lang])
				g.queue_free()
	Store.settings()["text_scale"] = was_scale
	Bus.settings_changed.emit()
	I18n.set_language(was_lang)
	done.emit()


## The games above are each measured on one puzzle. Plan the Errands is the one
## whose size depends most on the puzzle (which places, which opening times, which
## order rules), so it is measured on 24 puzzles at its hardest level, in each
## language, at normal size (must fit a short phone) and at A++ (never wider).
func test_plan_errands_fits_every_puzzle(t) -> void:
	var was_lang := I18n.lang
	var was_scale: float = Store.settings().get("text_scale", 1.0)
	var id := "d6_plan_errands"
	var top := Modules.levels(id).size()
	var worst := {}
	var why := {}
	for scale in [1.0, 1.3]:
		Store.settings()["text_scale"] = scale
		Bus.settings_changed.emit()
		for lang in ["en", "ta", "hi"]:
			I18n.set_language(lang)
			var games := []
			for seed in 24:   # all 24 laid out side by side, so one wait serves them all
				var g: GameModule = Modules.instantiate(id)
				var c := GameContext.create(id, false, App.module_theme(id), top)
				c.rng.seed = seed
				g.setup(c)
				add_child(g)
				g.size = Vector2(Ui.PLAY_W - 10, Ui.PLAY_H)   # as if the scroll bar showed: the narrowest it gets
				g.start()
				games.append(g)
			for i in 40:
				await get_tree().process_frame
			var key := "%s@%.1f" % [lang, scale]
			for g in games:
				var w := 0.0
				for k in g.stage.find_children("*", "Container", true, false):
					if not k is ScrollContainer:
						w = maxf(w, (k as Control).get_combined_minimum_size().x)
				var frame: float = g.prompt.get_combined_minimum_size().y + g.feedback.get_combined_minimum_size().y + Ui.s(16) * 2
				var h: float = frame + _tallest(g.stage)
				# a card never splits a word: at most one line per word
				for l in (g.stage.find_children("*", "GridContainer", true, false)[0] as Control).find_children("*", "Label", true, false):
					var lb := l as Label
					var words := lb.text.split(" ", false).size()
					if lb.get_line_count() > words:
						var f: Font = lb.get_theme_font("font")
						var fs: int = lb.get_theme_font_size("font_size")
						var ws := []
						for wd in lb.text.split(" ", false):
							ws.append("%d" % int(f.get_string_size(wd, HORIZONTAL_ALIGNMENT_LEFT, -1, fs).x))
						t.check(false, "plan errands [%s] x%.1f: '%s' splits a word (%d lines for %d words, %d px; words %s px at %d; font %s; %s; %s; oversampling %s)" % [lang, scale, lb.text, lb.get_line_count(), words, int(lb.size.x), ",".join(ws), fs, f.get_font_name(), TextServerManager.get_primary_interface().get_name(), DisplayServer.get_name(), str(get_viewport().get_oversampling()) if get_viewport().has_method("get_oversampling") else "-"])
				if h > worst.get(key, Vector2.ZERO).y:
					# what the tallest puzzle is made of, so a failure here or in CI says where
					var parts := ["frame=%d" % int(frame)]
					for ch in (g.stage.find_children("*", "VBoxContainer", true, false)[0] as Control).get_children():
						parts.append("%s=%d" % [ch.get_class(), int((ch as Control).get_combined_minimum_size().y)])
					var grid_c: Control = g.stage.find_children("*", "GridContainer", true, false)[0]
					for l in grid_c.find_children("*", "Label", true, false):
						var lb := l as Label
						parts.append("'%s' w=%d lines=%d" % [lb.text, int(lb.size.x), lb.get_line_count()])
					why[key] = "seed %d: %s" % [games.find(g), ", ".join(parts)]
				worst[key] = Vector2(maxf(worst.get(key, Vector2.ZERO).x, w), maxf(worst.get(key, Vector2.ZERO).y, h))
				g.queue_free()
			var v: Vector2 = worst["%s@%.1f" % [lang, scale]]
			t.check(v.x <= Ui.PLAY_W, "plan errands [%s] x%.1f: widest puzzle needs %d px of %d" % [lang, scale, int(v.x), Ui.PLAY_W])
			if scale == 1.0:
				t.check(v.y <= Ui.PLAY_H, "plan errands [%s]: tallest puzzle needs %d px of %d (%s)" % [lang, int(v.y), Ui.PLAY_H, why.get("%s@1.0" % lang, "")])
	print("  plan errands, worst of 24 puzzles: ", worst)
	print("  plan errands, tallest: ", why)
	Store.settings()["text_scale"] = was_scale
	Bus.settings_changed.emit()
	I18n.set_language(was_lang)
	done.emit()


## The bundled fonts load, with their Hindi and Tamil fallbacks: without them Godot
## quietly uses whatever font the system has, every size test measures different
## text, and patients see a different typeface from the one designed for.
func test_bundled_fonts_load(t) -> void:
	t.check(Ui.body_font != null and Ui.body_bold != null and Ui.display_font != null, "the three bundled fonts load")
	if Ui.body_font == null:
		return
	var fb: Array = Ui.body_font.fallbacks
	t.check(fb.size() == 2 and fb.all(func(f): return f != null), "body font has its Devanagari and Tamil fallbacks")
	t.check(fb.size() == 2 and fb[1] != null and (fb[1] as Font).has_char(0x0BA4), "the Tamil fallback has Tamil letters")
	t.check(fb.size() == 2 and fb[0] != null and (fb[0] as Font).has_char(0x0915), "the Devanagari fallback has Hindi letters")
	var w := Ui.body_font.get_string_size("உங்கள் காலையைத் திட்டமிடுங்கள்", HORIZONTAL_ALIGNMENT_LEFT, -1, 32).x
	print("  Tamil sample at 32 px: %d px wide" % int(w))


## Text in the app's fonts wherever it sits: a label under a plain Node (outside
## the root theme, as in a sub-viewport or under this test runner) must still
## get Mukta with its Tamil and Devanagari fallbacks, not Godot's built-in font.
func test_text_outside_the_theme_uses_the_app_fonts(t) -> void:
	var holder := Node.new()
	add_child(holder)
	var l := Label.new()
	l.text = "நாள் முழுவதும்"
	holder.add_child(l)
	var f := l.get_theme_font("font")
	t.check(f != null and f.get_font_name().begins_with("Mukta"), "a label outside the theme uses Mukta (got %s)" % (f.get_font_name() if f else "none"))
	t.check(f is FontFile and (f as FontFile).fallbacks.size() == 2, "with its Devanagari and Tamil fallbacks")
	holder.queue_free()


## The tallest thing in a game that does not scroll (a scroll area's content may be
## taller than the screen: that is what scrolling is for).
func _tallest(root: Control) -> float:
	var h := root.get_combined_minimum_size().y
	for c in root.find_children("*", "Control", true, false):
		var inside_scroll := false
		var n: Node = c
		while n and n != root:
			if n.get_parent() is ScrollContainer:
				inside_scroll = true
				break
			n = n.get_parent()
		if not inside_scroll:
			h = maxf(h, (c as Control).get_combined_minimum_size().y)
	return h
