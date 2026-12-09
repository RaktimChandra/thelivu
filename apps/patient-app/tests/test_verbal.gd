## Logic and content tests for Domain 4 Verbal learning (4.A-4.C).
extends Node


func _script(id: String, file: String) -> Script:
	return load(Modules.get_manifest(id).dir + "/" + file)


func test_shopping_lists(t) -> void:
	var s := _script("d4_shopping_list", "shopping_list.gd")
	var items: Array = Modules.theme_pack("d4_shopping_list", "shop").get_value("items", [])
	var by_cat := {}
	var other := []
	for it in items:
		if it.cat == "other":
			other.append(it.id)
		else:
			if not by_cat.has(it.cat):
				by_cat[it.cat] = []
			by_cat[it.cat].append(it.id)
	t.eq(by_cat.size(), 4, "four shopping categories")
	var rng := RandomNumberGenerator.new()
	rng.seed = 31
	for row in Modules.levels("d4_shopping_list"):
		for k in 50:
			var made: Dictionary = s.make_list(rng, by_cat, int(row.length))
			var list: Array = made.list
			t.eq(list.size(), int(row.length))
			t.eq(made.cats.size(), 2, "two categories per list")
			for id in list:
				t.check(made.cats.any(func(c): return id in by_cat[c]), "list items come from the list's categories")
			var opts: Array = s.recognition_set(rng, list, made.cats, by_cat, other, str(row.lures), 4)
			t.eq(opts.size(), list.size() + 4)
			for o in opts:
				if o in list:
					continue
				var related: bool = made.cats.any(func(c): return o in by_cat[c])
				t.eq(related, str(row.lures) == "related", "lure type matches the level")
	var sc: Dictionary = s.score(["apple", "milk"], ["apple", "banana", "pen"], ["fruit", "staples"], by_cat)
	t.eq(sc.hits, 1)
	t.eq(sc.false_picks, 2)
	t.eq(sc.related_picks, 1, "banana is a related lure, pen is not")


func test_messages(t) -> void:
	var s := _script("d4_pass_message", "pass_message.gd")
	var msgs: Array = Modules.theme_pack("d4_pass_message", "messages").get_value("messages", [])
	t.check(msgs.size() >= 8, "at least 8 messages")
	for m in msgs:
		t.eq(m.details.size(), 5, "%s has five details" % m.id)
		for d in m.details:
			for k in ["s", "alt", "q", "a", "b", "c"]:
				for lang in ["en", "ta", "hi"]:
					t.check(str(d[k].get(lang, "")) != "", "%s %s.%s present" % [m.id, k, lang])
			for lang in ["en", "ta", "hi"]:
				t.check(d.a[lang] != d.b[lang] and d.a[lang] != d.c[lang] and d.b[lang] != d.c[lang], "%s options differ (%s)" % [m.id, lang])
		t.eq(s.message_lines(m, 3, false).size(), 4, "topic + 3 details")
		t.eq(s.message_lines(m, 3, true)[1], m.details[0].alt, "similar message uses the alternative clause")
	t.eq(s.classify("b", true), "intrusion")
	t.eq(s.classify("b", false), "added", "a lure never heard is an added detail, not an intrusion")
	t.eq(s.classify("none", false), "omission")


func test_names_roles(t) -> void:
	var s := _script("d4_names_roles", "names_roles.gd")
	var th := Modules.theme_pack("d4_names_roles", "people")
	var rng := RandomNumberGenerator.new()
	rng.seed = 8
	for row in Modules.levels("d4_names_roles"):
		var roles: Array = th.get_value("roles_" + str(row.roles), [])
		t.check(roles.size() >= int(row.pairs) + 1, "enough roles for %s" % row.roles)
		for k in 40:
			var pairs: Array = s.make_pairs(rng, th.get_value("names", []).size(), roles.size(), int(row.pairs))
			var nm := {}
			var rl := {}
			for p in pairs:
				nm[p.name] = true
				rl[p.role] = true
			t.eq(nm.size(), int(row.pairs), "distinct names")
			t.eq(rl.size(), int(row.pairs), "distinct roles")
			var opts: Array = s.role_options(rng, pairs, roles.size(), 4)
			for p in pairs:
				t.check(int(p.role) in opts, "every studied role is an option")
			t.check(opts.size() >= mini(4, roles.size()), "at least four options")
