## Unrelated filler activity for delayed-recall tasks (client 4.A "a brief unrelated
## activity"; delays in Domains 4 and 5). Bubbles appear one at a time; tap them.
## Non-verbal on purpose, so it does not rehearse or interfere with verbal material.
## Runs for `seconds` of unpaused time, then emits `finished(taps, shown)`.
## Not scored: it only fills the delay. Timers pause with the game.
class_name FillerTask
extends Control

signal finished(taps: int, shown: int)

var seconds := 20.0
var demo := false
var _taps := 0
var _shown := 0
var _bubble: Button
var _title: Label
var _done := false
var _rng := RandomNumberGenerator.new()


func _ready() -> void:
	_rng.randomize()
	_title = Ui.label(I18n.t("filler.title"), Ui.SIZE_M, Ui.MUTED, true, HORIZONTAL_ALIGNMENT_CENTER)
	_title.set_anchors_and_offsets_preset(PRESET_TOP_WIDE)
	add_child(_title)
	_bubble = Button.new()
	_bubble.custom_minimum_size = Vector2(Ui.s(150), Ui.s(150))
	_bubble.size = _bubble.custom_minimum_size
	_bubble.focus_mode = FOCUS_NONE
	for st in ["normal", "hover", "pressed", "disabled", "focus"]:
		_bubble.add_theme_stylebox_override(st, Ui.box(Color(Ui.TEAL, 0.25), 999, Ui.TEAL, 5))
	_bubble.pressed.connect(_on_tap)
	_bubble.visible = false
	add_child(_bubble)
	get_tree().create_timer(seconds, false).timeout.connect(_finish)
	_next.call_deferred()


func _next() -> void:
	if _done or not is_inside_tree():
		return
	var area := size - _bubble.size
	_bubble.position = Vector2(_rng.randf_range(0, maxf(1.0, area.x)), _rng.randf_range(Ui.s(70), maxf(Ui.s(71), area.y)))
	_bubble.visible = true
	_bubble.scale = Vector2(0.6, 0.6)
	_bubble.pivot_offset = _bubble.size / 2.0
	create_tween().tween_property(_bubble, "scale", Vector2.ONE, 0.2)
	_shown += 1
	if demo:
		get_tree().create_timer(0.8, false).timeout.connect(func():
			if is_inside_tree() and _bubble.visible:
				_on_tap())


func _on_tap() -> void:
	if _done:
		return
	_taps += 1
	_bubble.visible = false
	Sfx.tick()
	get_tree().create_timer(0.5, false).timeout.connect(_next)


func _finish() -> void:
	if _done:
		return
	_done = true
	_bubble.visible = false
	finished.emit(_taps, _shown)
