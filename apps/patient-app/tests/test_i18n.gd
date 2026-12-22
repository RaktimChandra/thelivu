## Every key used by the app exists in every language, and every module ships all three languages.
extends Node


func test_locale_parity(t) -> void:
	var en: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://locales/en.json"))
	for code in ["ta", "hi"]:
		var other: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://locales/%s.json" % code))
		for k in en:
			t.check(other.has(k), "%s missing key %s" % [code, k])


func test_module_strings(t) -> void:
	for m in Modules.all():
		for code in ["en", "ta", "hi"]:
			var path: String = "%s/i18n/%s.json" % [m.dir, code]
			t.check(FileAccess.file_exists(path), "%s missing %s" % [m.id, path])
			var d: Variant = JSON.parse_string(FileAccess.get_file_as_string(path))
			for k in ["name", "goal", "tip", "voice"]:
				t.check(typeof(d) == TYPE_DICTIONARY and d.has(k), "%s/%s missing '%s'" % [m.id, code, k])


func test_placeholders(t) -> void:
	I18n.set_language("ta")
	t.check(I18n.t("library.level", {"n": 3, "max": 10}).contains("3"), "placeholder replaced in Tamil")
	I18n.set_language("en")
	t.eq(I18n.t("no.such.key"), "no.such.key", "missing key returns key")


## A label in front of a training-area name must not itself be one of those names:
## in Tamil and Hindi the word for "focus" is also the word for "attention", which
## made the home card read "today's attention: attention".
func test_labels_do_not_repeat_the_area_name(t) -> void:
	for code in ["en", "ta", "hi"]:
		var d: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://locales/%s.json" % code))
		var label := str(d["home.focus"]).replace("{domain}", "")
		for k in d:
			if str(k).begins_with("domain.") and (str(k).ends_with(".short") or str(k).ends_with(".name")):
				t.check(label.find(str(d[k])) == -1, "%s: home.focus label repeats the area name '%s'" % [code, d[k]])
