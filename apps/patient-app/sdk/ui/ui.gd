## Design system for the patient app: tokens + small factory helpers.
## One place for colour, type and shape, so every screen and module looks like
## one product (no ad-hoc styling inside modules).
class_name Ui
extends RefCounted

# ---- colour tokens (calm, high-contrast; see docs/design/design-system.md)
const MIST := Color("e8f0ee")
const PAPER := Color("fbfcfb")
const INK := Color("16302b")
const MUTED := Color("4f625d")
const LINE := Color("d2deda")
const TEAL := Color("1e7568")
const TEAL_DARK := Color("165b51")
const TEAL_SOFT := Color("d3eae4")
const TURMERIC := Color("d49a33")
const TURMERIC_SOFT := Color("f6e7c8")
const TURMERIC_DARK := Color("7a4e0a")   # turmeric for text: 6.2:1 on MIST (TURMERIC itself is 2.1:1, fills only)
const NIGHT := Color("152f45")
const SLATE := Color("4f6585")
const SLATE_SOFT := Color("e3e9f3")
const GOOD := Color("2c7a4b")

# ---- type scale (px at 720-wide design viewport)
## How far a finger may move during a tap before it counts as a scroll: 16 dp (32 px
## on the 720 canvas), twice Android's own touch slop, for hands with a tremor (a
## common side effect of antipsychotics). Not scaled with text size: it is about
## the hand, not the text.
const TOUCH_SLOP := 32
const SIZE_XS := 24   # never smaller: captions only (12 dp on a 360 dp phone)
const SIZE_S := 26
const SIZE_M := 30
const SIZE_L := 38
const SIZE_XL := 52
const SIZE_XXL := 72

## Smallest touch target, in design px (48 dp on a 360 dp phone).
const MIN_TAP := 96

const RADIUS := 22
const PAD := 28

static var body_font: Font
static var body_bold: Font
static var display_font: Font
static var scale := 1.0
## True after a key, D-pad or controller press; false after a touch. The focus ring
## and "focus the main button" only make sense for people moving with keys.
static var keyboard_nav := false


## Give `c` keyboard focus when the person navigates with keys, so a tap user never
## sees a ring around a button they did not touch.
static func focus(c: Control) -> void:
	if keyboard_nav and is_instance_valid(c):
		c.grab_focus.call_deferred()


static func s(px: int) -> int:
	return int(round(px * scale))


static func box(bg: Color, radius := RADIUS, border := Color.TRANSPARENT, bw := 0, pad := 0) -> StyleBoxFlat:
	var sb := StyleBoxFlat.new()
	sb.bg_color = bg
	sb.set_corner_radius_all(radius)
	if bw > 0:
		sb.border_color = border
		sb.set_border_width_all(bw)
	sb.set_content_margin_all(pad)
	sb.anti_aliasing = true
	return sb


static func label(text: String, size := SIZE_M, color := INK, bold := false, align := HORIZONTAL_ALIGNMENT_LEFT, wrap := true) -> Label:
	var l := Label.new()
	l.text = text
	l.add_theme_font_size_override("font_size", s(size))
	l.add_theme_color_override("font_color", color)
	if bold and body_bold:
		l.add_theme_font_override("font", body_bold)
	l.horizontal_alignment = align
	if wrap:
		l.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	return l


static func title(text: String, size := SIZE_XL, color := INK, align := HORIZONTAL_ALIGNMENT_LEFT) -> Label:
	var l := label(text, size, color, false, align)
	if display_font:
		l.add_theme_font_override("font", display_font)
	return l


## Buttons: "primary" (teal), "soft" (teal tint), "ghost" (outline), "light" (white on dark),
## "warm" (turmeric tint), "action" (solid turmeric: the one big in-game response button).
static func button(text: String, kind := "primary", size := SIZE_M, min_h := 96, icon_name := "") -> Button:
	var b := Button.new()
	b.text = text
	if icon_name != "":
		b.icon = icon(icon_name)
		b.add_theme_constant_override("icon_max_width", s(int(size * 1.15)))
		b.add_theme_constant_override("h_separation", s(12))
	# never under 48 dp (96 px on the 720 canvas of a 360 dp phone): Android's minimum
	# touch target, and patients may have a tremor from their medication
	b.custom_minimum_size = Vector2(0, s(maxi(min_h, MIN_TAP)))
	b.focus_mode = Control.FOCUS_ALL
	b.add_theme_font_size_override("font_size", s(size))
	if body_bold:
		b.add_theme_font_override("font", body_bold)
	b.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	var bg: Color
	var fg: Color
	var border := Color.TRANSPARENT
	match kind:
		"primary":
			bg = TEAL; fg = Color.WHITE
		"soft":
			bg = TEAL_SOFT; fg = TEAL_DARK
		"ghost":
			bg = PAPER; fg = INK; border = LINE
		"light":
			bg = PAPER; fg = TEAL_DARK
		"warm":
			bg = TURMERIC_SOFT; fg = Color("6a4a0e")
		"action":
			bg = TURMERIC; fg = Color("1a1406")
		_:
			bg = PAPER; fg = INK
	var bw := 3 if border != Color.TRANSPARENT else 0
	b.add_theme_stylebox_override("normal", box(bg, RADIUS, border, bw, 18))
	b.add_theme_stylebox_override("hover", box(bg.lightened(0.06), RADIUS, border, bw, 18))
	b.add_theme_stylebox_override("pressed", box(bg.darkened(0.08), RADIUS, border, bw, 18))
	b.add_theme_stylebox_override("focus", box(Color.TRANSPARENT, RADIUS, TURMERIC, 4, 18))
	b.add_theme_stylebox_override("disabled", box(bg.lerp(MIST, 0.55), RADIUS, border, bw, 18))
	for st in ["font_color", "font_hover_color", "font_pressed_color", "font_focus_color"]:
		b.add_theme_color_override(st, fg)
	b.add_theme_color_override("font_disabled_color", fg.lerp(MIST, 0.4))
	for st in ["icon_normal_color", "icon_hover_color", "icon_pressed_color", "icon_focus_color"]:
		b.add_theme_color_override(st, fg)
	b.set_meta("fit_px", s(size))
	b.resized.connect(fit_button_text.bind(b), CONNECT_DEFERRED)
	return b


## Keep a button's text clear of its edges in every language: when one line is
## nearly as wide as the button, step the size down (to 80% at most), so Tamil or
## Hindi glyphs are never clipped; longer text still wraps onto two lines. It only
## ever shrinks for a given text and width, so it cannot loop with its container.
static func fit_button_text(b: Button) -> void:
	if not is_instance_valid(b) or b.text == "" or b.size.x <= 0.0 or not b.is_inside_tree():
		return
	# A one-line button is as wide as its own text, so it can never clip: leave it.
	if b.autowrap_mode == TextServer.AUTOWRAP_OFF:
		return
	var key := "%s|%d" % [b.text, int(b.size.x)]
	if b.get_meta("fit_key", "") == key:
		return
	b.set_meta("fit_key", key)
	var base_px: int = b.get_meta("fit_px", s(SIZE_M))
	var f := b.get_theme_font("font")
	var avail := b.size.x - s(18) * 2 - s(8)
	if b.icon:
		avail -= b.get_theme_constant("icon_max_width") + b.get_theme_constant("h_separation")
	var px := base_px
	var w := f.get_string_size(b.text, HORIZONTAL_ALIGNMENT_LEFT, -1, px).x
	if w > avail and w < avail * 1.3:
		while px > int(base_px * 0.8) and f.get_string_size(b.text, HORIZONTAL_ALIGNMENT_LEFT, -1, px).x > avail:
			px -= 1
	px = mini(px, b.get_theme_font_size("font_size"))
	if b.get_theme_font_size("font_size") != px:
		b.add_theme_font_size_override("font_size", px)


## White line icon from res://assets/icons (tinted by the control that shows it).
static func icon(name: String) -> Texture2D:
	var p := "res://assets/icons/%s.svg" % name
	if not ResourceLoader.exists(p):
		if not p in Media.missing:
			Media.missing.append(p)
		return null
	return load(p)


## The look of a box while a finger is on it: a little darker, with a teal edge.
## On a phone there is no hover, so this is the only sign that a tap landed.
static func pressed_box(base: StyleBoxFlat) -> StyleBoxFlat:
	var p := base.duplicate() as StyleBoxFlat
	p.bg_color = base.bg_color.darkened(0.08) if base.bg_color.a > 0.0 else Color(TEAL, 0.10)
	p.border_color = TEAL
	p.set_border_width_all(maxi(base.border_width_top, 3))
	return p


static func card(bg := PAPER, pad := PAD, radius := RADIUS, border := LINE) -> PanelContainer:
	var p := PanelContainer.new()
	p.add_theme_stylebox_override("panel", box(bg, radius, border, 2 if border != Color.TRANSPARENT else 0, pad))
	return p


static func vbox(sep := 20) -> VBoxContainer:
	var v := VBoxContainer.new()
	v.add_theme_constant_override("separation", s(sep))
	return v


static func hbox(sep := 16) -> HBoxContainer:
	var h := HBoxContainer.new()
	h.add_theme_constant_override("separation", s(sep))
	return h


static func margin(px := PAD, top := -1, bottom := -1) -> MarginContainer:
	var m := MarginContainer.new()
	m.add_theme_constant_override("margin_left", s(px))
	m.add_theme_constant_override("margin_right", s(px))
	m.add_theme_constant_override("margin_top", s(px if top < 0 else top))
	m.add_theme_constant_override("margin_bottom", s(px if bottom < 0 else bottom))
	return m


## The Thelivu mark (assets/brand, made by tools/brand/make_logo.py), `px` tall.
static func logo(px: int, align := BoxContainer.ALIGNMENT_CENTER) -> Control:
	var row := HBoxContainer.new()
	row.alignment = align
	var t := TextureRect.new()
	t.texture = load("res://assets/brand/logo_256.png")
	t.custom_minimum_size = Vector2(px, px)
	t.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	t.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	t.mouse_filter = Control.MOUSE_FILTER_IGNORE
	row.add_child(t)
	return row


## A name or phrase that starts a line ("an elderly man says:", "From: the tailor")
## gets a capital first letter. Scripts without capitals are left as they are.
static func sentence_start(t: String) -> String:
	return t if t == "" else t.substr(0, 1).to_upper() + t.substr(1)


## The play area of a 360 dp phone in design pixels (720 less the page margins).
const PLAY_W := 664
## The play area's height on a short 16:9 phone (720 x 1280 less the top bar and margins).
const PLAY_H := 1100


## A board or grid size that follows the text-size setting but never grows past
## what fits: `n` items of `px` design pixels with `gap` between them, across
## PLAY_W less `inset` (a frame's padding, a scroll bar). Fonts still grow; only the
## board stops at the phone's width.
static func fit(px: int, n := 1, gap := 0, inset := 0) -> int:
	# 10 px are kept for the play area's scroll bar, which shows when it cannot fit.
	return mini(s(px), int(floor(float(PLAY_W - 10 - s(inset) - s(gap) * (n - 1)) / float(n))))


## Columns for `n` items, at most `max_cols` a row, with rows as even as possible.
static func balanced_columns(n: int, max_cols: int) -> int:
	if n <= max_cols:
		return maxi(n, 1)
	var rows := ceili(float(n) / float(max_cols))
	return ceili(float(n) / float(rows))


static func spacer(expand := true, h := 0) -> Control:
	var c := Control.new()
	if expand:
		c.size_flags_vertical = Control.SIZE_EXPAND_FILL
	c.custom_minimum_size = Vector2(0, h)
	return c


static func fill(c: Control) -> Control:
	c.set_anchors_preset(Control.PRESET_FULL_RECT)
	return c


## Keep a control's own size (used for scaled previews).
static func fill_none(c: Control) -> Control:
	c.set_anchors_preset(Control.PRESET_TOP_LEFT, true)
	return c
