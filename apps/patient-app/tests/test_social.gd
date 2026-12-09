## Logic and content tests for Domain 7 Social cognition (7.A-7.C).
extends Node


func _script(id: String, file: String) -> Script:
	return load(Modules.get_manifest(id).dir + "/" + file)


func _langs(t, d: Dictionary, what: String) -> void:
	for lang in ["en", "ta", "hi"]:
		t.check(str(d.get(lang, "")) != "", "%s (%s)" % [what, lang])


func test_emotion_items(t) -> void:
	var s := _script("d7_emotion_context", "emotion_context.gd")
	var th := Modules.theme_pack("d7_emotion_context", "everyday")
	var sits: Dictionary = th.get_value("situations", {})
	var neutral: Array = th.get_value("neutral", [])
	for e in s.EMOTIONS:
		t.check(sits.has(e) and sits[e].size() >= 2, "two situations for %s" % e)
		for x in sits.get(e, []):
			for k in ["ctx", "clear", "subtle", "tone", "tone_subtle", "who"]:
				_langs(t, x[k], "%s.%s" % [e, k])
	var rng := RandomNumberGenerator.new()
	rng.seed = 53
	for cues in ["clear", "subtle", "mixed", "insufficient"]:
		var nei := 0
		for k in 200:
			var it: Dictionary = s.make_item(rng, cues, sits, neutral)
			match cues:
				"clear":
					t.check(it.face == it.answer and it.face_intensity == 1.0, "clear: congruent")
				"subtle":
					t.check(it.face == it.answer and it.face_intensity < 0.6, "subtle: weaker face")
				"mixed":
					t.check(it.face != it.answer and it.answer != "nei", "mixed: the face disagrees")
				"insufficient":
					if it.answer == "nei":
						nei += 1
						t.eq(it.face, "neutral")
		if cues == "insufficient":
			t.check(nei > 60 and nei < 140, "about half are not enough information (%d)" % nei)


func test_meaning_items(t) -> void:
	var s := _script("d7_what_they_mean", "what_they_mean.gd")
	var items: Array = Modules.theme_pack("d7_what_they_mean", "everyday").get_value("items", [])
	for kind in ["explicit", "indirect", "context", "multiple"]:
		t.check(items.filter(func(x): return x.kind == kind).size() >= 4, "at least four %s items" % kind)
	for it in items:
		_langs(t, it.ctx, it.id + " ctx")
		_langs(t, it.q, it.id + " q")
		for c in it.line:
			_langs(t, c, it.id + " chunk")
		var n_ok: int = it.options.filter(func(o): return o.ok).size()
		t.eq(n_ok, 2 if it.kind == "multiple" else 1, "%s: right number of supported meanings" % it.id)
		t.check(not it.cue.is_empty(), "%s has a cue" % it.id)
	var opts := [{"ok": true}, {"ok": true}, {"ok": false}]
	t.check(s.multi_correct(opts, [0, 1]), "both plausible meanings")
	t.check(not s.multi_correct(opts, [0]), "only one of two plausible meanings")
	t.check(not s.multi_correct(opts, [0, 1, 2]), "an unsupported meaning added")
	t.check(s.cue_correct([1], [1]), "the clue word alone")
	t.check(not s.cue_correct([1], [0, 1]), "extra words that are not the clue")
	t.check(not s.cue_correct([1], []), "nothing chosen")


func test_explanations(t) -> void:
	var s := _script("d7_another_explanation", "another_explanation.gd")
	var sits: Array = Modules.theme_pack("d7_another_explanation", "everyday").get_value("situations", [])
	t.check(sits.size() >= 6, "six situations")
	for x in sits:
		_langs(t, x.text, x.id)
		_langs(t, x.news.text, x.id + " news")
		var fitting: Array = x.explanations.filter(func(e): return e.fits)
		t.check(fitting.size() >= 4, "%s: at least four explanations fit the facts" % x.id)
		t.eq(x.statements.filter(func(st): return st.fact).size(), 2, "%s: two facts, two guesses" % x.id)
		t.check(x.find_out.any(func(o): return o.useful), "%s: a useful way to find out" % x.id)
		var sc: Dictionary = s.score_alternatives(x.explanations, fitting.slice(0, 2).map(func(e): return e.id), 2)
		t.check(sc.ok, "two fitting explanations pass")
		var bad: Array = x.explanations.filter(func(e): return not e.fits).map(func(e): return e.id)
		t.check(not s.score_alternatives(x.explanations, fitting.slice(0, 3).map(func(e): return e.id) + bad, 2).ok, "an explanation against the facts fails")
		t.check(s.score_update(x, [x.news.fits_after[0]]), "%s: a fitting update passes" % x.id)
		t.check(not s.score_update(x, [x.news.fits_after[0], x.news.rules_out[0]]), "%s: keeping a ruled-out explanation fails" % x.id)
		# Unwelcome explanations are not penalised before the news.
		var unwelcome: String = x.news.rules_out[0]
		t.check(s.score_alternatives(x.explanations, [unwelcome, x.news.fits_after[0]], 2).ok, "%s: an unwelcome but possible explanation is accepted" % x.id)
