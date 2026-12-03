#!/usr/bin/env bash
set -euo pipefail

if [[ "$#" -ne 1 ]]; then
  echo "usage: scripts/smoke-runtime.sh <glade-executable>" >&2
  exit 2
fi

GLADE="$1"
if [[ "${GLADE}" != /* ]]; then
  GLADE="${PWD}/${GLADE}"
fi
if [[ ! -e "${GLADE}" ]]; then
  echo "glade executable does not exist: ${GLADE}" >&2
  exit 2
fi
if [[ ! -f "${GLADE}" || ! -x "${GLADE}" ]]; then
  echo "glade executable is not executable: ${GLADE}" >&2
  exit 2
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP="$(mktemp -d)"
SERVER_PID=""

cleanup() {
  if [[ -n "${SERVER_PID}" ]]; then
    if kill -0 "${SERVER_PID}" 2>/dev/null; then
      kill "${SERVER_PID}" 2>/dev/null || true
    fi
    wait "${SERVER_PID}" 2>/dev/null || true
  fi
  rm -rf "${TMP}"
}
trap cleanup EXIT

cd "${ROOT}"

"${GLADE}" version >/dev/null

PROJECT="${TMP}/project"
mkdir -p "${PROJECT}/force-app/main/classes"
cat >"${PROJECT}/sfdx-project.json" <<'JSON'
{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}
JSON
cat >"${PROJECT}/force-app/main/classes/Sample.cls" <<'APEX'
public class Sample {
  public static Integer add(Integer a, Integer b) {
    return a + b;
  }
}
APEX
cat >"${PROJECT}/force-app/main/classes/SampleTest.cls" <<'APEX'
@isTest
private class SampleTest {
  @isTest static void adds() {
    System.assertEquals(3, Sample.add(1, 2));
  }
}
APEX

"${GLADE}" parse "${PROJECT}/force-app/main/classes/Sample.cls" --json >"${TMP}/parse.json"
grep -q '"name": "Sample"' "${TMP}/parse.json"

"${GLADE}" check --project "${PROJECT}" --json >"${TMP}/check.json"
grep -q '"diagnostics": 0' "${TMP}/check.json"

"${GLADE}" exec --trace "${TMP}/trace.json" "Integer x = 1 + 1; System.assertEquals(2, x); System.debug('x=' + x);" >"${TMP}/exec.out"
grep -q 'x=2' "${TMP}/exec.out"

"${GLADE}" profile analyze "${TMP}/trace.json" --json >"${TMP}/profile.json"
grep -q '"events"' "${TMP}/profile.json"

"${GLADE}" test --project "${PROJECT}" --json >"${TMP}/test.json"
grep -q '"passed": 1' "${TMP}/test.json"

DB="${TMP}/glade.db"
cat >"${TMP}/fixture.json" <<'JSON'
{
  "version": "glade.storage.v1",
  "objects": [
    {
      "name": "Account",
      "records": [
        {"alias": "acme", "fields": {"Name": {"kind": "string", "string": "Acme"}}}
      ]
    }
  ]
}
JSON
"${GLADE}" db seed --project "${PROJECT}" --db "${DB}" "${TMP}/fixture.json" --json >"${TMP}/db-seed.json"
grep -q '"Account": 1' "${TMP}/db-seed.json"
"${GLADE}" db inspect --project "${PROJECT}" --db "${DB}" >"${TMP}/db-inspect.out"
grep -q 'Account: 1' "${TMP}/db-inspect.out"

DB_UI_READY="${TMP}/db-ui-ready.json"
unset GLADE_SERVER_CAPABILITY

local_request() {
  local credential_file="$1" route="$2"
  shift 2
  # Bind the credential to the origin in its record and pass it via stdin.
  python3 - "${credential_file}" "${route}" <<'PY' |
import json
import re
import sys

with open(sys.argv[1], encoding="utf-8") as stream:
    record = json.load(stream)
origin = record["origin"]
capability = record["capability"]
route = sys.argv[2]
match = re.fullmatch(r"http://127\.0\.0\.1:([0-9]{1,5})", origin)
if not match or not 1 <= int(match[1]) <= 65535 or not route.startswith("/"):
    raise SystemExit("listener credentials must identify the bound loopback origin")
if not re.fullmatch(r"[A-Za-z0-9_-]{43}", capability):
    raise SystemExit("invalid listener credential")
print("url = " + json.dumps(origin + route))
print("header = " + json.dumps("X-Glade-Capability: " + capability))
PY
    curl --disable -fsS --no-location --noproxy '*' --config - "$@"
}

wait_for_listener_credentials() {
  local log="$1" pid="$2" credentials
  for _ in $(seq 1 300); do
    credentials="$(sed -n 's/^Owner credentials  //p' "${log}")"
    if [[ -n "${credentials}" && -s "${credentials}" ]]; then
      printf '%s\n' "${credentials}"
      return 0
    fi
    if ! kill -0 "${pid}" 2>/dev/null; then
      break
    fi
    sleep 0.1
  done
  tail -c 4000 "${log}" >&2
  return 1
}

"${GLADE}" db ui --project "${PROJECT}" --db "${DB}" --addr 127.0.0.1:0 --no-open --ready-file "${DB_UI_READY}" >"${TMP}/db-ui.log" 2>&1 &
SERVER_PID="$!"
db_ui_ready=0
for _ in $(seq 1 300); do
  if [[ -s "${DB_UI_READY}" ]]; then
    db_ui_ready=1
    break
  fi
  sleep 0.1
done
if [[ "${db_ui_ready}" != "1" ]]; then
  tail -c 4000 "${TMP}/db-ui.log" >&2
  exit 1
fi
DB_UI_CREDENTIALS="$(python3 - "${DB_UI_READY}" <<'PY'
import json, sys

with open(sys.argv[1], encoding="utf-8") as f:
    print(json.load(f)["credentialsFile"])
PY
)"
local_request "${DB_UI_CREDENTIALS}" /db >"${TMP}/db-ui.html"
grep -q 'Glade Local Data' "${TMP}/db-ui.html"
kill "${SERVER_PID}" 2>/dev/null || true
wait "${SERVER_PID}" 2>/dev/null || true
SERVER_PID=""

DEMO_ROOT="${TMP}/demo"
mkdir -p "${DEMO_ROOT}"
(
  cd "${DEMO_ROOT}"
  "${GLADE}" playground --data-root .glade/playground --db .glade/playground/org.sqlite --example refinement-service --once >"${TMP}/playground.out"
)
grep -q 'Prepared demo project' "${TMP}/playground.out"
grep -q 'Example   refinement-service loaded' "${TMP}/playground.out"
DEMO_PROJECT="${DEMO_ROOT}/.glade/playground/workspaces/default"
"${GLADE}" init --project "${DEMO_PROJECT}" --yes >"${TMP}/demo-init.out"
"${GLADE}" config validate --project "${DEMO_PROJECT}" >"${TMP}/demo-config.out"
if [[ "${GLADE_SMOKE_REQUIRE_DOCTOR:-0}" == "1" ]]; then
  "${GLADE}" doctor --project "${DEMO_PROJECT}" --json >"${TMP}/demo-doctor.json"
  python3 - "${TMP}/demo-doctor.json" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as f:
    doctor = json.load(f)

if doctor.get("schemaVersion") != "1.1" or doctor.get("readinessScope") != "apex" or doctor.get("apexReady") is not True:
    raise SystemExit("bundled demo doctor did not report versioned Apex readiness")
if doctor.get("status") != "passed" or doctor.get("exitCode") != 0 or doctor.get("parserOK") is not True or doctor.get("toolchainOK") is not True:
    raise SystemExit("bundled demo doctor did not satisfy distribution readiness")
if "not contacted" not in doctor.get("salesforceBoundary", ""):
    raise SystemExit("bundled demo doctor did not preserve the Salesforce boundary")
PY
fi
"${GLADE}" check --project "${DEMO_PROJECT}" --json >"${TMP}/demo-check.json"
"${GLADE}" test --project "${DEMO_PROJECT}" --class RefinementServiceTest --method createsAndLabelsFileRow --json --no-progress >"${TMP}/demo-test.json"
python3 - "${TMP}/demo-check.json" "${TMP}/demo-test.json" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as f:
    check = json.load(f)
with open(sys.argv[2], encoding="utf-8") as f:
    test = json.load(f)

if check.get("status") != "passed" or check.get("exitCode") != 0:
    raise SystemExit("bundled demo check did not pass")
summary = test.get("summary", {})
if summary.get("total") != 1 or summary.get("passed") != 1:
    raise SystemExit("bundled demo did not execute exactly one passing test")
if any(summary.get(key, 0) != 0 for key in ("failed", "errors", "unsupported")):
    raise SystemExit("bundled demo reported a non-passing outcome")
tests = test.get("tests", [])
if not any(row.get("className") == "RefinementServiceTest" and row.get("methodName") == "createsAndLabelsFileRow" for row in tests):
    raise SystemExit("bundled demo result did not name RefinementServiceTest.createsAndLabelsFileRow")
PY

LSP_PROJECT="${TMP}/lsp-project"
mkdir -p "${LSP_PROJECT}/force-app/main/classes"
cat >"${LSP_PROJECT}/sfdx-project.json" <<'JSON'
{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}
JSON
cat >"${LSP_PROJECT}/force-app/main/classes/Broken.cls" <<'APEX'
public class Broken {
  public MissingType run() {
    return null;
  }
}
APEX
"${GLADE}" lsp --project "${LSP_PROJECT}" --diagnostics-once >"${TMP}/lsp.out"
grep -q 'textDocument/publishDiagnostics' "${TMP}/lsp.out"

"${GLADE}" server --addr 127.0.0.1:0 --db "${DB}" --project "${PROJECT}" >"${TMP}/server.log" 2>&1 &
SERVER_PID="$!"
SERVER_CREDENTIALS="$(wait_for_listener_credentials "${TMP}/server.log" "${SERVER_PID}")"
local_request "${SERVER_CREDENTIALS}" /services/data >"${TMP}/server-data.json"
grep -q 'v65.0' "${TMP}/server-data.json"
kill "${SERVER_PID}" 2>/dev/null || true
wait "${SERVER_PID}" 2>/dev/null || true
SERVER_PID=""

PLAYGROUND_DATA_ROOT="${TMP}/playground-live"
"${GLADE}" playground --addr 127.0.0.1:0 --data-root "${PLAYGROUND_DATA_ROOT}" --db "${TMP}/playground-live.sqlite" --examples --no-open >"${TMP}/playground-live.log" 2>&1 &
SERVER_PID="$!"
PLAYGROUND_CREDENTIALS="$(wait_for_listener_credentials "${TMP}/playground-live.log" "${SERVER_PID}")"
local_request "${PLAYGROUND_CREDENTIALS}" /playground/api/examples >"${TMP}/playground-examples.json"
local_request "${PLAYGROUND_CREDENTIALS}" /playground/api/examples/load -X POST -H 'Content-Type: application/json' --data '{"id":"refinement-service"}' >"${TMP}/refinement-meta.json"
REFINEMENT_PROJECT="${PLAYGROUND_DATA_ROOT}/workspaces/default"
"${GLADE}" init --project "${REFINEMENT_PROJECT}" --yes
"${GLADE}" check --project "${REFINEMENT_PROJECT}" --json >"${TMP}/refinement-check.json"
grep -q '"diagnostics": 0' "${TMP}/refinement-check.json"
"${GLADE}" test --project "${REFINEMENT_PROJECT}" --class RefinementServiceTest --json >"${TMP}/refinement-test.json"
python3 - "${TMP}/refinement-test.json" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as f:
    result = json.load(f)
summary = result.get("summary", {})
if summary.get("total", 0) < 1 or summary.get("passed", 0) < 1 or summary.get("errors", 0) != 0:
    raise SystemExit(f"named RefinementServiceTest did not pass: {summary}")
if not any(test.get("methodName") == "createsAndLabelsFileRow" for test in result.get("tests", [])):
    raise SystemExit("createsAndLabelsFileRow was not executed")
PY
python3 - "${TMP}/refinement-meta.json" "${TMP}/refinement-run.json" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as f:
    meta = json.load(f)
with open(sys.argv[2], "w", encoding="utf-8") as f:
    json.dump({"anonymousBody": meta["anonymousBody"], "mode": "scratch", "limitMode": "permissive"}, f)
PY
local_request "${PLAYGROUND_CREDENTIALS}" /playground/api/run -X POST -H 'Content-Type: application/json' --data-binary @"${TMP}/refinement-run.json" >"${TMP}/refinement-run-result.json"
python3 - "${TMP}/refinement-run-result.json" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as f:
    result = json.load(f)
if result.get("status") != "pass" or any(d.get("severity") == "error" for d in result.get("diagnostics", [])):
    raise SystemExit(f"refinement example did not run cleanly: {result}")
if "Refine 01 #F-100" not in "\n".join(result.get("logs", [])):
    raise SystemExit(f"refinement label missing: {result}")
if not any(diff.get("object") == "Account" and diff.get("inserted") == 1 for diff in result.get("orgDiff", [])):
    raise SystemExit(f"refinement insert missing: {result}")
PY
local_request "${PLAYGROUND_CREDENTIALS}" /playground/api/database >"${TMP}/refinement-before-invalid.json"
python3 - "${TMP}/refinement-meta.json" "${TMP}/refinement-invalid-source.json" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as f:
    meta = json.load(f)
source = next(file for file in meta["files"] if file["path"].endswith("RefinementService.cls"))
with open(sys.argv[2], "w", encoding="utf-8") as f:
    json.dump({"path": source["path"], "version": source["version"], "content": "public class RefinementService { public static void broken( { }\n"}, f)
PY
local_request "${PLAYGROUND_CREDENTIALS}" /playground/api/files -X PUT -H 'Content-Type: application/json' --data-binary @"${TMP}/refinement-invalid-source.json" >"${TMP}/refinement-invalid-save.json"
local_request "${PLAYGROUND_CREDENTIALS}" /playground/api/run -X POST -H 'Content-Type: application/json' --data-binary @"${TMP}/refinement-run.json" >"${TMP}/refinement-invalid-run.json"
local_request "${PLAYGROUND_CREDENTIALS}" /playground/api/database >"${TMP}/refinement-after-invalid.json"
cmp -s "${TMP}/refinement-before-invalid.json" "${TMP}/refinement-after-invalid.json"
python3 - "${TMP}/refinement-invalid-run.json" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as f:
    result = json.load(f)
if result.get("status") != "compile_error" or result.get("logs") or result.get("orgDiff"):
    raise SystemExit(f"invalid source must not run or change the org: {result}")
PY
kill "${SERVER_PID}" 2>/dev/null || true
wait "${SERVER_PID}" 2>/dev/null || true
SERVER_PID=""

echo "runtime smoke: ok"
