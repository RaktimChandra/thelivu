#!/usr/bin/env bash
# Build the portal's synthetic demo and audit every page for every role (see audit.py).
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
OUT=${1:-$ROOT/build/portal-audit}
DEMO=$(mktemp -d)
trap 'rm -rf "$DEMO"' EXIT
(cd "$ROOT/apps/clinic-portal" && VITE_DEMO_ONLY=1 npx vite build --outDir "$DEMO" --emptyOutDir >/dev/null)
python3 "$ROOT/tools/portal/audit.py" "$DEMO" "$OUT"
