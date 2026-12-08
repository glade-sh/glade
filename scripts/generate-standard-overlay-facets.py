#!/usr/bin/env python3
"""Build the reference and currency field lists used to check Apex stub overlays."""

import gzip
import hashlib
import json
import re
from pathlib import Path

storage = Path(__file__).resolve().parents[1] / "internal" / "storage"
stub_index = (storage / "standard_sobject_stub_overlay_generated.go").read_text()
stub_objects = set(re.findall(r'\{Name: "([^"]+)"[^\n]*HasFields: true', stub_index))

# Read the same member order, relationship targets and field spelling that
# the runtime sees in the V2 pack. The Go parity test checks each stub member.
index = (storage / "standard_describe_catalog_v2_index_generated.go").read_text()
index = index.split("var standardDescribeChildRelationshipsV2Index", 1)[0]
members = re.findall(r'\{Name: "([^"]+)", Offset: (\d+), CompressedLength: (\d+)', index)
pack = (storage / "standard_describe_catalog_v2.pack").read_bytes()
rows = []
for name, offset, length in sorted(members):
    if name not in stub_objects:
        continue
    start = int(offset)
    member = gzip.decompress(pack[start:start + int(length)])
    describe = json.loads(member)
    references = []
    currency = []
    for field in describe.get("fields") or []:
        kind = (field.get("type") or "").lower()
        if kind == "reference" and not field.get("deprecatedAndHidden"):
            ref = {"apiName": field["name"]}
            for facet in ("referenceTo", "relationshipName"):
                if field.get(facet):
                    ref[facet] = field[facet]
            references.append(ref)
        if kind == "currency":
            currency.append(field["name"])
    facets = {"references": references, "currency": currency}
    digest = hashlib.sha256(member).hexdigest()
    rows.append(f"{name}\t{digest}\t" + json.dumps(facets, separators=(",", ":")) + "\n")

if not rows:
    raise ValueError("no stub members found in the describe catalog")
data = gzip.compress("".join(rows).encode(), compresslevel=9, mtime=0)
(storage / "standard_overlay_facets.tsv.gz").write_bytes(data)
