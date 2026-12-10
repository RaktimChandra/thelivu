# Thelivu system architecture

| Field | Value |
| --- | --- |
| Version | 1.0, 10 Dec 2026 |
| Owner | Engineering (Raktim Chandra) |
| Status | All three parts built and tested together: patient app 0.3.2 (21 client tasks), API 2.8.0 (release 0.4.0), clinic portal; production hosting kit verified in CI |

## 1. Context

```mermaid
flowchart LR
  P[Patient<br/>Android phone] -->|trains daily, offline-first| APP[Patient app<br/>Godot 4.5]
  APP -->|HTTPS · sign-in · trial and event batches · alerts| API[Thelivu API<br/>Go modular monolith]
  API -->|clinician overrides| APP
  C[Clinician / clinic admin] --> PORTAL[Clinic portal<br/>React 18 + TypeScript]
  A[Platform admin] --> PORTAL
  PORTAL -->|HTTPS| API
  API --> DB[(PostgreSQL 16<br/>row-level security per clinic)]
  API -->|consent-gated, pseudonymised<br/>research export| R[(Research / model-training<br/>dataset, outside the clinic)]
```

All traffic goes through Caddy (HTTPS, security headers, load balancing) in production; see `docs/operations/DEPLOYMENT.md`.

## 2. Tenancy and roles

| Role | Sees | Can change |
| --- | --- | --- |
| `platform_admin` | All clinics, all staff; research export (pseudonymised, consent-gated) | Onboard / suspend clinics, add staff anywhere |
| `clinic_admin` | Patients and staff of their own clinic | Staff of their clinic, plus everything a clinician can |
| `clinician` | Patients of their clinic | Enrol, overrides, consent, patient account state, alert follow-up |
| `patient` | Own data | Plays; writes own trials, events and alerts |

Clinic isolation is enforced **in the database**. Each request opens a transaction that sets `app.role`, `app.clinic_id`, `app.patient_id` and `app.user_id`; row-level security policies filter every table by them. The same transaction first checks the account is still allowed (`auth_session_ok`: patient active, staff enabled, clinic active, token not revoked). Details: `docs/security/DATA-PROTECTION.md`.

## 3. Patient app

```mermaid
flowchart TB
  subgraph Shell
    S1[Screens: language · sign-in · readiness · home · library · game · review · progress · settings · safety]
  end
  subgraph Core
    APPC[App coordinator] --> ENG[SessionEngine<br/>~30-45 min · domain blocks]
    APPC --> BA[BlockAdapter<br/>accuracy first, speed second · fatigue hold]
    REG[ModuleRegistry<br/>discovers module.json] --> SDK
    STORE[Store<br/>encrypted offline state]
    TEL[Telemetry<br/>trial + event JSONL queues]
    API2[Api<br/>sign-in · sync every 2 min and after sessions · overrides · alerts]
    I18N[I18n en / ta / hi] ; VOICE[Voice<br/>recorded clip, then TTS]
  end
  subgraph SDK[Game Module SDK 1.1]
    GM[GameModule base<br/>trial loop · timing · pause · demo · scored/unscored · multi-item trials]
    UI[Shared widgets<br/>FillerTask · PickGrid]
  end
  subgraph Modules[21 client tasks, 7 domains × 3]
    D1[1.A-1.C attention] ; D2[2.A-2.C speed] ; D3[3.A-3.C working memory] ; D4[4.A-4.C verbal]
    D5[5.A-5.C visual] ; D6[6.A-6.C reasoning] ; D7[7.A-7.C social cognition]
  end
  Modules --> GM
  GM --> TEL --> API2
```

Key properties:

- **Offline-first.** Everything works without a network. Rows queue on the phone and upload when online; the server ignores duplicates, so retries are safe.
- **Client spec built in.** Each task changes exactly one difficulty variable per level step, has a strategy prompt and an everyday transfer activity, and adapts between blocks (up after two steady blocks at ≥80% accuracy and ≥70% within the time goal; down after a block under 60% or two under 70%; hold when tired). Specs: `docs/design/THL-SPEC-D1…D7`.
- **Plug-in modules.** A task is a folder with `module.json`, `levels.json`, themes and translations; the registry validates it and skips a broken one safely. Guide: `docs/sdk/MODULE_GUIDE.md`.
- **Accurate timing.** Response time is monotonic time since the stimulus appeared, minus paused time.
- **Safe on shared phones.** A different patient signing in never uploads the previous person's unsent rows.

## 4. API (Go modular monolith)

| Package | Responsibility |
| --- | --- |
| `internal/auth` | Tokens (HS256), bcrypt secrets, Thelivu IDs, weak-PIN check |
| `internal/db` | Tenant-scoped transactions, session check |
| `internal/migrate` + `migrations/` | Embedded SQL migrations (0001 schema and RLS, 0002 events and research pseudonyms, 0003 accounts and revocation, 0004 alert follow-up, 0005 two-factor, 0006 notices, agreements and consent detail, 0007 erasure, retention and delete rights, 0008 daily roll-up for the roster) with advisory lock |
| `internal/telemetry`, `internal/events` | Validate and store trial and event batches (idempotent) |
| `internal/patients` | Roster, progress, three outcomes, overrides, consent, research export, audit |
| `internal/accounts` | Clinics, staff, passwords, patient account state |
| `internal/httpx` | JSON, problem responses, CORS, security headers, request logging, rate limit |
| `internal/server` | Routes (32), role checks, two-factor gate, error mapping |

The contract is `contracts/openapi.yaml` (2.8.0, 58 routes). Emails go through a database outbox sent by a worker in each API instance (ADR-0013); billing keeps per-clinic contracts and immutable GST invoices and never locks patients out (ADR-0014). `contracts/validate_contracts.py` fails the build if a served route is undocumented (or the reverse) or if CORS does not allow a served method.

## 5. Clinic portal

React 18 + TypeScript, Vite 8, React Router 7, Recharts. Screens: sign-in (or synthetic demo as clinic or platform admin), patients (roster, enrolment with printable hand-over card), patient (progress charts, three outcomes, difficulty override, consent, account), safety alerts (follow-up notes), staff, clinics, my account. The task list is generated from the app's manifests, so it cannot drift. When the server ends a session the portal returns to sign-in.

## 6. Data captured

Per trial (schema 1.0, SDK 1.1): `event_id, session_id, module_id, module_version, theme_id, level, index, practice, outcome, correct, rt_ms, t_onset_ms, soft_goal_ms, stair_success, scored, n, n_correct, stimulus{…}, response{…}, recorded_at, schema_version`.

Per event: `block` (decision and reason), `strategy_response`, `transfer_log`, `hint`, `readiness`, `break_offer`, `session`.

These give the client's three outcomes separately: game performance, strategy use and daily-life transfer, plus readiness and support signals.

## 7. Verification

| Layer | How |
| --- | --- |
| App | 51 Godot test suites: logic of all 21 tasks, content, one-variable levels, contracts, i18n parity, self-play |
| API | Unit tests; integration test against real PostgreSQL (RLS isolation, revocation, accounts, consent, research export, alerts) |
| Portal | Component tests; live browser runs against the real API |
| Whole system | `tools/e2e/run.sh`: real database, API and headless app, from enrolment to the clinician reading outcomes, including device sign-out and shared-phone switch |
| Production | CI `production-stack`: real images, Caddy HTTPS, migrations, rate limit, backup |
| Supply chain | `govulncheck`, `npm audit`, `gofmt`, `actionlint` |

## 8. Decisions

See [`docs/adr`](../adr): Godot client (0001), module plug-ins (0002), theme packs (0003), staircase (0004, superseded by 0008), real media (0005), modular monolith with RLS (0006), alignment to the client's 21 tasks (0007), block-based adaptation (0008), strategy and transfer (0009).
