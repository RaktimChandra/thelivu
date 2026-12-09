# ADR-0007 · Align the game set and domain numbering to the client's 21 tasks

- Status: accepted · 2026-12-09
- Context: The client's design document of 1 Dec 2026 names 21 tasks, 3 per MATRICS domain, and numbers the domains with Attention first. Ten games built earlier only partly overlap with that list.
- Decision:
  - The 21 client tasks are the official set.
  - Domain order and module IDs follow the client numbering (`d1_` = attention … `d7_` = social).
  - Four earlier games are reworked into client tasks; six are moved to `modules/_archive` with `status: archived`. The registry ignores them for patients and sessions, but their tests still run.
- Consequences:
  - Module IDs change, so demo-phone data from APKs 0.1–0.2 is reset on upgrade (no real participant data exists yet).
  - Earlier research dossier THL-RES-001 stays as background; the per-domain specs in `docs/design` are now authoritative.
