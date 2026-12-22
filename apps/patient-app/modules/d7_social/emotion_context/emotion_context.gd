## Task 7.A · Read the Emotion in Context (client spec 1 Dec 2026, Social cognition).
## Primary target: emotion perception and understanding.
##
## A brief everyday moment: what is happening (context), what the person says and
## how they say it (voice), and their face. Which feeling do these cues support
## best? "Not enough information" is always a choice. After each answer the patient
## says how sure they are.
##
## Design boundary (client): a facial expression alone is not definitive evidence of
## another person's feelings, so at the mixed-cues level the face disagrees with the
## context and the voice, and the best-supported answer follows the two that agree.
##
## Faces: real photographs from res://assets/media/faces/<emotion>_<strong|subtle>_<n>
## are used when present (CLIENT?-3: licensed face set to be chosen); until then a
## drawn face with the same expression parameters is shown.
##
## Difficulty, one variable (`cues`):
##   clear         congruent face, words and voice         ("clear, congruent cues")
##   subtle        weaker face, milder words and voice     ("subtler expressions")
##   mixed         the face shows a different feeling      ("mixed cues")
##   insufficient  about half the moments carry too little to tell
##                                                         ("recognise when information is insufficient")
extends GameModule

const EMOTIONS := ["happy", "sad", "angry", "worried", "surprised"]
const SKIN := ["#8d5524", "#a86b3c", "#c68642", "#7a4a2a", "#b5784a"]

var _title: Label
var _area: VBoxContainer
var _item: Dictionary = {}
var _st := {"supported_ok": 0, "supported_n": 0, "nei_right": 0, "nei_items": 0, "nei_wrong_use": 0, "conf": {"sure": 0, "fairly": 0, "not_sure": 0}, "sure_and_right": 0, "sure_n": 0}


## A drawn face whose expression is set by emotion and intensity (0 = neutral).
class Face:
	extends Control
	var emotion := ""
	var intensity := 1.0
	var skin := Color("a86b3c")

	func _p(key: String) -> float:
		var P := {
			"happy": {"mouth": 0.7, "open": 0.15, "eye": -0.25, "brow_y": 0.1, "brow_tilt": 0.0},
			"sad": {"mouth": -0.45, "open": 0.0, "eye": -0.2, "brow_y": 0.05, "brow_tilt": 0.5},
			"angry": {"mouth": -0.25, "open": 0.0, "eye": -0.1, "brow_y": -0.25, "brow_tilt": -0.6},
			"worried": {"mouth": -0.2, "open": 0.2, "eye": 0.2, "brow_y": 0.2, "brow_tilt": 0.55},
			"surprised": {"mouth": 0.0, "open": 0.8, "eye": 0.45, "brow_y": 0.5, "brow_tilt": 0.0}}
		return float(P.get(emotion, {}).get(key, 0.0)) * intensity

	func _draw() -> void:
		var s := minf(size.x, size.y)
		var c := size / 2.0
		var r := s * 0.42
		draw_circle(c + Vector2(0, -r * 0.08), r * 1.02, Color("2b1d14"))          # hair
		draw_circle(c + Vector2(0, r * 0.06), r * 0.92, skin)                       # face
		var ink := Color("2b1d14")
		var eye_open := 1.0 + _p("eye")
		for side in [-1.0, 1.0]:
			var e: Vector2 = c + Vector2(side * r * 0.36, -r * 0.08)
			var h := r * 0.12 * eye_open
			draw_colored_polygon(_ellipse(e, r * 0.15, maxf(h, r * 0.03)), Color.WHITE)
			draw_circle(e, minf(r * 0.07, maxf(h, r * 0.03)), ink)
			var tilt: float = _p("brow_tilt") * side
			var by: float = e.y - r * (0.25 + 0.15 * _p("brow_y"))
			var inner := Vector2(c.x + side * r * 0.12, by - tilt * r * 0.12)
			var outer := Vector2(c.x + side * r * 0.55, by + tilt * r * 0.12)
			draw_line(inner, outer, ink, r * 0.07, true)
		draw_line(c + Vector2(0, r * 0.05), c + Vector2(-r * 0.05, r * 0.25), skin.darkened(0.3), r * 0.04, true)
		var m := c + Vector2(0, r * 0.5)
		var curve := _p("mouth")
		var open := _p("open")
		var pts := PackedVector2Array()
		for i in 13:
			var x := -1.0 + i / 6.0
			pts.append(m + Vector2(x * r * 0.34, -curve * r * 0.22 * (1.0 - x * x)))
		if open > 0.05:
			# Lower lip on the same x grid, always below the upper one, sharing only the
			# two corners: a simple polygon at every expression (no self-crossing).
			var low := PackedVector2Array()
			for i in range(11, 0, -1):
				var x := -1.0 + i / 6.0
				low.append(pts[i] + Vector2(0, open * 0.45 * r * (1.0 - x * x)))
			draw_colored_polygon(pts + low, Color("5a1f1f"))
		draw_polyline(pts, ink, r * 0.06, true)

	func _ellipse(c: Vector2, rx: float, ry: float) -> PackedVector2Array:
		var out := PackedVector2Array()
		for i in 20:
			var a := TAU * i / 20.0
			out.append(c + Vector2(cos(a) * rx, sin(a) * ry))
		return out


func _build() -> void:
	set_prompt("")
	_title = prompt   # the shared heading row: same place and style in every game
	_area = Ui.vbox(12)
	_area.size_flags_vertical = SIZE_EXPAND_FILL
	stage.add_child(_area)


func _L(d: Variant) -> String:
	return ctx.theme.localized(d)


func _present_trial(_lv: int, p: Dictionary, _i: int) -> void:
	_item = make_item(ctx.rng, str(p.cues), ctx.theme.get_value("situations", {}), ctx.theme.get_value("neutral", []))
	for c in _area.get_children():
		c.queue_free()
	_title.text = ctx.t("title")
	var s: Dictionary = _item.situation
	_area.add_child(_note(ctx.t("whats_happening"), _L(s.ctx)))
	var row := Ui.hbox(14)
	var face_box := PanelContainer.new()
	face_box.add_theme_stylebox_override("panel", Ui.box(Ui.MIST, 20, Color.TRANSPARENT, 0, 8))
	var photo := Media.load_texture("res://assets/media/faces/%s_%s_%d" % [_item.face, "strong" if float(_item.face_intensity) > 0.6 else "subtle", ctx.rng.randi_range(1, 3)], true)   # optional: a drawn face until the photo set is licensed
	if photo:
		var t := TextureRect.new()
		t.texture = photo
		t.custom_minimum_size = Vector2(Ui.s(220), Ui.s(220))
		t.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
		t.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_COVERED
		face_box.add_child(t)
	else:
		var f := Face.new()
		f.custom_minimum_size = Vector2(Ui.s(220), Ui.s(220))
		f.emotion = "" if _item.face == "neutral" else str(_item.face)
		f.intensity = float(_item.face_intensity)
		f.skin = Color(SKIN[ctx.rng.randi_range(0, SKIN.size() - 1)])
		face_box.add_child(f)
	row.add_child(face_box)
	var said := Ui.vbox(6)
	said.size_flags_horizontal = SIZE_EXPAND_FILL
	said.alignment = BoxContainer.ALIGNMENT_CENTER
	said.add_child(Ui.label(ctx.t("says", {"who": Ui.sentence_start(_L(s.who))}), Ui.SIZE_XS, Ui.MUTED, true))
	var bubble := Ui.label("“%s”" % _L(_item.line), Ui.SIZE_M, Ui.INK, true)
	bubble.add_theme_stylebox_override("normal", Ui.box(Ui.PAPER, 18, Ui.LINE, 2, 14))
	said.add_child(bubble)
	said.add_child(Ui.label(ctx.t("voice", {"x": _L(_item.tone)}), Ui.SIZE_S, Ui.TEAL_DARK, false))
	row.add_child(said)
	_area.add_child(row)
	if not demo and Voice.available() and not ctx.captions:
		Voice.call_out(_L(_item.line), 0.9)
	_area.add_child(Ui.label(ctx.t("question", {"who": _L(s.who)}), Ui.SIZE_M, Ui.INK, true))
	var grid := GridContainer.new()
	grid.columns = 2
	grid.add_theme_constant_override("h_separation", Ui.s(10))
	grid.add_theme_constant_override("v_separation", Ui.s(10))
	_area.add_child(grid)
	var target: Button = null
	var names: Dictionary = ctx.theme.get_value("emotions", {})
	for e in EMOTIONS + ["nei"]:
		var label := ctx.t("not_enough") if e == "nei" else _L(names[e])
		var b := Ui.button(label, "ghost" if e == "nei" else "soft", Ui.SIZE_M, 92)
		b.size_flags_horizontal = SIZE_EXPAND_FILL
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		b.pressed.connect(_on_answer.bind(e))
		grid.add_child(b)
		if e == _item.answer:
			target = b
	mark_onset()
	demo_tap(target, 2.0)


func _note(head: String, text: String) -> Control:
	var c := Ui.card(Ui.NIGHT, 16, 18, Color.TRANSPARENT)
	var v := Ui.vbox(4)
	c.add_child(v)
	v.add_child(Ui.label(head, Ui.SIZE_XS, Color("c9d6e3"), true))
	v.add_child(Ui.label(text, Ui.SIZE_M, Color.WHITE, true))
	return c


func _on_answer(choice: String) -> void:
	if _busy:
		return
	var rt := rt_ms()
	for c in _area.get_children():
		c.queue_free()
	_title.text = ctx.t("how_sure")
	var row := Ui.vbox(10)
	_area.add_child(row)
	var first: Button = null
	for k in ["sure", "fairly", "not_sure"]:
		var b := Ui.button(ctx.t("conf_" + k), "soft", Ui.SIZE_M, 96)
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		var kk: String = k
		b.pressed.connect(func(): _record(choice, kk, rt))
		row.add_child(b)
		if first == null:
			first = b
	demo_tap(first, 1.0)


func _record(choice: String, conf: String, rt: int) -> void:
	if _busy:
		return
	var ok: bool = choice == _item.answer
	var supported: bool = _item.answer != "nei"
	if supported:
		_st.supported_n += 1
		if ok:
			_st.supported_ok += 1
		elif choice == "nei":
			_st.nei_wrong_use += 1
	else:
		_st.nei_items += 1
		if ok:
			_st.nei_right += 1
	_st.conf[conf] += 1
	if conf == "sure":
		_st.sure_n += 1
		if ok:
			_st.sure_and_right += 1
	var names: Dictionary = ctx.theme.get_value("emotions", {})
	var best := ctx.t("not_enough") if not supported else _L(names[_item.answer])
	var msg := ctx.t("fb_right") if ok else ctx.t("fb_best", {"x": best})
	if str(_item.kind) == "mixed" and not ok:
		msg += " " + ctx.t("fb_mixed")
	complete_trial({"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt,
		"stimulus": {"kind": _item.kind, "answer": _item.answer, "face": _item.face, "face_intensity": _item.face_intensity},
		"response": {"choice": choice, "confidence": conf},
		"msg": msg, "wait": 1.4 if ok else 3.0})


func _measures() -> Dictionary:
	return {"accuracy_supported_items": snappedf(float(_st.supported_ok) / _st.supported_n, 0.01) if _st.supported_n > 0 else 0.0,
		"not_enough_info_used_correctly": _st.nei_right, "not_enough_info_items": _st.nei_items,
		"not_enough_info_used_when_supported": _st.nei_wrong_use, "confidence": _st.conf,
		"accuracy_when_sure": snappedf(float(_st.sure_and_right) / _st.sure_n, 0.01) if _st.sure_n > 0 else 0.0}


# ------------------------------------------------------------------ pure logic (unit-tested)
## One moment for the level: {kind, answer (emotion or "nei"), situation, line, tone,
## face (emotion or "neutral"), face_intensity}.
static func make_item(rng: RandomNumberGenerator, cues: String, situations: Dictionary, neutral: Array) -> Dictionary:
	if cues == "insufficient" and rng.randf() < 0.5:
		var n: Dictionary = neutral[rng.randi_range(0, neutral.size() - 1)]
		return {"kind": "insufficient", "answer": "nei", "situation": n, "line": n.line, "tone": n.tone, "face": "neutral", "face_intensity": 0.0}
	var e: String = EMOTIONS[rng.randi_range(0, EMOTIONS.size() - 1)]
	var s: Dictionary = situations[e][rng.randi_range(0, situations[e].size() - 1)]
	var kind := cues if cues != "insufficient" else ("subtle" if rng.randf() < 0.5 else "clear")
	match kind:
		"clear":
			return {"kind": "clear", "answer": e, "situation": s, "line": s.clear, "tone": s.tone, "face": e, "face_intensity": 1.0}
		"subtle":
			return {"kind": "subtle", "answer": e, "situation": s, "line": s.subtle, "tone": s.tone_subtle, "face": e, "face_intensity": 0.4}
	var others := EMOTIONS.filter(func(x): return x != e)
	var f: String = others[rng.randi_range(0, others.size() - 1)]
	return {"kind": "mixed", "answer": e, "situation": s, "line": s.clear, "tone": s.tone, "face": f, "face_intensity": 0.8}

