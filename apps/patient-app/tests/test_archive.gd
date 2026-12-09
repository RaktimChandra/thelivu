## Logic tests for archived and pre-rework modules, loaded by path so IDs can change.
extends Node

func test_nback_sequence(t) -> void:
	var nb: Script = load("res://modules/_archive/velocity_nback/velocity_nback.gd")
	var items: Array = JSON.parse_string(FileAccess.get_file_as_string("res://modules/_archive/velocity_nback/themes/fruit/theme.json")).items
	var rng := RandomNumberGenerator.new()
	rng.seed = 7
	for n in [1, 2]:
		var hist := []
		var matches := 0
		var total := 0
		for i in 3000:
			var pick: Dictionary = nb.next_item(rng, hist, n, 6, 0.3, items, 0.3)
			if hist.size() < n:
				t.check(not pick.match, "no match before n items")
			else:
				total += 1
				var is_rep: bool = pick.id == hist[hist.size() - n]
				t.check(is_rep == pick.match, "match flag is truthful")
				if pick.match:
					matches += 1
			hist.append(pick.id)
		var rate := float(matches) / total
		t.check(rate > 0.26 and rate < 0.34, "n=%d match rate %.3f near 0.30" % [n, rate])


func test_driver_events(t) -> void:
	var dr: Script = load("res://modules/_archive/constant_driver/constant_driver.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 5
	var go := 0
	var lures := 0
	for i in 4000:
		var e: String = dr.pick_event(rng, true, 0.6)
		if e in ["brake", "breaker"]:
			go += 1
		elif e == "indicator":
			lures += 1
	t.check(go > 1850 and go < 2150, "half go events (%d)" % go)
	t.check(lures > 1050 and lures < 1350, "60%% of no-go are look-alike lights (%d)" % lures)
	rng.seed = 6
	for i in 500:
		t.check(dr.pick_event(rng, false, 0.0) in ["brake", "board"], "no signs or lures at level 1")


func test_alnum_stimuli(t) -> void:
	var al: Script = load("res://modules/_archive/alnum_shift/alnum_shift.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 9
	var vowels := ["அ", "ஆ", "இ"]
	var cons := ["க்", "ச்", "ட்"]
	var incon := 0
	for i in 2000:
		var rule: String = ["number", "letter"][i % 2]
		var s: Dictionary = al.make_stimulus(rng, rule, true, 0.25, vowels, cons)
		var parts: PackedStringArray = s.text.split("  ")
		var digit := -1
		var letter := ""
		for part in parts:
			if part.is_valid_int():
				digit = int(part)
			else:
				letter = part
		var num_side := 0 if digit % 2 == 1 else 1
		var let_side := 0 if letter in vowels else 1
		t.eq(s.answer, num_side if rule == "number" else let_side, "answer follows the cued rule")
		t.eq(s.congruent, num_side == let_side, "congruency flag")
		if not s.congruent:
			incon += 1
	t.check(incon > 1350 and incon < 1650, "about 75%% incongruent (%d)" % incon)
	var r := ""
	var switches := 0
	for i in 1000:
		var n: String = al.pick_rule(rng, "random", i, r)
		if r != "" and n != r:
			switches += 1
		r = n
	t.check(switches > 420 and switches < 580, "random mode switches about half the time (%d)" % switches)
	t.eq(al.pick_rule(rng, "alt2", 0, ""), "number")
	t.eq(al.pick_rule(rng, "alt2", 2, "number"), "letter")


func test_echo_and_churn(t) -> void:
	var ee: Script = load("res://modules/_archive/echo_eraser/echo_eraser.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 21
	for i in 300:
		var s: Array = ee.make_stream(rng, 9, 12)
		for j in range(1, s.size()):
			t.check(s[j] != s[j - 1], "no immediate repeats")
	var sc: Dictionary = ee.score_positions([3, 1, 4], [3, 4, 1])
	t.eq(sc.correct, 1, "strict serial scoring")
	var ch: Script = load("res://modules/_archive/number_letter_churn/number_letter_churn.gd")
	var alpha := ["அ", "ஆ", "இ", "ஈ", "உ", "ஊ"]
	for i in 300:
		var set_: Dictionary = ch.make_set(rng, 6, 3, alpha)
		t.eq(set_.shown.size(), 6, "length")
		var o: Array = set_.ordered
		t.check(o[0] is int and o[1] is int and o[2] is int and o[0] < o[1] and o[1] < o[2], "numbers ascending first")
		t.check(alpha.find(o[3]) < alpha.find(o[4]) and alpha.find(o[4]) < alpha.find(o[5]), "letters in script order")
		var d: Array = ch.make_decoys(rng, set_.shown, 2, alpha)
		for x in d:
			t.check(x not in set_.shown, "decoys were not shown")
