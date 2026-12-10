# THL-OPS-006 · Staging: a copy of production to try changes on

**Why:** every release is tried on staging with two real phones before it reaches clinics (GAP G-069, G-187). **What:** the same `infra/production` stack on a second small VM (₹1,500–2,500 a month), with its own domains, secrets and database, and **only synthetic data**.

1. A second VM like the production one; DNS `api.staging.<domain>` and `portal.staging.<domain>`.
2. `git clone` the repository, `cd infra/production`, `cp .env.example .env` and fill it in with **new** secrets (never production's), the staging domains, `MAIL_MODE=` with the same SMTP relay but `MAIL_FROM` saying *Staging*, `BILLING_AUTO=0`, and an `ALERT_WEBHOOK` topic of its own.
3. `docker compose up -d --build`.
4. Fill it with synthetic data: on the staging VM, `SIM_PG=postgres://postgres:<owner password>@127.0.0.1:5432 tools/sim/run.sh 1 600` (10 clinics, synthetic patients; open the database port to localhost only for this, then close it).
5. Build an APK for staging: set the project setting `thelivu/api_base` to `https://api.staging.<domain>` and export; install it on the two test phones (a low-end Android 9–11 and a recent one).

**Rules:** no real patient data on staging, ever; staging and production never share secrets, keys or the database; staging may be reset at any time.

## Release process (each release)

1. Merge to `main` only with CI green.
2. Deploy the tag to staging (`THELIVU_VERSION=<tag> docker compose up -d --build`), run `infra/production/smoke.sh`, then the phone test plan's short list (`docs/testing/PHONE-TEST-PLAN.md`, checks marked *release*) on both phones, with the previous app version first (an app already on a patient's phone must keep working with the new server: GAP G-195).
3. Write the clinic release notes (`docs/release-notes/CLINIC-RELEASE-NOTES.md`; the portal's Help page shows them).
4. Back up production (`docker compose restart backup`, wait for the new file), then deploy the same tag. Migrations run first, by themselves.
5. For the Play Store: staged rollout, 10% for two days, then 100%, watching `/metrics` and the support inbox.
6. If something is wrong: roll back the app in Play Console; for the server, deploy the previous tag (migrations are additive; a `down` migration is used only after a restore has been considered).

Calendar: releases on Tuesdays or Wednesdays (never before a holiday or a weekend), at most every two weeks during the pilot, with a note to clinic administrators two days before.
