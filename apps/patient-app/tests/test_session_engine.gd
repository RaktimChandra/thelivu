extends Node


func _engine() -> SessionEngine:
	var e := SessionEngine.new()
	e.catalog = [
		{"id": "a1", "domain": "attention", "order": 1, "minutes": 5},
		{"id": "a2", "domain": "attention", "order": 2, "minutes": 5},
		{"id": "a3", "domain": "attention", "order": 3, "minutes": 5},
		{"id": "b1", "domain": "speed", "order": 1, "minutes": 5},
	]
	return e


func test_plan_picks_least_trained_domain(t) -> void:
	var e := _engine()
	e.week_minutes = {"attention": 40.0, "speed": 5.0}
	e.plan()
	t.eq(e.focus_domain, "speed")
	t.eq(e.queue.size(), 3, "block of 3 games")
	t.eq(e.queue[0], "b1")


func test_three_games_same_domain(t) -> void:
	var e := _engine()
	e.plan()
	t.eq(e.focus_domain, "attention", "ties broken by the client's domain order (attention first)")
	t.eq(Array(e.queue), ["a1", "a2", "a3"])


func test_hard_game_stays_easy_game_switches(t) -> void:
	var e := _engine()
	e.plan()
	var nxt := e.after_game("a1", 5.0, 0.55, false)   # hard
	t.eq(nxt, "a2")
	t.check(e.queue.has("a1"), "hard game stays in rotation")
	e.after_game("a2", 5.0, 0.92, false)               # mastered
	t.check(not e.queue.has("a2"), "mastered game leaves")
	t.check(e.queue.has("b1"), "replaced by weakest other domain")


func test_budget_and_completion(t) -> void:
	var e := _engine()
	e.budget_min = 12.0
	e.plan()
	e.after_game("a1", 5.0, 0.78, false)
	var nxt := e.after_game("a2", 5.0, 0.78, false)
	t.eq(nxt, "", "stops when the next game does not fit the time budget")
	t.check(not e.is_complete(), "2 games, 10 min is not complete by default rule")
	e.played.append({"module_id": "a3", "minutes": 5.0, "success": 0.8})
	t.check(e.is_complete(), "3 games completes the session")


## The app may be closed between games; "Continue" then plans afresh. Games already
## played today count toward the budget, completion and the "game N of today" step.
func test_earlier_games_today_count(t) -> void:
	var e := _engine()
	e.budget_min = 12.0
	e.earlier_games = 2
	e.earlier_minutes = 8.0
	e.plan()
	t.eq(e.games_played(), 2, "plan keeps today's earlier games")
	t.check(is_equal_approx(e.budget_left(), 4.0), "today's earlier minutes use up the budget (left %s)" % e.budget_left())
	var nxt := e.after_game("a1", 3.0, 0.78, false)
	t.eq(nxt, "", "stops: the next game does not fit what is left of today's budget")
	t.check(e.is_complete(), "2 earlier + 1 now = 3 games completes today")
	t.eq(e.games_played(), 3, "three games today")
	Store.reset()
	Store.day()["games"] = 1
	Store.day()["minutes"] = 2.5
	var a := App.build_engine()
	t.eq(a.games_played(), 1, "the app seeds a new plan with today's games")
	t.check(is_equal_approx(a.minutes_played(), 2.5), "and today's minutes")
	Store.reset()


func test_classify(t) -> void:
	var e := _engine()
	e.stats = {"x": {"success": 0.5}, "y": {"success": 0.78}, "z": {"success": 0.9}, "w": {"success": 0.76, "at_ceiling": true}}
	t.eq(e.classify("x"), "hard")
	t.eq(e.classify("y"), "on_target")
	t.eq(e.classify("z"), "mastered")
	t.eq(e.classify("w"), "mastered")
	t.eq(e.classify("none"), "unknown")


## Home's ring is full whenever Home says today is done (3 games or 45 minutes).
func test_home_ring_matches_done(t) -> void:
	var s := {"complete_min_minutes": 45, "complete_min_games": 3}
	var home := load("res://shell/screens/home_screen.gd")
	t.check(is_equal_approx(home.today_progress({"minutes": 4.0, "games": 3, "complete": true}, s), 1.0), "3 short games: done, ring full")
	t.check(is_equal_approx(home.today_progress({"minutes": 4.0, "games": 1, "complete": false}, s), 1.0 / 3.0), "1 of 3 games: a third")
	t.check(is_equal_approx(home.today_progress({"minutes": 30.0, "games": 1, "complete": false}, s), 30.0 / 45.0), "30 of 45 min: two thirds")
	t.check(is_equal_approx(home.today_progress({}, s), 0.0), "nothing yet: empty")


## A day split into two sessions (the app was closed between games) is reported to
## the clinic as complete, as Home tells the patient: the session that completes
## the day carries the flag.
func test_split_day_reports_complete(t) -> void:
	Store.reset()
	Telemetry.new_session()
	var first := Telemetry.session_id
	Store.day()["games"] = 1
	Store.day()["complete"] = false
	App._count_in_session(2.0, "attention")
	t.check(not bool(Store.get_value("sessions_out", {})[first].complete), "1 game: not complete")
	Telemetry.new_session()   # the app was closed and opened again
	var second := Telemetry.session_id
	Store.day()["games"] = 3
	Store.day()["complete"] = true
	App._count_in_session(1.0, "speed")
	App._count_in_session(1.0, "speed")
	var out: Dictionary = Store.get_value("sessions_out", {})
	t.eq(int(out[second].games), 2, "the second session holds its own two games")
	t.check(bool(out[second].complete), "the session that completed the day is complete")
	Store.reset()


## Progress shows the same score as the review screen and the clinic (scored answers).
func test_progress_shows_the_review_score(t) -> void:
	var prog := load("res://shell/screens/progress_screen.gd")
	t.check(is_equal_approx(prog.shown_accuracy({"last_result": {"accuracy": 0.83, "scored_accuracy": 0.56}}), 0.56), "scored, not raw")
	t.check(is_equal_approx(prog.shown_accuracy({"last_result": {"accuracy": 0.83}, "blocks": [{"accuracy": 0.5}, {"accuracy": 0.56}]}), 0.56), "older saved result: the last block's score")
	t.check(is_equal_approx(prog.shown_accuracy({"last_result": {"accuracy": 0.7}}), 0.7), "nothing else: the stored score")
