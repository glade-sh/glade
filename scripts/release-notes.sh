#!/usr/bin/env bash
set -euo pipefail

# Text about the Windows files of a release stands between the lines
# <!-- windows-files --> and <!-- /windows-files -->. It is left out, because the
# draft exists before the Windows check has run. --windows prints only that text;
# the release adds it when the files are published.
part=common
if [[ "${1:-}" == --windows ]]; then
	part=windows
	shift
fi
if [[ $# -lt 1 || $# -gt 2 ]]; then
	echo "usage: scripts/release-notes.sh [--windows] <version> [release-notes-file]" >&2
	exit 2
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
version="$1"
notes_file="${2:-${ROOT}/docs/RELEASE_NOTES.md}"

if [[ ! -f "${notes_file}" ]]; then
	echo "release notes file not found: ${notes_file}" >&2
	exit 1
fi

notes="$(
	awk -v version="${version}" -v part="${part}" '
		$0 == "## " version || index($0, "## " version " - ") == 1 {
			in_section = 1
			seen = 1
			next
		}
		in_section && /^## / {
			exit
		}
		in_section && $0 == "<!-- windows-files -->" {
			if (windows) broken = 1
			windows = 1
			next
		}
		in_section && $0 == "<!-- /windows-files -->" {
			if (!windows) broken = 1
			windows = 0
			next
		}
		in_section && (part == "windows") == (windows == 1) {
			lines[++n] = $0
		}
		END {
			if (!seen) {
				printf("release notes section not found for %s\n", version) > "/dev/stderr"
				exit 1
			}
			if (windows || broken) {
				printf("release notes for %s have an unpaired windows-files line\n", version) > "/dev/stderr"
				exit 1
			}
			start = 1
			while (start <= n && lines[start] == "") start++
			end = n
			while (end >= start && lines[end] == "") end--
			if (start > end && part == "windows") exit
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

printf '%s\n' "${notes}"
