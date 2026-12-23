#!/usr/bin/env bash
set -euo pipefail

if (( $# > 1 )); then
  echo "usage: $0 [release-dist-dir]" >&2
  exit 2
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP="$(mktemp -d)"
trap 'rm -rf "${TMP}"' EXIT

if (( $# == 1 )); then
  DIST="$(cd "$1" && pwd)"
else
  DIST="${TMP}/dist"
  DIST_DIR="${DIST}" VERSION="${VERSION:-v0.0.0-smoke}" "${ROOT}/scripts/release-build.sh"
fi

# The local build has checksums but no published attestations. Use the real
# installer in a fresh environment containing the required tools and no gh.
mkdir "${TMP}/home" "${TMP}/tools" "${TMP}/project"
# Reject the installer's network fallback with a stable diagnostic. Enforce
# file-only transfers and redirects in curl itself as well.
ln -s "$(command -v curl)" "${TMP}/tools/file-curl"
cat >"${TMP}/tools/curl" <<'SH'
#!/bin/sh
for arg do
  case "$arg" in
    http://*|https://*) echo "smoke install: network downloads are disabled" >&2; exit 1 ;;
  esac
done
exec file-curl -q "$@" --proto '=file' --proto-redir '=file'
SH
chmod +x "${TMP}/tools/curl"
for tool in awk cat cp grep gzip install mkdir mkfifo mktemp mv python3 rm sh sleep tar uname; do
  ln -s "$(command -v "${tool}")" "${TMP}/tools/${tool}"
done
checksum_tool="$(command -v shasum || command -v sha256sum)"
# macOS starts shasum through perl by the name it was called with, so a link to
# it does not run.
printf '#!/bin/sh\nexec "%s" "$@"\n' "${checksum_tool}" >"${TMP}/tools/${checksum_tool##*/}"
chmod +x "${TMP}/tools/${checksum_tool##*/}"

env -i HOME="${TMP}/home" PATH="${TMP}/tools" GOMAXPROCS=1 \
  "$(command -v bash)" -s -- "${ROOT}" "${DIST}" "${TMP}" <<'BASH'
set -euo pipefail
root="$1"
dist="$2"
tmp="$3"
cd "${tmp}/project"

download_base="$(python3 -c 'from pathlib import Path; import sys; print(Path(sys.argv[1]).as_uri())' "${dist}")"
cat "${root}/site/install.sh" | GLADE_DOWNLOAD_BASE="${download_base}" sh
export PATH="$HOME/.local/bin:$PATH"
test "$(command -v glade)" = "$HOME/.local/bin/glade"
glade version >"${tmp}/version.out"
python3 - "${dist}" "${tmp}/version.out" <<'PY'
import json
from pathlib import Path
import sys

manifest = json.loads((Path(sys.argv[1]) / "release-manifest.json").read_text())
verification = manifest["verification"]
if isinstance(verification, dict):
    verification = [verification]
installed_version = Path(sys.argv[2]).read_text().strip()
if not verification or any(row["versionOutput"] != installed_version for row in verification):
    raise SystemExit("smoke-install: installed version does not match release verification")
PY
test -s "$HOME/.local/share/glade/editor/vscode-glade.vsix"
glade toolchain status

# Prepare the bundled example in the empty evaluation directory.
GLADE_EXAMPLE_DIR="$(pwd)"
glade playground --data-root "$GLADE_EXAMPLE_DIR/playground" --db "$GLADE_EXAMPLE_DIR/org.sqlite" --example refinement-service --once
cd "$GLADE_EXAMPLE_DIR/playground/workspaces/default"
test -f sfdx-project.json
test -f glade.yml || glade init --project . --yes
test -s glade.yml
glade config validate --project .
glade config show --project .
glade doctor --project . >"${tmp}/doctor.out"
grep -F 'Ready.' "${tmp}/doctor.out"
glade check --project .

# Exercise the local source-backed Metadata REST deployment job.
PYTHONPATH="${root}/scripts" python3 - <<'PY'
from contextlib import closing
from http.client import HTTPConnection
import json
import subprocess

from smoke_listener import read_listener_credentials


def request(port, capability, path, body=None):
    headers = {"X-Glade-Capability": capability, "Content-Type": "application/json"}
    data = json.dumps(body).encode() if body is not None else None
    with closing(HTTPConnection("127.0.0.1", port, timeout=2)) as client:
        client.request("POST" if data is not None else "GET", "/services/data" + path, data, headers)
        with client.getresponse() as response:
            if response.status != 200:
                raise RuntimeError(f"Glade local API returned HTTP {response.status}")
            return json.load(response)

with subprocess.Popen(["glade", "server", "--project", ".", "--addr", "127.0.0.1:0"],
                      stdout=subprocess.PIPE) as server:
    try:
        port, capability = read_listener_credentials(server, 30)
        request(port, capability, "")
        deploy = "/v65.0/metadata/deployRequest"
        # A JSON body cannot carry deployOptions, as in Salesforce.
        job = request(port, capability, deploy, {})
        assert job["status"] == "Succeeded" and job["done"] and job["success"] and not job["checkOnly"], job
        assert job["numberComponentsTotal"] == job["numberComponentsDeployed"] == 3
        results = request(port, capability, f"{deploy}/{job['id']}/results")
        assert results["status"] == "Succeeded" and results["componentFailures"] == []
        assert sorted(row["fullName"] for row in results["componentSuccesses"]
                      if row["componentType"] == "ApexClass" and row["success"]) == [
            "FileRow", "RefinementService", "RefinementServiceTest",
        ]
    finally:
        if server.poll() is None:
            server.terminate()
PY

glade exec --project . "$(cat anonymous.apex)" >"${tmp}/anonymous.out"
grep -F 'Refine 01 #F-100' "${tmp}/anonymous.out"
glade test --project . --class RefinementServiceTest --method createsAndLabelsFileRow --json --no-progress >"${tmp}/test.json"
python3 - "${tmp}/test.json" <<'PY'
import json
from pathlib import Path
import sys

report = json.loads(Path(sys.argv[1]).read_text())
summary = report["summary"]
assert summary["total"] == summary["passed"] == 1, summary
assert all(summary[key] == 0 for key in ("failed", "errors", "skipped", "unsupported")), summary
test, = report["tests"]
assert (test["className"], test["methodName"], test["status"]) == (
    "RefinementServiceTest", "createsAndLabelsFileRow", "pass",
), test
PY

# Start the documented stdio server and verify its initialize response.
python3 - <<'PY'
import json
from pathlib import Path
import subprocess

request = json.dumps({
    "jsonrpc": "2.0", "id": 1, "method": "initialize",
    "params": {"rootUri": Path.cwd().as_uri(), "capabilities": {}},
}).encode()
frame = f"Content-Length: {len(request)}\r\n\r\n".encode() + request
result = subprocess.run(["glade", "lsp", "--project", "."], input=frame,
                        stdout=subprocess.PIPE, check=True, timeout=30)
header, response = result.stdout.split(b"\r\n\r\n", 1)
assert header == f"Content-Length: {len(response)}".encode(), header
initialize = json.loads(response)
assert initialize["id"] == 1 and initialize["jsonrpc"] == "2.0", initialize
assert initialize["result"]["capabilities"]["textDocumentSync"]["change"] == 2, initialize
PY

echo "smoke-install: ok"
BASH
