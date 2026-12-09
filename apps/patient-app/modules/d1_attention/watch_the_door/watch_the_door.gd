## Task 1.C · Watch the Door, Listen for Your Name (client spec 1 Dec 2026, Attention).
## Primary target: divided attention, monitoring a visual and an auditory stream.
##
## A clinic waiting room. The queue display shows the token being served; a voice
## calls names. Tap "My token" when the display shows your token, and "My name"
## when your name is called. Your token and your name stay on screen, and the two
## buttons never swap, so memory and rule switching do not drive difficulty
## (client design boundary).
##
## Every block starts with each stream on its own (6 events each), so the drop from
## single-stream to dual-stream performance is measured inside the block (client
## measure "performance drop from single-stream to dual-stream practice").
##
## Difficulty, one variable per step (order in module.json):
##   mode     "single"  -> each stream separately, slow                  (Easy)
##            "spaced"  -> streams combined, strictly alternating          (Moderate)
##            "mixed"   -> streams combined in unpredictable order         (Harder)
##            "overlap" -> as mixed, with occasional simultaneous events   (Advanced)
##   event_s  3.4 -> 3.0 -> 2.6 s per event (only after the four modes)
## Audio uses the phone's text-to-speech voice for now (recorded voices: CLIENT?-2).
## With captions on, or with no voice available, the called name is also shown.
extends GameModule

const TARGET_P := 0.3
const WARMUP := 6

var _display: Label
var _display_panel: PanelContainer
var _caption: Label
var _phase_label: Label
var _v_btn: Button
var _a_btn: Button
var _my_token := 0
var _name := ""
var _names: Array = []
var _schedule: Array = []      # [{v: -1 none | 0 non-target | 1 target, a: same, phase: "v"|"a"|"dual"}]
var _ev: Dictionary = {}
var _resp := {}                # stream -> rt_ms
var _v_onset := 0.0
var _a_onset := 0.0
var _captions := false
var _st := {}                  # per-stream tallies


func _build() -> void:
	_names = ctx.theme.get_value("names", ["Ravi", "Meena", "Arun", "Priya", "Kumar", "Lakshmi", "Suresh", "Divya"])
	_name = str(ctx.pick(_names))
	_my_token = ctx.rng.randi_range(12, 89)
	_captions = ctx.captions or not Voice.available()
	_st = {"v_hit": 0, "v_miss": 0, "v_fa": 0, "a_hit": 0, "a_miss": 0, "a_fa": 0, "v_rt": [], "a_rt": [],
		"single_ok": 0, "single_n": 0, "dual_ok": 0, "dual_n": 0, "simul_missed": 0}
	set_prompt("")
	var cues := Ui.hbox(12)
	cues.add_child(_cue(ctx.t("your_token"), str(_my_token)))
	cues.add_child(_cue(ctx.t("your_name"), _name))
	stage.add_child(cues)
	_phase_label = Ui.label("", Ui.SIZE_S, Ui.MUTED, true, HORIZONTAL_ALIGNMENT_CENTER)
	stage.add_child(_phase_label)
	var room := Ui.vbox(14)
	room.size_flags_vertical = SIZE_EXPAND_FILL
	room.alignment = BoxContainer.ALIGNMENT_CENTER
	stage.add_child(room)
	_display_panel = PanelContainer.new()
	_display_panel.add_theme_stylebox_override("panel", Ui.box(Color("101a24"), 22, Color("3b4b5a"), 6, 16))
	var dv := Ui.vbox(2)
	_display_panel.add_child(dv)
	dv.add_child(Ui.label(ctx.theme.text("display_title"), Ui.SIZE_S, Color("9fb3c8"), true, HORIZONTAL_ALIGNMENT_CENTER))
	_display = Ui.label("--", Ui.SIZE_XXL, Color("ffb238"), true, HORIZONTAL_ALIGNMENT_CENTER, false)
	_display.add_theme_font_size_override("font_size", Ui.s(110))
	dv.add_child(_display)
	room.add_child(_display_panel)
	_caption = Ui.label("", Ui.SIZE_L, Ui.INK, true, HORIZONTAL_ALIGNMENT_CENTER)
	_caption.custom_minimum_size.y = Ui.s(84)
	_caption.add_theme_stylebox_override("normal", Ui.box(Ui.TURMERIC_SOFT, 40, Color.TRANSPARENT, 0, 14))
	_caption.modulate.a = 0.0
	room.add_child(_caption)
	var row := Ui.hbox(16)
	stage.add_child(row)
	_v_btn = Ui.button(ctx.t("my_token"), "primary", Ui.SIZE_L, 150, "eye")
	_a_btn = Ui.button(ctx.t("my_name"), "warm", Ui.SIZE_L, 150, "speaker")
	for b in [_v_btn, _a_btn]:
		b.size_flags_horizontal = SIZE_EXPAND_FILL
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		row.add_child(b)
	_v_btn.pressed.connect(_on_press.bind("v"))
	_a_btn.pressed.connect(_on_press.bind("a"))
	var p := ctx.params(level())
	_schedule = make_schedule(ctx.rng, str(p.mode), 24 if not ctx.practice else 8, WARMUP if not ctx.practice else 3, TARGET_P)
	if demo:
		_schedule = _schedule + _schedule + _schedule
	else:
		ctx.n_trials = _schedule.size()


func _cue(caption: String, value: String) -> Control:
	var c := Ui.card(Ui.NIGHT, 14, 18, Color.TRANSPARENT)
	c.size_flags_horizontal = SIZE_EXPAND_FILL
	var v := Ui.vbox(0)
	c.add_child(v)
	v.add_child(Ui.label(caption, Ui.SIZE_XS, Color("c9d6e3"), true))
	v.add_child(Ui.label(value, Ui.SIZE_XL, Color.WHITE, true, HORIZONTAL_ALIGNMENT_LEFT, false))
	return c


func _present_trial(_lv: int, p: Dictionary, i: int) -> void:
	_ev = _schedule[i % _schedule.size()]
	_resp = {}
	_phase_label.text = ctx.t("phase_" + str(_ev.phase))
	for b in [_v_btn, _a_btn]:
		b.disabled = false
		b.modulate = Color.WHITE
	mark_onset()
	var t0 := elapsed_s()
	if int(_ev.v) >= 0:
		var shown := _my_token if int(_ev.v) == 1 else other_token(ctx.rng, _my_token, _display.text)
		_display.text = str(shown)
		_display_panel.pivot_offset = _display_panel.size / 2.0
		_display_panel.scale = Vector2(1.04, 1.04)
		create_tween().tween_property(_display_panel, "scale", Vector2.ONE, 0.25)
		_v_onset = t0
		if int(_ev.v) == 1:
			demo_tap(_v_btn, 0.9)
	if int(_ev.a) >= 0:
		var called := _name if int(_ev.a) == 1 else str(ctx.pick(_names.filter(func(n): return n != _name)))
		_call(called)
		_a_onset = t0 + 0.35
		if int(_ev.a) == 1:
			demo_tap(_a_btn, 1.4 if int(_ev.v) != 1 else 1.9)
	after(scaled_s(p, "event_s", 3.4), _resolve)


func _call(called: String) -> void:
	Sfx.tone(698.0, 0.14, 0.12)
	Sfx.tone(523.0, 0.2, 0.12, 0.16)
	if not demo and not _captions:
		get_tree().create_timer(0.35, false).timeout.connect(func():
			if is_inside_tree():
				Voice.call_out(called))
	if _captions or demo:
		_caption.text = called
		_caption.modulate.a = 1.0
		var tw := create_tween()
		tw.tween_interval(1.6)
		tw.tween_property(_caption, "modulate:a", 0.0, 0.3)


func _on_press(stream: String) -> void:
	if _busy or _resp.has(stream):
		return
	var onset := _v_onset if stream == "v" else _a_onset
	_resp[stream] = maxi(0, int((elapsed_s() - onset) * 1000.0))
	(_v_btn if stream == "v" else _a_btn).disabled = true


func _resolve() -> void:
	if _busy:
		return
	var out := score_event(_ev, _resp.keys())
	for s in ["v", "a"]:
		match str(out.streams.get(s, "")):
			"hit":
				_st[s + "_hit"] += 1
				_st[s + "_rt"].append(_resp[s])
			"miss":
				_st[s + "_miss"] += 1
			"fa":
				_st[s + "_fa"] += 1
	if out.scored:
		var key := "single" if str(_ev.phase) != "dual" else "dual"
		_st[key + "_n"] += 1
		if out.correct:
			_st[key + "_ok"] += 1
	if int(_ev.v) == 1 and int(_ev.a) == 1 and not out.correct:
		_st.simul_missed += 1
	var msg := ""
	if out.streams.get("v", "") == "miss":
		msg = ctx.t("missed_token")
	elif out.streams.get("a", "") == "miss":
		msg = ctx.t("missed_name")
	elif out.streams.get("v", "") == "fa" or out.streams.get("a", "") == "fa":
		msg = ctx.t("not_yours")
	if msg != "":
		say(msg, Ui.SLATE)
	elif out.correct and out.scored:
		say(ctx.t("got_it"), Ui.GOOD)
	var rts: Array = _resp.values()
	complete_trial({"correct": out.correct, "kind": out.kind, "unscored": not out.scored, "quiet": true,
		"rt_ms": int(rts.min()) if not rts.is_empty() else -1, "success": out.correct,
		"n": out.n, "n_correct": out.n_correct,
		"stimulus": {"v": int(_ev.v), "a": int(_ev.a), "phase": str(_ev.phase), "captions": _captions},
		"response": {"v_rt": _resp.get("v", -1), "a_rt": _resp.get("a", -1)},
		"wait": 0.5})


func _measures() -> Dictionary:
	var single: float = float(_st.single_ok) / _st.single_n if _st.single_n > 0 else 0.0
	var dual: float = float(_st.dual_ok) / _st.dual_n if _st.dual_n > 0 else 0.0
	return {
		"token_hits": _st.v_hit, "token_misses": _st.v_miss, "token_false_alarms": _st.v_fa, "token_rt_median_ms": _median(_st.v_rt),
		"name_hits": _st.a_hit, "name_misses": _st.a_miss, "name_false_alarms": _st.a_fa, "name_rt_median_ms": _median(_st.a_rt),
		"single_stream_accuracy": snappedf(single, 0.01), "dual_stream_accuracy": snappedf(dual, 0.01),
		"dual_cost": snappedf(single - dual, 0.01) if _st.dual_n > 0 and _st.single_n > 0 else 0.0,
		"simultaneous_missed": _st.simul_missed, "captions": _captions}


static func _median(a: Array) -> int:
	if a.is_empty():
		return 0
	var s := a.duplicate()
	s.sort()
	return int(s[s.size() / 2])


# ------------------------------------------------------------------ pure logic (unit-tested)
## Event list for one block. Warm-up: `warm` visual-only then `warm` audio-only events.
## "single" mode: the whole block is single-stream (half visual, then half audio).
## Each stream event is a target with probability p_target (at least one target per
## stream). "spaced" alternates V, A strictly; "mixed" orders them at random;
## "overlap" also turns about one event in five into a simultaneous V+A event.
static func make_schedule(rng: RandomNumberGenerator, mode: String, n: int, warm: int, p_target: float) -> Array:
	var out := []
	if mode == "single":
		for i in n:
			var vis := i < n / 2
			out.append({"v": _t(rng, p_target) if vis else -1, "a": -1 if vis else _t(rng, p_target), "phase": "v" if vis else "a"})
		_ensure_targets(rng, out)
		return out
	for i in warm:
		out.append({"v": _t(rng, p_target), "a": -1, "phase": "v"})
	for i in warm:
		out.append({"v": -1, "a": _t(rng, p_target), "phase": "a"})
	var dual := []
	for i in n:
		var vis := (i % 2 == 0) if mode == "spaced" else rng.randf() < 0.5
		var e := {"v": -1, "a": -1, "phase": "dual"}
		if mode == "overlap" and rng.randf() < 0.2:
			e.v = _t(rng, p_target)
			e.a = _t(rng, p_target)
		elif vis:
			e.v = _t(rng, p_target)
		else:
			e.a = _t(rng, p_target)
		dual.append(e)
	if mode == "overlap" and not dual.any(func(e): return int(e.v) == 1 and int(e.a) == 1):
		dual[rng.randi_range(n / 2, n - 1)] = {"v": 1, "a": 1, "phase": "dual"}
	_ensure_targets(rng, dual)
	return out + dual


static func _t(rng: RandomNumberGenerator, p: float) -> int:
	return 1 if rng.randf() < p else 0


static func _ensure_targets(rng: RandomNumberGenerator, events: Array) -> void:
	for s in ["v", "a"]:
		var idx := []
		for i in events.size():
			if int(events[i][s]) >= 0:
				idx.append(i)
		if not idx.is_empty() and not idx.any(func(i): return int(events[i][s]) == 1):
			events[idx[rng.randi_range(0, idx.size() - 1)]][s] = 1


## Score one event from the set of streams the patient pressed.
## Returns {correct, scored, kind, n, n_correct, streams: {v|a: hit|miss|fa|cr}}.
static func score_event(ev: Dictionary, pressed: Array) -> Dictionary:
	var streams := {}
	var n := 0
	var ok_n := 0
	for s in ["v", "a"]:
		var tgt := int(ev[s]) == 1
		var did: bool = s in pressed
		if tgt and did:
			streams[s] = "hit"
		elif tgt:
			streams[s] = "miss"
		elif did:
			streams[s] = "fa"
		else:
			streams[s] = "cr"
		if tgt or did:
			n += 1
			if tgt and did:
				ok_n += 1
	var correct := n == ok_n
	var kind := "correct_reject"
	if n > 0:
		var vals := streams.values()
		kind = "hit" if correct else ("false_alarm" if not vals.has("miss") and not vals.has("hit") else ("miss" if not vals.has("fa") else "wrong"))
	return {"correct": correct, "scored": n > 0, "kind": kind, "n": maxi(1, n), "n_correct": ok_n if n > 0 else 1, "streams": streams}


## A token number for the display that is neither mine nor the one showing now.
static func other_token(rng: RandomNumberGenerator, mine: int, showing: String) -> int:
	var t := rng.randi_range(10, 99)
	while t == mine or str(t) == showing:
		t = rng.randi_range(10, 99)
	return t
