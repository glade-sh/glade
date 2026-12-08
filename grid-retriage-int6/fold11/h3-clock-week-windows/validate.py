"""Check the archived native and two fresh Glade week-window observations."""
import calendar
import csv
from hashlib import sha256
from datetime import date, datetime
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
from oracle_common import org_shape
from oracle_shard import probe_fingerprint, shape_hash


# Entry and chunk are from the original manifests.
PROBES = {
    "methodfixture-250d65a675291dbd436fd220": ("07", "GapProbe62.weeksUS"),
    "methodfixture-642f5a14d928fb3d26991649": ("04", "GapProbe62.weeksGB"),
    "methodfixture-71412fe3f32b04bfd455edbb": ("02", "GapProbe67.weeksUS"),
    "methodfixture-a55dcf9061d99437fa22bbbb": ("04", "GapProbe67.weeksGB"),
}
FIXTURE_USERS = {
    "weeksUS": ("en_US", "America/Los_Angeles"),
    "weeksGB": ("en_GB", "GMT"),
}
KEYS = {(p, f"{v}.0") for p in PROBES for v in range(50, 69)}


def require(condition, message):
    if not condition:
        raise ValueError(message)


def windows(today, method):
    dow = (today.weekday() + 1) % 7
    start = -dow if method == "weeksUS" else -today.weekday()
    previous = (start - 7, start - 1)
    following = (start + 7, start + 13)
    month_end = calendar.monthrange(today.year, today.month)[1]
    bounds = {
        "THIS_WEEK": (start, start + 6),
        "LAST_WEEK": previous,
        "NEXT_WEEK": following,
        "LAST_N_WEEKS:1": previous,
        "NEXT_N_WEEKS:1": following,
        "N_WEEKS_AGO:1": previous,
        "LAST_N_WEEKS:2": (start - 14, start - 1),
        "THIS_MONTH": (1 - today.day, month_end - today.day),
    }
    clipped = {}
    for name, (lo, hi) in bounds.items():
        lo, hi = max(-21, lo), min(21, hi)
        clipped[name] = f"{lo}..{hi} n={hi-lo+1}"
    return clipped


def unique_fields(pairs):
    fields = dict(pairs)
    require(len(fields) == len(pairs), "duplicate JSON key")
    return fields


def inspect(outcome, method, instant=None):
    require(type(outcome) is list and len(outcome) == 1, "unexpected method result count")
    row, = outcome
    require(row["method"] == method and row["status"] == "fail"
            and row["exception_type"] == "System.AssertException", "unexpected test result")
    prefix = re.match(r"^Assertion Failed: CAPTURE(?:\||&#124;)" + method
                      + r"(?:\||&#124;)", row["message"])
    require(prefix is not None, "unexpected capture envelope")
    data = json.loads(row["message"][prefix.end():], object_pairs_hook=unique_fields)
    require(type(data) is dict, "expected JSON object")
    locale, tz = FIXTURE_USERS[method]
    require((data["locale"], data["tz"]) == (locale, tz), "unexpected fixture user")
    today = date.fromisoformat(data["today"])
    require(data["today"] == today.isoformat(), "noncanonical local date")
    if instant is not None:
        require(today == instant.astimezone(ZoneInfo(tz)).date(), "local clock gate failed")
    require(type(data["dow"]) is int and data["dow"] == (today.weekday() + 1) % 7,
            "weekday disagrees with local date")
    expected = windows(today, method)
    for name, value in expected.items():
        require(data[name] == value, f"{name} differs from clipped seeded window")
    # Diagnostic only. Equality of these residual leaves cannot satisfy the clock gate.
    remaining = {k: v for k, v in data.items() if k not in {*expected, "dow", "today"}}
    envelope = {k: v for k, v in row.items() if k != "message"}
    return today, json.dumps([envelope, remaining], sort_keys=True)


def json_lines(path):
    with path.open() as stream:
        for line in stream:
            yield json.loads(line, object_pairs_hook=unique_fields)


def exact_rows(rows):
    indexed = {}
    for row in rows:
        pair = (row["probe"], row["version"])
        require(pair not in indexed, "duplicate key")
        indexed[pair] = row
    require(indexed.keys() == KEYS, "incorrect exact-key coverage")
    return indexed


def native_date_gate(observed_date, method, interval):
    if interval is None:
        return "missing"
    start, end = interval
    require(start.utcoffset() is not None and end.utcoffset() is not None and start <= end,
            "invalid native interval")
    zone = ZoneInfo(FIXTURE_USERS[method][1])
    if start.astimezone(zone).date() <= observed_date <= end.astimezone(zone).date():
        return "pass"
    return "outside_interval"


def main():
    keys_file = HERE / "keys.tsv"
    require(sha256(keys_file.read_bytes()).hexdigest() ==
            "5dbf14ca81d86feb391fda33278cb5006430a27129ce908d4e819e4c04980f79",
            "unexpected key digest")
    with keys_file.open() as source:
        exact_rows(csv.DictReader(source, delimiter="\t"))
    families = ROOT / "advisor/oracle/grid-int6-families/h3-harness-classified.tsv"
    with families.open() as source:
        classified = exact_rows(r for r in csv.DictReader(source, delimiter="\t")
                                if r["rule"] == "clock_week_windows")
    require(all(r["class"] == "OPEN" for r in classified.values()), "wrong classification")
    manifest_root = GRID / "oracle-root"
    native_rows, manifests = [], {}
    for chunk in sorted({c for c, _ in PROBES.values()}):
        ids = {p for p, (c, _) in PROBES.items() if c == chunk}
        native_rows.extend(r for r in json_lines(GRID / "chunks" / f"chunk-{chunk}.jsonl")
                           if r["probe"] in ids)
        for entry in json_lines(manifest_root / f"manifest-chunk-{chunk}.jsonl"):
            p = entry["id"]
            if p in ids:
                require(p not in manifests and entry["entry"] == PROBES[p][1]
                        and entry["kind"] == "apex-test" and entry["channel"] == "exception",
                        "incorrect fixture or capture route")
                manifests[p] = entry
    native = exact_rows(native_rows)
    replays = {s: exact_rows(json_lines(HERE / (s + ".jsonl"))) for s in ("baseline", "candidate")}
    # These manifests stage classes and metadata in a temporary project with no
    # glade.yml. The VM initializes its deterministic clock from this constant.
    config = (ROOT / "internal/config/test_environment.go").read_text()
    fixed = re.search(r'^const DefaultTestClockStart = "([^"]+)"$', config, re.M)
    instant = datetime.fromisoformat(fixed.group(1).replace("Z", "+00:00"))
    require(instant.utcoffset() is not None, "default clock lacks UTC offset")
    reports = []
    cache = {}
    fingerprints = {p: probe_fingerprint(manifest_root, m, cache) for p, m in manifests.items()}
    intervals = {}
    clock_file = HERE / "native-clock.tsv"
    if clock_file.is_file():
        bindings = {p: (fingerprints[p], shape_hash(m)) for p, m in manifests.items()}
        zones = {p: FIXTURE_USERS[entry.split(".")[1]][1] for p, (_, entry) in PROBES.items()}
        intervals = load_intervals(clock_file, native, bindings, mode="single-civil-date", zones=zones)
    for probe, api in sorted(KEYS):
        pair = (probe, api)
        chunk, entry = PROBES[probe]
        method = entry.split(".")[1]
        manifest = manifests[probe]
        shape = org_shape(manifest)
        binding = fingerprints[probe]
        capture = native[pair]
        require((capture["kind"], capture["org_shape"]) == ("apex-test", shape), "native route")
        native_date, native_leaves = inspect(capture["native"], method)
        native_gate = native_date_gate(native_date, method, intervals.get(pair))
        dates = []
        for stage, rows in replays.items():
            replay = rows[pair]
            require((replay["kind"], replay["org_shape"], replay["status"])
                    == ("apex-test", shape, "observed"), f"{pair} {stage}: replay route")
            verify_replay_binding(replay["binding"], binding, shape_hash(manifest))
            day, residual = inspect(replay["outcome"], method, instant)
            require(residual == native_leaves, f"{pair} {stage}: unrelated leaves differ")
            dates.append(day)
        reports.append((probe, api, chunk, entry, native_date, *dates,
                        native_gate, "pass", "pass", "equal", "fixed" if native_gate == "pass" else "open"))
    writer = csv.writer(sys.stdout, delimiter="\t", lineterminator="\n")
    writer.writerow(("probe", "version", "chunk", "entry", "native_today", "baseline_today",
                     "candidate_today", "native_clock", "baseline_clock", "candidate_clock",
                     "unlisted_leaves", "disposition"))
    writer.writerows(reports)


if __name__ == "__main__":
    main()
