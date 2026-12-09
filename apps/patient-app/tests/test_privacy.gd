## Privacy notice and choices: bundled copies, Markdown handling, and the flow.
extends Node


func test_bundled_notice(t) -> void:
	for code in ["en", "ta", "hi"]:
		var n := Privacy.demo_notice(code)
		var body := str(n.body)
		t.check(body.length() > 500, "%s notice present" % code)
		t.check(not body.contains("{{"), "%s demo notice has every placeholder filled" % code)
		t.check(Privacy.title_of(body) != "", "%s notice has a title" % code)


func test_markup_is_escaped(t) -> void:
	var bb := Privacy.to_bbcode("# T\n\n## Heading\n- item with **bold** and [url=x]link[/url]")
	t.check(bb.contains("[b]bold[/b]"), "bold converted")
	t.check(bb.contains("[lb]url=x]"), "square brackets escaped")
	t.check(not bb.contains("# T"), "title line left to the screen")
	t.check(bb.contains("•  item"), "list bullet")


func test_offline_flow(t) -> void:
	Store.reset()
	Store.set_value("profile.language", "en", false)
	Store.set_value("profile.patient_id", "THL-DEMO-01", false)
	Store.set_value("profile.signed_in", true, false)
	t.check(Privacy.local_only(), "demo ID keeps choices on the phone")
	t.eq(App.first_screen(), "privacy", "notice comes right after sign-in")
	var c := Privacy.choices()
	t.check(not c.research and not c.product_improvement and not c.model_training, "optional uses are off by default")
	Privacy.accept(Privacy.demo_notice("en"), {"research": true, "care": false})
	t.check(not Privacy.needed(), "acknowledged")
	t.check(Privacy.choices().research, "research choice kept")
	t.check(not Privacy.choices().has("care"), "care is not an app choice")
	t.eq((Store.get_value("privacy.unsent", {}) as Dictionary).size(), 0, "nothing queued for a server")
	t.eq(App.first_screen(), "readiness", "then the comfort check")


func test_server_state(t) -> void:
	Store.reset()
	var notice := {"id": "n1", "version": "2026-12", "body": "# Notice\n\ntext"}
	var shown := Privacy.apply_server_state({"notice": notice, "acknowledged": false, "choices": {"research": true}})
	t.eq(str(shown.get("id", "")), "n1", "unacknowledged notice is shown")
	t.check(Privacy.choices().research, "server choices prefilled")
	t.check(not bool(Store.get_value("privacy.ok", true)), "must be read")
	shown = Privacy.apply_server_state({"notice": notice, "acknowledged": true, "choices": {}})
	t.check(shown.is_empty() and bool(Store.get_value("privacy.ok", false)), "acknowledged notice is not shown again")
	t.eq(str((Store.get_value("privacy.current", {}) as Dictionary).get("id", "")), "n1", "but stays available for Settings → Your data")
	shown = Privacy.apply_server_state({"notice": null, "acknowledged": false, "choices": {}})
	t.check(shown.is_empty() and bool(Store.get_value("privacy.ok", false)), "no published notice: nothing to show")
	Store.reset()
