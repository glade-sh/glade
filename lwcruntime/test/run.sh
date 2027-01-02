#!/usr/bin/env bash
set -euo pipefail

runtime_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
repo_dir=$(dirname -- "$runtime_dir")
scratch=
child_pid=
signal_status=0

cleanup() {
  trap '' HUP INT TERM
  if [[ -n "$child_pid" ]]; then
    if kill -TERM -- "-$child_pid" 2>/dev/null; then
      # Allow the child group to clean up before stopping any stragglers.
      sleep 0.25
      kill -KILL -- "-$child_pid" 2>/dev/null || true
    fi
    wait "$child_pid" 2>/dev/null || true
  fi
  if [[ -n "$scratch" ]]; then
    rm -rf -- "$scratch"
  fi
}

trap cleanup EXIT
trap 'signal_status=129' HUP
trap 'signal_status=130' INT
trap 'signal_status=143' TERM

run() {
  local dir=$1 status=0
  shift
  if (( signal_status != 0 )); then exit "$signal_status"; fi
  # Keep build and test subprocesses in groups this runner can stop on cancel.
  set -m
  (cd -- "$dir" && exec "$@") &
  child_pid=$!
  set +m
  if (( signal_status != 0 )); then exit "$signal_status"; fi
  wait "$child_pid" || status=$?
  if (( signal_status != 0 )); then exit "$signal_status"; fi
  if (( status == 0 )); then child_pid=; fi
  return "$status"
}

scratch=$(mktemp -d "${TMPDIR:-/tmp}/glade-lwcruntime.XXXXXXXX")
scratch=$(cd -- "$scratch" && pwd -P)
export TMPDIR="$scratch" TMP="$scratch" TEMP="$scratch"

run "$runtime_dir" npm run build

binary=${GLADE_LWCRUNTIME_TEST_BINARY:-}
if [[ -n "$binary" ]]; then
  # Tests interpret relative binary paths from the repository root.
  if [[ "$binary" != /* ]]; then binary="$repo_dir/$binary"; fi
  if [[ ! -f "$binary" || ! -x "$binary" ]]; then
    printf 'Runtime test binary is missing or is not executable: %s\n' "$binary" >&2
    exit 2
  fi
else
  binary="$scratch/glade"
  case ${OSTYPE:-} in msys*|cygwin*) binary+=.exe ;; esac
  run "$repo_dir" env CGO_ENABLED=1 go build -o "$binary" ./cmd/glade
fi

export GLADE_LWCRUNTIME_TEST_BINARY="$binary"
cd -- "$runtime_dir"
run "$runtime_dir" node --test "--test-concurrency=${GLADE_LWCRUNTIME_TEST_CONCURRENCY:-2}" "$@" \
  test/*.test.mjs test/support/browser-session.test.mjs
