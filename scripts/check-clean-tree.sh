#!/usr/bin/env bash
# Run a check against tracked files only. Use --worktree for checks that need Git.
set -euo pipefail

mode="export"
if [[ ${1:-} == --worktree ]]; then
    mode=worktree
    shift
fi
if [[ $# -lt 3 || $2 != -- ]]; then
    echo 'Usage: check-clean-tree.sh [--worktree] <commit> -- <command> [args...]' >&2
    exit 2
fi
commit=$(git rev-parse --verify --end-of-options "$1^{commit}")
shift 2
parent=$(cd "${TMPDIR:-/tmp}" && pwd -P)
scratch=$(mktemp -d "$parent/glade-check.XXXXXXXX")
tree=$scratch/tree
job_tmp=
child=
interrupted=0
# shellcheck disable=SC2329 # called by the EXIT trap
cleanup() {
    local status=$? changes
    trap - EXIT
    trap '' HUP INT TERM
    if [[ -n $child ]]; then
        if kill -TERM -- "-$child" 2>/dev/null; then
            sleep 0.25
            kill -KILL -- "-$child" 2>/dev/null || true
        fi
        wait "$child" 2>/dev/null || true
    fi
    if [[ -n $job_tmp ]]; then rm -rf -- "$job_tmp"; fi
    if [[ $mode == worktree && ( -e $tree || -L $tree ) ]]; then
        # Git may discard ignored files on an otherwise clean checkout.
        if [[ -L $tree || ! -f $tree/.git || $(git -C "$tree" rev-parse HEAD) != "$commit" ]] ||
            ! changes=$(git -C "$tree" status --porcelain --ignored=matching --untracked-files=all) ||
            [[ -n $changes ]] || ! git worktree remove "$tree"; then
            echo "Temporary checkout needs attention: $tree" >&2
            exit 1
        fi
    fi
    rm -rf -- "$scratch"
    exit "$status"
}
trap 'cleanup' EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

if [[ $mode == worktree ]]; then
    git worktree add --quiet --detach "$tree" "$commit"
else
    mkdir "$tree"
    git archive "$commit" | tar -x -C "$tree"
fi
# Unix-domain socket tests append up to 54 bytes under TMPDIR. On macOS
# even the default per-user temp prefix plus a nested checkout can be too long.
if [[ ${OSTYPE:-} == darwin* && ${#scratch} -gt 42 ]]; then
    job_tmp=$(mktemp -d /tmp/glade.XXXXXXXX)
else
    mkdir "$scratch/tmp"
    job_tmp=$scratch/tmp
fi
# Give the command its own process group. Defer cancellation until its PID
# is recorded so cleanup can stop the entire group before removing scratch.
trap 'interrupted=129' HUP
trap 'interrupted=130' INT
trap 'interrupted=143' TERM
set -m
(
    cd "$tree"
    export TMPDIR="$job_tmp" TEMP="$job_tmp" TMP="$job_tmp" GOTMPDIR="$job_tmp"
    exec "$@"
) <&0 &
child=$!
set +m
if (( interrupted )); then exit "$interrupted"; fi
result=0
wait "$child" || result=$?
if (( interrupted )); then exit "$interrupted"; fi
child=
exit "$result"
