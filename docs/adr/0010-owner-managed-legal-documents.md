# ADR-0010 · Notices and agreements are versioned documents the owner publishes

- Status: accepted · 2026-12-10
- Context: The owner sells subscriptions to clinics and must be able to draft the notices and agreements that clinics, staff and patients accept, change them over time, and prove who accepted which version. Patients must get a notice in their own language (DPDP Rules 2025, rule 3) and be able to give and withdraw optional choices as easily as each other.
- Decision:
  - `legal_documents` holds versions by kind and language; drafts are editable, publishing freezes the text, fills `{{VERSION}}` and `{{DATE}}`, and retires the previous version. Publishing is refused while any other `{{BLANK}}` remains. `{{CLINIC_NAME}}` is filled per patient when the notice is shown, so one notice per language serves every clinic.
  - `legal_acceptances` is append-only evidence: party, version, language, who, when, choices.
  - Clinic staff are blocked (403 `agreements_required`) until their clinic admin has accepted the current clinic agreement and data processing agreement and they have accepted the current staff terms. Only a clinic admin can accept for a clinic.
  - The patient notice is acknowledged in the app; the three optional choices become consent rows with `method = app`. Care is never an app choice: it comes from the signed form.
  - Seven templates ship with the API and are copied into the portal (demo) and the app (offline demo); `tools/check.sh` fails if the copies drift.
- Consequences:
  - The owner can change terms without a code change; every acceptance can be shown to an auditor.
  - Legal text is the owner's responsibility: the templates are drafts for counsel.
