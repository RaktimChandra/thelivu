@tool
extends EditorPlugin
## Adds android/reminders' AAR to Android exports made with "Use Gradle Build"
## (the release APK). Build the AAR first: see android/reminders/README.md. Exports
## without gradle (the quick demo APK) leave it out, and the app says reminders
## are unavailable.

var _export: AndroidExportPlugin


func _enter_tree() -> void:
	_export = AndroidExportPlugin.new()
	add_export_plugin(_export)


func _exit_tree() -> void:
	remove_export_plugin(_export)
	_export = null


class AndroidExportPlugin extends EditorExportPlugin:
	func _supports_platform(platform: EditorExportPlatform) -> bool:
		return platform is EditorExportPlatformAndroid

	func _get_android_libraries(_platform: EditorExportPlatform, debug: bool) -> PackedStringArray:
		var aar := "thelivu_reminders/bin/ThelivuReminders.%s.aar" % ("debug" if debug else "release")
		return PackedStringArray([aar]) if FileAccess.file_exists("res://addons/" + aar) else PackedStringArray()

	func _get_name() -> String:
		return "ThelivuReminders"
