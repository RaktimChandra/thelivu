"""Load test of the API against a database seeded by tools/load/seed.sql.

Measures response times of the clinic's and the owner's read paths and the
throughput of phone uploads under concurrency. Prints a table; exits 1 if a
target is missed. Synthetic data only.

  LOAD_API=http://127.0.0.1:18095 LOAD_SECRET=... LOAD_PG=postgres://... python3 load.py
"""
import base64
import concurrent.futures as cf
import hashlib
import hmac
import json
import os
import statistics
import subprocess
import sys
import time
import urllib.request
import uuid

API, SECRET, PG = os.environ["LOAD_API"], os.environ["LOAD_SECRET"].encode(), os.environ["LOAD_PG"]


def sql(q):
    return subprocess.run(["psql", PG, "-tAc", q], capture_output=True, text=True, check=True).stdout.strip()


def token(sub, role, clinic, patient=""):
    b = lambda d: base64.urlsafe_b64encode(d).rstrip(b"=").decode()
    now = int(time.time())
    body = {"sub": sub, "role": role, "clinic_id": clinic, "iat": now - 5, "exp": now + 3600}
    if patient:
        body["patient_id"] = patient
    s = b(b'{"alg":"HS256","typ":"JWT"}') + "." + b(json.dumps(body, separators=(",", ":")).encode())
    return s + "." + b(hmac.new(SECRET, s.encode(), hashlib.sha256).digest())


def call(method, path, tok, body=None):
    req = urllib.request.Request(API + path, data=json.dumps(body).encode() if body is not None else None, method=method)
    req.add_header("Authorization", "Bearer " + tok)
    req.add_header("Content-Type", "application/json")
    t = time.perf_counter()
    with urllib.request.urlopen(req, timeout=60) as r:
        r.read()
        return r.status, (time.perf_counter() - t) * 1000


def measure(name, fn, n, workers, target_p95):
    with cf.ThreadPoolExecutor(workers) as ex:
        t0 = time.perf_counter()
        res = list(ex.map(lambda i: fn(i), range(n)))
        wall = time.perf_counter() - t0
    ms = sorted(x[1] for x in res)
    bad = [x[0] for x in res if x[0] >= 400]
    p50, p95 = statistics.median(ms), ms[int(len(ms) * 0.95) - 1]
    ok = not bad and p95 <= target_p95
    print(f"{'ok  ' if ok else 'MISS'} {name:52s} n={n:4d} c={workers:2d}  p50 {p50:7.1f} ms  p95 {p95:7.1f} ms  "
          f"{n / wall:7.1f}/s  (target p95 <= {target_p95} ms){'  errors ' + str(bad[:3]) if bad else ''}")
    return ok


owner_id = sql("select id from staff where role = 'platform_admin' limit 1")
admin_id, clinic = sql("select id || '|' || clinic_id from staff where email = 'admin1@load.test'").split("|")
patients = sql(f"select id || '|' || clinic_id from patients where thelivu_id like 'LD%' order by thelivu_id limit 400").split("\n")
pids = [p.split("|") for p in patients]
owner = token(owner_id, "platform_admin", "")
admin = token(admin_id, "clinic_admin", clinic)
own_pids = sql(f"select id from patients where clinic_id = '{clinic}'").split("\n")
print(f"data: {sql('select count(*) from patients')} patients, {sql('select count(*) from trials')} trials, "
      f"{sql('select count(*) from app_events')} events, {sql('select count(*) from clinics')} clinics\n")

results = [
    measure("owner roster: every clinic's patients (GET /v1/patients)", lambda i: call("GET", "/v1/patients", owner), 20, 4, 2500),
    measure("clinic roster: one clinic, 40 patients", lambda i: call("GET", "/v1/patients", admin), 200, 10, 300),
    measure("patient progress, 30 days", lambda i: call("GET", f"/v1/patients/{own_pids[i % len(own_pids)]}/progress?days=30", admin), 200, 10, 400),
    measure("patient outcomes", lambda i: call("GET", f"/v1/patients/{own_pids[i % len(own_pids)]}/outcomes", admin), 200, 10, 400),
    measure("patient activity timeline, 30 days", lambda i: call("GET", f"/v1/patients/{own_pids[i % len(own_pids)]}/activity?days=30", admin), 200, 10, 400),
    measure("clinic alerts", lambda i: call("GET", "/v1/alerts", admin), 200, 10, 300),
]


def upload(i):
    pid, cid = pids[i % len(pids)]
    tok = token(pid, "patient", cid, pid)
    sid = str(uuid.uuid4())
    now = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    trials = [{"event_id": str(uuid.uuid4()), "session_id": sid, "module_id": "d2_sort_deliveries", "module_version": "1.0.0",
               "theme_id": "post", "level": 3, "index": k, "practice": False, "outcome": "correct", "correct": True, "rt_ms": 900,
               "t_onset_ms": k * 1000, "soft_goal_ms": 2500, "stair_success": True, "scored": True, "n": 1, "n_correct": 1,
               "stimulus": {}, "response": {}, "recorded_at": now, "schema_version": "1.1"} for k in range(50)]
    return call("POST", "/v1/telemetry/trials:batch", tok, {"trials": trials})


results.append(measure("phone uploads: 50-trial batches from 400 patients", upload, 400, 20, 1000))
print(f"\nuploads stored {sql('select count(*) from trials')} trials in total")
sys.exit(0 if all(results) else 1)
