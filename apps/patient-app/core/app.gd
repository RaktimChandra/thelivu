## Application coordinator: theme, fonts, navigation, daily tracking and the
## session lifecycle. Screens and modules never call each other directly.
extends Node

var engine: SessionEngine
var in_session := false
var current_module := ""
var session_points := 0
var _fonts_ready := false


func _ready() -> void:
	_setup_fonts()
	_apply_text_scale()
	var lang := str(Store.get_value("profile.language", ""))
	if lang != "":
		I18n.set_language(lang)
	Bus.game_finished.connect(_on_game_finished)
	Bus.settings_changed.connect(_apply_text_scale)
	Bus.language_changed.connect(func(_c): Reminders.apply())   # the reminder speaks the patient's language
	if signed_in():
		mark_signed_in_today()
	Reminders.apply()   # Android forgets alarms on some updates: set it again at every start


# ------------------------------------------------------------------ navigation
func go(screen: String, params: Dictionary = {}) -> void:
	Bus.navigate.emit(screen, params)


func first_screen() -> String:
	if str(Store.get_value("profile.language", "")) == "":
		return "language"
	if not signed_in():
		return "signin"
	if Privacy.needed():
		return "privacy"
	return first_screen_after_privacy()


## The next screen once the privacy notice has been dealt with (or could not be
## fetched right now: the app asks again after the next sync).
func first_screen_after_privacy() -> String:
	if needs_readiness():
		return "readiness"
	return "home"


# ------------------------------------------------------------------ readiness (client C8, C9)
func needs_readiness() -> bool:
	return (Store.get_value("profile.readiness", {}) as Dictionary).is_empty()


## Store the readiness check and apply what it implies (text size, captions,
## reading support, response-window stretch for slow motor responses).
func save_readiness(r: Dictionary) -> void:
	r["at"] = Time.get_datetime_string_from_system(true) + "Z"
	var s := Store.settings()
	if r.has("text_scale"):
		s["text_scale"] = float(r.text_scale)
	s["captions"] = not bool(r.get("heard_voice", true))
	s["reading_support"] = not bool(r.get("reads_comfortably", true))
	# Motor baseline: median tap time against a typical 600 ms reference; slower
	# responders get proportionally longer time limits, capped at x1.6 (GameContext).
	var motor := int(r.get("motor_median_ms", 0))
	r["motor_factor"] = snappedf(clampf(motor / 600.0, 1.0, 1.6), 0.01) if motor > 0 else 1.0
	Store.set_value("profile.readiness", r, false)
	Store.save()
	Telemetry.event("readiness", r)
	Bus.settings_changed.emit()


# ------------------------------------------------------------------ identity
func signed_in() -> bool:
	return bool(Store.get_value("profile.signed_in", false))


## Local part of sign-in. On online builds the sign-in screen first checks the ID and
## PIN with the clinic server (Api.login: lockout, device binding); demo IDs and
## offline builds sign in on the device only.
func sign_in(thelivu_id: String, pin: String) -> bool:
	if thelivu_id.strip_edges().length() < 4 or pin.length() < 4:
		return false
	Store.set_value("profile.patient_id", thelivu_id.strip_edges().to_upper(), false)
	Store.set_value("profile.signed_in", true)
	if thelivu_id.to_upper().contains("DEMO"):
		prepare_demo_profile(I18n.lang)   # founder/clinic demos: show a realistic 2-week history
	mark_signed_in_today()
	return true


## Demo profile for deep links, screenshots and the demo APK: a signed-in "Meena"
## with two weeks of history. Everything agrees with everything else: the days on
## Home and Progress, the minutes per area, each game's level and last result, and
## the everyday activities that unlock after a game.
const DEMO_GAMES := [
	# [module, level, plays, accuracy, typical ms, played days ago]
	["d1_catch_your_bus", 4, 6, 0.86, 1900, 1],
	["d1_find_on_shelf", 3, 4, 0.81, 2600, 3],
	["d2_sort_deliveries", 5, 7, 0.88, 1400, 0],
	["d2_check_price_tags", 4, 5, 0.83, 1700, 0],
	["d3_update_basket", 3, 4, 0.78, 3100, 2],
	["d4_shopping_list", 2, 3, 0.74, 3400, 4],
	["d5_where_put_it", 2, 2, 0.70, 3900, 5],
	["d6_shop_budget", 2, 3, 0.76, 5200, 6],
	["d7_emotion_context", 2, 2, 0.79, 4600, 8],
]


func prepare_demo_profile(lang: String) -> void:
	I18n.set_language(lang)
	Store.set_value("profile.display_name", "Meena", false)
	Store.set_value("profile.patient_id", "THL-DEMO-01", false)
	Store.set_value("profile.signed_in", true)
	var days: Dictionary = Store.get_value("days", {})
	if days.size() >= 3:
		Store.save()
		return
	var s := Store.settings()
	# Minutes trained 1..14 days ago (0 = a day off), and today so far.
	var mins := [32.0, 41.0, 0.0, 36.0, 44.0, 18.0, 12.0, 38.0, 45.0, 0.0, 30.0, 42.0, 35.0, 0.0]
	var by_day := {}   # days ago -> the games played that day
	for g in DEMO_GAMES:
		by_day[int(g[5])] = by_day.get(int(g[5]), []) + [g]
	for i in range(0, mins.size() + 1):
		var m: float = 14.0 if i == 0 else float(mins[i - 1])
		var games: int = 2 if i == 0 else int(m / 8.0)
		var key := Store.local_date(i)
		var opened := m > 0.0 or i % 5 == 0
		days[key] = {"signed_in": opened, "minutes": m, "games": games,
			"complete": m >= float(s.complete_min_minutes) or games >= int(s.complete_min_games)}
		if m <= 0.0:
			continue
		# Split the day's minutes between the areas of the games played that day (or,
		# on other days, the two areas the plan would have chosen).
		var played: Array = by_day.get(i, [DEMO_GAMES[i % DEMO_GAMES.size()], DEMO_GAMES[(i + 3) % DEMO_GAMES.size()]])
		for g in played:
			Store.add_domain_minutes(str(Modules.get_manifest(g[0]).get("domain", "attention")), m / played.size(), key)
	Store.set_value("days", days)
	for g in DEMO_GAMES:
		if not Modules.has(g[0]):
			continue
		var st := Store.module_state(g[0])
		st["level"] = mini(int(g[1]), Modules.levels(g[0]).size())
		st["plays"] = int(g[2])
		st["last_result"] = {"accuracy": g[3], "rt_median_ms": g[4], "active_ms": 300000, "omissions": 0, "commissions": 1,
			"level_end": st.level, "success_rate": g[3], "at": Store.local_date(int(g[5])) + "T18:30:00"}
	Store.save()


func sign_out() -> void:
	Api.sign_out()
	Store.set_value("profile.signed_in", false)


func display_name() -> String:
	var n := str(Store.get_value("profile.display_name", ""))
	return n if n != "" else I18n.t("common.friend")


## Startup requirement R2: was the patient signed in today?
func mark_signed_in_today() -> void:
	Store.day()["signed_in"] = true
	Store.save()


# ------------------------------------------------------------------ levels & stats
func module_level(id: String) -> int:
	var st := Store.module_state(id)
	var lv := int(st.level)
	if lv < 1:
		lv = int(Modules.get_manifest(id).get("start_level", 1))
	return lv


func module_theme(id: String) -> String:
	var t := str(Store.module_state(id).theme)
	return t if t != "" else str(Modules.get_manifest(id).default_theme)


func set_module_theme(id: String, theme_id: String) -> void:
	Store.module_state(id)["theme"] = theme_id
	Store.save()


## Success rate of the most recent counted block, or -1 if never played (ADR-0008).
func module_success(id: String) -> float:
	var blocks: Array = Store.module_state(id).get("blocks", [])
	return float(blocks[-1].accuracy) if not blocks.is_empty() else -1.0


## After every counted block: decide the next level (ADR-0008), log the block
## as its own event, update daily totals. Mutates `r` so the review screen can
## show the decision.
func _on_game_finished(module_id: String, r: Dictionary) -> void:
	if r.practice:
		return
	var st := Store.module_state(module_id)
	var blocks: Array = st.get("blocks", [])
	blocks.append({"level": r.level, "accuracy": r.scored_accuracy, "speed": r.success_rate, "scored": r.scored, "fatigue": r.fatigue,
		"at": Time.get_datetime_string_from_system(true) + "Z"})
	while blocks.size() > 12:
		blocks.pop_front()
	st["blocks"] = blocks
	var dec := BlockAdapter.decide(blocks, int(r.level), int(r.level_max), Store.override_for(module_id),
		Store.settings().get("adapt", {}))
	r["decision"] = dec
	r["level_end"] = dec.level
	st["level"] = dec.level
	st["last_decision"] = dec
	if dec.level != int(r.level):
		Bus.level_changed.emit(module_id, int(r.level), int(dec.level))
	Telemetry.event("block", {"module_id": module_id, "level": r.level, "next_level": dec.level, "decision": dec.decision,
		"reason": dec.reason, "fatigue": r.fatigue, "accuracy": r.scored_accuracy, "success_rate": r.success_rate,
		"scored": r.scored, "omissions": r.omissions, "commissions": r.commissions, "rt_median_ms": r.rt_median_ms,
		"first_half": r.first_half, "second_half": r.second_half, "active_ms": r.active_ms, "measures": r.measures,
		"theme_id": r.theme_id})
	st["plays"] = int(st.plays) + 1
	st["last_result"] = {"accuracy": r.accuracy, "scored_accuracy": r.get("scored_accuracy", r.accuracy), "rt_median_ms": r.rt_median_ms, "active_ms": r.active_ms,
		"omissions": r.omissions, "commissions": r.commissions, "level_end": r.level_end, "success_rate": r.success_rate,
		"at": Time.get_datetime_string_from_system()}
	var minutes := float(r.active_ms) / 60000.0
	var d := Store.day()
	d["minutes"] = float(d.minutes) + minutes
	d["games"] = int(d.games) + 1
	var s := Store.settings()
	d["complete"] = float(d.minutes) >= float(s.complete_min_minutes) or int(d.games) >= int(s.complete_min_games)
	if d.complete:
		Reminders.mark_done_today()
	Store.add_domain_minutes(r.domain, minutes)
	_count_in_session(minutes, r.domain)
	Store.save()


## Session record for the clinic (minutes, games, completion: R3, R4). Kept on the
## phone and uploaded by Api.sync_now(); updated after every counted block, so a
## session cut short by a closed app still reports what was done.
func _count_in_session(minutes: float, domain: String) -> void:
	if Telemetry.session_id == "":
		Telemetry.new_session()
	var all: Dictionary = Store.get_value("sessions_out", {})
	var now := Time.get_datetime_string_from_system(true) + "Z"
	var rec: Dictionary = all.get(Telemetry.session_id, {"started_at": now, "minutes": 0.0, "games": 0, "focus_domain": domain})
	rec["minutes"] = snappedf(float(rec.minutes) + minutes, 0.01)
	rec["games"] = int(rec.games) + 1
	rec["ended_at"] = now
	var s := Store.settings()
	# Complete when today's practice is complete as of this session: a day split
	# into two sessions (the app was closed between games) still reports as complete,
	# as the patient was told on Home, and the clinic's count matches it.
	rec["complete"] = float(rec.minutes) >= float(s.complete_min_minutes) or int(rec.games) >= int(s.complete_min_games) \
		or bool(Store.day().get("complete", false))
	rec["dirty"] = true
	all[Telemetry.session_id] = rec
	Store.set_value("sessions_out", all, false)


# ------------------------------------------------------------------ session
func build_engine() -> SessionEngine:
	var e := SessionEngine.new().configure(Store.settings())
	e.catalog = Modules.all().filter(func(m): return m.get("status", "official") == "official")
	for m in e.catalog:
		e.stats[m.id] = {"success": module_success(m.id), "at_ceiling": module_level(m.id) >= Modules.levels(m.id).size()}
	e.week_minutes = Store.week_domain_minutes().duplicate()
	var d := Store.day()
	e.earlier_games = int(d.games)
	e.earlier_minutes = float(d.minutes)
	return e


func start_session() -> void:
	engine = build_engine()
	engine.plan()
	in_session = true
	session_points = 0
	Telemetry.new_session()
	if engine.queue.is_empty():
		in_session = false
		go("home")
		return
	go("game", {"module_id": engine.queue[0], "session": true})


## Called by the review screen when a counted game in a session ends.
func continue_session(r: Dictionary) -> void:
	if not in_session:
		go("home")
		return
	var minutes := float(r.active_ms) / 60000.0
	var at_ceiling: bool = int(r.level_end) >= int(r.level_max)
	var nxt := engine.after_game(r.module_id, minutes, r.scored_accuracy, at_ceiling)
	if nxt == "":
		finish_session()
	else:
		go("rest", {"next": nxt})


func finish_session() -> void:
	Api.sync_now()
	in_session = false
	Sfx.done()
	Bus.session_completed.emit({"games": engine.games_played(), "minutes": engine.minutes_played()})
	go("session_done", {"games": engine.games_played(), "minutes": engine.minutes_played()})


## Points reward taking part, never penalise errors (client C6): 10 per block, +5 for a level-up.
func points_for(r: Dictionary) -> int:
	return 10 + (5 if str(r.get("decision", {}).get("decision", "")) == "up" else 0)


# ------------------------------------------------------------------ strategy and transfer (ADR-0009)
var _strategy_asked := {}   # module_id -> true, per app run (one prompt per task per session)


## Show the strategy card after this block? Once per task per session, counted blocks only.
func strategy_due(module_id: String, practice: bool) -> bool:
	return not practice and not _strategy_asked.has(module_id) and I18n.has("%s.strategy" % module_id)


func record_strategy(module_id: String, answer: String) -> void:
	_strategy_asked[module_id] = true
	var row := {"module_id": module_id, "answer": answer, "at": Time.get_datetime_string_from_system(true) + "Z"}
	(Store.get_value("strategy", []) as Array).append(row)
	Store.save()
	Telemetry.event("strategy_response", row)


func record_transfer(module_id: String, rating: String) -> void:
	var row := {"module_id": module_id, "rating": rating, "at": Time.get_datetime_string_from_system(true) + "Z"}
	(Store.get_value("transfer", []) as Array).append(row)
	Store.save()
	Telemetry.event("transfer_log", row)


func transfer_count(module_id: String) -> int:
	return (Store.get_value("transfer", []) as Array).filter(func(x): return x.module_id == module_id).size()


## Tasks whose transfer activity should be offered: everything played at least once.
func transfer_candidates() -> Array:
	return Modules.all().filter(func(m): return int(Store.module_state(m.id).plays) > 0 and I18n.has("%s.transfer_title" % m.id))


# ------------------------------------------------------------------ look and feel
func _setup_fonts() -> void:
	var f := func(name: String) -> FontFile:
		var path := "res://assets/fonts/%s.woff2" % name
		return load(path) if ResourceLoader.exists(path) else null
	var body: FontFile = f.call("mukta-latin-400-normal")
	var bold: FontFile = f.call("mukta-latin-600-normal")
	var disp: FontFile = f.call("baloo-2-latin-600-normal")
	if body == null:
		return
	body.fallbacks = [f.call("mukta-devanagari-400-normal"), f.call("mukta-malar-tamil-400-normal")]
	bold.fallbacks = [f.call("mukta-devanagari-600-normal"), f.call("mukta-malar-tamil-600-normal")]
	disp.fallbacks = [f.call("baloo-2-devanagari-600-normal"), f.call("baloo-thambi-2-tamil-600-normal")]
	Ui.body_font = body
	Ui.body_bold = bold
	Ui.display_font = disp
	# Text outside the root theme (a sub-viewport, a node added under a plain
	# Node, as the test runner does) would otherwise fall back to Godot's built-in
	# font, which has no Tamil or Devanagari: make ours the engine-wide fallback.
	ThemeDB.fallback_font = body
	ThemeDB.get_default_theme().default_font = body
	var th := Theme.new()
	th.default_font = body
	th.default_font_size = Ui.SIZE_M
	th.set_color("font_color", "Label", Ui.INK)
	th.set_stylebox("panel", "PanelContainer", Ui.box(Ui.PAPER, Ui.RADIUS, Ui.LINE, 2, Ui.PAD))
	th.set_stylebox("normal", "LineEdit", Ui.box(Ui.PAPER, 16, Ui.LINE, 3, 18))
	th.set_stylebox("focus", "LineEdit", Ui.box(Ui.PAPER, 16, Ui.TEAL, 3, 18))
	th.set_color("font_color", "LineEdit", Ui.INK)
	th.set_stylebox("background", "ProgressBar", Ui.box(Ui.LINE, 99))
	th.set_stylebox("fill", "ProgressBar", Ui.box(Ui.TEAL, 99))
	get_tree().root.theme = th
	_fonts_ready = true


func _apply_text_scale() -> void:
	Ui.scale = float(Store.settings().get("text_scale", 1.0))
