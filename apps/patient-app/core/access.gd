class_name Access
extends RefCounted
## Names for buttons and controls, for screen readers and the app's own "read
## buttons aloud" mode (GAP G-016).
##
## Why both: Godot 4.5 talks to screen readers (through AccessKit) on Windows,
## macOS and Linux only, not yet to Android's TalkBack. So on the patient's phone
## the app reads aloud itself: with the setting on, every button says its name
## when it is selected. Names are also set as accessibility_name, so the same
## labels reach TalkBack once Godot supports it, and desktop screen readers now.


## What a control is called: its accessibility name, else its own text, else its
## tooltip, else the text of the first label inside it. "" when it has none.
static func name_of(c: Control) -> String:
	if c == null:
		return ""
	if "accessibility_name" in c and str(c.accessibility_name).strip_edges() != "":
		return str(c.accessibility_name).strip_edges()
	if c is Button and (c as Button).text.strip_edges() != "":
		return (c as Button).text.strip_edges()
	if c.tooltip_text.strip_edges() != "":
		return c.tooltip_text.strip_edges()
	for l in c.find_children("*", "Label", true, false):
		if (l as Label).visible and (l as Label).text.strip_edges() != "":
			return (l as Label).text.strip_edges()
	return ""


## Every visible, usable button under root that has no name: the screen-reader check.
static func unnamed_buttons(root: Node) -> Array:
	var out := []
	for b in root.find_children("*", "BaseButton", true, false):
		var c := b as BaseButton
		if c.is_visible_in_tree() and not c.disabled and c.mouse_filter != Control.MOUSE_FILTER_IGNORE and name_of(c) == "":
			out.append(c)
	return out


## Fills accessibility_name from what name_of finds, for buttons that only show an
## icon or a drawing (TalkBack-ready; desktop screen readers today).
static func label_buttons(root: Node) -> void:
	for b in root.find_children("*", "BaseButton", true, false):
		var c := b as Control
		if "accessibility_name" in c and str(c.accessibility_name) == "":
			var n := name_of(c)
			if n != "":
				c.accessibility_name = n
