#!/usr/bin/env bash
set -euo pipefail

if [[ "$#" -gt 1 ]]; then
  echo "usage: scripts/smoke_glade_org_sf.sh [glade-executable]" >&2
  exit 2
fi

if ! command -v sf >/dev/null 2>&1; then
  echo "smoke_glade_org_sf: skipping; sf is not installed"
  exit 0
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP="$(mktemp -d)"
GLADE="${1:-}"
if [[ -n "${GLADE}" && "${GLADE}" != /* ]]; then
  GLADE="${PWD}/${GLADE}"
fi
SERVER_PID=""

cleanup() {
  if [[ -n "${SERVER_PID}" ]] && kill -0 "${SERVER_PID}" >/dev/null 2>&1; then
    kill "${SERVER_PID}" >/dev/null 2>&1 || true
    wait "${SERVER_PID}" >/dev/null 2>&1 || true
  fi
  rm -rf "${TMP}"
}
trap cleanup EXIT

cd "${ROOT}"

if [[ -z "${GLADE}" ]]; then
  GLADE="${TMP}/glade"
  go build -o "${GLADE}" ./cmd/glade
fi
if [[ ! -f "${GLADE}" || ! -x "${GLADE}" ]]; then
  echo "glade executable is not executable: ${GLADE}" >&2
  exit 2
fi

export HOME="${TMP}/home"
export SF_CONFIG_DIR="${TMP}/sf"
export SF_DISABLE_TELEMETRY=true SF_AUTOUPDATE_DISABLE=true SF_SKIP_NEW_VERSION_CHECK=true
export SF_USE_GENERIC_UNIX_KEYCHAIN=true
export NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
unset GLADE_SERVER_CAPABILITY GLADE_SERVER_CAPABILITY_ADDR SF_ACCESS_TOKEN SF_INSTANCE_URL SFDX_INSTANCE_URL SF_FORCE_VERSION_CACHE_UPDATE
ALIAS_NAME="my-glade-org"
DB="${TMP}/${ALIAS_NAME}.sqlite"
PROJECT="${TMP}/project"

mkdir -p "${HOME}" "${PROJECT}/force-app"
cat >"${PROJECT}/sfdx-project.json" <<'JSON'
{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}
JSON

"${GLADE}" org create "${ALIAS_NAME}" --project "${PROJECT}" --db "${DB}"
"${GLADE}" org start "${ALIAS_NAME}" --project "${PROJECT}" >"${TMP}/server.log" 2>&1 &
SERVER_PID="$!"

server_ready=0
for _ in $(seq 1 100); do
  if "${GLADE}" org status "${ALIAS_NAME}" --project "${PROJECT}" --json |
    grep -Eq '"status"[[:space:]]*:[[:space:]]*"running"'; then
    server_ready=1
    break
  fi
  sleep 0.1
done

if [[ "${server_ready}" != "1" ]]; then
  tail -c 4000 "${TMP}/server.log" >&2 || true
  exit 1
fi

"${GLADE}" org auth "${ALIAS_NAME}" --project "${PROJECT}" --sf-config-dir "${SF_CONFIG_DIR}"

sf data create record -o "${ALIAS_NAME}" -s Account -v "Name='SF Smoke'"
sf data query -o "${ALIAS_NAME}" -q "SELECT Id, Name FROM Account WHERE Name = 'SF Smoke'" --json

printf "insert new Account(Name = 'Apex Smoke');\n" >"${TMP}/smoke.apex"
sf apex run -o "${ALIAS_NAME}" -f "${TMP}/smoke.apex"

"${GLADE}" db query --db "${DB}" --project "${PROJECT}" --json "SELECT Id, Name FROM Account WHERE Name IN ('SF Smoke','Apex Smoke')"

echo "smoke_glade_org_sf: ok"
