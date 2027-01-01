#!/usr/bin/env bash
set -euo pipefail
events=${1:?usage: ci-pr-browser-go-test.sh EVENTS PACKAGE...}
shift
script_dir="$(dirname -- "${BASH_SOURCE[0]}")"
source "$script_dir/go-test-cache.sh"
if (( ${CI_TEST_PROCESSES:-1} > 1 )) && [[ "$1" != -run ]]; then
  # Only the PR service worker opts in. Discovery, terminal union and skip
  # validation still run in ci-pr-packages.sh. The vet job covers all packages.
  binaries=$(mktemp -d)
  trap 'rm -rf -- "$binaries"' EXIT
  python3 "$script_dir/ci-test-binary.py" build "$binaries" test "$@"
  CI_TEST_BIN_DIR="$binaries" python3 "$script_dir/ci-test-binary.py" test -json -count=1 -timeout=0 "$@" | tee "$events"
else
  go test -json -count=1 -timeout=0 "$@" | tee "$events"
fi
