#!/usr/bin/env bash
# Deploy the case module's synthetic metadata and run its saved Apex tests.
set -euo pipefail
if (( $# < 4 )); then
    echo 'usage: capture.sh PRIVATE_DIR CASE_MODULE.py SCRATCH_TARGET API [API ...]' >&2
    exit 2
fi
here=$(cd -- "$(dirname -- "$0")" && pwd -P)
exec bash "$here/capture-run.sh" "$1" "$here/deploy_capture.py" "${@:2}"
