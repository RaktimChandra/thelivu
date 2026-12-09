# Thelivu · engineering progress log

Newest first. Each entry: date (IST), what changed, evidence (tests, commits), what's next.
This file exists so that anyone, including a new engineer, can see exactly where the project stands.

## 2026-12-09 · Client spec alignment begins

- Received the client's task-design document (1 Dec 2026); stored in `docs/client/`.
- Reconciliation: `docs/design/THL-DES-001-client-spec-reconciliation.md`. 21 official tasks; 4 earlier games reworked, 6 archived, 17 new.
- Decisions: ADR-0007 (client numbering and task set), ADR-0008 (block-based adaptation, supersedes ADR-0004), ADR-0009 (strategy and transfer as separate outcomes).
- Requirements traceability: `docs/requirements/REQUIREMENTS.md`.
- Plan, in order:
  - P1: platform (domain order, adapter, strategy, transfer, readiness, audio);
  - P2–P8: Domains 1–7;
  - P9: server and portal;
  - P10: verification, APK, test plan, report.

## 2026-11-21 · Demo APK 0.2.0

- 10 games (earlier set), clinic portal, Go API with row-level security, 3D architecture explorer, CI.
- Commits `d886db8` … `452b4a6`.
