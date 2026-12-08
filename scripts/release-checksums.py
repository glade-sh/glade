#!/usr/bin/env python3
"""Write a SHA-256 manifest for the release assets in a directory."""

import argparse
import hashlib
import os
from pathlib import Path
import re
import unicodedata


def release_paths(directory):
    paths = set(directory.iterdir())
    # A normalizing filesystem can list a different spelling from the one
    # supplied to shasum. Its archive sidecar retains the build label verbatim.
    for sidecar in tuple(paths):
        if not sidecar.name.endswith((".tar.gz.sha256", ".zip.sha256")):
            continue
        if sidecar.is_symlink() or not sidecar.is_file():
            continue
        with sidecar.open("rb") as source:
            record = re.fullmatch(rb"[0-9a-f]{64}  \./([^/\n]+)\n", source.read(1024))
        if record is None:
            continue
        declared = os.fsdecode(record[1])
        listed = sidecar.name.removesuffix(".sha256")
        if declared == listed or unicodedata.normalize("NFD", declared) != unicodedata.normalize("NFD", listed):
            continue
        for path in tuple(paths):
            if path.name != listed and not path.name.startswith(listed + "."):
                continue
            alias = path.with_name(declared + path.name[len(listed):])
            if alias not in paths and alias.exists() and alias.samefile(path):
                paths.remove(path)
                paths.add(alias)
    return sorted(paths)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("--check", action="store_true", help="verify the exact inventory and digests")
    args = parser.parse_args()
    manifest = args.directory / "SHA256SUMS.txt"
    rows = []
    for path in release_paths(args.directory):
        if not path.is_symlink() and path.is_dir() and path != manifest:
            continue
        # Keep UTF-8 basenames in one unescaped field. Exclude controls and lone surrogates.
        plain_name = re.fullmatch(r"[^\s\\\x00-\x1f\x7f-\x9f\ud800-\udfff]+", path.name)
        if path.is_symlink() or not path.is_file() or not plain_name:
            raise SystemExit(f"invalid release checksum input: {path.name!r}")
        if path == manifest:
            continue
        digest = hashlib.sha256()
        with path.open("rb") as source:
            for chunk in iter(lambda: source.read(1024 * 1024), b""):
                digest.update(chunk)
        rows.append(f"{digest.hexdigest()}  ./{path.name}\n")
    if not rows:
        raise SystemExit("no release assets to checksum")
    expected = "".join(rows).encode("utf-8")
    if args.check:
        if not manifest.is_file() or manifest.read_bytes() != expected:
            raise SystemExit(f"release checksum inventory or digest mismatch: {manifest}")
    else:
        manifest.write_bytes(expected)


if __name__ == "__main__":
    main()
