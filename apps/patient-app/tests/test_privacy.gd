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


func test_demo_ids_sign_in_on_the_device_only_where_allowed(t) -> void:
	var S = load("res://shell/screens/signin_screen.gd")
	t.check(S.signs_in_on_device("THL-DEMO-01", false, false), "offline demo build: any ID signs in on the device")
	t.check(S.signs_in_on_device("MEE-2601-A2", false, false), "offline demo build: a real-looking ID too")
	t.check(not S.signs_in_on_device("THL-DEMO-01", true, false), "study build: a DEMO ID goes to the server like any other")
	t.check(not S.signs_in_on_device("MEE-2601-A2", true, true), "a real ID always goes to the server")
	t.check(S.signs_in_on_device("thl-demo-01", true, true), "a sales build that allows demo IDs signs them in on the device")
	t.check(not bool(ProjectSettings.get_setting("thelivu/allow_demo_ids", false)), "this project does not allow demo IDs against a server")


## A server built into the app always wins over one typed on the phone, the address
## box is offered only by a build without one and only before sign-in, and saving
## an address drops the sign-in token (it is only sent to the server that issued it).
func test_server_address_cannot_be_redirected(t) -> void:
	var was: Variant = ProjectSettings.get_setting("thelivu/api_base", "")
	Store.reset()
	ProjectSettings.set_setting("thelivu/api_base", "https://api.clinic.example")
	Store.set_value("settings.api_base", "https://elsewhere.example")
	t.eq(Api.base_url(), "https://api.clinic.example", "built-in server wins over a typed one")
	t.check(not Api.address_editable(), "no address box in a build with a server")
	ProjectSettings.set_setting("thelivu/api_base", "")
	t.eq(Api.base_url(), "https://elsewhere.example", "a build without a server uses the typed one")
	Store.set_value("auth.token", "tok")
	t.check(not Api.address_editable(), "no address box while signed in")
	Api.set_typed_base("https://other.example")
	t.eq(Api.token(), "", "saving an address drops the sign-in token")
	t.check(Api.address_editable(), "signed out, no built-in server: staff may type it")
	ProjectSettings.set_setting("thelivu/api_base", was)
	Store.reset()


## After sign-in the patient's own language choice on the phone stays; the enrolment
## language is used when the phone now belongs to another patient.
func test_language_after_sign_in(t) -> void:
	var f := func(prev, new, local, server): return Api.language_after_sign_in(prev, new, local, server)
	t.eq(f.call("P1", "P1", "hi", "ta"), "hi", "same patient signs in again: keeps their change to Hindi")
	t.eq(f.call("", "P1", "en", "ta"), "en", "first sign-in: keeps the language just picked on the phone")
	t.eq(f.call("P1", "P2", "hi", "ta"), "ta", "another patient on this phone: their enrolment language")
	t.eq(f.call("", "P1", "", "ta"), "ta", "nothing picked yet: enrolment language")
	t.eq(f.call("P1", "P2", "hi", "xx"), "hi", "unknown server language: keep the phone's")


## Sign out asks first: one tap on it must not sign the patient out.
func test_sign_out_asks_first(t) -> void:
	Store.reset()
	App.prepare_demo_profile("en")
	Store.set_value("auth.token", "tok")
	var main: Control = load("res://shell/boot.tscn").instantiate()
	get_tree().root.add_child(main)
	await get_tree().process_frame
	App.go("settings")
	for i in 20:
		await get_tree().process_frame
	var find := func(text: String) -> Button:
		var all: Array = main._current.find_children("*", "Button", true, false).filter(func(b: Button) -> bool: return b.text == text)
		return all[0] if all.size() > 0 else null
	var out: Button = find.call(I18n.t("settings.sign_out"))
	t.check(out != null, "settings has a sign out button")
	out.pressed.emit()
	await get_tree().process_frame
	t.eq(Store.get_value("auth.token", ""), "tok", "one tap on Sign out does not sign out")
	t.eq(str(main._current.screen_name), "settings", "still on settings")
	var stay: Button = find.call(I18n.t("settings.stay_signed_in"))
	t.check(stay != null and stay.is_visible_in_tree(), "asks: stay signed in is offered")
	stay.pressed.emit()
	await get_tree().process_frame
	t.check(out.is_visible_in_tree(), "staying puts Sign out back")
	out.pressed.emit()
	find.call(I18n.t("settings.sign_out_yes")).pressed.emit()
	for i in 10:
		await get_tree().process_frame
	t.eq(Store.get_value("auth.token", ""), "", "yes signs out")
	main.queue_free()
	Store.reset()
	await get_tree().process_frame
