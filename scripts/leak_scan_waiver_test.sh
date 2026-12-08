#!/usr/bin/env bash
# Checks LEAK_SCAN_WAIVER_FILE: a waiver covers one term in one file and nothing else.
# Uses a synthetic term, so no private denylist entry is needed or printed.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/repo"
cd "$tmp/repo"
git init -q .
git config user.email t@example.invalid
git config user.name t
mkdir -p a b
echo "x zzwaivertoken y" > a/fixture.txt
echo "x zzwaivertoken y" > b/other.txt
git add . && git commit -q -m base
base=$(git rev-parse HEAD)
echo "more zzwaivertoken" >> a/fixture.txt
echo "more zzwaivertoken" >> b/other.txt
git add . && git commit -q -m change
w="$tmp/waiver.tsv"
printf 'a/fixture.txt\tZZWAIVERTOKEN\n' > "$w"
run() { LEAK_SCAN_DENYLIST="zzwaivertoken" LEAK_SCAN_ALLOW_EMPTY_DENYLIST=0 bash "$here/leak-scan.sh" --range "$base..HEAD" 2>&1 || true; }
# 1. no waiver: both files hit
out=$(LEAK_SCAN_WAIVER_FILE= run)
echo "$out" | grep -q '^leak-scan: 2 finding(s) in 2 file(s)$' || { echo "FAIL no-waiver: $out"; exit 1; }
# 2. waiver: only the listed file is waived, the other still hits
literal="$tmp/waiver\terms.tsv"
cp "$w" "$literal"
for file in "$w" "$literal"; do
  out=$(LEAK_SCAN_WAIVER_FILE="$file" run)
  echo "$out" | grep -q '^leak-scan: 1 finding(s) in 1 file(s)$' || { echo "FAIL waiver: $out"; exit 1; }
  echo "$out" | grep -q 'waived by LEAK_SCAN_WAIVER_FILE' || { echo "FAIL waiver summary: $out"; exit 1; }
done
# 3. unreadable waiver file fails closed (exit 2)
set +e; LEAK_SCAN_WAIVER_FILE="$tmp/missing.tsv" LEAK_SCAN_DENYLIST=zzwaivertoken bash "$here/leak-scan.sh" --range "$base..HEAD" >/dev/null 2>&1; rc=$?; set -e
[ "$rc" = 2 ] || { echo "FAIL unreadable rc=$rc"; exit 1; }
# A waiver must be a regular file outside the checkout, including through links.
touch "$tmp/repo/local.tsv"
ln -s "$tmp/repo/local.tsv" "$tmp/linked.tsv"
for invalid in "$tmp/repo/local.tsv" "$tmp/linked.tsv" "$tmp"; do
  rc=0
  LEAK_SCAN_WAIVER_FILE="$invalid" LEAK_SCAN_DENYLIST=zzwaivertoken bash "$here/leak-scan.sh" --range "$base..HEAD" >/dev/null 2>&1 || rc=$?
  [ "$rc" = 2 ] || { echo "FAIL invalid waiver location or type: rc=$rc"; exit 1; }
done
echo "PASS leak_scan_waiver_test"
