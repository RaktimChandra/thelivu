# THL-OPS-004 · Installing the app for the pilot (before the Play Store)

Covers GAP-REGISTER G-027. Release 0.4.1. For clinic staff installing Thelivu on a patient's or a clinic's Android phone.

Until Thelivu is on the Play Store, the app is installed from a file (an APK). Android protects people from files from unknown sources, so it asks for permission once. This is expected.

## Before the clinic day (owner)
1. Put the signed APK and its `SHA256.txt` on the clinic's laptop or a pen drive. Never send the APK through WhatsApp groups: anyone could forward a changed copy.
2. Check the file: on Windows `certutil -hashfile Thelivu.apk SHA256`, on a Mac or Linux `shasum -a 256 Thelivu.apk`. The result must match `SHA256.txt` exactly.

## On each phone (5 minutes)
1. Check: Android 8 or newer (Settings → About phone), about 150 MB free.
2. Copy the APK by USB cable or Nearby Share, then open it from **Files → Downloads**.
3. Android asks to allow installing from this app (Files or Chrome): **Settings → Allow from this source** → back → **Install**.
   - Samsung: "Install unknown apps" → Files → Allow. Xiaomi/Redmi: may show a security scan; choose **Install anyway**. Vivo/Oppo/Realme: may ask for the phone's own account password; the patient types it.
4. Turn the permission off again: Settings → Apps → Special access → Install unknown apps → Files → off.
5. **Battery saver** (Xiaomi, Vivo, Oppo, Realme): Settings → Apps → Thelivu → Battery → **No restrictions**, so answers upload in the background (GAP G-008).
6. Open Thelivu, sign in with the patient's hand-over card, complete the privacy notice and the first session with the patient.

## If something goes wrong
- "App not installed": an older version with a different signature is on the phone. Uninstall it first (answers already uploaded are safe on the server).
- "Parse error": the file is incomplete; copy it again and check the SHA-256.
- Anything else: `SUPPORT.md`.

## Clinic phones lent to patients (GAP G-117)
Before giving a clinic phone to the next patient: open the app → Settings → **Sign out**, and on the portal use the previous patient's **Sign out all devices**.
