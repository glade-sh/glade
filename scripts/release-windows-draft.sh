#!/usr/bin/env bash
# release-windows-draft.sh <tag> <true|false>: makes a draft release agree with
# the Windows result. Without a pass, Windows files that one architecture has
# already uploaded are taken out of the draft, so that a release never has half
# of them. With a pass, the Windows text is added to the notes. A published
# release is not changed.
set -euo pipefail

if [[ $# -ne 2 || ( "$2" != true && "$2" != false ) ]]; then
	echo "usage: scripts/release-windows-draft.sh <tag> <true|false>" >&2
	exit 2
fi
tag="$1"
windows_files="$2"
GH_BIN="${GH_BIN:-gh}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

draft="$("$GH_BIN" release view "$tag" --json isDraft --jq .isDraft)"
if [[ "$draft" == false ]]; then
	echo "Release $tag is published; its files and notes stay as they are"
	exit 0
elif [[ "$draft" != true ]]; then
	echo "unexpected release draft state: $draft" >&2
	exit 1
fi

if [[ "$windows_files" == false ]]; then
	echo "::warning::The Windows check did not pass. $tag is released without Windows files."
	assets="$("$GH_BIN" release view "$tag" --json assets --jq '.assets[].name')"
	while IFS= read -r name; do
		case "$name" in
			"glade_${tag}_windows_"* | "glade-dataweave_${tag}_windows_"* | release-manifest-windows-*.json)
				"$GH_BIN" release delete-asset "$tag" "$name" --yes
				echo "removed $name from the draft"
				;;
		esac
	done <<<"$assets"
	exit 0
fi

text="$("$ROOT/scripts/release-notes.sh" --windows "$tag" ${RELEASE_NOTES_FILE:+"$RELEASE_NOTES_FILE"})"
[[ -n "$text" ]] || exit 0
body="$("$GH_BIN" release view "$tag" --json body --jq .body)"
body="${body//$'\r'/}"
if [[ "$body" == *"$text"* ]]; then
	echo "The notes already have the Windows text"
	exit 0
fi
notes="$(mktemp)"
trap 'rm -f "$notes"' EXIT
printf '%s\n\n%s\n' "$body" "$text" >"$notes"
"$GH_BIN" release edit "$tag" --notes-file "$notes"
