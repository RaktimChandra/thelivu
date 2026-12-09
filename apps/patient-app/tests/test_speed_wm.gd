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
