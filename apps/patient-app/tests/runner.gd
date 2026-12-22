## Headless test runner. Usage:
##   godot --headless --path apps/patient-app res://tests/runner.tscn
## Exit code 0 = all passed. Runs: script compile check, unit tests, module
## contract checks and an end-to-end smoke test of every module (self-play).
extends Node

const SUITES := [
	"res://tests/test_compile.gd",
	"res://tests/test_block_adapter.gd",
	"res://tests/test_session_engine.gd",
	"res://tests/test_modules.gd",
	"res://tests/test_archive.gd",
	"res://tests/test_speed_wm.gd",
	"res://tests/test_attention.gd",
	"res://tests/test_verbal.gd",
	"res://tests/test_visual.gd",
	"res://tests/test_reasoning.gd",
	"res://tests/test_social.gd",
	"res://tests/test_i18n.gd",
	"res://tests/test_privacy.gd",
	"res://tests/test_demo_hand.gd",
	"res://tests/test_offline_queue.gd",
	"res://tests/test_error_log.gd",
	"res://tests/test_reminders.gd",
	"res://tests/test_access.gd",
	"res://tests/test_consistency.gd",
	"res://tests/test_look.gd",
	"res://tests/test_smoke.gd",
]

var passed := 0
var failed := 0
var _current := ""


func _ready() -> void:
	# Watchdog: a hung test must fail the run, never block CI.
	get_tree().create_timer(600.0, true, false, true).timeout.connect(func():
		printerr("WATCHDOG: tests did not finish in 600 s")
		get_tree().quit(2))
	Store.reset()
	await get_tree().process_frame
	# THELIVU_TESTS=look,consistency runs only suites whose file name contains one of
	# the words (a quick loop while working); CI and tools/check.sh run them all.
	var only := OS.get_environment("THELIVU_TESTS").split(",", false)
	for path in SUITES:
		if not only.is_empty() and not Array(only).any(func(w): return path.get_file().contains(w)):
			continue
		var script: Script = load(path)
		if script == null or not script.can_instantiate():
			_fail("cannot load suite %s" % path)
			continue
		var suite: Node = script.new()
		add_child(suite)
		for m in suite.get_method_list():
			var name: String = m.name
			if not name.begins_with("test_"):
				continue
			_current = "%s::%s" % [path.get_file().get_basename(), name]
			var before := failed
			# A test that waits (await) hands back its paused state; waiting on it runs
			# the test to the end, so its checks are counted as its own, whether or
			# not the suite lists it in is_async().
			var state: Variant = suite.call(name, self)
			if state is Object and (state as Object).get_class() == "GDScriptFunctionState":
				await state.completed
			if failed == before:
				passed += 1
				print("  ok   ", _current)
		suite.queue_free()
	print("\n%d passed, %d failed" % [passed, failed])
	Store.reset()
	get_tree().quit(0 if failed == 0 else 1)


func check(cond: bool, msg: String) -> void:
	if not cond:
		_fail(msg)


func eq(a: Variant, b: Variant, msg := "") -> void:
	if a != b:
		_fail("%s expected %s got %s" % [msg, str(b), str(a)])


func _fail(msg: String) -> void:
	failed += 1
	printerr("  FAIL ", _current, " — ", msg)
