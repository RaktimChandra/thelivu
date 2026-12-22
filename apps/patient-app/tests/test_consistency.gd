## Things that must agree with each other on screen: counts read naturally, days are
## local days, "this week" means the same last 7 days everywhere, the demo history
## is coherent, and every game puts its heading in the same place.
extends Node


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
