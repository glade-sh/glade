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


def field_order_capture(path):
    result = {}
    with path.open(encoding="utf-8", newline="") as source:
        for row in csv.DictReader(source, delimiter="\t", quoting=csv.QUOTE_NONE):
            _, marker, order = row["outcome"].partition("fieldOrder=Fail System.AssertException: Assertion Failed: ORDER|")
            if not marker:
                continue
            for line in order.partition("; ")[0].split(r"\n"):
                name, flags, count, fields = line.split()
                key = name, row["api"]
                names = fields.split(",")
                if key in result or len(names) != int(count) or len(flags) != 4 or set(flags) - set("01"):
                    raise ValueError(f"{key}: invalid field order or flags")
                # This capture records accessibility followed by the three write flags.
                if len(set(names)) != len(names) or not all(n.isascii() and n.isidentifier() for n in names):
                    raise ValueError(f"{key}: invalid field names")
                result[key] = (fields, *flags[1:])
    if not result or {api for _, api in result} != {f"{v}.0" for v in VERSIONS}:
        raise ValueError("incomplete field order capture")
    return result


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
    for key, observation in field_order_capture(ADDITIONS.with_name("org.tsv")).items():
        if key in projected and projected[key] != observation:
            raise ValueError(f"{key}: conflicting field inventories")
        projected[key] = observation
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
