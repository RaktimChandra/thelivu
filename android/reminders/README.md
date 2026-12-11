# Daily reminder add-on (Android)

**What:** a small Android library that shows one notification a day at the time
the patient picks in Settings, and skips it on days the session is already done.
It is a Godot "v2 Android plugin" named `ThelivuReminders`; the app talks to it
from `apps/patient-app/core/services/reminders.gd`.

**Why separate:** Godot has no built-in way to show a notification while the app
is closed. This needs a few lines of Android code, compiled with the Android SDK.

**What the notification says:** only "Time for today's session" in the patient's
language. Never a name, an illness or a result, because the lock screen can be
seen by others.

## How it gets into the app

1. CI builds the library on every push (job "Android reminder add-on") and keeps
   the two files `ThelivuReminders.release.aar` and `ThelivuReminders.debug.aar` as
   a download called `thelivu-reminders-aar` (30 days).
2. To build them on a computer instead: install Android Studio (it brings the
   Android SDK and Java 17), then in a terminal at the repository root run
   `gradle -p android/reminders copyToGodot`. The files land in
   `apps/patient-app/addons/thelivu_reminders/bin/`.
3. The app must then be exported with **Use Gradle Build** switched on
   (Godot: Project → Install Android Build Template, then in the Android export
   preset tick *Gradle Build → Use Gradle Build*). The add-on in
   `apps/patient-app/addons/thelivu_reminders` adds the library automatically.

Until then (for example the quick demo APK, which is built without Gradle), the
reminder switch is in Settings but the app says reminders need a newer version.
Nothing else changes.

## When to check it on a phone

After the first Gradle build: turn the reminder on for 2 minutes from now, close
the app, wait; restart the phone and check it still comes the next day; finish a
session and check no reminder comes that day. Android may move the time by a
few minutes to save battery; that is expected.
