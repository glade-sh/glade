"""Verify independent native clock evidence for the fold-11 saved test captures."""
import argparse
from collections import defaultdict
import csv
from datetime import datetime, timedelta, timezone
from decimal import Decimal
from functools import lru_cache
from hashlib import sha256
import json
from pathlib import Path
import subprocess
from zoneinfo import ZoneInfo

C1 = "9e342924ca830087ae21eda4a150f084fa8c90d1"


def require(condition, message):
    if not condition:
        raise ValueError(message)


def digest(outcome):
    return sha256(json.dumps(outcome, sort_keys=True, separators=(",", ":")).encode()).hexdigest()


def instant(text):
    value = datetime.fromisoformat(text)
    require(value.utcoffset() is not None, "missing clock offset")
    return value.astimezone(timezone.utc)


def measured_start(end, elapsed):
    duration = Decimal(str(elapsed))
    require(duration >= Decimal("0.001"), "invalid elapsed time")
    # Use the later possible start, accounting for millisecond rounding.
    return end - timedelta(microseconds=int(duration * 1_000_000) - 500)


def interval(row):
    opened, closed = instant(row["lease_opened"]), instant(row["lease_closed"])
    published = instant(row["captured_at"])
    start = measured_start(published, row["elapsed_seconds"])
    require(opened <= start <= published <= closed, "row timing outside the verified lease")
    if row["clock_evidence"] == "single-civil-date":
        zone = ZoneInfo(row["civil_zone"])
        require(opened.astimezone(zone).date() == closed.astimezone(zone).date(),
                "lease spans two fixture dates")
        return opened, closed
    require(row["clock_evidence"] == "serial-version" and not row["civil_zone"],
            "unsupported clock evidence")
    barrier = instant(row["previous_boundary"])
    require(opened <= barrier <= start, "capture timer overlaps preceding version")
    return start, published


def load_intervals(path, captures, bindings, *, mode, zones=None):
    bounds = {}
    with path.open() as stream:
        for row in csv.DictReader(stream, delimiter="\t"):
            key = row["probe"], row["version"]
            require(key in captures and key not in bounds, "unbound or ambiguous native execution")
            require(row["ledger_commit"] == C1 and
                    (row["manifest"], row["shapes"]) == bindings[key[0]], "native fixture binding mismatch")
            require(row["clock_evidence"] == mode, "wrong clock precision")
            if mode == "single-civil-date":
                require(zones and row["civil_zone"] == zones[key[0]], "wrong fixture time zone")
            require(row["native_sha256"] == digest(captures[key]["native"]), "native outcome mismatch")
            bounds[key] = interval(row)
    return bounds


def check_archive(archive, tables):
    def git(*args):
        return subprocess.check_output(["git", "-C", archive, *args], stderr=subprocess.DEVNULL)

    @lru_cache(maxsize=8)
    def lines(commit, path, blob):
        require(commit == C1 and git("rev-parse", commit + ":" + path).decode().strip() == blob,
                "archive file binding mismatch")
        return git("cat-file", "blob", blob).splitlines()

    def record(row, prefix, index):
        number = int(row[index])
        require(number > 0, "invalid archive row position")
        return json.loads(lines(row["ledger_commit"], row[prefix + "_path"],
                                row[prefix + "_blob"])[number - 1])

    @lru_cache(maxsize=2)
    def serial_boundaries(path, blob, lease, opened, closed, runner):
        by_version = defaultdict(list)
        for line in lines(C1, path, blob):
            # Exclude all unrelated leases before decoding larger payloads.
            if lease.encode() in line:
                raw = json.loads(line)
                if raw["binding"].get("lease") == lease:
                    require(raw["binding"]["runner"] == runner and raw["kind"] == "apex-test"
                            and raw["status"] == "observed", "inconsistent serial execution")
                    by_version[raw["version"]].append(raw)
        versions = [f"{v}.0" for v in range(50, 69)]
        require(list(by_version) == versions, "missing or reordered API group")
        previous = opened
        group_ids = {r["probe"] for r in by_version[versions[0]]}
        require(len(group_ids) == 4, "expected four methods in the saved calendar class")
        boundaries = {}
        for version in versions:
            group = by_version[version]
            require(len(group) == len(group_ids) and {r["probe"] for r in group} == group_ids,
                    "incomplete serial API group")
            ends = [instant(r["captured_at"]) for r in group]
            starts = [measured_start(e, r["elapsed_seconds"]) for e, r in zip(ends, group)]
            require(ends == sorted(ends) and previous <= min(starts) <= max(starts) < min(ends)
                    and max(ends) <= closed, "non-serial API timing")
            boundaries[version] = previous
            previous = max(ends)
        return boundaries

    for table in tables:
        with table.open() as stream:
            rows = list(csv.DictReader(stream, delimiter="\t"))
        for row in rows:
            raw = record(row, "ledger", "line")
            lease = record(row, "lease", "lease_line")
            binding = raw["binding"]
            require((raw["probe"], raw["version"], raw["status"], raw["kind"], binding["path"])
                    == (row["probe"], row["version"], "observed", "apex-test", "fast"),
                    "wrong archive row")
            require(digest(raw["outcome"]) == row["native_sha256"]
                    and all(binding[k] == row[k] for k in ("runner", "manifest", "shapes")),
                    "archive observation or binding mismatch")
            require(lease["verified"] is True and lease["lease"] == binding["lease"]
                    and lease["opened"] == row["lease_opened"] and lease["closed"] == row["lease_closed"],
                    "wrong lease interval")
            require(raw["captured_at"] == row["captured_at"]
                    and Decimal(str(raw["elapsed_seconds"])) == Decimal(row["elapsed_seconds"]),
                    "capture timing mismatch")
            interval(row)
            if row["clock_evidence"] == "serial-version":
                timing = record(row, "timing", "timing_line")
                require(timing["lease"] == binding["lease"] and timing["kind"] == "serial"
                        and timing["units"] == 1, "calendar capture requires single-unit serial execution")
                boundaries = serial_boundaries(row["ledger_path"], row["ledger_blob"], binding["lease"],
                                               instant(lease["opened"]), instant(lease["closed"]), binding["runner"])
                require(boundaries[row["version"]] == instant(row["previous_boundary"]), "wrong serial boundary")
        print(f"{table.parent.name} verified {len(rows)} native clock witnesses")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("archive", type=Path)
    parser.add_argument("tables", nargs="+", type=Path)
    args = parser.parse_args()
    check_archive(args.archive, args.tables)
