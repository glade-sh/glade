"""Audit the three CalendarSettingsObservation methods across API 50.0 to 68.0."""
import csv
from datetime import datetime, timezone
from hashlib import sha256
import json
from pathlib import Path
import re
import sys
from zoneinfo import ZoneInfo

HERE = Path(__file__).resolve().parent
GRID = HERE.parents[1]
ROOT = GRID.parent
sys.path.insert(0, str(HERE.parent))
from native_clock import load_intervals
from replay import verify_replay_binding

sys.path.insert(0, str(GRID / "tools"))
import oracle_common
import oracle_shard

CASES = {
    "remaining-4c8b296dd755497db5457906": ("02", "utc", "GMT"),
    "remaining-73527184304bbfd9a9f65ba2": ("02", "german", "America/New_York"),
    "remaining-94bb505c4e5fa6dd491a45d1": ("04", "berlin", "Europe/Berlin"),
}
SOURCE = "sources/remaining-ca19778ad18da0db06c7/force-app/main/default/classes/CalendarSettingsObservation.cls"
KEY_DIGEST = "f224f202601189c78bad0a1ce41ace28555606e117518501fe2cf7a67e20ab8b"


def require(condition, message):
    if not condition:
        raise ValueError(message)


def keyed(rows):
    result = {}
    for row in rows:
        key = (row["probe"], row["version"])
        require(key not in result, f"duplicate key {key}")
        result[key] = row
    return result


def json_lines(path):
    return (json.loads(line) for line in path.read_text().splitlines())


def tsv(path):
    with path.open() as stream:
        return list(csv.DictReader(stream, delimiter="\t"))


def iso_instant(value):
    instant = datetime.fromisoformat(value)
    require(instant.utcoffset() is not None, "clock evidence lacks UTC offset")
    return instant.astimezone(timezone.utc)


class ClockOutsideBounds(ValueError):
    """A well-formed observation that falls outside its independent clock gate."""


def inspect(outcome, method, zone, bounds):
    require(isinstance(outcome, list) and len(outcome) == 1, "expected one selected method")
    record = outcome[0].copy()
    require(record["status"] == "fail" and record["exception_type"] == "System.AssertException"
            and record["method"] == method, "unexpected method or assertion envelope")
    message = record.pop("message")
    marker = re.match(r"^Assertion Failed: CALENDAR_ROW(?:\||&#124;)", message)
    require(marker, "missing CALENDAR_ROW delimiter")
    row = json.loads(message[marker.end():])
    require(isinstance(row, list) and len(row) == 20 and all(type(v) is str for v in row),
            "expected a 20-element array of strings")
    require(re.fullmatch(r"[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}", row[0]),
            "invalid UTC timestamp format")
    instant = datetime.strptime(row[0], "%Y-%m-%d %H:%M:%S").replace(tzinfo=timezone.utc)
    if bounds is not None:
        start, end = bounds
        require(start <= end, "reversed live interval")
        if not start.replace(microsecond=0) <= instant <= end.replace(microsecond=0):
            raise ClockOutsideBounds("UTC instant outside independent clock bounds")
    require(row[1] == zone, "unexpected running user time zone")
    civil = instant.astimezone(ZoneInfo(zone)).date().isoformat()
    require(row[11] == row[12] == civil, "civil date does not match running user time zone")
    # Compare all unrelated leaves, including additional outcome fields and log lines.
    return json.dumps(record, sort_keys=True, allow_nan=False), row[1:11] + row[13:]


def main():
    require(sha256((HERE / "keys.tsv").read_bytes()).hexdigest() == KEY_DIGEST, "row-key digest")
    keys = set(keyed(tsv(HERE / "keys.tsv")))
    family = ROOT / "advisor/oracle/grid-int6-families/h3-harness-classified.tsv"
    classified = keyed(r for r in tsv(family) if r["rule"] == "clock_calendar_row")
    require(keys == classified.keys() and all(r["class"] == "OPEN" for r in classified.values()),
            "unexpected classified keys")
    replays = [keyed(json_lines(HERE / f"{label}.jsonl")) for label in ("baseline", "candidate")]
    require(all(rows.keys() == keys for rows in replays), "unexpected replay keys")
    # The fast runner stages a fresh project with no test.clock override.
    config = (ROOT / "internal/config/test_environment.go").read_text()
    clock = iso_instant(re.search(r'^const DefaultTestClockStart = "([^"]+)"$', config, re.M)[1])
    captures, manifests, fingerprints = {}, {}, {}
    for probe, (chunk, method, _) in CASES.items():
        oracle = GRID / "oracle-root"
        entries = [r for r in json_lines(oracle / f"manifest-chunk-{chunk}.jsonl") if r["id"] == probe]
        require(len(entries) == 1, "ambiguous manifest")
        manifest = entries[0]
        require(manifest["kind"] == "apex-test" and manifest["channel"] == "exception"
                and manifest["shape"] == "default" and manifest["sources"] == [SOURCE]
                and manifest["entry"] == "CalendarSettingsObservation." + method, "unexpected fixture or route")
        native = keyed(r for r in json_lines(GRID / "chunks" / f"chunk-{chunk}.jsonl") if r["probe"] == probe)
        require(native.keys() == {k for k in keys if k[0] == probe}, "unexpected native key set")
        captures.update(native)
        manifests[probe] = manifest
        fingerprints[probe] = oracle_shard.probe_fingerprint(oracle, manifest, {})

    # Accept only a measured interval bound to this archived execution.
    intervals = {}
    native_clock = HERE / "native-clock.tsv"
    if native_clock.exists():
        bindings = {p: (fingerprints[p], oracle_shard.shape_hash(m)) for p, m in manifests.items()}
        intervals = load_intervals(native_clock, captures, bindings, mode="serial-version")

    results = []
    for key, original in sorted(captures.items()):
        probe, _ = key
        chunk, method, zone = CASES[probe]
        manifest = manifests[probe]
        shape = oracle_common.org_shape(manifest)
        require(original["kind"] == "apex-test" and original["org_shape"] == shape, "native fixture")
        interval = intervals.get(key)
        native_clock_gate = "unavailable"
        try:
            expected = inspect(original["native"], method, zone, interval)
            if interval is not None:
                native_clock_gate = "pass"
        except ClockOutsideBounds:
            # Continue checking local dates and all unrelated leaves for this open row.
            expected = inspect(original["native"], method, zone, None)
            native_clock_gate = "outside interval"
        row = [*key, chunk, method]
        for replay in replays:
            actual = replay[key]
            require(actual["kind"] == "apex-test" and actual["org_shape"] == shape
                    and actual["status"] == "observed", f"{key} replay fixture")
            verify_replay_binding(actual["binding"], fingerprints[probe], oracle_shard.shape_hash(manifest))
            actual_leaves = inspect(actual["outcome"], method, zone, (clock, clock))
            require(expected == actual_leaves, f"{key} unrelated leaf mismatch")
            row.append("pass")
        row.extend((native_clock_gate, "fixed" if native_clock_gate == "pass" else "open"))
        results.append(row)
    writer = csv.writer(sys.stdout, delimiter="\t", lineterminator="\n")
    writer.writerow(("probe", "version", "chunk", "method", "baseline_clock_and_leaves",
                     "candidate_clock_and_leaves", "native_clock", "disposition"))
    writer.writerows(sorted(results))


if __name__ == "__main__":
    main()
