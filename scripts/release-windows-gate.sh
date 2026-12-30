#!/usr/bin/env bash
# release-windows-gate.sh: decides whether this release gets its Windows files.
#
# It runs when the other platforms are ready and reads the Windows jobs of the
# same workflow run. Publishing does not depend on those jobs themselves: a job
# that waits for a runner would hold the release up without a limit.
#
#   files=true      every Windows job passed ("<WINDOWS_JOBS> / passed")
#   files=false     a Windows job failed, or did not finish in WAIT_MINUTES
#   required=true   WINDOWS_BLOCKS is true: a failure ends this script with an
#                   error, and there is no limit to the wait
set -euo pipefail
: "${GH_REPO:?}" "${GITHUB_RUN_ID:?}" "${GITHUB_OUTPUT:?}"
GH_BIN="${GH_BIN:-gh}"
jobs="${WINDOWS_JOBS:-windows}"
poll="${POLL_SECONDS:-30}"
wait_minutes="${WAIT_MINUTES:-30}"
required=false
[[ "${WINDOWS_BLOCKS:-}" == true ]] && required=true
deadline=$((SECONDS + wait_minutes * 60))

decide() {
	printf 'files=%s\nrequired=%s\n' "$1" "$required" >>"$GITHUB_OUTPUT"
	echo "$2"
	if [[ "$1" == false ]]; then
		if [[ "$required" == true ]]; then
			echo "::error::$2 WINDOWS_BLOCKS_RELEASE is true, so the release stops here."
			exit 1
		fi
		echo "::warning::$2 The release goes on without Windows files."
	fi
	exit 0
}

while :; do
	# A failed request is asked again. It must not decide about a release.
	rows="$("$GH_BIN" api --paginate "repos/$GH_REPO/actions/runs/$GITHUB_RUN_ID/jobs?filter=latest&per_page=100" \
		--jq '.jobs[] | [.name, .status, (.conclusion // "")] | join("\t")')" || rows=""
	verdict="$(awk -F '\t' -v jobs="$jobs" '
		$1 != jobs && index($1, jobs " / ") != 1 { next }
		$2 != "completed" { next }
		$1 == jobs " / passed" && $3 == "success" { passed = 1; next }
		$1 == jobs && $3 == "skipped" { bad = $1 " was skipped"; next }
		$3 != "success" && $3 != "skipped" && $3 != "neutral" { bad = $1 ": " $3 }
		END { if (bad != "") print "bad " bad; else if (passed) print "passed" }
	' <<<"$rows")"
	case "$verdict" in
		passed) decide true "Every Windows job passed." ;;
		bad*) decide false "The Windows check did not pass (${verdict#bad })." ;;
	esac
	if [[ "$required" == false ]] && ((SECONDS >= deadline)); then
		decide false "The Windows check did not finish within $wait_minutes minutes after the other platforms."
	fi
	sleep "$poll"
done
