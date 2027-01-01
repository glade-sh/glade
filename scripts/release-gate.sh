#!/usr/bin/env bash
set -euo pipefail

# Source and package checks previously run by CI and Security. Use Go 1.27.5,
# a C compiler, Node 22, and CodeQL 2.27.5 with the bundled Go packs.
# For the complete gate, use a reviewed copy of release-gate-trusted.sh.
# On Linux amd64 the workflow installer supplies actionlint.
# On other hosts, install actionlint 1.7.12 before running this gate.
#
# The hosted inventory also included PR Dependency Review (high severity),
# OpenSSF Scorecard, Required CI and Salesforce authority, and release payload,
# notice, SBOM, attestation, asset and download verification. Those checks use
# GitHub repository/PR state, test evidence, or built release artifacts.
# The workflow had no standalone staticcheck or source license/header check.

if [[ "${1:-}" == --help || $# -gt 1 ]]; then
  printf 'Usage: %s [base-ref]\n' "$0"
  printf 'The fast CodeQL scan compares the base (default HEAD^1) against HEAD.\n'
  printf 'For leak scanning, use a reviewed copy of scripts/release-gate-trusted.sh.\n'
  printf 'Retains lane logs and reports. Removes temporary databases and binaries on exit.\n'
  printf 'Exit 0 when all checks pass, 1 for failed checks, 2 for invalid usage.\n'
  if (( $# == 1 )); then exit 0; fi
  exit 2
fi

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
base=$(git rev-parse --verify --end-of-options "${1:-HEAD^1}^{commit}") || exit 2
export CI=1 CGO_ENABLED=1
unset LEAK_SCAN_DENYLIST
log_dir=$(mktemp -d "${TMPDIR:-/tmp}/glade-release-gate.XXXXXXXX")
log_dir=$(cd -- "$log_dir" && pwd -P)
scratch_dir="$log_dir/scratch"
failures=0
child_pid=
interrupted=0

finish() {
  local status=$1
  trap - EXIT
  trap '' HUP INT TERM
  if [[ -n "$child_pid" ]]; then
    if kill -TERM -- "-$child_pid" 2>/dev/null; then
      # Let the check stop its own children before stopping any stragglers.
      sleep 0.25
      kill -KILL -- "-$child_pid" 2>/dev/null || true
    fi
    wait "$child_pid" 2>/dev/null || true
  fi
  if ! rm -rf -- "$scratch_dir"; then
    printf 'Unable to remove release gate scratch at %s\n' "$scratch_dir" >&2
    if (( status == 0 )); then status=1; fi
  fi
  case "$status" in
    129|130|143) printf 'Release gate interrupted. Logs: %s\n' "$log_dir" ;;
    *) printf 'Release gate: %s failed. Logs: %s\n' "$failures" "$log_dir" ;;
  esac
  exit "$status"
}
trap 'finish "$?"' EXIT
trap 'interrupted=129' HUP
trap 'interrupted=130' INT
trap 'interrupted=143' TERM
mkdir -p -- "$scratch_dir/tmp"
export TMPDIR="$scratch_dir/tmp" TMP="$scratch_dir/tmp" TEMP="$scratch_dir/tmp"

check() {
  local name=$1 status=0
  shift
  if (( interrupted )); then exit "$interrupted"; fi
  # A background wait catches signals sent only to this launcher. Defer
  # cancellation until the worker's process group is recorded.
  set -m
  (if "$@"; then exit 0; else exit $?; fi) <&0 >"$log_dir/$name.log" 2>&1 &
  child_pid=$!
  set +m
  if (( interrupted )); then exit "$interrupted"; fi
  wait "$child_pid" || status=$?
  if (( interrupted )); then exit "$interrupted"; fi
  child_pid=
  if (( status == 0 )); then
    printf 'PASS %s\n' "$name"
  else
    printf 'FAIL %s (exit %s)\n' "$name" "$status"
    failures=$((failures + 1))
  fi
}

actionlint_check() (
  if [[ $(uname -s) == Linux && $(uname -m) == x86_64 ]]; then
    scripts/install-actionlint.sh "$scratch_dir/actionlint" || return $?
    export PATH="$scratch_dir/actionlint:$PATH"
  fi
  local version
  version=$(actionlint -version) || return $?
  if [[ ${version%%$'\n'*} != 1.7.12 ]]; then
    printf 'actionlint 1.7.12 is required\n' >&2
    return 1
  fi
  scripts/ci-actionlint.sh
)

parser_tidy() (
  cd third_party/glade-apex-parser && go mod tidy -diff
)

site_check() {
  npm ci --prefix site &&
    npm test --prefix site &&
    npm run build --prefix site &&
    npm run check:built --prefix site
}

playground_check() {
  local static=internal/playground/static output="$scratch_dir/playground-static" status
  npm ci --prefix internal/playground/web &&
    npm test --prefix internal/playground/web &&
    npm run build --prefix internal/playground/web -- --outDir "$output" &&
    status=$(git status --porcelain --untracked-files=all -- "$static") || return $?
  if [[ -n "$status" ]]; then
    printf '%s\n' "$status" >&2
    return 1
  fi
  git diff --no-index --no-ext-diff --stat -- "$static" "$output"
}

extension_package() (
  cd contrib/vscode-glade && npm ci && npm test && npm run package
)

gosec_check() {
  go run github.com/securego/gosec/v2/cmd/gosec@v2.30.0 \
    -no-fail -fmt sarif -out "$log_dir/gosec.sarif" ./... &&
    test -s "$log_dir/gosec.sarif"
}

codeql_check() (
  local profile=$1 section config database sarif version profile_dir
  shift
  version=$(codeql version --format=terse) || return $?
  if [[ "$version" != 2.27.5 ]]; then
    printf 'CodeQL 2.27.5 is required\n' >&2
    return 1
  fi
  case "$profile" in
    fast)
      section='pull request'
      set -- --local-base "$base"
      ;;
    full) section='full-branch' ;;
  esac
  # Keep the query filters and source scope in the workflow as their single source.
  profile_dir=$(mktemp -d "$scratch_dir/codeql-$profile.XXXXXXXX") || return $?
  trap 'rm -rf -- "$profile_dir"' EXIT
  config="$profile_dir/codeql.yml"
  database="$profile_dir/database"
  sarif="$log_dir/codeql-$profile.sarif"
  sed -n "/^      - name: Initialize $section CodeQL$/,/^          build-mode: manual$/s/^            //p" \
    .github/workflows/codeql.yml >"$config" &&
    test -s "$config" &&
    codeql database init --language=go --source-root=. --codescanning-config="$config" "$database" &&
    codeql database trace-command "$database" -- go build -o "$profile_dir/glade" ./cmd/glade &&
    CODEQL_ACTION_TEMP="$profile_dir" python3 scripts/ci-codeql.py analyze \
      --profile "$profile" --codeql "$(command -v codeql)" --database "$database" \
      --output "$sarif" "$@" &&
    test -s "$sarif" &&
    python3 scripts/ci-codeql.py check "$sarif"
)

check gofmt scripts/ci-gofmt.sh
check actionlint actionlint_check
check ci-cache scripts/ci-cache-check.sh
check vet env CI_LOCAL_RELEASE_ARTIFACT_DIR="$log_dir/vet" scripts/ci-go-test.sh local-release-lane vet
check tidy-go go mod tidy -diff
check tidy-parser parser_tidy
check site site_check
check playground-drift playground_check
check vscode-package extension_package
check govulncheck go run golang.org/x/vuln/cmd/govulncheck@v1.6.0 ./...
check gosec gosec_check
check npm-audit-lwc npm audit --prefix third_party/lwc --omit=dev --audit-level=high
check npm-audit-vscode npm audit --prefix contrib/vscode-glade --omit=dev --audit-level=high
check codeql-fast codeql_check fast
check codeql-full codeql_check full

if (( interrupted )); then exit "$interrupted"; fi
if (( failures != 0 )); then exit 1; fi
