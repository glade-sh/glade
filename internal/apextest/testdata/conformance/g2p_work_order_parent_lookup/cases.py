"""Anonymous Apex cases for the capture-conformance driver."""

import csv
from pathlib import Path


fixture = Path(__file__).parent
with (fixture / "cases.tsv").open(encoding="utf-8", newline="") as table:
    sources = {row["id"]: row["source"] for row in csv.DictReader(table, delimiter="\t")}

# The driver maps a native compile diagnostic back to its case by line number.
RUNTIME = [
    (case, " ".join((fixture / source).read_text(encoding="utf-8").splitlines()), "", "")
    for case, source in sources.items()
]
COMPILE = []
