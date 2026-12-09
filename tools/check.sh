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
python3 contracts/validate_contracts.py | grep -v "^ok" || true
python3 contracts/validate_contracts.py >/dev/null || { echo "contracts: FAILED"; exit 1; }
(cd "$ROOT/tools/analysis" && python3 -m unittest -q test_calibration 2>/dev/null) || { echo "analysis tools: FAILED"; exit 1; }
echo "check: all green"
