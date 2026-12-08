#!/usr/bin/env python3
"""Render imported INT6 metadata at its owning case's API before checking it in."""

import fcntl
import json
import os
import re
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1] / "internal/gladecli/testdata/conformance/int6-probes"
ROW_API = b"<apiVersion>{apiVersion}</apiVersion>"


def replace_file(path, contents):
    # All outputs share the locked fixture tree. One reserved staging path lets
    # the next publisher recover even if the process died just before rename.
    pending = ROOT / ".row-api-metadata.pending"
    pending.unlink(missing_ok=True)
    with pending.open("xb") as output:
        output.write(contents)
    if path.exists():
        pending.chmod(path.stat().st_mode)
    pending.replace(path)


def materialize():
    # Editors can replace cases.json. Lock its stable directory before opening
    # the manifest and keep the lock through the final XML rename.
    directory = os.open(ROOT, os.O_RDONLY | os.O_DIRECTORY)
    try:
        fcntl.flock(directory, fcntl.LOCK_EX)
        publish(json.loads((ROOT / "cases.json").read_text()))
    finally:
        os.close(directory)


def publish(cases):
    index = ROOT / "row-api-metadata.json"
    previous = json.loads(index.read_text()) if index.exists() else {}
    versions = {}
    updates = {}
    imports = {}
    for path in sorted((ROOT / "sources").rglob("*-meta.xml")):
        source = path.read_bytes()
        artifact = path.relative_to(ROOT).as_posix()
        if ROW_API not in source and artifact not in previous:
            continue

        # An imported artifact is shared by many cases. Keep the version of the
        # directory's own case on disk, and record which artifacts vary by row.
        _, section, case, *_ = path.relative_to(ROOT).parts
        apis = {
            api
            for entry in cases[f"{section}/{case}"]
            if artifact in entry.get("Files", {}).values()
            for api in entry["APIs"]
        }
        suffix = re.search(r"--api-(\d+)$", case)
        if suffix:
            version = f"{suffix[1]}.0"
        else:
            # Unversioned case names span multiple APIs. Use their capture floor.
            version = min(apis, key=lambda api: tuple(map(int, api.split("."))))
        target = f"<apiVersion>{version}</apiVersion>".encode()
        match = re.search(rb"<apiVersion>([0-9]+\.[0-9]+|\{apiVersion\})</apiVersion>", source)
        if version not in apis or source.count(b"<apiVersion>") != 1 or not match:
            raise ValueError(f"{artifact}: metadata does not match its owning case")
        original = match[0]
        # An indexed unversioned case can contain a floor from a superseded
        # manifest. A versioned case has a fixed target given by its suffix.
        if suffix and original != ROW_API and match[1] not in (previous[artifact].encode(), version.encode()):
            raise ValueError(f"{artifact}: metadata does not match its owning case")
        if original == ROW_API:
            imports[path] = source.replace(original, target)
        elif original != target:
            updates[path] = source.replace(original, target)
        versions[artifact] = version

    # Existing XML stays concrete across floor changes. Record new imports in
    # the index before replacing the template that identifies them on retry.
    for path, rendered in updates.items():
        replace_file(path, rendered)
    replace_file(index, (json.dumps(versions, indent=2, sort_keys=True) + "\n").encode())
    for path, rendered in imports.items():
        replace_file(path, rendered)


if __name__ == "__main__":
    materialize()
