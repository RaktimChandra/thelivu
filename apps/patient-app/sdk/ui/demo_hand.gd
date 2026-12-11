## The "hand" in instruction demos. Uses a real photograph of a pointing hand
## (res://assets/media/hands/point.*) when one is approved in the media manifest;
## otherwise a soft touch marker. It glides to a target and ripples on tap.
class_name DemoHand
extends Control

const PHOTO := "res://assets/media/hands/point"
## Fingertip position inside the photo, as a fraction of its size.
const TIP := Vector2(0.42, 0.04)

var _ripple := 0.0
var _pos := Vector2(-200, -200)
var _photo: Texture2D
var _tween: Tween
var _queue: Array = []
var _moving := false


func _ready() -> void:
	mouse_filter = MOUSE_FILTER_IGNORE
	Ui.fill(self)
	z_index = 10
	if Media.is_photo(PHOTO) and Media.approved("hands/point"):
		_photo = Media.load_texture(PHOTO)


func move_to(dest: Vector2, dur: float, on_arrive: Callable) -> void:
	glide_to(func() -> Vector2: return dest, dur, on_arrive)


## Glide towards a point that is read again every frame, so the finger follows a
## target that moves or resizes during the glide, and lands exactly on it.
##
## Taps are a queue: a tap asked for while the finger is still on its way to the
## previous one waits until that one has been pressed. (Cancelling the glide in
## flight lost the earlier press on slow frames, and the demo stalled.)
func glide_to(dest: Callable, dur: float, on_arrive: Callable) -> void:
	_queue.append([dest, dur, on_arrive])
	if not _moving:
		_next()


## Forget any queued taps (the screen is being cleared).
func cancel() -> void:
	_queue.clear()
	if _tween and _tween.is_valid():
		_tween.kill()
	_moving = false
	modulate.a = 0.0


func _next() -> void:
	if _queue.is_empty():
		_moving = false
		return
	_moving = true
	var job: Array = _queue.pop_front()
	var dest: Callable = job[0]
	var dur: float = job[1]
	var on_arrive: Callable = job[2]
	if _pos.x < -100:
		_pos = Vector2(size.x * 0.6, size.y + 60)
	var from := _pos
	if _tween and _tween.is_valid():
		_tween.kill()   # only the fade-out of the previous tap, which is cosmetic
	_tween = create_tween()
	var tw := _tween
	# Fade in as it sets off, glide (following the target), tap, then fade out, so
	# between taps the finger never rests over something it is not about to press.
	tw.tween_property(self, "modulate:a", 1.0, 0.12)
	tw.tween_method(func(t: float): _set_pos(from.lerp(dest.call(), t)), 0.0, 1.0, dur) \
		.set_trans(Tween.TRANS_CUBIC).set_ease(Tween.EASE_IN_OUT)
	tw.tween_callback(func():
		_ripple = 0.001
		on_arrive.call()
		if not _queue.is_empty():
			_ripple = 0.0
			queue_redraw()
			_next.call_deferred()   # the next tap leaves straight from here
		else:
			_moving = false)
	tw.tween_method(func(v): _ripple = v; queue_redraw(), 0.001, 1.0, 0.45)
	tw.tween_callback(func(): _ripple = 0.0; queue_redraw())
	tw.tween_property(self, "modulate:a", 0.0, 0.25)


func snap_to(p: Vector2) -> void:
	_set_pos(p)


## The fingertip, in the hand's own (= the module's) coordinates.
func point() -> Vector2:
	return _pos


func _set_pos(v: Vector2) -> void:
	_pos = v
	queue_redraw()


func _draw() -> void:
	var r := float(Ui.s(30))
	if _ripple > 0.0:
		draw_arc(_pos, r + _ripple * r * 1.6, 0, TAU, 48, Color(Ui.TURMERIC, 1.0 - _ripple), 5, true)
	if _photo:
		var h := float(Ui.s(220))
		var w := h * _photo.get_width() / maxf(1.0, _photo.get_height())
		var press := 0.06 if _ripple > 0.0 and _ripple < 0.4 else 0.0
		var sz := Vector2(w, h) * (1.0 - press)
		draw_texture_rect(_photo, Rect2(_pos - sz * TIP, sz), false)
		return
	draw_circle(_pos + Vector2(3, 5), r, Color(0, 0, 0, 0.12))
	draw_circle(_pos, r, Color(Ui.TURMERIC, 0.85))
	draw_arc(_pos, r, 0, TAU, 48, Color.WHITE, 4, true)
