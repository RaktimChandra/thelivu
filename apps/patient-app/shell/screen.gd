## Base class for app screens: consistent page frame, top bar, scrolling body
## and bottom tab bar. Screens override build().
class_name Screen
extends Control

var screen_name := ""
var params: Dictionary = {}
var body: VBoxContainer
## The top bar's title (null when the page has no top bar).
var title_label: Label
var _page_root: VBoxContainer
var _page_scroll: ScrollContainer
## Empty space at the bottom of the page as tall as the on-screen keyboard, so the
## page (and its footer or tabs) ends above the keyboard instead of under it.
var _kb_pad: Control
var _kb_shown := 0.0
var _kb_focus: Control
var _kb_view_h := 0.0
## Tests stand in for the keyboard with these; -1 reads the real one.
static var keyboard_override := -1.0     # how much of the window it covers (canvas units)
static var keyboard_up_override := -1    # 1 up, 0 down


## Whether Android's on-screen keyboard is open.
static func keyboard_is_up() -> bool:
	if keyboard_up_override >= 0:
		return keyboard_up_override == 1
	return DisplayServer.has_feature(DisplayServer.FEATURE_VIRTUAL_KEYBOARD) and DisplayServer.virtual_keyboard_get_height() > 0


func build() -> void:
	pass


func leave() -> void:
	pass


## Called when the app goes to the background. Screens with timed work override it.
func on_app_paused() -> void:
	pass


func on_back() -> void:
	if screen_name != "home":
		App.go("home")


## Standard page: optional top bar + scrollable body (+ optional tabs).
func page(title_text := "", back := false, tabs := false) -> VBoxContainer:
	var root := Ui.vbox(0)
	Ui.fill(root)
	add_child(root)
	_page_root = root
	if title_text != "" or back:
		var bar := Ui.margin(Ui.PAD, 22, 6)
		var h := Ui.hbox(12)
		bar.add_child(h)
		if back:
			var b := Ui.button("", "ghost", Ui.SIZE_XL, Ui.MIN_TAP, "back")
			b.custom_minimum_size.x = Ui.s(Ui.MIN_TAP)   # a square, 48 dp each way
			b.tooltip_text = I18n.t("common.back")
			b.pressed.connect(on_back)
			h.add_child(b)
		var t := Ui.title(title_text, Ui.SIZE_L)
		title_label = t
		t.size_flags_horizontal = SIZE_EXPAND_FILL
		t.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		h.add_child(t)
		root.add_child(bar)
	var scroll := ScrollContainer.new()
	scroll.size_flags_vertical = SIZE_EXPAND_FILL
	scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	root.add_child(scroll)
	_page_scroll = scroll
	var m := Ui.margin(Ui.PAD, 12, 32)
	m.size_flags_horizontal = SIZE_EXPAND_FILL
	scroll.add_child(m)
	body = Ui.vbox(22)
	body.size_flags_horizontal = SIZE_EXPAND_FILL
	m.add_child(body)
	if tabs:
		root.add_child(_tab_bar())
	return body


## How much of the page the on-screen keyboard covers, in canvas units (the app
## draws on a 720-wide canvas scaled to the phone; the keyboard reports physical
## pixels). 0 when hidden. Godot 4.5 already shrinks its window above the keyboard
## on many phones (adjustResize; changed in 4.6), so only the part of the keyboard
## that still overlaps the window counts, or the page would leave a second,
## keyboard-high gap.
func keyboard_height() -> float:
	if keyboard_override >= 0.0:
		return keyboard_override
	if not DisplayServer.has_feature(DisplayServer.FEATURE_VIRTUAL_KEYBOARD):
		return 0.0
	var px := DisplayServer.virtual_keyboard_get_height()
	var win := DisplayServer.window_get_size().y
	if px <= 0 or win <= 0:
		return 0.0
	var overlap := px - (DisplayServer.screen_get_size().y - win)   # what the window does not already leave free
	if overlap <= 0:
		return 0.0
	return (overlap * get_viewport().get_visible_rect().size.y / float(win)) + Ui.s(24)   # and air above it


## Where the keyboard still covers the window, a field low on the page (the PIN,
## the server address) would be typed into blind. While a text field has focus and
## the keyboard is up, the page stops above the keyboard, and the field is
## scrolled into view either way (a shrunken window can also hide it).
func _process(_delta: float) -> void:
	if _page_root == null:
		return
	var focus := get_viewport().gui_get_focus_owner()
	var typing := focus is LineEdit or focus is TextEdit
	var h := keyboard_height() if typing else 0.0
	var view_h := get_viewport().get_visible_rect().size.y
	var changed := (typing and focus != _kb_focus) or not is_equal_approx(view_h, _kb_view_h) or not is_equal_approx(h, _kb_shown)
	_kb_focus = focus if typing else null
	_kb_view_h = view_h
	if not changed:
		return
	if not is_equal_approx(h, _kb_shown):
		_kb_shown = h
		if _kb_pad == null:
			_kb_pad = Control.new()
			_kb_pad.mouse_filter = MOUSE_FILTER_IGNORE
			_page_root.add_child(_kb_pad)
		_page_root.move_child(_kb_pad, -1)
		_kb_pad.custom_minimum_size.y = h
	if typing and _page_scroll != null and _page_scroll.is_ancestor_of(focus):
		_reveal.call_deferred(focus)


func _reveal(c: Control) -> void:
	await get_tree().process_frame   # the page has to shrink first
	if is_instance_valid(c) and is_instance_valid(_page_scroll) and _page_scroll.is_ancestor_of(c):
		_page_scroll.ensure_control_visible(c)


## A strip under the scrolling body that never scrolls away: for the one action the
## page is for (Start), so it is on screen however short the phone and however
## large the text. Call after page().
func footer() -> VBoxContainer:
	var p := PanelContainer.new()
	p.add_theme_stylebox_override("panel", Ui.box(Ui.PAPER, 0, Ui.LINE, 0))
	var line := ColorRect.new()
	line.color = Ui.LINE
	line.custom_minimum_size.y = 2
	var m := Ui.margin(Ui.PAD, 16, 20)
	var v := Ui.vbox(12)
	m.add_child(v)
	p.add_child(m)
	_page_root.add_child(line)
	_page_root.move_child(line, _page_scroll.get_index() + 1)
	_page_root.add_child(p)
	_page_root.move_child(p, line.get_index() + 1)
	return v


func _tab_bar() -> Control:
	var p := PanelContainer.new()
	p.add_theme_stylebox_override("panel", Ui.box(Ui.PAPER, 0, Ui.LINE, 0, 10))
	var h := Ui.hbox(0)
	p.add_child(h)
	var tabs: Array[Button] = []
	for t in [["home", "nav.home", "home"], ["library", "nav.activities", "grid"], ["progress", "nav.progress", "progress"], ["settings", "nav.settings", "settings"]]:
		var active: bool = t[0] == screen_name
		var b := Button.new()
		b.text = I18n.t(t[1])
		b.icon = Ui.icon(t[2])
		b.icon_alignment = HORIZONTAL_ALIGNMENT_CENTER
		b.vertical_icon_alignment = VERTICAL_ALIGNMENT_TOP
		b.add_theme_constant_override("icon_max_width", Ui.s(40))
		b.flat = true
		b.size_flags_horizontal = SIZE_EXPAND_FILL
		b.clip_text = true   # four equal tabs; tab_label_px() keeps every label inside its tab
		b.custom_minimum_size.y = Ui.s(104)
		var col := Ui.TEAL if active else Ui.MUTED
		for st in ["font_color", "font_hover_color", "font_pressed_color", "font_focus_color", "icon_normal_color", "icon_hover_color", "icon_pressed_color", "icon_focus_color"]:
			b.add_theme_color_override(st, col)
		if active and Ui.body_bold:
			b.add_theme_font_override("font", Ui.body_bold)
		var dest: String = t[0]
		b.pressed.connect(func(): App.go(dest))
		h.add_child(b)
		tabs.append(b)
	var px := tab_label_px(tabs.map(func(b: Button) -> String: return b.text))
	for b in tabs:
		b.add_theme_font_size_override("font_size", px)
	return p


## One size for all four tab labels: the chosen text size, stepped down only as far
## as the longest label needs to fit a quarter of the 720 canvas, and never below
## the caption floor (Ui.SIZE_XS). Measured in bold, the active tab's face.
static func tab_label_px(labels: Array) -> int:
	var f: Font = Ui.body_bold if Ui.body_bold else ThemeDB.fallback_font
	var avail := 720.0 / 4.0 - 8.0 - 10.0   # the flat button's own margins, and air
	var px := Ui.s(Ui.SIZE_XS)
	while px > Ui.SIZE_XS and labels.any(func(l: String) -> bool: return f.get_string_size(l, HORIZONTAL_ALIGNMENT_LEFT, -1, px).x > avail):
		px -= 1
	return px


func not_well_button(context: String) -> Button:
	var b := Ui.button(I18n.t("safety.button"), "ghost", Ui.SIZE_S, 84, "heart")
	b.add_theme_stylebox_override("normal", Ui.box(Ui.SLATE_SOFT, Ui.RADIUS, Color("c9d6e6"), 2, 14))
	for st in ["font_color", "font_hover_color", "font_pressed_color", "icon_normal_color", "icon_hover_color", "icon_pressed_color", "icon_focus_color"]:
		b.add_theme_color_override(st, Ui.SLATE)
	b.pressed.connect(func(): Bus.safety_requested.emit(context))
	return b
