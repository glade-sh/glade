#!/usr/bin/env python3
import argparse
import json
import re
import sys
import urllib.request


USER_AGENT = "glade-release-workflow/1.0"
STABLE_VERSION = re.compile(r"^v[0-9]+\.[0-9]+\.[0-9]+$")
PREVIEW_VERSION = re.compile(r"^v[0-9]+\.[0-9]+\.[0-9]+-preview\.[1-9][0-9]*$")


def channel_of(version):
    """Return the release channel a tag belongs to, or None if it is neither."""
    if STABLE_VERSION.match(version):
        return "stable"
    if PREVIEW_VERSION.match(version):
        return "preview"
    return None


def main():
    parser = argparse.ArgumentParser(description="Build the Glade download index.")
    parser.add_argument("--version", required=True)
    parser.add_argument("--download-base", default="https://downloads.glade.sh")
    parser.add_argument("--existing-index-url", default="https://downloads.glade.sh/index.json")
    parser.add_argument("--output", default="index.json")
    args = parser.parse_args()

    channel = channel_of(args.version)
    if channel is None:
        raise SystemExit(f"error: {args.version!r} is neither vX.Y.Z nor vX.Y.Z-preview.N")
    download_base = args.download_base.rstrip("/")
    current_version_row = {
        "version": args.version,
        "channel": channel,
        "manifest": f"{download_base}/{args.version}/release-manifest.json",
    }
    versions_by_version, existing_latest = read_existing_versions(args.existing_index_url)
    versions_by_version[args.version] = current_version_row

    if channel == "stable":
        latest = args.version
    else:
        # A preview never moves the stable pointer; keep the published one.
        if not existing_latest or channel_of(existing_latest) != "stable":
            raise SystemExit("error: a preview release needs the existing index to name a stable latest")
        latest = existing_latest

    index = {
        "schemaVersion": 1,
        "channel": "stable",
        "latest": latest,
        "versions": sorted(versions_by_version.values(), key=version_key, reverse=True),
    }
    with open(args.output, "w", encoding="utf-8") as f:
        json.dump(index, f, indent=2, sort_keys=True)
        f.write("\n")


def read_existing_versions(index_url):
    versions_by_version = {}
    latest = None
    try:
        request = urllib.request.Request(index_url, headers={"User-Agent": USER_AGENT})
        with urllib.request.urlopen(request, timeout=10) as response:
            existing_index = json.load(response)
        for row in existing_index.get("versions", []):
            row_version = row.get("version")
            row_manifest = row.get("manifest")
            if row_version and row_manifest:
                versions_by_version[row_version] = {
                    "version": row_version,
                    "channel": row.get("channel") or channel_of(row_version) or "stable",
                    "manifest": row_manifest,
                }
        latest = existing_index.get("latest")
    except Exception as exc:
        print(f"warning: could not read existing download index: {exc}", file=sys.stderr)
    return versions_by_version, latest


def version_key(row):
    """Semver order: a pre-release sorts below its release (v1.2.3-preview.2 < v1.2.3)."""
    core, _, pre = row["version"].lstrip("v").partition("-")
    numbers = tuple(int(part) for part in core.split(".") if part.isdigit())
    if not pre:
        return (numbers, (1,))
    parts = tuple((1, int(p), "") if p.isdigit() else (2, 0, p) for p in pre.split("."))
    return (numbers, (0, parts))


if __name__ == "__main__":
    main()
