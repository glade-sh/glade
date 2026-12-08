"""Check both Q11 replays against the exact saved methods and archived observations."""
import csv
from hashlib import sha256
from datetime import date, datetime, timedelta, timezone
import json
from pathlib import Path
import re
import sys

HERE = Path(__file__).resolve().parent
GRID = HERE.parents[1]
sys.path.insert(0, str(HERE.parent))
from native_clock import load_intervals
from replay import verify_replay_binding

sys.path.insert(0, str(GRID / "tools"))
import oracle_shard

# Probe, original chunk, method and capture marker are scoped to the saved fixture.
PROBES = {
    "methodfixture-74d7fa5a0ee6d4a465673ac5": ("07", "locale0ThisWeek", "Q11.en_US.THIS_WEEK"),
    "methodfixture-d3c775a6fc9f1975c20040cc": ("04", "locale0NextWeek", "Q11.en_US.NEXT_WEEK"),
    "methodfixture-ef45fcc97c7b110f8b0da4e8": ("04", "locale1ThisWeek", "Q11.en_GB.THIS_WEEK"),
}
KEYS = {(probe, f"{v}.0") for probe in PROBES for v in range(50, 69)}


def require(condition, reason):
    if not condition:
        raise ValueError(reason)


def unique_fields(pairs):
    result = dict(pairs)
    require(len(result) == len(pairs), "duplicate Q11 JSON field")
    return result


def iso_date(value):
    require(isinstance(value, str) and re.fullmatch(r"[0-9]{4}-[0-9]{2}-[0-9]{2}", value),
            "expected ISO civil date")
    return date.fromisoformat(value)


def contact_identity(value):
    require(isinstance(value, str) and re.fullmatch(r"003[A-Za-z0-9]{12}(?:[A-Z0-5]{3})?", value),
            "expected 15- or 18-character Contact ID")
    if len(value) == 18:
        alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ012345"
        suffix = "".join(alphabet[sum(1 << i for i, ch in enumerate(value[start:start + 5])
                                      if ch.isupper())] for start in (0, 5, 10))
        require(value[15:] == suffix, "invalid Contact ID case checksum")
    return value[:15]


class ClockMismatch(ValueError):
    """The observation is outside a bound fixed clock or execution interval."""


def projection(outcome, probe, clock_dates):
    """Return a diagnostic projection. A missing clock bound never certifies parity."""
    _, method, marker = PROBES[probe]
    require(isinstance(outcome, list) and len(outcome) == 1 and isinstance(outcome[0], dict),
            "expected one selected method")
    record = dict(outcome[0])
    require(record["method"] == method and record["status"] == "fail" and
            record["exception_type"] == "System.AssertException", "unexpected method or assertion envelope")
    # Only the two structural marker separators may use the archived pipe entity.
    prefix = re.match(r"^Assertion Failed: CAPTURE(?:\||&#124;)" + re.escape(marker) +
                      r"(?:\||&#124;)", record["message"])
    require(prefix, "missing exact Q11 capture marker")
    payload = json.loads(record["message"][prefix.end():], object_pairs_hook=unique_fields)
    require(isinstance(payload, dict) and payload["status"] == "observed" and
            payload["stage"] == "clock-gate" and payload["runTz"] == "GMT" and
            isinstance(payload["tz"], str) and isinstance(payload["locale"], str) and
            payload["runLocale"] == marker.split(".")[1], "wrong Q11 fixture context")
    require(isinstance(payload["rows"], list), "expected ordered Contact records")
    today, sunday = iso_date(payload["today"]), iso_date(payload["sunday"])
    if clock_dates is not None:
        start, end = clock_dates
        if not start <= today <= end:
            raise ClockMismatch("date outside independent UTC clock bounds")
    require(sunday == today - timedelta(days=(today.weekday() + 1) % 7), "wrong Sunday anchor")
    payload["today"] = (today - sunday).days
    payload["sunday"] = "fixture Sunday"
    identities = {}
    for contact in payload["rows"]:
        require(isinstance(contact, dict) and isinstance(contact["LastName"], str), "invalid Contact row")
        birthday = iso_date(contact["Birthdate"])
        identity = contact_identity(contact["Id"])
        contact["Birthdate"] = (birthday - sunday).days
        contact["Id"] = identities.setdefault(identity, len(identities))
    record["message"] = (marker, payload)
    # JSON preserves distinctions such as true vs 1 while ignoring key serialization order.
    return json.dumps([record], sort_keys=True, allow_nan=False)


def check_native(outcome, probe, dates):
    try:
        expected = projection(outcome, probe, dates)
        return expected, "validated" if dates else "unwitnessed"
    except ClockMismatch:
        return None, "outside-interval"
    except (KeyError, ValueError, TypeError):
        return None, "invalid-observation"


def indexed(rows):
    result = {}
    for row in rows:
        key = row["probe"], row["version"]
        require(key not in result, "duplicate key")
        result[key] = row
    require(result.keys() == KEYS, "missing or unexpected Q11 key")
    return result


def json_lines(path):
    with path.open() as stream:
        yield from (json.loads(line) for line in stream)


def main():
    keys_path = HERE / "keys.tsv"
    require(sha256(keys_path.read_bytes()).hexdigest() ==
            "519dc2ca2348e0ee6273b67f9c6a7e312cf4537fa13a3f73f5924a3173fed3cf",
            "unexpected row-key file")
    with keys_path.open() as stream:
        indexed(csv.DictReader(stream, delimiter="\t"))
    rule_table = GRID.parent / "advisor/oracle/grid-int6-families/h3-harness-classified.tsv"
    with rule_table.open() as stream:
        classified = indexed(row for row in csv.DictReader(stream, delimiter="\t")
                             if (row["probe"], row["version"]) in KEYS)
    require(all(row["rule"] == "clock_q11_fixture_dates" for row in classified.values()),
            "unexpected H3 classification")
    native_rows = []
    bindings = {}
    root = GRID / "oracle-root"
    for chunk in sorted({spec[0] for spec in PROBES.values()}):
        probes = {p for p, spec in PROBES.items() if spec[0] == chunk}
        for row in json_lines(GRID / "chunks" / f"chunk-{chunk}.jsonl"):
            if row["probe"] in probes and (row["probe"], row["version"]) in KEYS:
                native_rows.append(row)
        for entry in json_lines(root / f"manifest-chunk-{chunk}.jsonl"):
            p = entry["id"]
            if p in probes:
                require(entry["kind"] == "apex-test" and entry["channel"] == "exception" and
                        entry["entry"] == "DootSoqlQ11TestB1031." + PROBES[p][1] and
                        entry["shape"] == "default" and p not in bindings, "unexpected source or route")
                bindings[p] = oracle_shard.probe_fingerprint(root, entry, {}), oracle_shard.shape_hash(entry)
    native = indexed(native_rows)
    intervals = {}
    witness = HERE / "native-clock.tsv"
    if witness.exists():
        intervals = load_intervals(witness, native, bindings, mode="single-civil-date",
                                   zones={p: "UTC" for p in bindings})
    replays = [indexed(json_lines(HERE / (stage + ".jsonl"))) for stage in ("baseline", "candidate")]
    # project_config stages the source API and scratch definition only. The saved class has
    # no clock override and each Glade runner uses the pinned EffectiveEnvironment default.
    config = (GRID.parent / "internal/config/test_environment.go").read_text()
    clock = re.search(r'^const DefaultTestClockStart = "([^"]+)"$', config, re.M)
    fixed = datetime.fromisoformat(clock[1].replace("Z", "+00:00")).astimezone(timezone.utc).date()
    report = csv.writer(sys.stdout, delimiter="\t", lineterminator="\n")
    report.writerow(["probe", "version", "chunk", "baseline_projection", "candidate_projection",
                     "native_clock", "disposition"])
    for pair, capture in sorted(native.items()):
        probe, version = pair
        bounds = intervals.get(pair)
        # System.now().dateGmt() uses the UTC calendar day of the operation.
        dates = (bounds[0].date(), bounds[1].date()) if bounds else None
        expected, native_clock = check_native(capture["native"], probe, dates)
        checks = []
        for stage in replays:
            row = stage[pair]
            require(row["status"] == "observed" and row["org_shape"] == capture["org_shape"] and
                    row["kind"] == capture["kind"] == "apex-test", "unexpected replay result")
            verify_replay_binding(row["binding"], *bindings[probe])
            try:
                actual = projection(row["outcome"], probe, (fixed, fixed))
                checks.append("match" if actual == expected else "different")
            except ClockMismatch:
                checks.append("outside-fixed-clock")
            except (KeyError, ValueError, TypeError):
                checks.append("invalid-observation")
        fixed_row = native_clock == "validated" and checks == ["match", "match"]
        report.writerow([probe, version, "chunk-" + PROBES[probe][0], *checks,
                         native_clock, "fixed" if fixed_row else "open"])


if __name__ == "__main__":
    main()
