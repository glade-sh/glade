#!/usr/bin/env python3
"""Pack the default Developer saved Apex field and write-access captures."""

import argparse
import csv
import json
from itertools import groupby
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
FIXTURE = ROOT / "internal/apextest/testdata/conformance/lookup_shape"
# A later capture replaces the inventory of an object that gained fields.
ADDITIONS = ROOT / "internal/apextest/testdata/conformance/standard_catalog_additions/field-inventory.tsv"
OUTPUT = ROOT / "internal/storage/seeddata/plain_developer_apex_fields.tsv"
VERSIONS = range(50, 69)


def read_capture(path, column):
    records = {}
    with path.open(encoding="utf-8", newline="") as source:
        rows = csv.DictReader(source, delimiter="\t", quoting=csv.QUOTE_NONE)
        if rows.fieldnames != ["api", "object", column]:
            raise ValueError(f"{path}: unexpected columns")
        for row in rows:
            key = row["object"], row["api"]
            if not key[0] or key in records:
                raise ValueError(f"{path}:{rows.line_num}: invalid or duplicate object/version")
            records[key] = json.loads(row[column])
    return records


def format_observation(key, fields, flags):
    if fields is None and flags is None:
        return "-", "-", "-", "-"
    if not isinstance(fields, list) or not all(
        isinstance(name, str) and name.isascii() and name.isidentifier() for name in fields
    ):
        raise ValueError(f"{key}: invalid field inventory")
    if len({name.lower() for name in fields}) != len(fields):
        raise ValueError(f"{key}: duplicate field name")
    if not isinstance(flags, list) or len(flags) != 5 or not all(type(v) is bool for v in flags):
        raise ValueError(f"{key}: invalid describe capabilities")
    # Accessible and queryable are retained in the source fixture. Object write
    # methods use the final three flags, in create, update and delete order.
    return (",".join(fields), *("1" if v else "0" for v in flags[2:]))


def generate(fixture, output):
    fields = read_capture(fixture / "inventory.tsv", "canonicalFieldsJson")
    caps = read_capture(fixture / "caps.tsv", "objectFlags")
    later = read_capture(ADDITIONS, "canonicalFieldsJson")
    if any(fields.get(key) != names[: len(fields.get(key) or [])] for key, names in later.items()):
        raise ValueError("a later inventory must extend the original field order")
    fields.update(later)
    objects = sorted({name for name, _ in fields})
    expected = {(obj, f"{version}.0") for obj in objects for version in VERSIONS}
    if not objects or fields.keys() != expected or caps.keys() != expected:
        raise ValueError("each object must have one inventory and capability row at every API 50–68")
    projected = {key: format_observation(key, values, caps[key]) for key, values in fields.items()}
    parents = read_capture(fixture / "parent-create.tsv", "createable")
    versions = {f"{v}.0" for v in VERSIONS}
    for (obj, api), createable in parents.items():
        if obj in objects or api not in versions or type(createable) is not bool:
            raise ValueError(f"{obj} at {api}: invalid supplemental createability observation")
        projected[obj, api] = ("?", "1" if createable else "0", "?", "?")
    lines = ["object\tfirst_api\tlast_api\tfields\tcreateable\tupdateable\tdeletable"]
    for obj in sorted({name for name, _ in projected}):
        def row_at(version):
            return projected.get((obj, f"{version}.0"))

        for row, group in groupby(VERSIONS, key=row_at):
            band = list(group)
            if row is not None:
                lines.append("\t".join([obj, str(band[0]), str(band[-1]), *row]))
    output.write_text("\n".join(lines) + "\n", encoding="utf-8")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--fixture", type=Path, default=FIXTURE)
    parser.add_argument("--output", type=Path, default=OUTPUT)
    args = parser.parse_args()
    generate(args.fixture, args.output)
