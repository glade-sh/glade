#!/usr/bin/env bash
# Check that a published preview tag can be promoted to its stable release, then
# print the exact commands. Promotion tags the preview's own commit as vX.Y.Z;
# it never creates, moves or pushes a tag itself.
#
# usage: scripts/release-promote.sh <vX.Y.Z-preview.N> <evidence-file>
#
# The evidence file is the operator's record that the full run and the full
# corpus gate passed on that exact commit. It must name the commit.
#
# Environment: PROMOTE_SKIP_REMOTE_CHECK=1 skips the check that the stable tag
# is absent on origin (offline use and tests); the local check always runs.
set -euo pipefail

usage() {
  echo "usage: $0 vMAJOR.MINOR.PATCH-preview.N <evidence-file>" >&2
  echo "  PROMOTE_SKIP_REMOTE_CHECK=1 skips the origin check that the stable tag is absent." >&2
  exit 2
}

[[ $# -eq 2 && "$1" =~ ^(v[0-9]+\.[0-9]+\.[0-9]+)-preview\.[1-9][0-9]*$ ]] || usage
preview="$1"
stable="${BASH_REMATCH[1]}"
evidence="$2"
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

[[ "$(git for-each-ref --format='%(objecttype)' "refs/tags/$preview")" == tag ]] || {
  echo "$preview is not an annotated tag in this checkout; fetch tags first" >&2
  exit 1
}
if git rev-parse -q --verify "refs/tags/$stable" >/dev/null; then
  echo "$stable already exists locally; refusing to promote" >&2
  exit 1
fi
if [[ -n "${PROMOTE_SKIP_REMOTE_CHECK:-}" ]]; then
  :
elif [[ -n "$(git ls-remote --tags origin "refs/tags/$stable")" ]]; then
  echo "$stable already exists on origin; refusing to promote" >&2
  exit 1
fi

sha="$(git rev-parse "refs/tags/$preview^{commit}")"
tools_sha="$(bash "$root/scripts/verify-salesforce-check.sh" --tag-tools-sha "$preview")"

if [[ ! -s "$evidence" ]] || ! grep -Fq "$sha" "$evidence"; then
  echo "Do not promote: $evidence must record the full run and full corpus gate for exactly $sha" >&2
  exit 1
fi
notes="$(mktemp)"
trap 'rm -f "$notes"' EXIT
git show "$sha:docs/RELEASE_NOTES.md" > "$notes"
bash "$root/scripts/release-notes.sh" "$stable" "$notes" >/dev/null || {
  echo "Do not promote: docs/RELEASE_NOTES.md has no usable $stable section in the tagged commit" >&2
  exit 1
}

# The same approvals as any stable tag: main-push Required CI and Salesforce
# correctness for this exact product/tools pair.
bash "$root/scripts/release-preflight.sh" "$sha" "$tools_sha" >/dev/null

cat <<COMMANDS
Promotion of $preview is allowed: $stable would be the same commit $sha.
Run these yourself; this script created nothing:

git tag -a "$stable" "$sha" -m "Release $stable" -m "Glade-Tools-SHA: $tools_sha"
git push origin "refs/tags/$stable"
COMMANDS
