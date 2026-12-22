extends Node


func _b(level: int, acc: float, fatigue := false, scored := 12) -> Dictionary:
	return {"level": level, "accuracy": acc, "fatigue": fatigue, "scored": scored}


func test_up_needs_two_stable_blocks(t) -> void:
	t.eq(BlockAdapter.decide([_b(3, 0.9)], 3, 10).decision, "stay", "one good block is not enough")
	var d := BlockAdapter.decide([_b(3, 0.85), _b(3, 0.9)], 3, 10)
	t.eq(d.decision, "up")
	t.eq(d.level, 4)
	t.eq(BlockAdapter.decide([_b(2, 0.9), _b(3, 0.9)], 3, 10).decision, "stay", "a block at another level does not count")


func test_down_rules(t) -> void:
	t.eq(BlockAdapter.decide([_b(5, 0.5)], 5, 10).level, 4, "one block below 60% steps down")
	t.eq(BlockAdapter.decide([_b(5, 0.65), _b(5, 0.68)], 5, 10).decision, "down", "two blocks below 70% step down")
	t.eq(BlockAdapter.decide([_b(5, 0.65), _b(5, 0.75)], 5, 10).decision, "stay")
	t.eq(BlockAdapter.decide([_b(1, 0.2)], 1, 10).level, 1, "never below level 1")


func test_fatigue_blocks_progress(t) -> void:
	var d := BlockAdapter.decide([_b(3, 0.9), _b(3, 0.9, true)], 3, 10)
	t.eq(d.decision, "stay")
	t.check(d.fatigue, "fatigue reported")
	t.check(BlockAdapter.fatigue_signal([1, 1, 1, 1, 1, 1, 1, 0, 0, 0]), "three errors at the end")
	t.check(BlockAdapter.fatigue_signal([1, 1, 1, 1, 1, 1, 0, 1, 0, 1, 0, 0]), "second half much worse")
	t.check(not BlockAdapter.fatigue_signal([1, 0, 1, 1, 0, 1, 1, 1, 1, 0, 1, 1]), "ordinary variation is not fatigue")


func test_overrides(t) -> void:
	t.eq(BlockAdapter.decide([_b(4, 0.9), _b(4, 0.95)], 4, 10, {"ceiling": 4}).level, 4, "ceiling holds")
	t.eq(BlockAdapter.decide([_b(4, 0.3)], 4, 10, {"floor": 4}).level, 4, "floor holds")
	var d := BlockAdapter.decide([_b(2, 0.9), _b(2, 0.9)], 2, 10, {"locked": true, "level": 6})
	t.eq(d.level, 6)
	t.eq(d.decision, "locked")


func test_too_few_trials(t) -> void:
	t.eq(BlockAdapter.decide([_b(3, 0.0, false, 3)], 3, 10).reason, "not_enough_data")


func test_simulated_learner_settles_in_band(t) -> void:
	# A simulated learner whose accuracy falls 6 points per level settles where accuracy is 70-85%.
	var rng := RandomNumberGenerator.new()
	rng.seed = 3
	var level := 1
	var hist := []
	var accs := []
	for block in 60:
		var p := clampf(1.02 - 0.06 * level, 0.05, 0.99)
		var ok := 0
		for i in 16:
			if rng.randf() < p:
				ok += 1
		var acc := ok / 16.0
		hist.append(_b(level, acc))
		if block >= 30:
			accs.append(acc)
		level = BlockAdapter.decide(hist, level, 12).level
	var mean := 0.0
	for a in accs:
		mean += a
	mean /= accs.size()
	t.check(mean > 0.70 and mean < 0.88, "settles in the target band (mean %.2f)" % mean)


## Accuracy first, speed second (client C7): accurate but slow blocks hold the level.
func test_speed_is_second_criterion(t) -> void:
	var slow := [{"level": 3, "accuracy": 0.9, "speed": 0.4, "scored": 20}, {"level": 3, "accuracy": 0.92, "speed": 0.5, "scored": 20}]
	var d := BlockAdapter.decide(slow, 3, 8)
	t.eq(d.decision, "stay")
	t.eq(d.reason, "accurate_not_yet_quick")
	var quick := [{"level": 3, "accuracy": 0.9, "speed": 0.8, "scored": 20}, {"level": 3, "accuracy": 0.92, "speed": 0.75, "scored": 20}]
	t.eq(BlockAdapter.decide(quick, 3, 8).decision, "up")
	var slow_and_wrong := [{"level": 3, "accuracy": 0.5, "speed": 0.9, "scored": 20}]
	t.eq(BlockAdapter.decide(slow_and_wrong, 3, 8).decision, "down", "speed never rescues low accuracy")


## After one strong round the level holds (two are needed); the patient is told one
## more like it opens the next level, and only when that is true.
func test_one_more_round_is_said_only_when_true(t) -> void:
	t.check(BlockAdapter.decide([_b(3, 0.9)], 3, 10).get("one_more", false), "one strong round: one more opens the next level")
	t.check(not BlockAdapter.decide([_b(3, 0.75)], 3, 10).get("one_more", false), "a middling round: not promised")
	var slow := _b(3, 0.95)
	slow["speed"] = 0.4
	t.check(not BlockAdapter.decide([slow], 3, 10).get("one_more", false), "accurate but slow: not promised (speed is needed too)")
	t.check(not BlockAdapter.decide([_b(3, 0.9, true)], 3, 10).get("one_more", false), "tired: not promised")
	t.check(not BlockAdapter.decide([_b(10, 0.9)], 10, 10).get("one_more", false), "at the top level: nothing to open")
	t.check(not BlockAdapter.decide([_b(3, 0.9)], 3, 10, {}, {"stable_blocks": 3}).get("one_more", false), "three needed, one done: not yet one more")
	t.check(BlockAdapter.decide([_b(3, 0.9), _b(3, 0.85)], 3, 10, {}, {"stable_blocks": 3}).get("one_more", false), "three needed, two done: one more")
