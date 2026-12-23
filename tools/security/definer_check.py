#!/usr/bin/env python3
"""Check every SECURITY DEFINER function in the database migrations (GAP G-106).

A security-definer function runs with its owner's rights and skips row-level
security, so each one is a place where one clinic could reach another's data. For
the final version of every such function (the last migration that creates it,
unless a later one drops it) this checks:

  1. it sets search_path (otherwise a schema planted by a caller could hijack it);
  2. EXECUTE is revoked from PUBLIC (only the app role may call it);
  3. it guards who may use it: it calls app_role(), app_clinic(),
     app_is_platform(), app_is_staff_of(), app_patient() or reads app.user_id, or it
     is listed in OPEN below with the reason it needs no guard.

Writes docs/security/DEFINER-REVIEW.md (the list a second reviewer works through)
and exits 1 if a function fails a check. Run: python3 tools/security/definer_check.py
"""
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
MIG = sorted((ROOT / "services/api/migrations").glob("*.up.sql"))
GUARDS = re.compile(r"app_role\(\)|app_clinic\(\)|app_is_platform\(\)|app_is_staff_of\(|app_patient\(\)|app\.user_id|app_may_see|app_sees_patient")

# Functions that are safe without a caller check, and why. A second reviewer
# confirms each reason (docs/security/DEFINER-REVIEW.md).
OPEN = {
    "auth_patient_lookup": "sign-in: returns only the PIN hash and status for one Thelivu ID; the API compares the PIN and rate-limits sign-in",
    "auth_staff_lookup": "sign-in: returns only the password hash and state for one email; rate-limited",
    "auth_session_ok": "says whether a token's account is still allowed; returns a boolean only",
    "patient_pseudonym": "derives the owner's pseudonym from an ID the caller already has",
    "outbox_claim": "mail worker: claims queued emails; the app role is the only caller (EXECUTE revoked from public)",
    "outbox_result": "mail worker: records a send result for one email id",
    "outbox_prune": "mail worker: deletes sent emails older than 30 days",
    "outbox_alert": "queues an alert email to the opted-in staff who may see that patient (0033); called inside alert-raising transactions",
    "staff_may_see_patient": "returns one boolean; not granted to the app role, so only the alert-email functions (0033) can call it",
    "outbox_escalation": "queues an escalation email; called by the hourly job",
    "client_errors_record": "error reports are anonymous by design (no sign-in); capped per day and per error",
    "client_errors_24h": "returns one number for monitoring",
    "rate_hit": "counts sign-in attempts per address for the rate limit",
    "ops_status": "counts for monitoring; no personal data",
    "audit_skip_repeat_views": "trigger: drops a repeated view entry; reads only the caller's own entries",
    "raise_missed_day_alerts": "hourly job (system role); raises alerts, returns Thelivu IDs for the clinic's own emails",
    "billing_reminders_due": "checks app_role() itself",
    "staff_signin_record": "sign-in: notes a successful sign-in for the person's own list (G-118); called by the API's sign-in code after the password and code were checked",
    "security_failure": "sign-in: counts one failed sign-in per address (account names only hashed); called by the API's sign-in code before anyone is signed in",
    "security_events_24h": "returns one number for monitoring",
    "clinic_requires_2fa": "sign-in: says whether a clinic requires two-factor; no personal data",
    "clinic_display_name": "sign-in: returns only the name of the clinic of the account whose password was just checked, so the portal can show it; no personal data",
    "auth_patient_result": "sign-in: records one attempt's result for the patient just looked up (lock-out after 5 failures); called only by the API's sign-in code",
    "auth_staff_result": "sign-in: same for staff; also records the last sign-in time",
    "auth_staff_totp_used": "sign-in: remembers the last authenticator code used, so it cannot be replayed",
    "auth_patient_app_version": "sign-in: stores the app version a patient signed in with (validated as a version number)",
    "auth_staff_reset_request": "password reset request: answers nothing to the caller about whether the address exists; at most 3 a hour per person",
    "auth_staff_reset_complete": "password reset: works only with the hash of a valid, unused, unexpired link token",
}


def strip_comments(sql):
    return re.sub(r"--[^\n]*", "", sql)


def main():
    funcs = {}   # name -> (file, body)
    for f in MIG:
        sql = strip_comments(f.read_text())
        for m in re.finditer(r"drop function (?:if exists )?([a-z_0-9]+)", sql, re.I):
            funcs.pop(m.group(1).lower(), None)
        for m in re.finditer(r"create (?:or replace )?function ([a-z_0-9]+)\s*\((.*?)\$\$(.*?)\$\$", sql, re.I | re.S):
            name, head, body = m.group(1).lower(), m.group(2), m.group(3)
            if re.search(r"security\s+definer", head, re.I):
                funcs[name] = (f.name, head, body, sql)
            else:
                funcs.pop(name, None)
    rows, fails = [], []
    for name in sorted(funcs):
        fname, head, body, sql = funcs[name]
        path_ok = bool(re.search(r"set\s+search_path", head, re.I))
        revoked = bool(re.search(r"revoke all on function[^;]*\b" + name + r"\b[^;]*from public", "\n".join(strip_comments(x.read_text()) for x in MIG), re.I | re.S))
        guard = GUARDS.search(body)
        why = OPEN.get(name)
        trigger = bool(re.search(r"returns\s+trigger", head, re.I))
        problems = []
        if trigger:
            why = why or "trigger: runs only on its table's insert or update and cannot be called directly"
        if not path_ok:
            problems.append("no search_path")
        if not revoked and not trigger:
            problems.append("EXECUTE not revoked from public")
        if not guard and not why:
            problems.append("no caller check and no recorded reason")
        rows.append((name, fname, "yes" if path_ok else "**no**", "yes" if revoked else "n/a (trigger)" if trigger else "**no**",
                     f"`{guard.group(0)}`" if guard else f"open: {why}" if why else "**none**", "; ".join(problems) or "ok"))
        if problems:
            fails.append(f"{name} ({fname}): {', '.join(problems)}")
    out = ROOT / "docs/security/DEFINER-REVIEW.md"
    lines = ["# Security-definer functions: review list (THL-SEC-DEF)", "",
             "Generated by `tools/security/definer_check.py` (part of `tools/check.sh`). Each of these",
             "functions runs with the database owner's rights and skips row-level security, so each",
             "is a place where one clinic could reach another's data (GAP G-106).", "",
             "**Automated checks** (all must pass): search_path is set; EXECUTE is revoked from PUBLIC;",
             "the function checks who is calling, or has a recorded reason why it need not.", "",
             "**Still needed:** a second person reads each function against its row, ticks the last",
             "column and signs below. The automated check finds missing guards, not wrong ones.", "",
             f"{len(rows)} functions.", "",
             "| Function | Last defined in | search_path | Revoked from public | Caller check | Automated result | Reviewed by |",
             "|---|---|---|---|---|---|---|"]
    for r in rows:
        lines.append("| `" + r[0] + "` | " + " | ".join(r[1:]) + " | |")
    lines += ["", "Reviewer: ____________________  Date: __________  Signature: ____________________", ""]
    out.write_text("\n".join(lines))
    for f in fails:
        print("  FAIL", f)
    print(f"definer check: {len(rows)} functions, {len(fails)} failed")
    return 1 if fails else 0


if __name__ == "__main__":
    sys.exit(main())
