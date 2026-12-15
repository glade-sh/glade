#!/usr/bin/env bash
set -euo pipefail
events=${1:?usage: ci-pr-browser-go-test.sh EVENTS PACKAGE...}
shift
source "$(dirname -- "${BASH_SOURCE[0]}")/go-test-cache.sh"
go test -json -count=1 -timeout=0 "$@" | tee "$events"
