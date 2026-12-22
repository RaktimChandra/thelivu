#!/usr/bin/env python3
"""Validate contracts and every module manifest / media manifest against them."""
import json, pathlib, sys
import jsonschema, yaml
from openapi_spec_validator import validate
ROOT = pathlib.Path(__file__).resolve().parents[1]
C = ROOT / "contracts"
errors = 0
validate(yaml.safe_load((C / "openapi.yaml").read_text()), base_uri=(C / "openapi.yaml").as_uri())
print("openapi.yaml: valid OpenAPI 3.1")
# Every route the API serves is documented, and every documented operation is served.
import re
spec = yaml.safe_load((C / "openapi.yaml").read_text())
documented = {(m.upper(), path) for path, ops in spec["paths"].items() for m in ops if m in ("get", "post", "put", "patch", "delete")}
served = set()
for go in (ROOT / "services/api/internal/server").glob("*.go"):
    for m, path in re.findall(r'HandleFunc\("(GET|POST|PUT|PATCH|DELETE) (/v1/[^"]+|/metrics)"', go.read_text()):
        served.add((m, path))
for missing in sorted(served - documented):
    errors += 1; print("ERR route not in openapi.yaml:", *missing)
for extra in sorted(documented - served):
    errors += 1; print("ERR openapi.yaml documents a route the API does not serve:", *extra)
cors = re.search(r'Allow-Methods", "([^"]+)"', (ROOT / "services/api/internal/httpx/httpx.go").read_text()).group(1)
for m in sorted({m for m, _ in served} - {x.strip() for x in cors.split(",")}):
    errors += 1; print("ERR browsers cannot call", m, "- add it to CORS Allow-Methods in httpx.go")
# Every custom header the app or the portal sends must be allowed by CORS, or the
# browser refuses the whole request (the portal's error reports would never arrive).
allowed = re.search(r'AllowedRequestHeaders = "([^"]+)"', (ROOT / "services/api/internal/httpx/httpx.go").read_text()).group(1)
allowed = {x.strip().lower() for x in allowed.split(",")}
sent = set()
for f in [*(ROOT / "apps/patient-app").rglob("*.gd"), *(ROOT / "apps/clinic-portal/src").rglob("*.ts"), *(ROOT / "apps/clinic-portal/src").rglob("*.tsx")]:
    if ".godot" in f.parts or ".test." in f.name or "/tests/" in str(f):
        continue
    sent |= {h.lower() for h in re.findall(r'["\'](X-[A-Za-z-]+)(?:"|\'|:)', f.read_text(errors="ignore"))}
for h in sorted(sent - allowed):
    errors += 1; print("ERR a client sends header", h, "- add it to AllowedRequestHeaders in httpx.go")
print(f"ok  request headers the clients send: {', '.join(sorted(sent))}" if sent <= allowed else "")
if served == documented: print(f"ok  routes: {len(served)} served, all documented")
mod_schema = json.loads((C / "schemas/module.schema.json").read_text())
for m in sorted((ROOT / "apps/patient-app/modules").rglob("module.json")):
    try:
        jsonschema.validate(json.loads(m.read_text()), mod_schema)
        print("ok ", m.relative_to(ROOT))
    except jsonschema.ValidationError as e:
        errors += 1; print("ERR", m.relative_to(ROOT), e.message)
media = json.loads((C / "schemas/media-manifest.schema.json").read_text())
jsonschema.validate(json.loads((ROOT / "apps/patient-app/assets/media/manifest.json").read_text()), media)
print("ok  media manifest")
ev = json.loads((C / "schemas/app-event.schema.json").read_text())
for ex in sorted((C / "examples").glob("event-*.json")):
    try:
        jsonschema.validate(json.loads(ex.read_text()), ev); print("ok ", ex.relative_to(ROOT))
    except jsonschema.ValidationError as e:
        errors += 1; print("ERR", ex.relative_to(ROOT), e.message)
sys.exit(1 if errors else 0)
