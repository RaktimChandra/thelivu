#!/usr/bin/env bash
# Builds the patient app's web demo and zips it for static hosting (Netlify Drop,
# any static host). Synthetic data only; the demo needs no server.
#   tools/package_web.sh [out.zip]
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="${1:-$ROOT/build/thelivu-web-demo.zip}"
cd "$ROOT/apps/patient-app"
godot --headless --export-release "Web" ../../build/web/index.html >/dev/null 2>&1
cp web_static/_headers web_static/robots.txt ../../build/web/
rm -f "$OUT"
(cd ../../build/web && zip -qr "$OUT" .)
echo "web demo: $OUT"
