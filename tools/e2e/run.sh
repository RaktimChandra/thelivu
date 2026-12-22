#!/usr/bin/env bash
# End-to-end check: real PostgreSQL + real API + the real patient app (headless Godot).
#
#   1. recreate a throwaway database, run the embedded migrations, load the dev seed
#   2. start the API
#   3. a clinician signs in, enrols a patient (PIN 4821) and sets a difficulty override
#   4. the app signs in (wrong PIN first), records trials and a block event, raises an
#      alert and syncs                                   -> tools/e2e/e2e_client.gd
#   5. the clinician reads the patient's outcomes and alerts; the database is checked
#
# Needs: a local PostgreSQL superuser URL in E2E_PG (default below), Go, Godot, curl, jq.
# Synthetic data only. Nothing here is used in production.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
PG="${E2E_PG:-postgres://postgres@127.0.0.1:55432}"
DB=thelivu_e2e
PORT="${E2E_PORT:-18080}"
API="http://127.0.0.1:$PORT"
GODOT="${GODOT:-godot}"
fail() { echo "E2E FAIL: $*"; exit 1; }

echo "== database"
psql "$PG/postgres" -qtAc "drop database if exists $DB with (force)" -c "create database $DB" >/dev/null
( cd "$ROOT/services/api" && GOTOOLCHAIN=local GOPROXY=direct GOSUMDB=off go build -o /tmp/thelivu-api ./cmd/api )
THELIVU_MIGRATE_URL="$PG/$DB" /tmp/thelivu-api migrate
psql "$PG/$DB" -q -f "$ROOT/infra/dev-seed.sql" >/dev/null

echo "== api"
THELIVU_DATABASE_URL="postgres://thelivu_app:thelivu-app-dev@127.0.0.1:${PG##*:}/$DB" \
THELIVU_TOKEN_SECRET="e2e-secret-0123456789abcdef0123456789abcdef" THELIVU_ADDR="127.0.0.1:$PORT" \
  /tmp/thelivu-api >/tmp/thelivu-e2e-api.log 2>&1 &
APIPID=$!
trap 'kill $APIPID 2>/dev/null || true' EXIT
for _ in $(seq 40); do curl -fs "$API/readyz" >/dev/null && break; sleep 0.25; done
curl -fs "$API/readyz" >/dev/null || fail "API did not become ready (see /tmp/thelivu-e2e-api.log)"

echo "== clinician enrols a patient"
STAFF=$(curl -fs "$API/v1/auth/staff/login" -H 'Content-Type: application/json' \
  -d '{"email":"clinician@dev.thelivu.in","password":"thelivu-dev"}' | jq -r .access_token)
[ -n "$STAFF" ] && [ "$STAFF" != null ] || fail "staff login"
NEW=$(curl -fs "$API/v1/patients" -H "Authorization: Bearer $STAFF" -H 'Content-Type: application/json' \
  -d '{"display_name":"E2E Synthetic","date_of_birth":"1990-05-17","sex":"female","language":"ta","study_arm":"intervention","pin":"4821"}')
PID=$(echo "$NEW" | jq -r .id); TID=$(echo "$NEW" | jq -r .thelivu_id)
[ "$PID" != null ] || fail "create patient: $NEW"
curl -fs -X PUT "$API/v1/patients/$PID/modules/d2_sort_deliveries/override" -H "Authorization: Bearer $STAFF" \
  -H 'Content-Type: application/json' -d '{"level":3,"reason":"e2e: start higher"}' >/dev/null || fail "override"
echo "   patient $TID"

echo "== app signs in, records, syncs"
APPDATA=$(mktemp -d)
OUT=$(cd "$ROOT/apps/patient-app" && E2E_API="$API" E2E_ID="$TID" E2E_PIN=4821 XDG_DATA_HOME="$APPDATA" \
  timeout 90 "$GODOT" --headless --path . -s "$ROOT/tools/e2e/e2e_client.gd" 2>&1 | grep '^RESULT' || true)
echo "$OUT" | sed 's/^/   /'
for want in "wrong_pin true" "login true token=true" "queues_empty true" "alert_synced true" "override_level 3"; do
  echo "$OUT" | grep "RESULT $want" >/dev/null || fail "app: expected '$want'"
done

echo "== owner publishes the Tamil privacy notice; the app shows it and records the patient's choice"
OWNER=$(curl -fs "$API/v1/auth/staff/login" -H 'Content-Type: application/json' \
  -d '{"email":"admin@dev.thelivu.in","password":"thelivu-dev"}' | jq -r .access_token)
BODY=$(curl -fs "$API/v1/legal/templates" -H "Authorization: Bearer $OWNER" \
  | jq -r '.templates[] | select(.kind == "patient_notice" and .language == "ta") | .body' \
  | sed -E 's/\{\{(OWNER_NAME|RETENTION|HOSTING_REGION|GRIEVANCE_CONTACT|GRIEVANCE_DAYS)\}\}/E2E/g')
DOC=$(jq -n --arg b "$BODY" '{kind:"patient_notice",language:"ta",version:"e2e-1",title:"Notice",body:$b}' \
  | curl -fs "$API/v1/legal/documents" -H "Authorization: Bearer $OWNER" -H 'Content-Type: application/json' -d @- | jq -r .id)
[ -n "$DOC" ] && [ "$DOC" != null ] || fail "create notice"
curl -fs -X POST "$API/v1/legal/documents/$DOC/publish" -H "Authorization: Bearer $OWNER" || fail "publish notice"
OUTP=$(cd "$ROOT/apps/patient-app" && E2E_MODE=privacy E2E_API="$API" XDG_DATA_HOME="$APPDATA" \
  timeout 60 "$GODOT" --headless --path . -s "$ROOT/tools/e2e/e2e_client.gd" 2>&1 | grep '^RESULT' || true)
echo "$OUTP" | sed 's/^/   /'
for want in "privacy_notice ta true" "privacy_sent true"; do
  echo "$OUTP" | grep "RESULT $want" >/dev/null || fail "privacy: expected '$want'"
done
C=$(psql "$PG/$DB" -qtAc "select count(*) from consents where patient_id = '$PID' and purpose = 'research' and granted and method = 'app'")
[ "$C" = 1 ] || fail "expected the app's research choice as a consent record, found $C"
L=$(psql "$PG/$DB" -qtAc "select count(*) from legal_acceptances where party = 'patient' and party_id = '$PID' and version = 'e2e-1'")
[ "$L" = 1 ] || fail "expected one notice acknowledgement, found $L"

echo "== clinic signs out the phone; the app's next sync drops its token"
curl -fs -X POST "$API/v1/patients/$PID/sign-out-devices" -H "Authorization: Bearer $STAFF" || fail "sign-out-devices"
OUT2=$(cd "$ROOT/apps/patient-app" && E2E_MODE=after_revoke E2E_API="$API" XDG_DATA_HOME="$APPDATA" \
  timeout 60 "$GODOT" --headless --path . -s "$ROOT/tools/e2e/e2e_client.gd" 2>&1 | grep '^RESULT' || true)
echo "$OUT2" | sed 's/^/   /'
for want in "token_before true" "token_cleared true"; do
  echo "$OUT2" | grep "RESULT $want" >/dev/null || fail "revocation: expected '$want'"
done

echo "== shared phone: patient 2 signs in where patient 1 left an unsent row"
NEW2=$(curl -fs "$API/v1/patients" -H "Authorization: Bearer $STAFF" -H 'Content-Type: application/json' \
  -d '{"display_name":"E2E Second","date_of_birth":"1985-02-11","sex":"male","language":"en","study_arm":"control","pin":"1357"}')
PID2=$(echo "$NEW2" | jq -r .id); TID2=$(echo "$NEW2" | jq -r .thelivu_id)
OUT3=$(cd "$ROOT/apps/patient-app" && E2E_MODE=switch E2E_API="$API" E2E_ID2="$TID2" XDG_DATA_HOME="$APPDATA" \
  timeout 60 "$GODOT" --headless --path . -s "$ROOT/tools/e2e/e2e_client.gd" 2>&1 | grep '^RESULT' || true)
echo "$OUT3" | sed 's/^/   /'
echo "$OUT3" | grep -E "RESULT switch_login true queued_after=0 set_aside=[12]$" >/dev/null || fail "patient switch: rows not set aside"
N2=$(psql "$PG/$DB" -qtAc "select count(*) from trials where patient_id = '$PID2'")
[ "$N2" = 0 ] || fail "patient 1's row was uploaded under patient 2 ($N2 rows)"

echo "== clinician sees it"
OUTC=$(curl -fs "$API/v1/patients/$PID/outcomes" -H "Authorization: Bearer $STAFF")
echo "$OUTC" | jq -e '.game | length >= 1' >/dev/null || fail "outcomes: $OUTC"
ALERTS=$(curl -fs "$API/v1/alerts" -H "Authorization: Bearer $STAFF")
echo "$ALERTS" | jq -e "[.alerts[] | select(.patient_id == \"$PID\")] | length == 1" >/dev/null || fail "alerts: $ALERTS"
N=$(psql "$PG/$DB" -qtAc "select count(*) from trials where patient_id = '$PID'")
[ "$N" = 2 ] || fail "expected 2 trials in the database, found $N"
S=$(psql "$PG/$DB" -qtAc "select minutes || '/' || games from sessions where patient_id = '$PID'")
[ "$S" = "3.50/1" ] || fail "expected one session of 3.5 minutes and 1 game, found '$S'"
E=$(psql "$PG/$DB" -qtAc "select count(*) from app_events where patient_id = '$PID' and type = 'block'")
[ "$E" = 1 ] || fail "expected 1 block event, found $E"
A=$(psql "$PG/$DB" -qtAc "select count(*) from audit_log where entity = 'patient_outcomes' and entity_id = '$PID'")
[ "$A" -ge 1 ] || fail "outcomes read was not audited"
rm -rf "$APPDATA"
echo "E2E PASS: sign-in, lockout-safe wrong PIN, privacy notice and choice, trials (with a fresh-launch empty session), session minutes, events, alert, override, device sign-out, shared-phone switch, outcomes, audit"
