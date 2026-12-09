## Logic tests for Domain 5 Visual learning (5.A-5.C).
extends Node


func _script(id: String, file: String) -> Script:
	return load(Modules.get_manifest(id).dir + "/" + file)


func test_arrangements(t) -> void:
	var s := _script("d5_where_put_it", "where_put_it.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 17
	var objs := ["a", "b", "c", "d", "e", "f", "g", "h"]
	for n in [3, 4, 5, 6]:
		for k in 40:
			var arr: Dictionary = s.make_arrangement(rng, objs, n, 9)
			t.eq(arr.size(), n)
			var seen := {}
			for cell in arr:
				t.check(int(cell) >= 0 and int(cell) < 9, "cell in range")
				seen[arr[cell]] = true
			t.eq(seen.size(), n, "distinct objects")
	var arr := {0: "keys", 4: "glasses", 8: "wallet"}
	var right := {"keys": 0, "glasses": 4, "wallet": 8}
	t.eq(s.score(arr, right).correct, 3)
	var swapped := {"keys": 4, "glasses": 0, "wallet": 8}
	var sc: Dictionary = s.score(arr, swapped)
	t.eq(sc.correct, 1)
	t.eq(sc.swaps, 1, "keys and glasses swapped")


func test_routes(t) -> void:
	var s := _script("d5_remember_route", "remember_route.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 23
	for steps in [3, 4, 5, 6, 7]:
		for k in 60:
			var r: Array = s.make_route(rng, 4, steps)
			t.eq(r.size(), steps + 1)
			var start: Vector2i = r[0]
			t.check(start.x == 0 or start.y == 0 or start.x == 3 or start.y == 3, "starts at the entrance edge")
			var seen := {}
			for i in r.size():
				var v: Vector2i = r[i]
				t.check(v.x >= 0 and v.y >= 0 and v.x < 4 and v.y < 4, "on the plan")
				t.check(not seen.has(v), "never revisits a junction")
				seen[v] = true
				if i > 0:
					t.eq(absi(v.x - r[i - 1].x) + absi(v.y - r[i - 1].y), 1, "one junction per step")


func test_packing(t) -> void:
	var s := _script("d5_pack_from_memory", "pack_from_memory.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 29
	var pool: Array = Modules.theme_pack("d5_pack_from_memory", "day_out").get_value("items", [])
	for row in Modules.levels("d5_pack_from_memory"):
		for k in 40:
			var packed: Array = rng_pick(rng, pool, int(row.items))
			var opts: Array = s.options(rng, packed, pool, str(row.alternatives), 4)
			t.eq(opts.size(), packed.size() + mini(4, packed.size() if str(row.alternatives) == "similar" else 4))
			for p in packed:
				t.check(p in opts, "every packed thing is offered")
			for o in opts:
				if o in packed:
					continue
				if str(row.alternatives) == "similar":
					t.check("~" in str(o) and str(o).get_slice("~", 0) in packed, "similar lure is a recoloured packed thing")
				else:
					t.check(not ("~" in str(o)) and not (o in packed), "distinct lure is another thing")
	var sc: Dictionary = s.score(["a", "b", "c"], ["a", "x"])
	t.eq(sc.hits, 1)
	t.eq(sc.false_recognitions, 1)
	t.eq(sc.omissions, 2)


func rng_pick(rng: RandomNumberGenerator, pool: Array, n: int) -> Array:
	var p := pool.duplicate()
	for i in range(p.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = p[i]
		p[i] = p[j]
		p[j] = tmp
	return p.slice(0, n)


func test_route_landmarks_unique(t) -> void:
	for th in Modules.get_manifest("d5_remember_route").themes:
		var lm: Array = Modules.theme_pack("d5_remember_route", th).get_value("landmarks", [])
		var u := {}
		for x in lm:
			u[x] = true
		t.check(u.size() >= 16, "%s: one distinct landmark per junction (16)" % th)
