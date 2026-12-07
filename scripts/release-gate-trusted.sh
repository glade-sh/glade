#!/usr/bin/env bash
set -euo pipefail

# Run from the candidate repository with LEAK_SCAN_DENYLIST set. Load this
# launcher from an independently reviewed revision. For example:
#   git show "$trusted_launcher:scripts/release-gate-trusted.sh" | bash -s -- "$trusted_base"
# The base is the trusted target commit, including for a multi-commit candidate.
if [[ $# != 1 || $1 == --help ]]; then
  printf 'Usage: bash release-gate-trusted.sh <trusted-base-ref>\n'
  printf 'Run a reviewed copy from the candidate repository with LEAK_SCAN_DENYLIST set.\n'
  if [[ ${1:-} == --help && $# == 1 ]]; then exit 0; fi
  exit 2
fi

denylist=${LEAK_SCAN_DENYLIST-}
unset LEAK_SCAN_DENYLIST
export -n denylist
# Git hooks export repository-local settings that would follow the scan into
# the trusted worktree and can override its root and allowlist.
git_env=$(git rev-parse --local-env-vars) || exit 2
while IFS= read -r name; do
  unset "$name"
done <<< "$git_env"
root=$(git rev-parse --show-toplevel) || exit 2
cd -- "$root"
base=$(git rev-parse --verify --end-of-options "$1^{commit}") || exit 2
head=$(git rev-parse --verify HEAD) || exit 2
log_dir=$(mktemp -d "${TMPDIR:-/tmp}/glade-release-trusted.XXXXXXXX")
trust_tree="$log_dir/base"

remove_trust_tree() {
  if [[ -e "$trust_tree/.git" ]]; then
    git worktree remove --force "$trust_tree"
  fi
}
trap remove_trust_tree EXIT

trusted_leak_scan() (
  git -c core.hooksPath=/dev/null worktree add --detach "$trust_tree" "$base" || exit $?
  cd -- "$trust_tree" || exit $?
  export LEAK_SCAN_DENYLIST="$denylist" LEAK_SCAN_ALLOW_EMPTY_DENYLIST=0
  bash scripts/leak-scan.sh --range "$base..$head" || exit $?
  [[ "$base" != "$head" ]] || exit 0
  # Scan each commit on its own with the base's leak-scan.sh, so a finding
  # removed before the tip still fails. The loop lives in this launcher
  # because a release base may predate scripts/leak-scan-commits.sh.
  commits=$(git rev-list --reverse "$base..$head") || exit 2
  empty_tree=$(git hash-object -t tree /dev/null) || exit 2
  total=0 bad=0
  for commit in $commits; do
    total=$((total + 1))
    parent=$(git rev-parse -q --verify "$commit^") || parent=$empty_tree
    if out=$(bash scripts/leak-scan.sh --range "$parent..$commit" 2>&1); then
      continue
    fi
    bad=$((bad + 1))
    printf 'leak-scan: commit %s\n%s\n' "$(git rev-parse --short "$commit")" "$out"
  done
  if (( total == 0 )); then
    printf 'leak-scan: no commits in %s\n' "$base..$head"
    exit 2
  fi
  if (( bad > 0 )); then
    printf 'leak-scan: %d of %d commit(s) have findings\n' "$bad" "$total"
    exit 1
  fi
  printf 'leak-scan: %d commit(s) clean\n' "$total"
)

if trusted_leak_scan >"$log_dir/leak-scan.log" 2>&1; then
  printf 'PASS leak-scan\n'
else
  printf 'FAIL leak-scan (exit %s)\n' "$?"
  printf 'Leak scan log: %s\n' "$log_dir/leak-scan.log"
  exit 1
fi
unset denylist
remove_trust_tree >>"$log_dir/leak-scan.log" 2>&1
trap - EXIT
printf 'Leak scan log: %s\n' "$log_dir/leak-scan.log"
exec bash scripts/release-gate.sh "$base"
