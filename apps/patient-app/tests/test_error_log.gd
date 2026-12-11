## The app's own errors are caught, counted and kept on the device until sent, so
## the team hears about a broken game without waiting for a patient to tell the
## clinic (GAP G-006). The reports carry no identity.
extends Node


func test_errors_are_caught_counted_and_drained(t) -> void:
	Api.errors.drain()
	for i in 2:   # the same error from the same line
		push_error("test: something broke")
	push_warning("test: only a warning")
	var got := Api.errors.drain()
	var ours := got.filter(func(e): return str(e.message).begins_with("test: something broke"))
	t.check(ours.size() == 1 and str(ours[0].place).contains("test_error_log.gd"), "the place is the script line, not engine code")
	t.eq(ours.size(), 1, "identical errors are one kind")
	t.eq(int(ours[0].count) if ours.size() == 1 else 0, 2, "and counted")
	t.check(got.filter(func(e): return str(e.message).contains("only a warning")).is_empty(), "warnings are not reported")
	t.eq(Api.errors.drain().size(), 0, "draining empties the list")


func test_kinds_are_capped(t) -> void:
	var log := ErrorLog.new()
	for i in 50:
		log.add("error %d" % i, "res://x.gd:1", 1)
	t.eq(log.drain().size(), ErrorLog.MAX_KINDS, "at most %d kinds are kept" % ErrorLog.MAX_KINDS)


func test_kept_errors_merge_and_survive(t) -> void:
	var kept := [{"message": "a", "place": "p", "count": 999}, {"message": "", "place": "p", "count": 1}, "junk"]
	var merged := ErrorLog.merge(kept, [{"message": "a", "place": "p", "count": 5}, {"message": "b", "place": "q", "count": 0}])
	t.eq(merged.size(), 2, "empty and malformed entries are dropped")
	t.eq(int(merged[0].count), 1000, "counts are capped at 1,000")
	t.eq(int(merged[1].count), 1, "a count is at least 1")
	var saved: Variant = Store.get_value("errors.unsent", [])
	Store.set_value("errors.unsent", [], false)
	Api.errors.drain()
	Api.errors.add("test: kept for later", "res://y.gd:2", 3)
	Api.keep_errors()
	var unsent: Array = Store.get_value("errors.unsent", [])
	t.eq(unsent.size(), 1, "caught errors are kept on the device until the server has them")
	t.eq(int(unsent[0].count) if unsent.size() == 1 else 0, 3, "with their count")
	Store.set_value("errors.unsent", saved, false)
	Store.save()
