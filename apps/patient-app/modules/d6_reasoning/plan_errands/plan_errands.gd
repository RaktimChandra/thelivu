## Task 6.A · Plan the Errands (client spec 1 Dec 2026, Reasoning and problem solving).
## Primary target: planning under constraints.
##
## Several places to visit in one morning. Each visit takes one hour, starting at
## 9:00. Opening times (and at higher levels, an order rule such as "bank before
## market: you need cash") are always on screen; the client asks to keep all
## relevant information visible so memory does not drive performance. The patient
## taps the places in the order they would visit them, then checks the plan.
## Any order that satisfies every condition is right; there is no single answer.
## No time limit (client design boundary).
##
## Difficulty, one variable per step (order in module.json):
##   stops        2 -> 3 -> 4                     ("few stops" -> "more stops")
##   constraints  1 -> 2  (two conditions that interact: only a few orders work)
##   change       0 -> 1  after a working plan, one condition changes and the plan
##                        must be revised ("revise the plan after one condition changes")
extends GameModule

const START_H := 9
const MAX_REVISIONS := 2

var _places: Array = []          # theme pool
var _title: Label
var _area: VBoxContainer
var _puzzle: Dictionary = {}     # {stops: [idx], hours: {idx: [open, close]}, deps: [[a, b]]}
var _plan: Array = []
var _slots: Array = []
var _pick_btns := {}
var _info: VBoxContainer
var _hours_lbls := {}
var _cards := {}            # place -> its card (button and words stacked)
var _check_btn: Button
var _undo_btn: Button
var _fails := 0
var _changed := false
var _first_ratio := -1.0
var _st := {"undos": 0, "fails": 0, "first_valid": 0, "plans": 0, "ratio_sum": 0.0}


func _build() -> void:
	_places = ctx.theme.get_value("places", [])
	set_prompt("")
	_title = prompt   # the shared heading row: same place and style in every game
	_area = Ui.vbox(8)
	_area.size_flags_vertical = SIZE_EXPAND_FILL
	stage.add_child(_area)


func _name(i: int) -> String:
	return ctx.theme.localized(_places[i].name)


static func hour_label(h: int) -> String:
	return "%d:00" % (h if h <= 12 else h - 12)


func _hours_text(i: int) -> String:
	var hr: Array = _puzzle.hours.get(i, [START_H, 17])
	if int(hr[0]) > START_H:
		return ctx.t("opens_at", {"t": hour_label(int(hr[0]))})
	if int(hr[1]) < 17:
		return ctx.t("closes_at", {"t": hour_label(int(hr[1]))})
	return ctx.t("open_all_day")


func _present_trial(_lv: int, p: Dictionary, _i: int) -> void:
	_puzzle = make_puzzle(ctx.rng, _places.size(), int(p.stops), int(p.constraints))
	_plan = []
	_fails = 0
	_changed = false
	_first_ratio = -1.0
	for c in _area.get_children():
		c.queue_free()
	_title.text = ctx.t("plan_title")
	# The rules of the morning: when you leave, and any order rule. Each place's
	# opening times are on its own card below, so every condition stays on screen
	# (client: information always visible, so memory does not drive performance).
	_info = Ui.vbox(4)
	var info_card := Ui.card(Ui.PAPER, 10, 18, Ui.LINE)
	info_card.add_child(_info)
	_area.add_child(info_card)
	_fill_info()
	var tl := Ui.vbox(4)
	_slots = []
	for k in _puzzle.stops.size():
		var row := Ui.hbox(10)
		var tlab := Ui.label(hour_label(START_H + k), Ui.SIZE_S, Ui.MUTED, true)
		tlab.custom_minimum_size.x = Ui.s(96)
		tlab.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		row.add_child(tlab)
		var slot := Ui.label(ctx.t("empty_slot"), Ui.SIZE_S, Ui.MUTED, true)
		slot.size_flags_horizontal = SIZE_EXPAND_FILL
		slot.custom_minimum_size.y = Ui.s(52)
		slot.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		slot.add_theme_stylebox_override("normal", _slot_box(Ui.MIST, Ui.LINE, 2))
		row.add_child(slot)
		tl.add_child(row)
		_slots.append(slot)
	_area.add_child(tl)
	# One card per place: tap it to add the next stop.
	var n: int = _puzzle.stops.size()
	var grid := GridContainer.new()
	grid.columns = _card_columns(n)
	grid.add_theme_constant_override("h_separation", Ui.s(10))
	grid.add_theme_constant_override("v_separation", Ui.s(10))
	_pick_btns = {}
	_hours_lbls = {}
	_cards = {}
	for idx in _puzzle.stops:
		var b := _place_card(int(idx))
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		b.pressed.connect(_on_pick.bind(int(idx)))
		grid.add_child(_cards[int(idx)])
		_pick_btns[int(idx)] = b
	_area.add_child(grid)
	var row2 := Ui.hbox(12)
	_undo_btn = Ui.button(I18n.t("common.undo"), "ghost", Ui.SIZE_M, 96, "back")
	_check_btn = Ui.button(ctx.t("check_plan"), "primary", Ui.SIZE_M, 96, "check")
	for b in [_undo_btn, _check_btn]:
		b.size_flags_horizontal = SIZE_EXPAND_FILL
		b.focus_mode = FOCUS_NONE if demo else FOCUS_ALL
		row2.add_child(b)
	_check_btn.size_flags_stretch_ratio = 1.6   # the longer label (Tamil, Hindi) keeps to one line
	_undo_btn.pressed.connect(_on_undo)
	_check_btn.pressed.connect(_on_check)
	_area.add_child(row2)
	_refresh()
	mark_onset()
	if demo:
		_demo_plan()


func _demo_plan() -> void:
	var sol: Array = solutions(_puzzle, 1)[0]
	var d := 1.2
	for idx in sol:
		after(d, func(): demo_tap(_pick_btns[int(idx)], 0.0))
		d += 1.0
	after(d, func(): demo_tap(_check_btn, 0.0))


func _fill_info() -> void:
	for c in _info.get_children():
		c.queue_free()
	_info.add_child(Ui.label(ctx.t("rules", {"t": hour_label(START_H)}), Ui.SIZE_S, Ui.MUTED, true))
	for dep in _puzzle.deps:
		_info.add_child(Ui.label(ctx.t("before_rule", {"a": _name(dep[0]), "b": _name(dep[1])}), Ui.SIZE_S, Ui.TEAL_DARK, true))
	for idx in _hours_lbls:
		_show_hours(int(idx))


## A place to tap: its picture, its name and its opening times, which stay readable
## after it is placed (the card dims, the facts do not go away). The button and the
## words are stacked in one container, which is as tall as the taller of the two:
## plain container layout, the same on every phone.
func _place_card(idx: int) -> Button:
	var stack := MarginContainer.new()
	stack.size_flags_horizontal = SIZE_EXPAND_FILL
	var b := Ui.button("", "soft", Ui.SIZE_S, 84)
	b.size_flags_vertical = SIZE_FILL
	stack.add_child(b)
	var pad := MarginContainer.new()
	pad.mouse_filter = MOUSE_FILTER_IGNORE
	for side in ["left", "right"]:
		pad.add_theme_constant_override("margin_" + side, Ui.s(8))
	for side in ["top", "bottom"]:
		pad.add_theme_constant_override("margin_" + side, Ui.s(6))
	# picture and name on the first line; the opening hours across the whole card
	# below, where a long Tamil or Hindi word has the most room
	var r := Ui.vbox(0)
	var top := Ui.hbox(8)
	var t := TextureRect.new()
	t.texture = ctx.theme.texture(str(_places[idx].id))
	t.custom_minimum_size = Vector2(Ui.s(40), Ui.s(40))
	t.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	t.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	t.size_flags_vertical = SIZE_SHRINK_CENTER
	top.add_child(t)
	var nm := Ui.label(_name(idx), Ui.SIZE_S, Ui.INK, true)
	nm.size_flags_horizontal = SIZE_EXPAND_FILL
	nm.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	top.add_child(nm)
	r.add_child(top)
	var h := Ui.label("", Ui.SIZE_S, Ui.MUTED)
	r.add_child(h)
	pad.add_child(r)
	stack.add_child(pad)
	for c in pad.find_children("*", "Control", true, false):
		(c as Control).mouse_filter = MOUSE_FILTER_IGNORE
	_cards[idx] = stack
	_hours_lbls[idx] = h
	_show_hours(idx)
	return b


## A time slot's look: room for one line of text, a little more across than down.
func _slot_box(bg: Color, border: Color, bw: int) -> StyleBoxFlat:
	var sb := Ui.box(bg, 14, border, bw, 0)
	sb.content_margin_left = Ui.s(12)
	sb.content_margin_right = Ui.s(12)
	sb.content_margin_top = Ui.s(4)
	sb.content_margin_bottom = Ui.s(4)
	return sb


## Cards to a row: as many as keep the rows even (two, or three for three places)
## while the longest word on any card still fits on one line. A long Tamil word
## such as "திறந்திருக்கும்" must never be split in the middle, at any text size.
func _card_columns(n: int) -> int:
	var font: Font = Ui.body_bold if Ui.body_bold else get_theme_default_font()
	var px := Ui.s(Ui.SIZE_S)
	var name_w := 0.0    # longest word of a name (beside the picture)
	var hours_w := 0.0   # longest word of any wording of the hours (full card width)
	for idx in _puzzle.stops:
		for word in _name(idx).split(" ", false):
			name_w = maxf(name_w, font.get_string_size(word, HORIZONTAL_ALIGNMENT_LEFT, -1, px).x)
		# the hours can change at the hardest level, so measure every wording of them
		for txt in [ctx.t("open_all_day"), ctx.t("opens_at", {"t": "12:00"}), ctx.t("closes_at", {"t": "12:00"})]:
			for word in str(txt).split(" ", false):
				hours_w = maxf(hours_w, font.get_string_size(word, HORIZONTAL_ALIGNMENT_LEFT, -1, px).x)
	var options: Array[int] = [3 if n == 3 else mini(n, 2), 2, 1]
	for c in options:
		if c > n:
			continue
		# 10 px for the scroll bar; 10% to spare, as text measures a little
		# differently from one phone (and one test machine) to another
		var inner: float = float(Ui.PLAY_W - 10 - Ui.s(10) * (c - 1)) / c - Ui.s(8) * 2
		if hours_w * 1.1 <= inner and name_w * 1.1 <= inner - Ui.s(40) - Ui.s(8):
			return c
	return 1


func _show_hours(idx: int) -> void:
	var h: Label = _hours_lbls[idx]
	var restricted: bool = _puzzle.hours.has(idx)
	h.text = _hours_text(idx)
	h.add_theme_color_override("font_color", Ui.TEAL_DARK if restricted else Ui.MUTED)
	if Ui.body_bold and restricted:
		h.add_theme_font_override("font", Ui.body_bold)
	else:
		h.remove_theme_font_override("font")
	# what TalkBack and "Read buttons aloud" say for the card: the place and its hours
	var b: Button = _cards[idx].get_child(0)
	if "accessibility_name" in b:
		b.accessibility_name = "%s, %s" % [_name(idx), h.text]


func _refresh() -> void:
	for k in _slots.size():
		var s: Label = _slots[k]
		if k < _plan.size():
			s.text = _name(_plan[k])
			s.add_theme_color_override("font_color", Ui.INK)
			s.add_theme_stylebox_override("normal", _slot_box(Ui.PAPER, Ui.TEAL, 3))
		else:
			s.text = ctx.t("empty_slot")
			s.add_theme_color_override("font_color", Ui.MUTED)
			s.add_theme_stylebox_override("normal", _slot_box(Ui.MIST, Ui.LINE, 2))
	for idx in _pick_btns:
		var placed: bool = idx in _plan
		_pick_btns[idx].disabled = placed
		_cards[idx].modulate.a = 0.55 if placed else 1.0
	_undo_btn.disabled = _plan.is_empty()
	_check_btn.disabled = _plan.size() < _slots.size()


func _on_pick(idx: int) -> void:
	if _busy or idx in _plan:
		return
	_plan.append(idx)
	_refresh()


func _on_undo() -> void:
	if _busy or _plan.is_empty():
		return
	_plan.pop_back()
	_st.undos += 1
	_refresh()


func _on_check() -> void:
	if _busy or _plan.size() < _slots.size():
		return
	var probs := check(_plan, _puzzle)
	if _first_ratio < 0.0:
		_first_ratio = constraint_ratio(_plan, _puzzle)
		_st.ratio_sum += _first_ratio
		_st.plans += 1
		if probs.is_empty():
			_st.first_valid += 1
	for k in _slots.size():
		var bad := probs.filter(func(x): return int(x.slot) == k)
		var s: Label = _slots[k]
		if bad.is_empty():
			s.add_theme_stylebox_override("normal", _slot_box(Color(Ui.GOOD, 0.12), Ui.GOOD, 3))
		else:
			s.add_theme_stylebox_override("normal", _slot_box(Ui.SLATE_SOFT, Ui.SLATE, 3))
			s.text = "%s · %s" % [_name(_plan[k]), ctx.t("why_" + str(bad[0].reason))]
	if probs.is_empty():
		var p := ctx.params(level())
		if int(p.change) == 1 and not _changed and not ctx.practice:
			_apply_change()
			return
		_end_plan(true)
		return
	_fails += 1
	_st.fails += 1
	if _fails > MAX_REVISIONS:
		_end_plan(false)
		return
	say(ctx.t("revise"), Ui.SLATE)


## Advanced level: one condition changes so the current plan no longer works.
func _apply_change() -> void:
	_changed = true
	var ch := make_change(ctx.rng, _puzzle, _plan)
	if ch.is_empty():
		_end_plan(true)
		return
	_puzzle.hours[int(ch.place)] = ch.hours
	_fails = 0
	_fill_info()
	var msg := ctx.t("change_news", {"place": _name(int(ch.place)), "when": _hours_text(int(ch.place))})
	say(msg, Ui.TURMERIC_DARK)
	_title.text = msg
	_refresh()
	for s in _slots:
		s.add_theme_stylebox_override("normal", _slot_box(Ui.PAPER, Ui.TURMERIC, 3))


func _end_plan(ok: bool) -> void:
	var rt := rt_ms()
	_check_btn.disabled = true
	_undo_btn.disabled = true
	for b in _pick_btns.values():
		b.disabled = true
	if not ok:
		var sol: Array = solutions(_puzzle, 1)[0]
		for k in _slots.size():
			_slots[k].text = _name(sol[k])
			_slots[k].add_theme_stylebox_override("normal", _slot_box(Color(Ui.GOOD, 0.12), Ui.GOOD, 3))
	complete_trial({"correct": ok, "kind": "correct" if ok else "wrong", "rt_ms": rt,
		"success": ok and _fails == 0,
		"stimulus": {"stops": _puzzle.stops.map(func(i): return _places[i].id), "hours": _puzzle.hours, "deps": _puzzle.deps, "changed": _changed},
		"response": {"plan": _plan.map(func(i): return _places[i].id), "failed_checks": _fails, "first_ratio": _first_ratio},
		"msg": ctx.t("good_plan") if ok else ctx.t("one_way"), "quiet": false, "wait": 2.6 if ok else 4.0})


func _measures() -> Dictionary:
	return {"constraints_satisfied_first_try": snappedf(_st.ratio_sum / _st.plans, 0.01) if _st.plans > 0 else 0.0,
		"plans_valid_first_try": _st.first_valid, "revisions_needed": _st.fails, "unnecessary_steps_undos": _st.undos}


# ------------------------------------------------------------------ pure logic (unit-tested)
## Problems with a plan: [{slot, reason: closed | not_open | order}]. A visit at hour h
## needs the place open from h to h + 1.
static func check(plan: Array, pz: Dictionary) -> Array:
	var out := []
	for k in plan.size():
		var h: int = START_H + k
		var hr: Array = pz.hours.get(plan[k], [START_H, 17])
		if h < int(hr[0]):
			out.append({"slot": k, "reason": "not_open"})
		elif h + 1 > int(hr[1]):
			out.append({"slot": k, "reason": "closed"})
	for dep in pz.deps:
		var a := plan.find(dep[0])
		var b := plan.find(dep[1])
		if a >= 0 and b >= 0 and a > b:
			out.append({"slot": b, "reason": "order"})
	return out


## Share of conditions (one per stop for hours, one per order rule) the plan meets.
static func constraint_ratio(plan: Array, pz: Dictionary) -> float:
	var total: int = plan.size() + pz.deps.size()
	var bad := {}
	for pr in check(plan, pz):
		bad["%s-%d" % [pr.reason, pr.slot]] = true
	return float(total - bad.size()) / total if total > 0 else 1.0


static func _perms(a: Array) -> Array:
	if a.size() <= 1:
		return [a.duplicate()]
	var out := []
	for i in a.size():
		var rest := a.duplicate()
		var x = rest.pop_at(i)
		for p in _perms(rest):
			out.append([x] + p)
	return out


## Valid plans (up to `limit`; 0 = all).
static func solutions(pz: Dictionary, limit := 0) -> Array:
	var out := []
	for p in _perms(pz.stops):
		if check(p, pz).is_empty():
			out.append(p)
			if limit > 0 and out.size() >= limit:
				break
	return out


## A puzzle with `stops` places and `constraints` conditions. One condition: one place
## opens late or closes early. Two: the conditions interact, so only a few orders work.
## Always solvable, and never solvable by every order.
static func make_puzzle(rng: RandomNumberGenerator, pool: int, stops: int, constraints: int) -> Dictionary:
	for _attempt in 400:
		var idx := range(pool)
		for i in range(idx.size() - 1, 0, -1):
			var j := rng.randi_range(0, i)
			var tmp = idx[i]
			idx[i] = idx[j]
			idx[j] = tmp
		var st: Array = idx.slice(0, stops)
		var pz := {"stops": st, "hours": {}, "deps": []}
		var last := START_H + stops
		var kinds := []
		for c in constraints:
			kinds.append(["opens", "closes", "order"][rng.randi_range(0, 2 if (stops >= 3 and c > 0) else 1)])
		var used := []
		for kind in kinds:
			if kind == "order":
				var a: int = st[rng.randi_range(0, stops - 1)]
				var b: int = st[rng.randi_range(0, stops - 1)]
				if a == b:
					continue
				pz.deps.append([a, b])
			else:
				var free := st.filter(func(x): return not (x in used))
				var who: int = free[rng.randi_range(0, free.size() - 1)]
				used.append(who)
				if kind == "opens":
					pz.hours[who] = [rng.randi_range(START_H + 1, last - 1), 17]
				else:
					pz.hours[who] = [START_H, rng.randi_range(START_H + 1, last - 1)]
		if pz.hours.size() + pz.deps.size() != constraints:
			continue
		var n_sol := solutions(pz).size()
		var n_all := _perms(st).size()
		if n_sol == 0 or n_sol == n_all:
			continue
		if constraints >= 2 and n_sol > maxi(1, n_all / 3):
			continue
		return pz
	return {"stops": range(stops), "hours": {0: [START_H, START_H + 1]}, "deps": []}


## A change that breaks `plan` but leaves the puzzle solvable: one place in the plan
## now closes earlier or opens later than its current slot allows.
static func make_change(rng: RandomNumberGenerator, pz: Dictionary, plan: Array) -> Dictionary:
	var order := range(plan.size())
	for i in range(order.size() - 1, 0, -1):
		var j := rng.randi_range(0, i)
		var tmp = order[i]
		order[i] = order[j]
		order[j] = tmp
	for k in order:
		var place: int = plan[k]
		var h: int = START_H + k
		var options := []
		if h > START_H:
			options.append([START_H, h])            # now closes before this visit ends
		if h < START_H + plan.size() - 1:
			options.append([h + 1, 17])             # now opens after this visit starts
		for hr in options:
			var trial := pz.duplicate(true)
			trial.hours[place] = hr
			if not check(plan, trial).is_empty() and not solutions(trial, 1).is_empty():
				return {"place": place, "hours": hr}
	return {}
