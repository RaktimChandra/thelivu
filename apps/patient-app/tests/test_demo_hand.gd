## Every game's instruction demo must put the finger exactly on the button it
## presses, however the demo is scaled or placed. A client demo once showed the
## finger halfway to the right row because the demo was shrunk into its card.
extends Node

signal done
var _async := {"test_finger_lands_on_target_at_any_scale": true, "test_finger_on_real_instructions_screen": true,
	"test_rapid_taps_all_land_in_order": true}


func is_async(name: String) -> bool:
	return _async.has(name)


func test_finger_lands_on_target_at_any_scale(t) -> void:
	Engine.time_scale = 20.0
	var checked := 0
	# (outer scale, outer offset, demo scale): the card in the game screen, a
	# scaled parent, and an unscaled demo.
	var setups := [[1.0, Vector2(0, 0), 0.45], [0.8, Vector2(37, 91), 0.5], [1.0, Vector2(12, 40), 1.0]]
	for m in Modules.all(true):
		var src := FileAccess.get_file_as_string(m.dir.path_join(m.id.substr(3) + ".gd"))
		if src == "":
			for f in DirAccess.get_files_at(m.dir):
				if f.ends_with(".gd"):
					src += FileAccess.get_file_as_string(m.dir.path_join(f))
		if not src.contains("demo_tap("):
			continue
		for s in setups:
			var outer := Control.new()
			outer.position = s[1]
			outer.scale = Vector2(s[0], s[0])
			outer.size = Vector2(900, 1400)
			get_tree().root.add_child(outer)
			var g := Modules.instantiate(m.id)
			g.setup(GameContext.create(m.id, true, ""))
			outer.add_child(g)
			g.size = Vector2(720, 1100)
			g.scale = Vector2(s[2], s[2])
			g.position = Vector2(20, 30)
			var hit := []
			# Measure at the moment of arrival: the trial may move on (and free the button) right after.
			g.demo_arrived.connect(func(target: Control):
				if hit.is_empty():
					hit.append([(target.get_global_transform() * Rect2(Vector2.ZERO, target.size)).grow(1.0), g.demo_hand_global()]))
			g.play_demo(outer)
			var frames := 0
			while hit.is_empty() and frames < 900:
				await get_tree().process_frame
				frames += 1
			if hit.is_empty():
				t.check(false, "%s: the demo finger never reached a target (scale %s)" % [m.id, str(s)])
			else:
				var rect: Rect2 = hit[0][0]
				t.check(rect.has_point(hit[0][1]), "%s: finger at %s, target %s (scale %s)" % [m.id, str(hit[0][1]), str(rect), str(s)])
				checked += 1
			outer.queue_free()
			await get_tree().process_frame
	Engine.time_scale = 1.0
	t.check(checked >= 30, "demo fingers checked in at least 10 games x 3 setups (got %d)" % checked)
	done.emit()


## The path the client saw: the instructions screen of each game, with its live
## demo shrunk into the card, inside the real app shell.
func test_finger_on_real_instructions_screen(t) -> void:
	Engine.time_scale = 20.0
	var main: Control = load("res://shell/boot.tscn").instantiate()
	get_tree().root.add_child(main)
	await get_tree().process_frame
	var checked := 0
	for m in Modules.all(false):
		App.go("game", {"module_id": m.id})
		for i in 3:
			await get_tree().process_frame
		var screen = main._current
		var demo = screen.get("_demo")
		if demo == null:
			t.check(false, "%s: no demo on the instructions screen" % m.id)
			continue
		var hit := []
		demo.demo_arrived.connect(func(target: Control):
			if hit.is_empty():
				hit.append([(target.get_global_transform() * Rect2(Vector2.ZERO, target.size)).grow(1.0), demo.demo_hand_global()]))
		var frames := 0
		while hit.is_empty() and frames < 900 and is_instance_valid(demo):
			await get_tree().process_frame
			frames += 1
		if hit.is_empty():
			continue   # this game's demo has no taps in its first trial (checked by the other test)
		t.check(hit[0][0].has_point(hit[0][1]), "%s: on the instructions screen the finger is at %s, the button at %s" % [m.id, str(hit[0][1]), str(hit[0][0])])
		checked += 1
	Engine.time_scale = 1.0
	t.check(checked >= 12, "instructions-screen demos checked: %d" % checked)
	App.go("home")
	main.queue_free()
	await get_tree().process_frame
	done.emit()


## Taps asked for faster than the finger can travel are queued, not lost: the
## demo used to stall when a second tap cancelled the first in flight.
func test_rapid_taps_all_land_in_order(t) -> void:
	var hand := DemoHand.new()
	var holder := Control.new()
	holder.size = Vector2(600, 900)
	get_tree().root.add_child(holder)
	holder.add_child(hand)
	var got: Array = []
	for i in 4:
		var p := Vector2(100 + i * 100, 200 + i * 100)
		hand.glide_to(func() -> Vector2: return p, 0.2, func(): got.append(i))
	var start := Time.get_ticks_msec()
	while got.size() < 4 and Time.get_ticks_msec() - start < 10000:
		await get_tree().process_frame
	t.eq(got, [0, 1, 2, 3], "every queued tap is pressed, in order")
	t.check(hand.point().distance_to(Vector2(400, 500)) < 1.0, "the finger ends on the last target")
	hand.glide_to(func() -> Vector2: return Vector2(5, 5), 0.2, func(): got.append(99))
	hand.cancel()
	for k in 30:
		await get_tree().process_frame
	t.check(not got.has(99), "cancelled taps are never pressed")
	holder.queue_free()
	done.emit()
