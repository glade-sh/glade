#!/usr/bin/env python3
"""Write public Salesforce capture provenance beside the observed rows."""

import argparse
from datetime import date, datetime, timezone
from fcntl import LOCK_EX, flock
import json
import os
from pathlib import Path
import re
from stat import S_IMODE
from tempfile import NamedTemporaryFile


TITLE = b"Salesforce native run"


def api_version(value):
    if not re.fullmatch(r"[1-9][0-9]{0,2}\.0", value):
        raise argparse.ArgumentTypeError("expected a Salesforce API version such as 67.0")
    return value


def capture_time(value):
    try:
        if re.fullmatch(r"[0-9]{4}-[0-9]{2}-[0-9]{2}", value):
            date.fromisoformat(value)
            return value
        timestamp = (
            r"[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}"
            r"(?:\.[0-9]{1,6})?(?:Z|[+-](?:[01][0-9]|2[0-3]):[0-5][0-9])"
        )
        if re.fullmatch(timestamp, value):
            parsed = datetime.fromisoformat(value.replace("Z", "+00:00"))
            return parsed.astimezone(timezone.utc).isoformat().replace("+00:00", "Z")
    except (OverflowError, ValueError):
        pass
    raise argparse.ArgumentTypeError("expected an ISO date or a timestamp with a valid UTC offset")


def read_run(path):
    versions = []
    run_versions = []
    times = []
    for line in path.read_text(encoding="utf-8").splitlines():
        field, _, value = line.partition(": ")
        if field == "api version":
            # The driver may append the execution route in parentheses.
            match = re.fullmatch(r"([^ ]+)(?: \([^()]*\))?", value)
            if not match:
                raise ValueError("invalid API version field")
            versions.append(api_version(match[1]))
        elif field == "run api version":
            run_versions.append(api_version(value))
        elif field in {"date", "run start"}:
            times.append(capture_time(value))
    if not (versions or run_versions) or not times:
        raise ValueError("incomplete run summary")
    return versions, run_versions, times


def write_summary(target, entry, *, append_to_prose=False):
    # Lock the fixture directory so two follow-up captures cannot lose updates.
    directory = os.open(target.parent, os.O_RDONLY)
    try:
        flock(directory, LOCK_EX)
        try:
            with target.open("rb") as existing:
                previous = existing.read()
                mode = S_IMODE(os.fstat(existing.fileno()).st_mode)
        except FileNotFoundError:
            previous = b""
            mode = None
        if previous and not previous.startswith(TITLE + b"\n\n"):
            if re.match(rb"[A-Za-z_][A-Za-z0-9_.-]*[ \t]*=", previous.lstrip()):
                raise ValueError("update this fixture's key=value provenance in its original format")
            try:
                json.loads(previous)
            except json.JSONDecodeError:
                pass
            else:
                raise ValueError("update this fixture's JSON provenance in its original format")
            if not append_to_prose:
                raise ValueError(
                    "preserve the existing provenance format; use --append-to-prose for handwritten prose"
                )
        if entry in previous:
            return
        separator = b""
        if previous:
            separator = b"\n" if previous.endswith(b"\n") else b"\n\n"
        notes = NamedTemporaryFile(dir=target.parent, prefix=".run-facts-", delete=False)
        temporary = Path(notes.name)
        try:
            with notes:
                notes.write(previous + separator + entry)
                if mode is not None:
                    notes.flush()
                    os.fchmod(notes.fileno(), mode)
            temporary.replace(target)
        finally:
            temporary.unlink(missing_ok=True)
    finally:
        os.close(directory)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("fixture", type=Path, help="directory containing org.tsv")
    parser.add_argument("--api", action="append", type=api_version)
    parser.add_argument("--captured-at", action="append", type=capture_time)
    parser.add_argument("--from-run", action="append", type=Path, help="private capture driver ORG-RUN.txt")
    parser.add_argument(
        "--append-to-prose", action="store_true", help="append to an existing handwritten prose summary"
    )
    args = parser.parse_args()

    run_versions = []
    if args.from_run:
        if args.api or args.captured_at:
            parser.error("use either --from-run or explicit API versions and capture times")
        args.api, args.captured_at = [], []
        for run in args.from_run:
            try:
                versions, run_apis, times = read_run(run)
            except (OSError, ValueError, argparse.ArgumentTypeError):
                parser.error("run summary needs a valid API version and capture time")
            args.api.extend(versions)
            run_versions.extend(run_apis)
            args.captured_at.extend(times)
    elif not args.api or not args.captured_at:
        parser.error("supply both --api and --captured-at, or --from-run")

    if not (args.fixture / "org.tsv").is_file():
        parser.error("the fixture directory must contain org.tsv")
    target = args.fixture / "RUN-FACTS.txt"
    version_lines = "".join(
        f"{label}: {', '.join(sorted(set(versions), key=float))}\n"
        for label, versions in [("Source API versions", args.api), ("Run API versions", run_versions)]
        if versions
    )
    times = ", ".join(sorted(set(args.captured_at)))
    entry = TITLE + (
        "\n\n"
        f"{version_lines}"
        f"Captured at: {times}\n"
        "Observed outcomes: org.tsv\n"
    ).encode("utf-8")
    try:
        write_summary(target, entry, append_to_prose=args.append_to_prose)
    except ValueError as error:
        parser.error(str(error))
    except OSError:
        parser.error("could not write RUN-FACTS.txt")


if __name__ == "__main__":
    main()
