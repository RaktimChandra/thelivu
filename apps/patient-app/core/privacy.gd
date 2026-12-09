## Privacy notice and the patient's own choices (DPDP Act 2023 / Rules 2025, rule 3).
##
## The owner publishes the notice in the portal; the app shows it in the patient's
## language after sign-in and whenever a new version is published, and records the
## acknowledgement and the optional choices (research, product improvement, model
## training; all off unless ticked). Care is not a choice made in the app: it is the
## basis of using Thelivu at all and is recorded by the clinic from the signed form.
##
## Offline and demo builds show the bundled notice with demo values and keep the
## acknowledgement on the phone only.
class_name Privacy
extends RefCounted

const CHOICES := ["research", "product_improvement", "model_training"]

const DEMO_VALUES := {
	"en": {"CLINIC_NAME": "Your clinic", "OWNER_NAME": "The Thelivu team", "HOSTING_REGION": "on this phone", "GRIEVANCE_CONTACT": "your clinic",
		"GRIEVANCE_DAYS": "30", "RETENTION": "In this demo version everything stays on this phone and nothing is sent anywhere."},
	"ta": {"CLINIC_NAME": "உங்கள் மருத்துவமனை", "OWNER_NAME": "Thelivu குழு", "HOSTING_REGION": "இந்த ஃபோனில்", "GRIEVANCE_CONTACT": "உங்கள் மருத்துவமனை",
		"GRIEVANCE_DAYS": "30", "RETENTION": "இந்த டெமோ பதிப்பில் எல்லாம் இந்த ஃபோனிலேயே இருக்கும்; எதுவும் வெளியே அனுப்பப்படாது."},
	"hi": {"CLINIC_NAME": "आपका क्लिनिक", "OWNER_NAME": "Thelivu टीम", "HOSTING_REGION": "इसी फ़ोन पर", "GRIEVANCE_CONTACT": "आपका क्लिनिक",
		"GRIEVANCE_DAYS": "30", "RETENTION": "इस डेमो संस्करण में सब कुछ इसी फ़ोन पर रहता है और कहीं नहीं भेजा जाता।"},
}


## True when this phone keeps privacy choices locally (offline build or a demo ID).
static func local_only() -> bool:
	return not Api.online_enabled() or str(Store.get_value("profile.patient_id", "")).to_upper().contains("DEMO")


## Whether the notice must be shown before the patient continues.
static func needed() -> bool:
	if local_only():
		return (Store.get_value("privacy.ack", {}) as Dictionary).is_empty()
	return not bool(Store.get_value("privacy.ok", false))


static func choices() -> Dictionary:
	var c: Dictionary = Store.get_value("privacy.choices", {})
	var out := {}
	for k in CHOICES:
		out[k] = bool(c.get(k, false))
	return out


## The bundled notice for offline and demo builds, with demo values filled in.
static func demo_notice(lang: String) -> Dictionary:
	var code := lang if DEMO_VALUES.has(lang) else "en"
	var body := FileAccess.get_file_as_string("res://assets/legal/patient_notice.%s.md" % code)
	var vals: Dictionary = DEMO_VALUES[code].duplicate()
	vals["VERSION"] = "demo"
	vals["DATE"] = Time.get_date_string_from_system()
	for k in vals:
		body = body.replace("{{%s}}" % k, str(vals[k]))
	return {"id": "local-demo", "version": "demo", "language": code, "body": body}


## Record the acknowledgement and choices. Online, the acceptance is queued and sent
## by Api (also when the phone is offline right now).
static func accept(notice: Dictionary, picked: Dictionary) -> void:
	var clean := {}
	for k in CHOICES:
		clean[k] = bool(picked.get(k, false))
	Store.set_value("privacy.ack", {"id": str(notice.get("id", "")), "version": str(notice.get("version", "")),
		"at": Time.get_datetime_string_from_system(true) + "Z"}, false)
	Store.set_value("privacy.choices", clean, false)
	if not local_only():
		Store.set_value("privacy.unsent", {"document_id": str(notice.get("id", "")), "choices": clean}, false)
		Store.set_value("privacy.ok", true, false)
	Store.save()
	Api.sync_now()


## The server's view (GET /v1/me/legal). Returns the notice still to show, or {}.
static func apply_server_state(j: Dictionary) -> Dictionary:
	var notice: Variant = j.get("notice")
	if typeof(notice) != TYPE_DICTIONARY:
		Store.set_value("privacy.current", {}, false)
		Store.set_value("privacy.ok", true)   # nothing published yet
		return {}
	var unsent: Dictionary = Store.get_value("privacy.unsent", {})
	var server_choices: Dictionary = j.get("choices", {}) if typeof(j.get("choices")) == TYPE_DICTIONARY else {}
	if unsent.is_empty():
		var c := {}
		for k in CHOICES:
			c[k] = bool(server_choices.get(k, false))
		Store.set_value("privacy.choices", c, false)
	Store.set_value("privacy.current", notice, false)   # for Settings → Your data
	var done: bool = bool(j.get("acknowledged", false)) or str(unsent.get("document_id", "")) == str(notice.get("id", ""))
	Store.set_value("privacy.ok", done, false)
	if done:
		Store.set_value("privacy.ack", {"id": str(notice.id), "version": str(notice.get("version", ""))}, false)
		Store.set_value("privacy.notice", {}, false)
	else:
		Store.set_value("privacy.notice", notice, false)
	Store.save()
	return {} if done else notice


## Minimal Markdown to BBCode for the notice: headings, lists, **bold**. Square
## brackets in the text are escaped so it cannot inject markup.
static func to_bbcode(md: String) -> String:
	var out := PackedStringArray()
	var bold := RegEx.create_from_string("\\*\\*([^*]+)\\*\\*")
	var blank := false
	for raw in md.replace("\r", "").split("\n"):
		var l := raw.strip_edges(false, true).replace("[", "[lb]")
		l = bold.sub(l, "[b]$1[/b]", true)
		if l.begins_with("# "):
			continue   # the screen shows the title itself
		if l == "":
			blank = not out.is_empty()   # one blank line between blocks, none at the top
			continue
		if blank and not out[-1].ends_with("[/font_size]"):   # no gap under a heading
			out.append("")
		blank = false
		if l.begins_with("## "):
			out.append("[font_size=%d][b]%s[/b][/font_size]" % [Ui.s(Ui.SIZE_M), l.substr(3)])
		elif l.begins_with("- "):
			out.append("•  " + l.substr(2))
		else:
			out.append(l)
	return "\n".join(out)


static func title_of(md: String) -> String:
	for l in md.split("\n"):
		if l.begins_with("# "):
			return l.substr(2).strip_edges()
	return ""


## Plain text for reading aloud.
static func plain(md: String) -> String:
	return md.replace("**", "").replace("#", "").replace("- ", "").strip_edges()
