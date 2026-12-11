#!/usr/bin/env bash
# Local gate before every commit: patient-app tests + contracts. Exits non-zero on any failure.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT/apps/patient-app"
python3 tools/svg_import_scale.py >/dev/null
timeout 300 godot --headless --path . --import >/dev/null 2>&1 || true
timeout 600 godot --headless --path . res://tests/runner.tscn > /tmp/thelivu-tests.log 2>&1 || true
grep -E "SCRIPT ERROR|Parse Error|FAIL" /tmp/thelivu-tests.log && { echo "patient-app tests: FAILED"; exit 1; }
grep -E "passed, 0 failed" /tmp/thelivu-tests.log || { echo "patient-app tests: no result"; exit 1; }
cd "$ROOT"
# The notices bundled in the app and portal (offline/demo) must match the API's templates.
for f in services/api/internal/legal/templates/*.md; do
  b=$(basename "$f")
  cmp -s "$f" "apps/clinic-portal/src/legal/$b" || { echo "legal: portal copy of $b differs from the API template"; exit 1; }
  case "$b" in patient_notice.*) cmp -s "$f" "apps/patient-app/assets/legal/$b" || { echo "legal: app copy of $b differs"; exit 1; } ;; esac
done
python3 contracts/validate_contracts.py | grep -v "^ok" || true
python3 contracts/validate_contracts.py >/dev/null || { echo "contracts: FAILED"; exit 1; }
(cd "$ROOT/tools/analysis" && python3 -m unittest -q test_calibration 2>/dev/null) || { echo "analysis tools: FAILED"; exit 1; }
python3 tools/security/definer_check.py >/dev/null || { python3 tools/security/definer_check.py | grep FAIL; echo "security-definer check: FAILED"; exit 1; }
python3 tools/a11y/colour_check.py >/dev/null || { python3 tools/a11y/colour_check.py | grep FAIL; echo "colour check: FAILED"; exit 1; }
echo "check: all green"
