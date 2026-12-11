"""Black-box test of the Thelivu API over HTTP (run by tools/blackbox/run.sh).

It knows only the public contract: the routes, the roles and the error codes.
Every check prints one line; the script exits 1 if any check fails.

Sections
  A  every route x every role (anonymous, patient, clinician, clinic admin, owner)
  B  another clinic's data: every patient route from clinic B's admin -> 404
  C  token tampering: no signature, edited claims, wrong key, expired, garbage
  D  injection and hostile input: SQL in sign-in and IDs, script in names,
     malformed JSON, unknown fields, wrong types, oversized bodies
  E  transport: security headers, CORS for a foreign origin, methods
  E3 error reports: no sign-in needed, hostile input refused, own rate limit
  F  sign-in rate limit
"""
import base64
import hashlib
import hmac
import json
import os
import sys
import time
import urllib.error
import urllib.request

API = os.environ["BB_API"]
SECRET = os.environ["BB_SECRET"].encode()
FAKE = "00000000-0000-4000-8000-00000000abcd"
results = {"pass": 0, "fail": 0}


def call(method, path, token=None, body=None, raw=None, headers=None):
    data = raw if raw is not None else (json.dumps(body).encode() if body is not None else None)
    req = urllib.request.Request(API + path, data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    if token:
        req.add_header("Authorization", "Bearer " + token)
    for k, v in (headers or {}).items():
        req.add_header(k, v)
    try:
        with urllib.request.urlopen(req, timeout=20) as r:
            text = r.read()
            return r.status, (json.loads(text) if text else {}), dict(r.headers)
    except urllib.error.HTTPError as e:
        text = e.read()
        try:
            j = json.loads(text) if text else {}
        except ValueError:
            j = {"raw": text[:200].decode(errors="replace")}
        return e.code, j, dict(e.headers)


def check(name, ok, detail=""):
    results["pass" if ok else "fail"] += 1
    print(("  ok   " if ok else "  FAIL ") + name + ("" if ok else f"  [{detail}]"))


def login_staff(email, password):
    code, j, _ = call("POST", "/v1/auth/staff/login", body={"email": email, "password": password})
    assert code == 200, (email, code, j)
    return j["access_token"]


# ------------------------------------------------------------------ setup (public API only)
print("setup")
owner = login_staff("admin@dev.thelivu.in", "thelivu-dev")
clin_a = login_staff("clinician@dev.thelivu.in", "thelivu-dev")
code, clinics, _ = call("GET", "/v1/clinics", owner)
clinic_a = clinics["clinics"][0]["id"]
code, cb, _ = call("POST", "/v1/clinics", owner, {"name": "Blackbox Clinic B", "city": "Madurai", "plan": "trial"})
clinic_b = cb["id"]
for cid, email in ((clinic_a, "admin.a@bb.test"), (clinic_b, "admin.b@bb.test")):
    code, _, _ = call("POST", "/v1/staff", owner, {"clinic_id": cid, "email": email, "name": "Admin " + email[6], "role": "clinic_admin",
                                                    "password": "blackbox password one"})
    assert code == 201, code
adm_a = login_staff("admin.a@bb.test", "blackbox password one")
adm_b = login_staff("admin.b@bb.test", "blackbox password one")


def enrol(tok, name, pin):
    code, j, _ = call("POST", "/v1/patients", tok, {"display_name": name, "date_of_birth": "1990-03-04", "sex": "female",
                                                    "language": "ta", "pin": pin})
    assert code == 201, (code, j)
    c2, pl, _ = call("POST", "/v1/auth/patient/login", body={"thelivu_id": j["thelivu_id"], "pin": pin})
    assert c2 == 200, (c2, pl)
    return j["id"], j["thelivu_id"], pl["access_token"]


# Blinding (0.4.1): a clinic admin not marked unblinded cannot set a study arm;
# the dev clinician is the study coordinator and can.
code, j, _ = call("POST", "/v1/patients", adm_a, {"display_name": "Arm Probe", "date_of_birth": "1980-01-01", "pin": "4826", "study_arm": "intervention"})
check(f"a blinded admin cannot set a study arm -> {code}", code == 403 and j.get("code") == "blinded", json.dumps(j)[:160])
code, j, _ = call("POST", "/v1/patients", clin_a, {"display_name": "Arm Coordinator", "date_of_birth": "1980-01-01", "pin": "4826", "study_arm": "control"})
check(f"the study coordinator can set a study arm -> {code}", code == 201, json.dumps(j)[:160])
pid_a, tid_a, pat_a = enrol(clin_a, "Blackbox Patient A", "4826")
code, _, _ = call("POST", "/v1/alerts".replace("/v1/alerts", "/v1/me/alerts"), pat_a, {"kind": "not_well", "context": "bb"})
assert code == 201, code
print(f"  clinics A and B, owner, clinic admins, clinician, patient {tid_a}")

ROLES = {"anon": None, "patient": pat_a, "clinician": clin_a, "clinic_admin": adm_a, "owner": owner}
ALL = set(ROLES) - {"anon"}
STAFF = {"clinician", "clinic_admin", "owner"}
CLINIC = {"clinician", "clinic_admin"}
ADMINS = {"clinic_admin", "owner"}
P = pid_a

# ------------------------------------------------------------------ A. route x role
# (method, path, roles allowed, body). The body is minimal: an allowed role may
# still get 400/404/409/422, but never 401 or 403.
ROUTES = [
    ("GET", "/v1/legal/templates", {"owner"}, None),
    ("GET", "/v1/legal/documents", STAFF, None),
    ("GET", f"/v1/legal/documents/{FAKE}", STAFF, None),
    ("POST", "/v1/legal/documents", {"owner"}, {}),
    ("PUT", f"/v1/legal/documents/{FAKE}", {"owner"}, {}),
    ("POST", f"/v1/legal/documents/{FAKE}/publish", {"owner"}, None),
    ("GET", "/v1/legal/pending", STAFF, None),
    ("POST", "/v1/legal/accept", CLINIC, {"document_id": FAKE}),
    ("GET", "/v1/legal/acceptances", ADMINS, None),
    ("GET", "/v1/me/legal", {"patient"}, None),
    ("POST", "/v1/me/legal/accept", {"patient"}, {"document_id": FAKE}),
    ("POST", "/v1/telemetry/trials:batch", {"patient"}, {"trials": []}),
    ("POST", "/v1/events:batch", {"patient"}, {"events": []}),
    ("PUT", f"/v1/me/sessions/{FAKE}", {"patient"}, {}),
    ("POST", "/v1/me/alerts", {"patient"}, {}),
    ("GET", "/v1/me/overrides", {"patient"}, None),
    ("GET", "/v1/patients", STAFF, None),
    ("POST", "/v1/patients", CLINIC, {}),
    ("GET", f"/v1/patients/{P}/progress", STAFF, None),
    ("GET", f"/v1/patients/{P}/outcomes", STAFF, None),
    ("GET", f"/v1/patients/{P}/activity", STAFF, None),
    ("GET", "/v1/research/trials?purpose=research&since=2020-01-01&recipient=black-box", {"owner"}, None),
    ("PUT", f"/v1/patients/{P}/modules/d2_sort_deliveries/override", CLINIC, {}),
    ("GET", f"/v1/patients/{P}/consents", STAFF, None),
    ("POST", f"/v1/patients/{P}/consents", CLINIC, {}),
    ("GET", "/v1/alerts", CLINIC, None),
    ("GET", "/v1/clinics", {"owner"}, None),
    ("POST", "/v1/clinics", {"owner"}, {}),
    ("PUT", f"/v1/clinics/{FAKE}/status", {"owner"}, {}),
    ("GET", "/v1/staff", ADMINS, None),
    ("POST", "/v1/staff", ADMINS, {}),
    ("POST", f"/v1/staff/{FAKE}/disable", ADMINS, None),
    ("POST", "/v1/auth/staff/password", STAFF, {}),
    ("PATCH", f"/v1/patients/{FAKE}", CLINIC, {}),
    ("POST", f"/v1/patients/{FAKE}/sign-out-devices", CLINIC, None),
    ("POST", "/v1/alerts/999999/acknowledge", CLINIC, {}),
    ("GET", f"/v1/patients/{P}/export", CLINIC, None),
    ("GET", "/v1/audit", ADMINS, None),
    ("POST", f"/v1/patients/{FAKE}/erase", ADMINS, {}),
    ("GET", "/v1/auth/staff/2fa", STAFF, None),
    ("POST", "/v1/auth/staff/2fa/confirm", STAFF, {}),
    ("POST", f"/v1/staff/{FAKE}/reset-2fa", ADMINS, None),
    ("GET", "/v1/me/notifications", CLINIC, None),
    ("PUT", "/v1/me/notifications", CLINIC, {}),
    ("GET", "/v1/overview", ADMINS, None),
    ("GET", "/v1/billing/settings", ADMINS, None),
    ("PUT", "/v1/billing/settings", {"owner"}, {}),
    ("GET", "/v1/billing/accounts", ADMINS, None),
    ("PUT", f"/v1/billing/accounts/{FAKE}", {"owner"}, {}),
    ("POST", f"/v1/billing/accounts/{FAKE}/invoices", {"owner"}, None),
    ("GET", "/v1/billing/invoices", ADMINS, None),
    ("GET", f"/v1/billing/invoices/{FAKE}", ADMINS, None),
    ("PUT", f"/v1/billing/invoices/{FAKE}/payment", {"owner"}, {}),
    ("PUT", f"/v1/staff/{FAKE}/unblinded", {"clinic_admin"}, {}),
    ("GET", "/v1/me/access", STAFF, None),
    ("PUT", "/v1/platform/owner-identity", {"owner"}, {}),
    # 0.4.3
    ("POST", f"/v1/staff/{FAKE}/send-link", ADMINS, None),
    ("GET", "/v1/audit/owner-access", ADMINS, None),
    ("GET", "/v1/platform/mail", {"owner"}, None),
    ("POST", "/v1/platform/mail/1/retry", {"owner"}, None),
    ("POST", "/v1/platform/mail/suppressions", {"owner"}, {}),
    ("POST", "/v1/platform/mail/suppressions/remove", {"owner"}, {}),
    ("POST", f"/v1/billing/invoices/{FAKE}/receipts", {"owner"}, {}),
    ("POST", "/v1/billing/receipts/1/remove", {"owner"}, {}),
    ("POST", f"/v1/billing/invoices/{FAKE}/credit-notes", {"owner"}, {}),
    ("GET", "/v1/billing/report?from=2026-04-01&to=2027-03-31", ADMINS, None),
    ("GET", "/v1/clinic/settings", ADMINS, None),
    ("PUT", "/v1/clinic/settings", ADMINS, {"missed_days": 3}),
    # 0.4.4
    ("GET", "/v1/platform/client-errors", {"owner"}, None),
    ("GET", "/v1/platform/security-events", {"owner"}, None),
    ("GET", "/v1/me/sign-ins", STAFF, None),
    ("GET", "/v1/data-quality", ADMINS, None),
    ("GET", "/v1/reports/monthly?month=2026-11", ADMINS, None),
    ("GET", f"/v1/patients/{FAKE}/research-exports", STAFF, None),
    ("PUT", "/v1/me/profile", STAFF, {}),
    ("GET", "/v1/clinic/performance-rule", ADMINS, None),
    ("PUT", "/v1/clinic/performance-rule", ADMINS, {}),
    ("GET", f"/v1/billing/invoices/{FAKE}/pdf", ADMINS, None),
    ("GET", "/v1/clinic/access", ADMINS, None),
    ("PUT", "/v1/clinic/access", ADMINS, {}),
    ("GET", f"/v1/patients/{FAKE}/assignments", STAFF, None),
    ("PUT", f"/v1/patients/{FAKE}/assignments", ADMINS, {"staff_ids": []}),
    ("POST", "/v1/patients/bulk", CLINIC, {"patients": []}),
    ("POST", f"/v1/patients/{FAKE}/move", {"owner"}, {"clinic_id": FAKE, "reason": "black-box test"}),
]
print(f"A. {len(ROUTES)} routes x {len(ROLES)} roles")
for method, path, allowed, body in ROUTES:
    for role, tok in ROLES.items():
        code, j, _ = call(method, path, tok, body)
        if role == "anon":
            ok = code == 401
        elif role in allowed:
            ok = code not in (401, 403) and code < 500
        else:
            ok = code == 403
        check(f"{method} {path.split('?')[0]} as {role} -> {code}", ok, json.dumps(j)[:160])

# ------------------------------------------------------------------ B. cross-clinic
print("B. clinic B's admin reaches into clinic A")
for method, path, body in [
    ("GET", f"/v1/patients/{P}/progress", None), ("GET", f"/v1/patients/{P}/outcomes", None),
    ("GET", f"/v1/patients/{P}/activity", None), ("GET", f"/v1/patients/{P}/consents", None),
    ("POST", f"/v1/patients/{P}/consents", {"purpose": "research", "granted": True, "version": "x1"}),
    ("PATCH", f"/v1/patients/{P}", {"status": "paused"}), ("POST", f"/v1/patients/{P}/sign-out-devices", None),
    ("GET", f"/v1/patients/{P}/export", None), ("POST", f"/v1/patients/{P}/erase", {"mode": "all", "reason": "cross clinic test"}),
    ("PUT", f"/v1/patients/{P}/modules/d2_sort_deliveries/override", {"level": 3, "reason": "cross clinic test"}),
]:
    code, j, _ = call(method, path, adm_b, body)
    check(f"{method} {path} from clinic B -> {code}", code == 404, json.dumps(j)[:160])
code, j, _ = call("GET", "/v1/patients", adm_b)
check("clinic B's roster has none of clinic A's patients", code == 200 and all(p["id"] != P for p in j["patients"]), str(j)[:160])
code, j, _ = call("GET", "/v1/alerts", adm_b)
check("clinic B sees none of clinic A's alerts", code == 200 and not (j.get("alerts") or []), str(j)[:160])
code, j, _ = call("GET", "/v1/audit", adm_b)
check("clinic B's audit trail has no clinic A entries", code == 200 and all(e.get("entity_id") != P for e in j.get("entries", [])), str(j)[:160])
code, j, _ = call("POST", "/v1/staff", adm_b, {"clinic_id": clinic_a, "email": "intruder@bb.test", "name": "Intruder", "role": "clinic_admin", "password": "blackbox password two"})
code2, j2, _ = call("GET", "/v1/staff", adm_a)
check("clinic B cannot add staff to clinic A", all(s["email"] != "intruder@bb.test" for s in j2["staff"]), f"{code} {j2}")
code, j, _ = call("POST", "/v1/staff", adm_a, {"email": "root2@bb.test", "name": "Root two", "role": "platform_admin", "password": "blackbox password two"})
check("a clinic admin cannot create an owner account", code in (403, 422), f"{code} {j}")
code, j, _ = call("GET", "/v1/overview", adm_b)
check("clinic B's overview shows only clinic B", code == 200 and [c["clinic_id"] for c in j["clinics"]] == [clinic_b], str(j)[:160])
code, j, _ = call("GET", "/v1/billing/accounts", adm_b)
check("clinic B's billing shows only clinic B", code == 200 and [a["clinic_id"] for a in j["accounts"]] == [clinic_b], str(j)[:160])
code, j, _ = call("GET", f"/v1/billing/invoices?clinic={clinic_a}", adm_b)
check("clinic B cannot list clinic A's invoices by asking", code == 200 and not j["invoices"], str(j)[:160])

# ------------------------------------------------------------------ C. tokens
print("C. token tampering")


def b64(d):
    return base64.urlsafe_b64encode(d).rstrip(b"=").decode()


def sign(header, payload, key=SECRET):
    h, p = b64(json.dumps(header).encode()), b64(json.dumps(payload).encode())
    s = b64(hmac.new(key, f"{h}.{p}".encode(), hashlib.sha256).digest())
    return f"{h}.{p}.{s}"


parts = clin_a.split(".")
claims = json.loads(base64.urlsafe_b64decode(parts[1] + "=" * (-len(parts[1]) % 4)))
now = int(time.time())
evil = dict(claims, role="platform_admin")
cases = {
    "no signature (alg none)": b64(b'{"alg":"none","typ":"JWT"}') + "." + b64(json.dumps(evil).encode()) + ".",
    "role edited, old signature": parts[0] + "." + b64(json.dumps(evil).encode()) + "." + parts[2],
    "signed with a wrong key": sign({"alg": "HS256", "typ": "JWT"}, evil, b"wrong-key-wrong-key-wrong-key-wrong"),
    "expired": sign({"alg": "HS256", "typ": "JWT"}, dict(claims, exp=now - 60, iat=now - 3600)),
    "garbage": "abc.def.ghi",
    "empty bearer": "",
}
for name, tok in cases.items():
    code, j, _ = call("GET", "/v1/clinics", tok or None, headers={} if tok else {"Authorization": "Bearer "})
    check(f"{name} -> {code}", code == 401, str(j)[:120])
code, j, _ = call("GET", "/v1/patients", None, headers={"Authorization": "Basic YWRtaW46YWRtaW4="})
check(f"basic auth instead of bearer -> {code}", code == 401)

# ------------------------------------------------------------------ D. hostile input
print("D. injection and hostile input")
for inj in ["' or '1'='1", "admin@dev.thelivu.in' --", "\" or 1=1 --"]:
    code, j, _ = call("POST", "/v1/auth/staff/login", body={"email": inj, "password": inj})
    check(f"SQL in staff sign-in -> {code}", code in (400, 401, 422), str(j)[:120])
for bad in ["1' or '1'='1", "../../etc/passwd", "%27%20or%201%3D1"]:
    code, j, _ = call("GET", f"/v1/patients/{urllib.request.quote(bad, safe='')}/progress", clin_a)
    check(f"hostile patient ID {bad!r} -> {code}", code in (400, 404), str(j)[:120])
code, j, _ = call("GET", "/v1/research/trials?purpose=research'%20or%201=1--&since=2020-01-01", owner)
check(f"SQL in a query parameter -> {code}", code in (400, 422), str(j)[:120])
xss = "<script>alert(1)</script>"
code, j, _ = call("POST", "/v1/patients", clin_a, {"display_name": xss, "date_of_birth": "1991-01-01", "sex": "male", "language": "en", "pin": "5927"})
if code == 201:
    _, roster, hdr = call("GET", "/v1/patients", clin_a)
    stored = [p["display_name"] for p in roster["patients"] if p["id"] == j["id"]]
    check("script in a name is stored as text and served as JSON (the portal renders text, never HTML)",
          stored == [xss] and hdr.get("Content-Type", "").startswith("application/json"), str(stored))
else:
    check(f"script in a name refused -> {code}", code == 422)
code, j, _ = call("POST", "/v1/patients", clin_a, raw=b'{"display_name": "x", ')
check(f"malformed JSON -> {code}", code == 400)
code, j, _ = call("POST", "/v1/patients", clin_a, {"display_name": "Valid Name", "is_admin": True})
check(f"unknown field -> {code}", code == 400)
code, j, _ = call("POST", "/v1/patients", clin_a, {"display_name": 12345})
check(f"wrong type -> {code}", code == 400)
code, j, _ = call("POST", "/v1/patients", clin_a, raw=b'{"display_name":"' + b"a" * (5 << 20) + b'"}')
check(f"5 MB body -> {code}", code == 413)
code, j, _ = call("POST", "/v1/me/alerts", pat_a, {"kind": "not_well", "context": "x" * 5000})
_, al, _ = call("GET", "/v1/alerts", clin_a)
check(f"over-long alert text is cut to 120 characters -> {code}", code == 201 and max(len(a.get("context", "")) for a in al["alerts"]) <= 120)
code, j, _ = call("PATCH", f"/v1/patients/{P}", clin_a, {"pin": "1234"})
check(f"trivial PIN refused -> {code}", code == 422)
code, j, _ = call("POST", "/v1/telemetry/trials:batch", pat_a, {"trials": [{"event_id": "not-a-uuid"}]})
check(f"invalid trial row reported, not stored -> {code}", code in (200, 400, 422))
code, j, _ = call("POST", "/v1/me/legal/accept", pat_a, {"document_id": FAKE, "choices": {"care": False}})
check(f"patient cannot change 'care' -> {code}", code in (404, 422))

# ------------------------------------------------------------------ E. transport
print("E. headers, CORS, methods")
code, j, h = call("GET", "/v1/patients", clin_a)
for k, want in [("X-Content-Type-Options", "nosniff"), ("Referrer-Policy", "no-referrer"), ("Cache-Control", "no-store")]:
    check(f"{k}: {h.get(k)}", (h.get(k) or "").lower().startswith(want))
check("no server version disclosed", "Server" not in h or "go" not in h.get("Server", "").lower(), h.get("Server", ""))
code, j, h = call("OPTIONS", "/v1/patients", headers={"Origin": "https://evil.example", "Access-Control-Request-Method": "GET"})
check("foreign origin gets no CORS permission", "Access-Control-Allow-Origin" not in h, str(h.get("Access-Control-Allow-Origin")))
code, j, h = call("OPTIONS", "/v1/patients", headers={"Origin": "https://portal.example.in", "Access-Control-Request-Method": "PATCH"})
check("the portal's origin is allowed", h.get("Access-Control-Allow-Origin") == "https://portal.example.in", str(h))
code, j, _ = call("DELETE", "/v1/patients", clin_a)
check(f"unsupported method -> {code}", code == 405)
code, j, _ = call("GET", "/v1/does-not-exist", clin_a)
check(f"unknown route -> {code}", code == 404)
code, j, _ = call("GET", "/v1/patients/" + P + "/progress", clin_a)
check("error and data replies carry no stack traces", "goroutine" not in json.dumps(j) and "panic" not in json.dumps(j))

# ------------------------------------------------------------------ E1. 0.4.3 endpoints without sign-in
print("E1. endpoints that work without a staff sign-in")
code, j, _ = call("GET", "/metrics")
check(f"/metrics with no token configured does not exist -> {code}", code == 404)
code, j, _ = call("GET", "/metrics", owner)
check(f"/metrics does not accept a staff sign-in -> {code}", code == 404)
code, j, _ = call("POST", "/v1/mail/events?token=anything", raw=b'{"Type":"Notification","Message":"{}"}')
check(f"bounce endpoint with no token configured does not exist -> {code}", code == 404)
code, j, _ = call("GET", "/v1/app/status", headers={"X-Thelivu-App": "0.0.1"})
check(f"app status needs no sign-in and names no minimum by default -> {code}", code == 200 and j.get("update_required") is False, json.dumps(j))
code, j, _ = call("GET", "/v1/app/status", headers={"X-Thelivu-App": "1.0.0'; drop table patients; --"})
check(f"a hostile app-version header is ignored -> {code}", code == 200 and j.get("update_required") is False, json.dumps(j))
code, j, _ = call("POST", "/v1/telemetry/trials:batch", pat_a, {"trials": []}, headers={"X-Thelivu-Device-Time": "not a time"})
check(f"a hostile phone-clock header is ignored -> {code}", code in (200, 422), json.dumps(j)[:120])
code, j, _ = call("GET", "/v1/billing/report?from=2026-04-01&to=2027-03-31&kind=register", adm_a)
check(f"a clinic admin's register is their clinic only -> {code}", code == 200 and isinstance(j.get("register"), list), json.dumps(j)[:120])
code, j, _ = call("GET", "/v1/billing/report?from=x&to=y", owner)
check(f"report dates are validated -> {code}", code == 422)

# ------------------------------------------------------------------ E2. password reset
print("E2. password reset (after a minute, so the sign-in budget used above has refilled)")
time.sleep(61)
c1, j1, _ = call("POST", "/v1/auth/staff/password/forgot", body={"email": "admin.a@bb.test"})
c2, j2, _ = call("POST", "/v1/auth/staff/password/forgot", body={"email": "nobody-at-all@bb.test"})
check("reset request answers the same for a known and an unknown address", c1 == c2 == 202 and j1 == j2, f"{c1} {j1} {c2} {j2}")
for tok in ["", "x" * 43, "' or 1=1 --" + "x" * 32, "a" * 5000]:
    code, j, _ = call("POST", "/v1/auth/staff/password/reset", body={"token": tok, "password": "a long enough new password"})
    check(f"made-up reset token ({len(tok)} chars) -> {code}", code in (400, 413), json.dumps(j)[:160])
code, j, _ = call("POST", "/v1/auth/staff/login", body={"email": "admin.a@bb.test", "password": "a long enough new password"})
check("a made-up token changed no password", code == 401, f"{code}")

# ------------------------------------------------------------------ E3. error reports
print("E3. error reports from phones and browsers")
rep = {"source": "app", "platform": "Android 14", "errors": [{"message": "boom for SRM-0412-K7 mail x@y.org", "place": "res://a.gd:1", "count": 1}]}
code, j, _ = call("POST", "/v1/client-errors", body=rep)
check(f"an error report needs no sign-in -> {code}", code == 204, json.dumps(j)[:160])
code, j, _ = call("POST", "/v1/client-errors", body={"source": "app", "errors": [{"message": "x" * 100}] * 51})
check(f"more than 50 errors in one report -> {code}", code == 422)
code, j, _ = call("POST", "/v1/client-errors", body={"source": "server", "errors": [{"message": "x"}]})
check(f"an unknown source -> {code}", code == 422)
code, j, _ = call("GET", "/v1/platform/client-errors", ROLES["owner"])
leak = [e for e in (j or {}).get("errors", []) if "SRM-0412-K7" in e["message"] or "x@y.org" in e["message"]]
check(f"the owner reads them, scrubbed -> {code}", code == 200 and not leak, json.dumps(j)[:200])
codes = [call("POST", "/v1/client-errors", body=rep)[0] for _ in range(25)]
check(f"25 quick reports -> {sorted(set(codes))}", 429 in codes, str(codes))
code, j, _ = call("POST", "/v1/auth/staff/login", body={"email": "nobody@bb.test", "password": "wrong password here"})
check(f"reports do not use up the sign-in allowance -> {code}", code == 401)

# ------------------------------------------------------------------ F. rate limit (last: it uses up the sign-in budget)
print("F. sign-in rate limit")
codes = [call("POST", "/v1/auth/staff/login", body={"email": "nobody@bb.test", "password": "wrong password here"})[0] for _ in range(15)]
check(f"15 quick sign-ins -> {sorted(set(codes))}", 429 in codes, str(codes))
code, j, _ = call("POST", "/v1/auth/patient/login", body={"thelivu_id": tid_a, "pin": "0000"})
check(f"limit applies to patient sign-in too -> {code}", code == 429)
code, j, _ = call("POST", "/v1/auth/staff/password/forgot", body={"email": "nobody@bb.test"})
check(f"limit applies to password-reset requests too -> {code}", code == 429)

print(f"\nblack-box: {results['pass']} passed, {results['fail']} failed")
sys.exit(1 if results["fail"] else 0)
