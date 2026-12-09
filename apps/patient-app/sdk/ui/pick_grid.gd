## Multi-select answer grid for recognition tasks (Domains 4 and 5): tap cards to
## choose them, tap again to un-choose, then Done. Items: [{id, texture?, text?, tint?}].
## Emits `submitted(chosen_ids)`. `reveal(correct_ids)` outlines the right answers.
class_name PickGrid
extends VBoxContainer

signal submitted(chosen: Array)

var columns := 3
var cell := 180
var _grid: GridContainer
var _done: Button
var _buttons := {}
var _chosen := {}
var _locked := false


func setup(items: Array, done_text: String) -> void:
	add_theme_constant_override("separation", Ui.s(14))
	alignment = BoxContainer.ALIGNMENT_CENTER
	var cc := CenterContainer.new()
	add_child(cc)
	_grid = GridContainer.new()
	_grid.columns = columns
	_grid.add_theme_constant_override("h_separation", Ui.s(12))
	_grid.add_theme_constant_override("v_separation", Ui.s(12))
	cc.add_child(_grid)
	for it in items:
		var b := Button.new()
		b.custom_minimum_size = Vector2(Ui.s(cell), Ui.s(cell) if it.has("texture") else Ui.s(96))
		var v := Ui.vbox(4)
		Ui.fill(v)
		v.alignment = BoxContainer.ALIGNMENT_CENTER
		v.mouse_filter = MOUSE_FILTER_IGNORE
		b.add_child(v)
		if it.has("texture"):
			var t := TextureRect.new()
			t.texture = it.texture
			t.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
			t.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
			t.size_flags_vertical = SIZE_EXPAND_FILL
			t.custom_minimum_size = Vector2(0, Ui.s(cell) * 0.5)
			t.mouse_filter = MOUSE_FILTER_IGNORE
			if it.has("tint"):
				t.modulate = it.tint
			v.add_child(t)
		if it.has("text"):
			var l := Ui.label(str(it.text), Ui.SIZE_S, Ui.INK, true, HORIZONTAL_ALIGNMENT_CENTER)
			l.mouse_filter = MOUSE_FILTER_IGNORE
			v.add_child(l)
		var id = it.id
		b.pressed.connect(func(): _toggle(id))
		_style(b, false)
		_grid.add_child(b)
		_buttons[id] = b
	_done = Ui.button(done_text, "primary", Ui.SIZE_L, 110, "check")
	_done.pressed.connect(_submit)
	add_child(_done)


func button(id) -> Button:
	return _buttons.get(id)


func done_button() -> Button:
	return _done


func set_demo(on: bool) -> void:
	for b in _buttons.values():
		b.focus_mode = FOCUS_NONE if on else FOCUS_ALL
	_done.focus_mode = FOCUS_NONE if on else FOCUS_ALL


func _toggle(id) -> void:
	if _locked:
		return
	_chosen[id] = not bool(_chosen.get(id, false))
	_style(_buttons[id], _chosen[id])


func _submit() -> void:
	if _locked:
		return
	_locked = true
	_done.disabled = true
	var out := []
	for id in _chosen:
		if _chosen[id]:
			out.append(id)
	submitted.emit(out)


func reveal(correct: Array) -> void:
	for id in _buttons:
		var b: Button = _buttons[id]
		b.disabled = true
		var pick := bool(_chosen.get(id, false))
		var col := Ui.GOOD if id in correct else (Ui.SLATE if pick else Ui.LINE)
		var bg := Color(col, 0.15) if (id in correct or pick) else Ui.PAPER
		for st in ["normal", "disabled"]:
			b.add_theme_stylebox_override(st, Ui.box(bg, 18, col, 5 if (id in correct or pick) else 2))


func _style(b: Button, on: bool) -> void:
	var bg := Color(Ui.TEAL, 0.14) if on else Ui.PAPER
	var edge := Ui.TEAL if on else Ui.LINE
	for st in ["normal", "hover", "pressed", "disabled"]:
		b.add_theme_stylebox_override(st, Ui.box(bg, 18, edge, 5 if on else 2))
	b.add_theme_stylebox_override("focus", Ui.box(Color.TRANSPARENT, 18, Ui.TURMERIC, 4))
