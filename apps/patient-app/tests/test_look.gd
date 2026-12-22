## How the app looks and responds, measured: text contrast against its real
## background, and (below) touch targets and press feedback. Every screen and the
## instructions and first trial of every game. WCAG 2.2: 4.5:1 for text, 3:1 for
## large text (24 dp, or 18.7 dp bold; the design canvas is 2 px per dp).
extends Node

signal done

var _async := {"test_every_view_contrast_targets_and_press": true, "test_android_back_everywhere": true, "test_every_game_runs_smoothly": true}

const SCREENS := ["language", "signin", "home", "library", "progress", "settings", "safety",
	"session_done", "readiness", "daily_life", "privacy", "credits"]


## Wait until screen changes and fades have finished: they run in real time, so a
## fixed number of frames is too short on a fast machine and catches text half
## faded in.
func _settle() -> void:
	await get_tree().create_timer(0.45).timeout   # the fade is 0.22 s (shell/main.gd)


func is_async(name: String) -> bool:
	return _async.has(name)


## WCAG relative luminance and contrast ratio.
static func luminance(c: Color) -> float:
	var ch := func(v: float) -> float:
		return v / 12.92 if v <= 0.03928 else pow((v + 0.055) / 1.055, 2.4)
	return 0.2126 * ch.call(c.r) + 0.7152 * ch.call(c.g) + 0.0722 * ch.call(c.b)


static func contrast(a: Color, b: Color) -> float:
	var la := luminance(a)
	var lb := luminance(b)
	return (maxf(la, lb) + 0.05) / (minf(la, lb) + 0.05)


static func over(top: Color, under: Color) -> Color:
	return Color(lerpf(under.r, top.r, top.a), lerpf(under.g, top.g, top.a), lerpf(under.b, top.b, top.a), 1.0)


## The fill a control draws behind its children, or a transparent colour.
static func _fill(n: Node) -> Color:
	var sb: StyleBox = null
	if n is Button:
		var b := n as Button
		if b.flat:
			return Color(0, 0, 0, 0)
		sb = b.get_theme_stylebox("disabled" if b.disabled else "normal")
	elif n is Label:
		sb = (n as Label).get_theme_stylebox("normal")
	elif n is PanelContainer or n is Panel:
		sb = (n as Control).get_theme_stylebox("panel")
	elif n is ColorRect:
		return (n as ColorRect).color
	if sb is StyleBoxFlat and (sb as StyleBoxFlat).draw_center:
		return (sb as StyleBoxFlat).bg_color
	return Color(0, 0, 0, 0)


## What is really behind a control: its own and its ancestors' fills, blended
## over the window's clear colour.
static func background(c: Control) -> Color:
	var layers := []
	var n: Node = c
	while n != null:
		if n is CanvasItem:
			var f := _fill(n)
			if f.a > 0.0:
				layers.append(f)
				if f.a >= 0.999:
					break
		n = n.get_parent()
	var col: Color = ProjectSettings.get_setting("rendering/environment/defaults/default_clear_color", Ui.MIST)
	for i in range(layers.size() - 1, -1, -1):
		col = over(layers[i], col)
	return col


static func _alpha(c: CanvasItem) -> float:
	var a := c.self_modulate.a
	var n: Node = c
	while n != null:
		if n is CanvasItem:
			a *= (n as CanvasItem).modulate.a
		n = n.get_parent()
	return a


## True for text WCAG exempts: a disabled button, or anything inside one, or
## inside a dimmed (used, inactive) card.
static func _inactive(c: Control) -> bool:
	var n: Node = c
	while n != null:
		if n is BaseButton and (n as BaseButton).disabled:
			return true
		n = n.get_parent()
	return _alpha(c) < 0.95


## Every piece of visible text under root that is below its contrast minimum.
static func low_contrast(root: Node) -> Array:
	var out := []
	for x in root.find_children("*", "Control", true, false):
		var c := x as Control
		var text := ""
		var col: Color
		if c is Label:
			text = (c as Label).text
			col = c.get_theme_color("font_color")
		elif c is Button:
			text = (c as Button).text
			col = c.get_theme_color("font_color")
		else:
			continue
		if text.strip_edges() == "" or not c.is_visible_in_tree() or _inactive(c):
			continue
		checked += 1
		var px: int = c.get_theme_font_size("font_size")
		var f: Font = c.get_theme_font("font")
		var bold := f != null and (f.get_font_name().contains("Bold") or f.get_font_style_name().contains("Bold") or f.get_font_style_name().contains("SemiBold") or f == Ui.display_font)
		var large := px >= 48 or (bold and px >= 38)
		var need := 3.0 if large else 4.5
		var bg := background(c)
		var fg := over(Color(col.r, col.g, col.b, col.a * _alpha(c)), bg)
		var r := contrast(fg, bg)
		if r < need:
			out.append("'%s' %.2f:1 (needs %.1f; text #%s on #%s, %d px)" % [text.substr(0, 30).replace("\n", " "), r, need, fg.to_html(false), bg.to_html(false), px])
	return out


func test_contrast_maths(t) -> void:
	t.check(absf(contrast(Color.BLACK, Color.WHITE) - 21.0) < 0.01, "black on white is 21:1")
	t.check(absf(contrast(Color.WHITE, Color.WHITE) - 1.0) < 0.001, "white on white is 1:1")
	# the palette's main pairs
	for pair in [[Ui.INK, Ui.MIST], [Ui.INK, Ui.PAPER], [Ui.MUTED, Ui.MIST], [Ui.MUTED, Ui.PAPER],
			[Color.WHITE, Ui.TEAL], [Ui.TEAL_DARK, Ui.TEAL_SOFT], [Ui.TEAL_DARK, Ui.PAPER], [Ui.SLATE, Ui.SLATE_SOFT]]:
		t.check(contrast(pair[0], pair[1]) >= 4.5, "#%s on #%s: %.2f:1" % [pair[0].to_html(false), pair[1].to_html(false), contrast(pair[0], pair[1])])


func test_contrast_check_catches_faint_text(t) -> void:
	var card := PanelContainer.new()
	card.add_theme_stylebox_override("panel", Ui.box(Ui.TEAL_SOFT))
	var l := Label.new()
	l.text = "faint"
	l.add_theme_color_override("font_color", Ui.LINE)
	card.add_child(l)
	add_child(card)
	var bad := low_contrast(card)
	t.check(bad.size() == 1, "a light-grey label on soft teal is caught")
	var ok := Label.new()
	ok.text = "fine"
	ok.add_theme_color_override("font_color", Ui.INK)
	card.add_child(ok)
	t.check(low_contrast(card).size() == 1, "dark ink on soft teal passes")
	card.queue_free()


## Feedback after a tap is coloured by meaning (right, not quite, something
## changed): each colour games use must stay readable on the feedback line.
func test_feedback_colours_are_readable(t) -> void:
	var m = Modules.all(true)[0]
	var g: GameModule = Modules.instantiate(m.id)
	g.setup(GameContext.create(m.id, false, App.module_theme(m.id)))
	add_child(g)
	g.start()
	for col in [Ui.MUTED, Ui.GOOD, Ui.SLATE, Ui.TURMERIC_DARK, Ui.TEAL_DARK, Ui.INK]:
		g.say("Plan changed: the bank now opens at 11:00", col)
		g.feedback.modulate.a = 1.0
		var bad := low_contrast(g.feedback)
		t.check(bad.is_empty(), "feedback in #%s: %s" % [col.to_html(false), "; ".join(bad)])
	# and every say() in the games uses one of those colours, never a fill colour
	for f in _gd_files("res://modules"):
		var src := FileAccess.get_file_as_string(f)
		for bad_col in ["Ui.TURMERIC)", "Ui.TEAL)", "Ui.LINE)", "Ui.TURMERIC_SOFT)", "Ui.TEAL_SOFT)"]:
			t.check(not src.contains("say(") or not _say_uses(src, bad_col), "%s: say() with %s (a fill colour, too light for text)" % [f.get_file(), bad_col])
	g.queue_free()


static func _say_uses(src: String, col: String) -> bool:
	for line in src.split("\n"):
		if line.contains("say(") and line.contains(col):
			return true
	return false


static func _gd_files(dir: String) -> Array:
	var out := []
	var d := DirAccess.open(dir)
	if d == null:
		return out
	for sub in d.get_directories():
		out.append_array(_gd_files(dir.path_join(sub)))
	for f in d.get_files():
		if f.ends_with(".gd"):
			out.append(dir.path_join(f))
	return out


static var checked := 0


## Every control a patient can tap is at least 48 x 48 dp (96 px on the design
## canvas of a 360 dp phone; Android's minimum): fingers that shake or are unsure
## need room.
static func small_targets(root: Node, limit: float) -> Array:
	var out := []
	for x in root.find_children("*", "BaseButton", true, false):
		var b := x as BaseButton
		if not b.is_visible_in_tree() or b.disabled or b.mouse_filter == Control.MOUSE_FILTER_IGNORE:
			continue
		var r := b.get_global_rect()
		var sc := b.get_global_transform().get_scale()
		var w := r.size.x * sc.x
		var h := r.size.y * sc.y
		# demo previews are drawn shrunk inside the instructions card and are not tapped
		if sc.x < 0.99:
			continue
		if w < limit or h < limit:
			out.append("%s '%s' %dx%d" % [b.get_class(), Access.name_of(b).substr(0, 24), int(w), int(h)])
	return out


## Android Back never strands the patient: on a page it goes back (to Home, or to
## Settings from Credits); in a game it
## pauses (it never drops a game in progress); on Home it asks for a second press.
func test_android_back_everywhere(t) -> void:
	Store.reset()
	App.prepare_demo_profile("en")
	var main: Control = load("res://shell/boot.tscn").instantiate()
	get_tree().root.add_child(main)
	await _settle()
	# credits is opened from settings, so Back returns there
	for pair in [["library", "home"], ["progress", "home"], ["settings", "home"], ["safety", "home"], ["daily_life", "home"], ["credits", "settings"]]:
		App.go(pair[0])
		await _settle()
		main._notification(NOTIFICATION_WM_GO_BACK_REQUEST)
		await _settle()
		t.check(str(main._current.screen_name) == pair[1], "Back on %s goes to %s (now on %s)" % [pair[0], pair[1], main._current.screen_name])
	for m in Modules.all(true):
		App.go("game", {"module_id": m.id, "level": 1})
		await _settle()
		var g: Node = main._current
		if g.has_method("_begin") and str(g.get("_phase")) != "play":
			g._begin(false)
			await _settle()
		main._notification(NOTIFICATION_WM_GO_BACK_REQUEST)
		await get_tree().process_frame
		t.check(main._current == g and get_tree().paused and g.get("_pause_layer") != null, "%s: Back during play pauses the game" % m.id)
		get_tree().paused = false
		if g.get("_pause_layer"):
			g._pause(false)
	App.go("home")
	await _settle()
	main._notification(NOTIFICATION_WM_GO_BACK_REQUEST)
	await get_tree().process_frame
	t.check(str(main._current.screen_name) == "home", "one Back on Home stays (a second within 2 s closes)")
	main.queue_free()
	await get_tree().process_frame
	done.emit()


## On a phone there is no hover: the only sign a tap landed is the pressed look.
## Every button must change visibly when pressed (its fill or its border).
static func _look(b: Button, state: String) -> String:
	var sb := b.get_theme_stylebox(state)
	if sb is StyleBoxFlat:
		var f := sb as StyleBoxFlat
		return "%s|%s|%d|%s" % [f.bg_color.to_html(), f.border_color.to_html(), f.border_width_top, str(f.draw_center)]
	return str(sb.get_class()) if sb else "none"


static func no_press_look(root: Node) -> Array:
	var out := []
	for x in root.find_children("*", "Button", true, false):
		var b := x as Button
		if not b.is_visible_in_tree() or b.disabled or b.mouse_filter == Control.MOUSE_FILTER_IGNORE:
			continue
		if _look(b, "pressed") == _look(b, "normal"):
			out.append("'%s'" % Access.name_of(b).substr(0, 30))
	return out


## One walk through every screen and the instructions and first trial of every
## game, from the demo patient (the same start on every run), checking at each:
## text contrast, touch-target size and the pressed look.
func test_every_view_contrast_targets_and_press(t) -> void:
	checked = 0
	Store.reset()
	App.prepare_demo_profile("en")
	var main: Control = load("res://shell/boot.tscn").instantiate()
	get_tree().root.add_child(main)
	await _settle()
	var look := func(where: String, root: Node) -> void:
		var bad := low_contrast(root)
		t.check(bad.is_empty(), "%s: low contrast: %s" % [where, "; ".join(bad)])
		bad = small_targets(root, 95.5)
		t.check(bad.is_empty(), "%s: too small to tap: %s" % [where, "; ".join(bad)])
		bad = no_press_look(root)
		t.check(bad.is_empty(), "%s: no pressed look: %s" % [where, ", ".join(bad)])
	for s in SCREENS:
		App.go(s)
		await _settle()
		look.call("screen " + s, main._current)
	for m in Modules.all(true):
		App.go("game", {"module_id": m.id, "level": 1})
		await _settle()
		var g: Node = main._current
		look.call(m.id + " instructions", g)
		if g.has_method("_begin") and str(g.get("_phase")) != "play":
			g._begin(false)
			await _settle()
			look.call(m.id + " first trial", g)
	print("  contrast: %d pieces of text checked" % checked)
	t.check(Media.missing.is_empty(), "every picture and icon asked for exists: missing %s" % str(Media.missing))
	t.check(checked > 750, "the check saw the app's text (%d)" % checked)
	App.go("home")
	await get_tree().process_frame
	main.queue_free()
	await get_tree().process_frame
	done.emit()


## Smoothness: each game plays itself at normal speed for 1.5 s (its first trial
## laid out and running), and the real time between frames is measured. On this
## machine a frame is about 7 ms; a hitch shows as a longer gap. Phones are several
## times slower, so the budget here is well under the 16.7 ms of 60 frames a second.
## (Godot's per-frame process-time monitor is not used: headless, it reported
## 90 ms spikes in frames that took 8 ms.)
func test_every_game_runs_smoothly(t) -> void:
	Store.reset()
	App.prepare_demo_profile("en")
	var worst := ["", 0.0]
	for m in Modules.all(true):
		var g := Modules.instantiate(m.id)
		var holder := Control.new()
		holder.size = Vector2(720, 1100)
		get_tree().root.add_child(holder)
		holder.add_child(g)
		g.setup(GameContext.create(m.id, false))
		g.play_demo(holder)
		await get_tree().process_frame
		await get_tree().process_frame   # creating the game is the screen change, not play
		var gaps: Array[float] = []
		var t0 := Time.get_ticks_usec()
		var start := Time.get_ticks_msec()
		while Time.get_ticks_msec() - start < 1500:
			await get_tree().process_frame
			var t1 := Time.get_ticks_usec()
			gaps.append((t1 - t0) / 1000.0)
			t0 = t1
		gaps.sort()
		var p99 := gaps[int(gaps.size() * 0.99)]
		if gaps[-1] > worst[1]:
			worst = [m.id, gaps[-1]]
		t.check(p99 < 12.0 and gaps[-1] < 40.0, "%s: frames 99%% under %.1f ms, slowest %.1f ms (budget 12 and 40 here)" % [m.id, p99, gaps[-1]])
		holder.queue_free()
		await get_tree().process_frame
	print("  smoothness: slowest frame %.1f ms (%s)" % [worst[1], worst[0]])
	done.emit()
