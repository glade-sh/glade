#!/usr/bin/env python3
"""Preserve field sequences from the owned standard describe captures.

The broad catalog is the authoritative input. The existing packed describe
format deliberately sorts fields, so its order cannot serve FIELDS(STANDARD).
The names-only projections preserve both that order and versioned REST order.
"""

import gzip
import json
import re
import shutil
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
STORAGE = ROOT / "internal/storage"
PROFILES = ROOT / "internal/apextest/testdata/conformance/standard_describe_profiles"
# These objects already use the versioned P0 sequence as their fallback.
REST_P0_FALLBACK = {"Account", "Lead", "PermissionSet", "Profile"}


def load_describes(source):
    with gzip.open(source, "rt", encoding="utf-8") as stream:
        return json.load(stream)["describes"]


def field_order(name, describe):
    fields = [field["name"] for field in describe["fields"]]
    if any(not re.fullmatch(r"[A-Za-z][A-Za-z0-9_]*", part) for part in [name, *fields]):
        raise ValueError(f"invalid object or field name in {name}")
    if len(fields) != len(set(fields)):
        raise ValueError(f"duplicate field in {name}")
    return fields


def write_orders(destination, rows):
    # Empty filename and zero timestamp make the gzip header reproducible.
    with destination.open("wb") as output:
        with gzip.GzipFile(fileobj=output, mode="wb", filename="", mtime=0) as compressed:
            compressed.write("".join(rows).encode("utf-8"))


def project_profile_rows(profiles):
    # Use the project loader so settings, licenses and edition have the same
    # meaning in the capture key as they do in a consuming project.
    with tempfile.TemporaryDirectory() as directory:
        # The loader searches ancestors for glade.yml, including TMPDIR.
        (Path(directory) / "glade.yml").touch()
        roots = []
        for index, profile in enumerate(profiles):
            definition = PROFILES / "profiles" / f"{profile}.json"
            if "/" in profile:
                definition = PROFILES / profile / "profile-definition.json"
            root = Path(directory) / str(index)
            (root / "config").mkdir(parents=True)
            shutil.copyfile(definition, root / "config/project-scratch-def.json")
            roots.append(root)
        output = subprocess.check_output(
            ["go", "run", "./scripts/describe-profile-features.go", *roots], cwd=ROOT, text=True,
        )
    signatures = output.splitlines()
    if len(set(signatures)) != len(profiles) or len(signatures) != len(profiles):
        raise ValueError("expected one distinct project feature signature per REST profile")
    return [f"profile/{signature}\t{profile}\n" for signature, profile in zip(signatures, profiles)]


def main():
    describes = load_describes(STORAGE / "standard_describe_catalog.json.gz")
    write_orders(STORAGE / "standard_field_order.tsv.gz", [
        f"{name}\t{','.join(field_order(name, describe))}\n"
        for name, describe in sorted(describes.items())
    ])

    rows = []
    profiles = set()
    for capture in PROFILES.glob("**/api*/default/describes.json.gz"):
        profile_dir = capture.parents[2]
        profile = profile_dir.relative_to(PROFILES).as_posix()
        profiles.add(profile)
        version = capture.parents[1].name
        api = version.removeprefix("api") + ".0"
        granted_capture = capture.parent.with_name("granted") / capture.name
        granted = load_describes(granted_capture) if granted_capture.exists() else {}
        for name, describe in load_describes(capture).items():
            key = f"{api}/{name}"
            fields = field_order(name, describe)
            if profile == "P0" and name in REST_P0_FALLBACK:
                rows.append((name, f"{key}\t{','.join(fields)}\n"))
            if name in granted:
                expanded = field_order(name, granted[name])
                visible = set(fields)
                if [field for field in expanded if field in visible] == fields:
                    fields = expanded
            rows.append((name, f"{profile}/{key}\t{','.join(fields)}\n"))
    # Group each object's sequences together for reproducible, compact gzip.
    index = project_profile_rows(sorted(profiles))
    write_orders(STORAGE / "standard_rest_field_order.tsv.gz", index + [row for _, row in sorted(rows)])


if __name__ == "__main__":
    main()
