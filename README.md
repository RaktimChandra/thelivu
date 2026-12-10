<p align="center"><img src="docs/brand/thelivu-lockup.png" alt="Thelivu · தெளிவு" width="520"></p>

# Thelivu (தெளிவு)

**Cognitive remediation training for people living with schizophrenia.** Built for the SRM Medical College Hospital & Research Centre / SCARF study (with CINTEL, SRMIST), as a multi-clinic platform: clinics subscribe, each sees only its own patients, and the platform admin sees all clinics.

*Thelivu* means "clarity" in Tamil.

> Research software and training prototypes. Not a medical device, not a validated assessment. It does not diagnose or treat any condition and does not replace clinical care.

---

## What it does

- **Patients** train daily on 21 short everyday-life tasks, three in each of seven cognitive domains (attention, speed of processing, working memory, verbal learning, visual learning, reasoning and problem solving, social cognition), in Tamil, Hindi or English. Instructions come from self-playing demos and voice. The app works offline and uploads when a network is available.
- **Every task adapts between blocks,** following the client's design: accuracy first, then speed, steady across blocks, with a rest when the person tires. Each level step changes exactly one thing. Each task has a strategy prompt and an everyday practice activity.
- **Clinics** enrol patients (with a printable ID-and-PIN card), see sign-ins, session completion, accuracy, response time, errors, progression, and the three outcomes kept apart (game, strategy use, daily life). Clinicians adjust difficulty, record consent, manage accounts and follow up safety alerts.
- **The platform admin** onboards clinics and their admins and can export pseudonymised data for research and model training, only for patients whose consent allows it.

## Status (10 Dec 2026)

| Part | Path | Status |
| --- | --- | --- |
| Patient app 0.3.4 (Godot 4.5, Android + web) | `apps/patient-app` | ✅ All 21 client tasks 1.A–7.C, instruction demos whose finger is tested to land on its target at any size, the new logo, privacy notice and choices (Tamil, Hindi, English), readiness check, strategy and transfer, block adaptation, clinic sync |
| API 2.10.0 (Go 1.25, PostgreSQL 16 RLS) | `services/api` | ✅ 76 routes: staff invitations, alert escalation, email health, app-version gate and phone-clock correction, part payments with TDS, credit notes, revenue reports, monitoring, study blinding, owner pseudonyms, guardian consent for minors, auth with two-factor and password reset by email, telemetry, events, outcomes, activity timeline, consent, notices and agreements, erasure and retention, accounts, alerts with emails and missed-days alerts, overview totals, billing with GST invoices, audit, patient export, research export |
| Clinic portal | `apps/clinic-portal` | ✅ Owner overview (totals, 30-day trend, what needs attention), billing and printable invoices, forgotten-password flow, sign-out after 15 idle minutes, roster with server search past 2,000 (owner: every clinic), enrolment, progress, three outcomes, activity timeline, overrides, consent with representative and witness, erasure, accounts, alerts, staff, clinics, audit trail, two-factor, notices and agreements with acceptance gate |
| Production hosting kit | `infra/production` | ✅ Caddy HTTPS + API + PostgreSQL + backups, verified in CI; needs a cloud account and domain |
| Real human faces and voices | `tools/media` | ⏳ Faces drawn in-app until licensed photos are approved (CLIENT?-3) |

Week-by-week history: [`docs/PROGRESS.md`](docs/PROGRESS.md). What is left and who does it: [`docs/HANDOVER.md`](docs/HANDOVER.md), [`docs/ROADMAP-TO-PRODUCTION.md`](docs/ROADMAP-TO-PRODUCTION.md) and the 200-item [`docs/GAP-REGISTER.md`](docs/GAP-REGISTER.md). The 10,000-patient simulation: [`docs/testing/SIMULATION-REPORT.md`](docs/testing/SIMULATION-REPORT.md). Draft clinical safety procedures: [`docs/clinical/`](docs/clinical). Running it: [`docs/operations/`](docs/operations) (deployment, clinic onboarding, support). Plain-language guides: [`docs/guides/`](docs/guides).

## Repository map

```
apps/
  patient-app/        Godot 4.5 client: core/ (coordinator, adaptation, services incl. Api),
                      sdk/ (GameModule SDK 1.1), shell/ (screens), modules/d1…d7/ (21 tasks),
                      locales/ (en, ta, hi), tests/ (headless runner)
  clinic-portal/      React 18 + TypeScript portal (Vite 8, React Router 7, Recharts, Vitest)
services/api/         Go API: internal/{auth,db,migrate,telemetry,events,patients,accounts,httpx,server}
                      migrations/ (embedded, 0001–0004)
contracts/            OpenAPI 3.1, JSON Schemas, examples, validate_contracts.py
infra/                docker-compose.yml (local), dev-seed.sql, production/ (hosting kit)
tools/                check.sh (local gate), e2e/ (whole-system test), media/
docs/                 design/ (client spec + per-domain specs), architecture/, requirements/,
                      security/, operations/, adr/, sdk/, research/, reports/, PROGRESS.md
viz/architecture-3d/  Interactive 3D architecture explorer
```

## Run it

```bash
# Everything local: PostgreSQL, migrations, synthetic seed, API on :8080
docker compose -f infra/docker-compose.yml up --build

# Clinic portal on :5173 (or use "Explore with synthetic demo data" without the API)
cd apps/clinic-portal && npm ci && npm run dev

# Patient app (Godot 4.5.1)
godot --path apps/patient-app

# Checks
tools/check.sh                                  # app tests + contracts (run before every commit)
(cd services/api && go test ./...)              # API unit tests; set THELIVU_TEST_DATABASE_URL for integration
(cd apps/clinic-portal && npm test)
tools/e2e/run.sh                                # real database + API + headless app, end to end
```

Dev sign-in: `clinician@dev.thelivu.in` / `thelivu-dev` (synthetic data only). Demo app IDs containing `DEMO` sign in offline, e.g. `THL-DEMO-01` with PIN `2468`.

Web-build deep links for demos: `#screen=home&lang=ta`, `#game=d2_sort_deliveries`, `#play=d6_shop_budget&level=4&lang=hi`.

## Deploy

See [`docs/operations/DEPLOYMENT.md`](docs/operations/DEPLOYMENT.md): host options in India, first deployment step by step, backups, scaling and monitoring.

## Principles

1. **Same mechanism, different scenery.** Themes change what a task looks like, never what the brain must do. Difficulty lives only in the level table, one variable at a time.
2. **Errorless and respectful.** Gentle feedback, no red error colour, practice that never counts, and an "I'm not feeling well" button on every screen.
3. **Evidence first.** Every task has a specification linked to the client's design document; deviations are written down for the clinicians to decide.
4. **Privacy by design.** Clinic-issued IDs, clinic isolation in the database, consent per purpose, pseudonymised research export, audit of every access.

## Documentation

- Client spec reconciliation: [`THL-DES-001`](docs/design/THL-DES-001-client-spec-reconciliation.md) · task specs [`THL-SPEC-D1…D7`](docs/design)
- [Architecture](docs/architecture/ARCHITECTURE.md) · [Requirements and traceability](docs/requirements/REQUIREMENTS.md) · [ADRs](docs/adr)
- [Security and data protection](docs/security/DATA-PROTECTION.md) · [Deployment](docs/operations/DEPLOYMENT.md)
- [Module guide (SDK 1.1)](docs/sdk/MODULE_GUIDE.md) · [Research dossiers](docs/research) · [Reports](docs/reports)

Proprietary. See `LICENSE` and `CREDITS.md`.
