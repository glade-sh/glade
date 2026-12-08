#!/usr/bin/env bash
# leak-scan.sh [--range A..B] [--diff FILE]
#
# Scans the added lines of a git diff for material that must never reach the
# public tree: personal absolute paths, host volume paths, private temp paths,
# and every entry of LEAK_SCAN_DENYLIST (newline-separated, case-insensitive
# substrings; comments start with #). Files under a prefix listed in
# .github/leak-scan-allow.txt skip the denylist entries only. The output identifies
# the file by ordinal, line and pattern class, never filenames or matched text.
#
# Gzip text, describe packs and Go gob files (.gob) are decoded and scanned; a gob
# is walked value by value (strings, byte slices, map keys and values). Other binaries fail unless
# .github/leak-scan-binary-allow.txt names paths where a human has reviewed the
# binary (for example image files). An entry ending in "/" is a directory
# prefix; any other entry is one exact file. A binary change at a listed path
# passes and is reported as "binary change accepted by allow list: <path>".
# Both allow lists are read from the scanner checkout, which CI takes from the
# base commit, so a change cannot add itself to either list.
#
# A LEAK_SCAN_DENYLIST with no entries (unset, empty, or comments only) fails
# the scan, so a missing secret cannot silently disable the private-name check.
# LEAK_SCAN_ALLOW_EMPTY_DENYLIST=1 opts out deliberately: the scan then prints
# a WARNING that the denylist check was skipped, while the pattern checks
# (personal, volume and private temp paths) still run.
#
# Exit 0 when clean, 1 when there are findings or the denylist is empty without
# the opt-out, 2 on usage or git errors.
set -euo pipefail

range=""
difffile=""
while [ $# -gt 0 ]; do
  case $1 in
    --range) range=${2:?--range needs A..B}; shift 2 ;;
    --diff) difffile=${2:?--diff needs a file}; shift 2 ;;
    *) echo "usage: $0 [--range A..B] [--diff FILE]" >&2; exit 2 ;;
  esac
done

root=$(git rev-parse --show-toplevel) || exit 2
umask 077
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

printf '%s\n' "${LEAK_SCAN_DENYLIST:-}" >"$work/deny"
allowempty=0
if [ "${LEAK_SCAN_ALLOW_EMPTY_DENYLIST:-}" = "1" ]; then allowempty=1; fi
allow="$root/.github/leak-scan-allow.txt"
[ -f "$allow" ] || allow=/dev/null
binallow="$root/.github/leak-scan-binary-allow.txt"
[ -f "$binallow" ] || binallow=/dev/null
# Optional narrow waiver, read from a file OUTSIDE the repo (never committed). Lines are
# "<repo path><TAB><denylist term>" and waive that one term in that one file only.
# An unreadable waiver file fails closed.
waiver="${LEAK_SCAN_WAIVER_FILE:-}"
if [[ -n "$waiver" ]]; then
  if [[ ! -f "$waiver" || ! -r "$waiver" ]]; then
    echo "leak-scan: LEAK_SCAN_WAIVER_FILE must be a readable regular file" >&2
    exit 2
  fi
  waiver=$(realpath -- "$waiver") || exit 2
  if [[ "$waiver" == "${root%/}/"* ]]; then
    echo "leak-scan: LEAK_SCAN_WAIVER_FILE must be outside the checkout" >&2
    exit 2
  fi
fi

scan() {
LEAK_SCAN_WAIVER_FILE="$waiver" awk -v range_scan="$1" -v denyfile="$work/deny" -v allowfile="$allow" -v binallowfile="$binallow" -v allowempty="$allowempty" '
BEGIN {
  nd = 0; overlap = 16
  while ((getline line < denyfile) > 0) {
    sub(/\r$/, "", line); gsub(/^[ \t]+|[ \t]+$/, "", line)
    if (line == "" || line ~ /^#/) continue
    deny[++nd] = tolower(line)
    if (length(line) > overlap) overlap = length(line)
  }
  close(denyfile)
  na = 0
  while ((getline line < allowfile) > 0) {
    sub(/\r$/, "", line); gsub(/^[ \t]+|[ \t]+$/, "", line)
    if (line == "" || line ~ /^#/) continue
    allow[++na] = line
  }
  close(allowfile)
  nb = 0
  while ((getline line < binallowfile) > 0) {
    sub(/\r$/, "", line); gsub(/^[ \t]+|[ \t]+$/, "", line)
    if (line == "" || line ~ /^#/) continue
    binallow[++nb] = line
  }
  close(binallowfile)
  waiverfile = ENVIRON["LEAK_SCAN_WAIVER_FILE"]; waived = 0
  if (waiverfile != "") {
    while ((getline line < waiverfile) > 0) {
      sub(/\r$/, "", line)
      if (line == "" || line ~ /^#/) continue
      nf = split(line, wf, "\t")
      if (nf == 2 && wf[1] != "" && wf[2] != "") waive[wf[1] SUBSEP tolower(wf[2])] = 1
    }
    close(waiverfile)
  }
  file = ""; lineno = 0; added = 0; findings = 0; fileid = 0; in_hunk = 0
}
# Inspect one bounded fragment with the suffix of its logical line. The home
# directory component has no maximum length, so also remember an unfinished
# component once the path prefix no longer fits in the suffix. By then the
# component is also too long to be the allowed runner directory.
function scan_fragment(fragment, continues,    text,personalhome,components,count,lower,i) {
    text = tail fragment
    personalhome = pending_home && index(fragment, "/")
    if (!personalhome && index(text, "/home/")) {
      count = split(text, components, "/")
      for (i = 2; i + 2 <= count; i++) {
        if (components[i] == "home" && components[i+1] != "" && components[i+1] != "runner") {
          personalhome = 1
          break
        }
      }
    }
    if (text ~ /\/Users\/[^\/]/) class = "personal-path"
    else if (personalhome) class = "personal-path"
    else if (class != "personal-path" && text ~ /\/Volumes\//) class = "volume-path"
    else if (class != "personal-path" && class != "volume-path" && text ~ /\/private\/tmp\//) class = "private-tmp"
    if (class == "" && !allowed) {
      lower = tolower(text)
      for (i = 1; i <= nd; i++) if (index(lower, deny[i]) > 0) {
        if ((file SUBSEP deny[i]) in waive) { waived++; continue }
        class = "denylist"; break
      }
    }
    if (continues) {
      pending_home = (pending_home && !index(fragment, "/")) || (match(text, /\/home\/[^\/]*$/) && RLENGTH > overlap)
      tail = length(text) > overlap ? substr(text, length(text) - overlap + 1) : text
    } else {
      if (class != "") { findings++; files[fileid] = 1; printf "file %d:%d: %s\n", fileid, lineno, class }
      class = ""; tail = ""; pending_home = 0
      lineno++; added++
    }
}
function scan_binary(bpath,    ok,lower,i) {
  ok = 0
  # Quoted paths (special characters) and unparsed paths are never accepted.
  if (bpath != "" && bpath !~ /^"/) {
    for (i = 1; i <= nb; i++) {
      if (substr(binallow[i], length(binallow[i])) == "/") { if (index(bpath, binallow[i]) == 1) ok = 1 }
      else if (bpath == binallow[i]) ok = 1
    }
  }
  if (ok) {
    lower = tolower(bpath)
    for (i = 1; i <= nd; i++) if (index(lower, deny[i]) > 0) ok = 0
    if (bpath ~ /\/Users\/[^\/]/ || bpath ~ /\/Volumes\// || bpath ~ /\/private\/tmp\// || bpath ~ /\/home\/[^\/]+\//) ok = 0
  }
  if (ok) printf "binary change accepted by allow list: %s\n", bpath
  else {
    findings++; files[fileid] = 1
    printf "file %d: binary change cannot be scanned\n", fileid
  }
}
# Hunk counts determine when metadata resumes. Added lines can look exactly
# like headers, so their contents must never change the current file.
in_hunk {
  prefix = substr($0, 1, 1)
  if (prefix == "+") {
    scan_fragment(substr($0, 2), 0)
    newleft--
  } else if (prefix == "-") oldleft--
  else if (prefix == " ") { oldleft--; newleft--; lineno++ }
  if (oldleft <= 0 && newleft <= 0) in_hunk = 0
  next
}
# Only the helper for a Git range can produce decoded records.
range_scan && $0 == "!end-of-input" { complete = 1; next }
range_scan && $0 == "@@ decoded blob @@" { decoded = 1; lineno = 1; next }
decoded && /^[~=]/ { scan_fragment(substr($0, 2), substr($0, 1, 1) == "~"); next }
decoded && $0 == "!unscannable" {
  if (class != "") scan_fragment("", 0)
  scan_binary(file)
  decoded = 0; class = ""; tail = ""; pending_home = 0; next
}
decoded && $0 == "!scanned" { printf "file %d: decoded binary scanned\n", fileid; decoded = 0; next }
/^diff --git / {
  fileid++; file = ""; allowed = 0; deleted = 0; hdrpath = ""
  # Without a rename the header is "a/P b/P", so P is the middle of the line.
  hdr = substr($0, 12); n = length(hdr)
  if (n > 5 && (n - 5) % 2 == 0) {
    p = (n - 5) / 2
    if (substr(hdr, 1, 2) == "a/" && substr(hdr, p + 3, 1) == " " && substr(hdr, p + 4, 2) == "b/" && substr(hdr, 3, p) == substr(hdr, p + 6, p)) hdrpath = substr(hdr, 3, p)
  }
  next
}
/^deleted file mode / { deleted = 1; next }
/^Binary files .* differ$/ || /^GIT binary patch$/ {
  if (!deleted) {
    bpath = hdrpath
    if ($0 ~ /^Binary files /) {
      line = $0; sub(/ differ$/, "", line); at = 0
      for (i = 1; i <= length(line) - 6; i++) if (substr(line, i, 7) == " and b/") at = i
      if (at > 0) bpath = substr(line, at + 7)
    }
    scan_binary(bpath)
  }
  next
}
/^\+\+\+ / {
  file = substr($0, 5)
  sub(/^b\//, "", file)
  allowed = 0
  for (i = 1; i <= na; i++) if (index(file, allow[i]) == 1) allowed = 1
  next
}
/^@@ / {
  split($0, parts, " ")
  old = parts[2]; plus = parts[3]
  sub(/^-/, "", old); sub(/^\+/, "", plus)
  split(old, oldparts, ","); split(plus, newparts, ",")
  oldleft = index(old, ",") ? oldparts[2] + 0 : 1
  newleft = index(plus, ",") ? newparts[2] + 0 : 1
  lineno = newparts[1] + 0
  in_hunk = (oldleft > 0 || newleft > 0)
  next
}
END {
  if (range_scan && !complete) exit 2
  nfiles = 0; for (f in files) nfiles++
  # The skip warning must also be disclosed when findings end the scan with
  # exit 1, so it prints before the findings exit, not only on a clean scan.
  if (nd == 0 && allowempty) {
    printf "leak-scan: WARNING denylist check skipped: LEAK_SCAN_DENYLIST is empty (LEAK_SCAN_ALLOW_EMPTY_DENYLIST=1); the pattern checks still ran\n"
  }
  if (waived > 0) printf "leak-scan: %d denylist hit(s) waived by LEAK_SCAN_WAIVER_FILE (one term, one file each)\n", waived
  if (findings > 0) { printf "leak-scan: %d finding(s) in %d file(s)\n", findings, nfiles; exit 1 }
  if (nd == 0 && !allowempty) {
    printf "leak-scan: FAIL LEAK_SCAN_DENYLIST is empty; the private-name check cannot run. Set the secret, or pass LEAK_SCAN_ALLOW_EMPTY_DENYLIST=1 to skip it deliberately.\n"
    exit 1
  }
  printf "leak-scan: clean (%d added lines scanned, %d denylist entries)\n", added, nd
}
'
}

if [ -n "$difffile" ]; then
  scan 0 <"$difffile"
else
  git -C "$root" diff -U0 --no-color --no-ext-diff --no-textconv "${range:-HEAD~1..HEAD}" -- . >"$work/diff" || exit 2
  helper=$(cd "$(dirname "$0")" && pwd)/leak-scan-expand-gzip.py
  python3 "$helper" "$root" "$work/diff" "${range:-HEAD~1..HEAD}" | scan 1
fi
