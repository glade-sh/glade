#!/usr/bin/env bash
# Execute assigned PR packages and retain the existing package/skip authority.
set -euo pipefail
dir=${1:?usage: ci-pr-packages.sh DIR PACKAGE...}
shift
if (( $# == 0 )); then echo 'no assigned packages' >&2; exit 2; fi
mkdir -p "$dir"
go list -f '{{.ImportPath}}{{"\t"}}{{if or .TestGoFiles .XTestGoFiles}}has-tests{{else}}no-tests{{end}}' "$@" > "$dir/metadata.tsv"
python3 scripts/ci-pr-package-discovery.py collect "$dir" "$@"
rc=0
test_selection=()
if [[ -n "${CI_TEST_RUN_REGEX:-}" ]]; then test_selection=(-run "$CI_TEST_RUN_REGEX"); fi
bash scripts/ci-pr-browser-go-test.sh "$dir/events.json" "${test_selection[@]}" "$@" || rc=$?
# Before the summary: GitHub keeps only the first ten errors of a step.
if (( rc != 0 )); then python3 scripts/ci-annotate-failures.py 'PR packages' "$dir/events.json" || true; fi
validation=0
python3 scripts/ci-pr-package-discovery.py validate "$dir" "$@" || validation=$?
canonical_packages=()
while IFS=$'\t' read -r package status; do canonical_packages+=("$package"); done < "$dir/metadata.tsv"
bash scripts/ci-go-test.sh package-summary remaining-go 'PR packages' "$dir/events.json" "$dir/summary.json" "$dir/metadata.tsv" "${canonical_packages[@]}" || validation=$?
if (( rc != 0 )); then exit "$rc"; fi
exit "$validation"
