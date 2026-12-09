## Logic tests for the reworked Speed tasks (2.A-2.C) and Track the Delivery Van (3.C).
extends Node


func _script(id: String, file: String) -> Script:
	return load(Modules.get_manifest(id).dir + "/" + file)


func test_sort_zones(t) -> void:
	var s := _script("d2_sort_deliveries", "sort_deliveries.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 7
	var counts := [0, 0, 0, 0]
	var a := -1
	var b := -2
	for i in 2000:
		var z: int = s.next_zone(rng, 4, a, b)
		t.check(z >= 0 and z < 4, "zone in range")
		t.check(not (z == a and a == b), "never three in a row")
		counts[z] += 1
		b = a
		a = z
	for c in counts:
		t.check(c > 400 and c < 600, "zones roughly uniform (%d)" % c)
	var lv := Modules.levels("d2_sort_deliveries")
	t.eq(float(lv[0].pace_s), 0.0, "level 1 is self-paced")
	for i in range(1, lv.size()):
		t.check(float(lv[i].pace_s) > 0.0 and (i == 1 or float(lv[i].pace_s) < float(lv[i - 1].pace_s)), "pace only gets faster")


func test_price_codes(t) -> void:
	var s := _script("d2_check_price_tags", "check_price_tags.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 11
	for i in 300:
		var n := 2 + i % 3
		var code: Array = s.make_code(rng, n, 6)
		t.eq(code.size(), n)
		for k in range(1, n):
			t.check(code[k] != code[k - 1], "no symbol twice in a row")
		var one: Array = s.mismatch(rng, code, "one", 6)
		var diffs := 0
		for k in n:
			if one[k] != code[k]:
				diffs += 1
		t.eq(diffs, 1, "'one' changes exactly one position")
		var all_: Array = s.mismatch(rng, code, "all", 10)
		for k in n:
			t.check(all_[k] != code[k], "'all' changes every position")


func test_find_sign(t) -> void:
	var s := _script("d2_find_the_sign", "find_the_sign.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 3
	var prev := -1
	for i in 500:
		var k: int = s.next_target(rng, 12, prev)
		t.check(k != prev, "target moves every trial")
		prev = k
	t.check(s.adjacent(0, 4, 3), "diagonal neighbours touch")
	t.check(s.adjacent(4, 5, 3), "side neighbours touch")
	t.check(not s.adjacent(2, 3, 3), "end of one row does not touch start of next")
	t.check(not s.adjacent(0, 8, 3), "far cells do not touch")
	for th in Modules.get_manifest("d2_find_the_sign").themes:
		t.check(Modules.theme_pack("d2_find_the_sign", th).get_value("signs", []).size() >= 12, "%s has 12+ signs" % th)


func test_van_paths(t) -> void:
	var s := _script("d3_track_van", "track_van.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 5
	for n in [3, 4, 5]:
		for moves in [2, 3, 4, 5]:
			for k in 40:
				var plan: Dictionary = s.make_path(rng, n, moves)
				t.eq(plan.moves.size(), moves)
				var pos: Vector2i = plan.start
				var prev := ""
				for m in plan.moves:
					var d: Vector2i = s.DIRS[m.dir]
					t.check(prev == "" or d != -s.DIRS[prev], "no immediate undo")
					pos += d
					t.check(pos.x >= 0 and pos.y >= 0 and pos.x < n and pos.y < n, "stays on the grid")
					prev = m.dir
				t.eq(pos, plan.end, "end matches the moves")
				t.check(plan.end != plan.start, "ends away from the start")


func test_basket_updates(t) -> void:
	var s := _script("d3_update_basket", "update_basket.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 13
	for row in Modules.levels("d3_update_basket"):
		for k in 80:
			var tr: Dictionary = s.make_trial(rng, 18, int(row.items), int(row.changes))
			t.eq(tr.list.size(), int(row.items))
			t.eq(tr.changes.size(), int(row.changes))
			t.check(not tr.final.is_empty(), "basket never empty")
			# Replay the changes and compare with the stored final basket.
			var b: Array = tr.list.duplicate()
			var gone := []
			for c in tr.changes:
				match str(c.type):
					"remove":
						t.check(c.item in b, "removes something in the basket")
						b.erase(c.item)
						gone.append(c.item)
					"add":
						t.check(not (c.item in b) and not (c.item in gone), "adds something new")
						b.append(c.item)
					"replace":
						t.check(c.item in b and not (c.new in b) and not (c.new in gone), "valid replacement")
						b[b.find(c.item)] = c.new
						gone.append(c.item)
			t.eq(b, tr.final, "final basket matches the changes")
			var opts: Array = s.answer_options(rng, tr, 18)
			for f in tr.final:
				t.check(f in opts, "every basket item is offered")
			for g in gone:
				t.check(g in opts, "every removed item is offered (persistence lure)")
			t.check(opts.size() >= mini(6, 18) and opts.size() <= 9 + int(row.changes) + int(row.items), "sensible number of choices")
			t.check(s.score(tr, tr.final).correct, "exact basket scores correct")
			if not gone.is_empty():
				var sc: Dictionary = s.score(tr, tr.final + [gone[0]])
				t.check(not sc.correct and sc.persisted == 1, "picking a removed item counts as persistence")


func test_errand_rules(t) -> void:
	var s := _script("d3_rearrange_errands", "rearrange_errands.gd")
	t.eq(s.apply_rule([1, 2, 3, 4], "last_to_first"), [4, 1, 2, 3])
	t.eq(s.apply_rule([1, 2, 3, 4], "first_to_last"), [2, 3, 4, 1])
	t.eq(s.apply_rule([5, 6], "last_to_first"), [6, 5])
	t.eq(s.positions_wrong([4, 1, 2, 3], [4, 1, 2, 3]), 0)
	t.eq(s.positions_wrong([4, 1, 2, 3], [1, 2, 3, 4]), 4, "forgetting to move shifts every position")
	var rng := RandomNumberGenerator.new()
	rng.seed = 2
	for n in [2, 3, 4, 5, 6]:
		var e: Array = s.pick_errands(rng, 12, n)
		t.eq(e.size(), n)
		var u := {}
		for x in e:
			u[x] = true
		t.eq(u.size(), n, "errands are distinct")
