## Logic and content tests for Domain 6 Reasoning (6.A-6.C).
extends Node


func _script(id: String, file: String) -> Script:
	return load(Modules.get_manifest(id).dir + "/" + file)


func test_errand_puzzles(t) -> void:
	var s := _script("d6_plan_errands", "plan_errands.gd")
	var rng := RandomNumberGenerator.new()
	rng.seed = 41
	for row in Modules.levels("d6_plan_errands"):
		for k in 40:
			var pz: Dictionary = s.make_puzzle(rng, 9, int(row.stops), int(row.constraints))
			t.eq(pz.stops.size(), int(row.stops))
			t.eq(pz.hours.size() + pz.deps.size(), int(row.constraints), "constraint count matches the level")
			var sols: Array = s.solutions(pz)
			var n_all: int = s._perms(pz.stops).size()
			t.check(sols.size() >= 1, "always solvable")
			t.check(sols.size() < n_all, "not every order works")
			if int(row.constraints) >= 2:
				t.check(sols.size() <= maxi(1, n_all / 3), "interacting conditions leave few orders")
			for sol in sols:
				t.check(s.check(sol, pz).is_empty(), "solutions pass the check")
			if int(row.change) == 1:
				var ch: Dictionary = s.make_change(rng, pz, sols[0])
				if not ch.is_empty():
					var pz2 := pz.duplicate(true)
					pz2.hours[ch.place] = ch.hours
					t.check(not s.check(sols[0], pz2).is_empty(), "the change breaks the old plan")
					t.check(not s.solutions(pz2, 1).is_empty(), "still solvable after the change")
	var pz := {"stops": [0, 1], "hours": {0: [9, 10]}, "deps": []}
	t.eq(s.check([1, 0], pz)[0].reason, "closed", "a place that closes at 10 cannot be visited at 10")
	t.eq(s.hour_label(13), "1:00")


func test_budget_shops(t) -> void:
	var s := _script("d6_shop_budget", "shop_budget.gd")
	var th := Modules.theme_pack("d6_shop_budget", "kirana")
	var cats: Array = th.get_value("needs", []).map(func(c): return {"id": str(c.id), "base": int(c.base)})
	var ex: Array = th.get_value("extras", []).map(func(c): return {"id": str(c.id), "base": int(c.base)})
	var rng := RandomNumberGenerator.new()
	rng.seed = 43
	for row in Modules.levels("d6_shop_budget"):
		for k in 50:
			var pz: Dictionary = s.make_shop(rng, cats, ex, int(row.needs), int(row.alternatives))
			t.eq(pz.needs.size(), int(row.needs))
			t.eq(pz.products.size(), int(row.needs) * int(row.alternatives) + 2, "products plus two extras")
			var cheap: Array = s.cheapest_basket(pz)
			t.check(s.check(pz, cheap).ok, "the cheapest basket always fits")
			for p in pz.products:
				t.eq(int(p.price) % 5, 0, "round prices")
			if int(row.alternatives) > 1:
				var dear := []
				for n in pz.needs:
					var best := -1
					for i in pz.products.size():
						if pz.products[i].cat == n and (best < 0 or int(pz.products[i].price) > int(pz.products[best].price)):
							best = i
					dear.append(best)
				t.check(not s.check(pz, dear).ok, "the dearest basket never fits: comparing matters")
	var pz := {"needs": ["rice"], "products": [{"cat": "rice", "price": 60}, {"cat": "chocolate", "price": 40}], "budget": 80}
	var r: Dictionary = s.check(pz, [0, 1])
	t.eq(r.over, 20)
	t.eq(r.extras, 1)


func test_household_content(t) -> void:
	var s := _script("d6_household_problem", "household_problem.gd")
	var probs: Array = Modules.theme_pack("d6_household_problem", "everyday").get_value("problems", [])
	t.check(probs.size() >= 8, "eight problems")
	var rng := RandomNumberGenerator.new()
	rng.seed = 47
	for p in probs:
		t.eq(p.options.size(), 5)
		t.eq(p.options.filter(func(o): return not o.ok).size(), 1, "%s has one option that does not solve it" % p.id)
		for lang in ["en", "ta", "hi"]:
			t.check(str(p.text.get(lang, "")) != "" and str(p.constraint.text.get(lang, "")) != "" and str(p.news.text.get(lang, "")) != "", "%s texts in %s" % [p.id, lang])
			for o in p.options:
				t.check(str(o.text.get(lang, "")) != "" and str(o.then.get(lang, "")) != "", "%s option %s in %s" % [p.id, o.id, lang])
		var works: Array = p.options.filter(func(o): return s.judge(o, p.constraint.rules_out, p.news.rules_out) == "works")
		t.check(works.size() >= 2, "%s: at least two answers still work after the condition and the news" % p.id)
		var clear: Array = s.visible_options(rng, p.options, "clear")
		t.eq(clear.size(), 3)
		t.eq(clear.filter(func(o): return o.ok).size(), 2, "clear stage: two that work, one that does not")
