#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 1 || $# -gt 2 ]]; then
	echo "usage: scripts/release-notes.sh <version> [release-notes-file]" >&2
	exit 2
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
version="$1"
notes_file="${2:-${ROOT}/docs/RELEASE_NOTES.md}"

if [[ ! -f "${notes_file}" ]]; then
	echo "release notes file not found: ${notes_file}" >&2
	exit 1
fi

# A preview tag (vX.Y.Z-preview.N) may carry its own section. Without one it
# uses the vX.Y.Z section, so the commit that is later promoted to vX.Y.Z needs
# only the notes it will ship with.
banner=""
section_version="${version}"
if [[ "${version}" =~ ^(v[0-9]+\.[0-9]+\.[0-9]+)-preview\.([1-9][0-9]*)$ ]] &&
	! grep -Eq "^## ${version//./\\.}( - .*)?$" "${notes_file}"; then
	section_version="${BASH_REMATCH[1]}"
	banner="Preview ${BASH_REMATCH[2]} of ${section_version}. This is a preview release, not a stable release; it is not installed by default."$'\n\n'
fi

notes="$(
	awk -v version="${section_version}" '
		$0 == "## " version || index($0, "## " version " - ") == 1 {
			in_section = 1
			seen = 1
			next
		}
		in_section && /^## / {
			exit
		}
		in_section {
			lines[++n] = $0
		}
		END {
			if (!seen) {
				printf("release notes section not found for %s\n", version) > "/dev/stderr"
				exit 1
			}
			start = 1
			while (start <= n && lines[start] == "") start++
			end = n
			while (end >= start && lines[end] == "") end--
			if (start > end) {
				printf("release notes section is empty for %s\n", version) > "/dev/stderr"
				exit 1
			}
			for (i = start; i <= end; i++) print lines[i]
		}
	' "${notes_file}"
)"

if [[ "${notes}" == *\\n* ]]; then
	echo "release notes for ${version} contain a literal \\n sequence" >&2
	exit 1
fi

printf '%s%s\n' "${banner}" "${notes}"
