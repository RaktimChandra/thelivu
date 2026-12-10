# THL-ARCH-009 · API versioning and old app versions

**Problem (GAP G-053, G-005):** patients keep an app version for months. The server changes every few weeks. An old app must keep working, and when it cannot, it must say so clearly and lose nothing.

## Policy

1. **Additive by default.** Endpoints and fields are added, never renamed or removed while any supported app uses them. New request fields are optional. The contract is `contracts/openapi.yaml` (version in `info.version`, also `GET /v1/app/status` → `api_version`).
2. **Every app sends its version.** From app 0.3.4 every request carries `X-Thelivu-App: <version>` (and uploads carry `X-Thelivu-Device-Time`, so the server can correct a wrong phone clock). Apps from before 0.3.4 send nothing and are always served.
3. **A minimum version, raised on purpose.** `MIN_APP_VERSION` in `.env` (empty by default). A patient-app request from a lower version gets `426 Upgrade Required` with `code: update_required` and `min_app_version`. The app then shows "Please update Thelivu", keeps working offline and keeps every training record queued; the updated app sends them. Staff and portal requests are never gated.
4. **How long an old version is served:** at least **6 months** after its successor is in the Play Store, and never while more than 5% of active patients use it. The portal shows each patient's app version (recorded at sign-in) so the owner can check before raising the minimum.
5. **Breaking change** (rare): ship the new app first; serve both old and new behaviour until the old app is below 5%; tell clinics two weeks ahead (release notes, email to clinic administrators); then raise `MIN_APP_VERSION`.

## Tests

- `TestIntegration` uses requests exactly as app 0.3.3 sends them (no version or clock header): sign-in, uploads, sessions, alerts. It runs in CI on every change (GAP G-195).
- `TestIntegrationStaffMail/app_version_gate_and_wrong_phone_clocks`: the 426 answer, the version recorded at sign-in, staff never gated, and a phone a day fast whose rows are stored at the true time with the correction kept in `clock_skew_s`.
- App: `tests/test_offline_queue.gd` checks the headers, the update notice and that nothing queued is lost.
