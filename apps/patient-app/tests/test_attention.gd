## Logic tests for Domain 1 Attention tasks (1.A-1.C).
extends Node


func _script(id: String, file: String) -> Script:
	return load(Modules.get_manifest(id).dir + "/" + file)


func test_bus_schedule(t) -> void:
	var s := _script("d1_catch_your_bus", "catch_your_bus.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 9
	for row in Modules.levels("d1_catch_your_bus"):
		var n := int(row.trials)
		var sch: Array = s.make_schedule(rng, n, float(row.target_p))
		t.eq(sch.size(), n)
		t.eq(sch.count(true), clampi(roundi(n * float(row.target_p)), 1, n - 1), "exact target count")
		t.check(not sch[0], "first bus is never yours")
		t.check(sch.count(true) >= AppConfig.ADAPT.min_scored_trials, "enough targets to score a block")
		for i in range(2, n):
			t.check(not (sch[i] and sch[i - 1] and sch[i - 2]), "no three targets in a row")
	var rt := ["21G", "47A", "5C"]
	for i in 50:
		t.check(s.distractor(rng, rt, "21G") != "21G", "distractor is never my route")


func test_shelf_sets(t) -> void:
	var s := _script("d1_find_on_shelf", "find_on_shelf.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 4
	for row in Modules.levels("d1_find_on_shelf"):
		for k in 60:
			var made: Dictionary = s.make_set(rng, int(row.items), float(row.similar), 6, 6, 6)
			var items: Array = made.items
			t.eq(items.size(), int(row.items), "right number of items")
			var tg: Dictionary = items[made.target]
			var keys := {}
			var n_sim := 0
			for i in items.size():
				var it: Dictionary = items[i]
				keys["%d-%d-%d" % [it.shape, it.colour, it.symbol]] = true
				if i == made.target:
					continue
				if it.shape == tg.shape and it.colour == tg.colour:
					n_sim += 1
					t.check(it.symbol != tg.symbol, "similar items differ by symbol")
				else:
					t.check(it.shape != tg.shape and it.colour != tg.colour, "other items differ in shape and colour")
			t.eq(keys.size(), items.size(), "no duplicate items")
			t.eq(n_sim, mini(roundi((int(row.items) - 1) * float(row.similar)), 5), "similar share as the level says")


func test_door_schedule_and_scoring(t) -> void:
	var s := _script("d1_watch_the_door", "watch_the_door.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 21
	for mode in ["single", "spaced", "mixed", "overlap"]:
		for k in 30:
			var sch: Array = s.make_schedule(rng, mode, 24, 6, 0.3)
			t.eq(sch.size(), 24 if mode == "single" else 36)
			for st in ["v", "a"]:
				t.check(sch.any(func(e): return int(e[st]) == 1), "%s has a target in stream %s" % [mode, st])
			var both := sch.filter(func(e): return int(e.v) >= 0 and int(e.a) >= 0)
			if mode == "overlap":
				t.check(both.any(func(e): return int(e.v) == 1 and int(e.a) == 1), "overlap has a double target")
			else:
				t.eq(both.size(), 0, "%s never overlaps" % mode)
			if mode == "spaced":
				var dual := sch.slice(12)
				for i in dual.size():
					t.eq(int(dual[i].v) >= 0, i % 2 == 0, "spaced alternates strictly")
	var hit: Dictionary = s.score_event({"v": 1, "a": -1}, ["v"])
	t.check(hit.correct and hit.scored and hit.kind == "hit", "visual hit")
	var miss: Dictionary = s.score_event({"v": -1, "a": 1}, [])
	t.check(not miss.correct and miss.kind == "miss", "audio miss")
	var fa: Dictionary = s.score_event({"v": 0, "a": -1}, ["v"])
	t.check(not fa.correct and fa.kind == "false_alarm", "false alarm")
	var wrong_btn: Dictionary = s.score_event({"v": 1, "a": -1}, ["a"])
	t.check(not wrong_btn.correct and wrong_btn.kind == "wrong", "wrong stream button")
	var cr: Dictionary = s.score_event({"v": 0, "a": -1}, [])
	t.check(cr.correct and not cr.scored, "correct rejection is not scored")
	var dbl: Dictionary = s.score_event({"v": 1, "a": 1}, ["v"])
	t.check(not dbl.correct and dbl.n == 2 and dbl.n_correct == 1, "half of a simultaneous pair")
	for i in 100:
		t.check(s.other_token(rng, 27, "40") not in [27, 40], "display never shows my token by accident")
