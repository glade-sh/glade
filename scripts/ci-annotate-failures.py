#!/usr/bin/env python3
"""Name failed tests in GitHub annotations: ci-annotate-failures.py LABEL EVENTS [OFFSET].

GitHub shows the log of a job only after the whole run has ended, but its
annotations at once. OFFSET skips the bytes that an earlier call has reported.
"""
import collections
import json
import os
import re
import sys

# GitHub keeps ten error annotations of a step. The last one counts the rest.
LIMIT = 9
NOISE = re.compile(r"\s*(=== |--- |FAIL$|PASS$|exit status)")
SOURCE = re.compile(r"\s*[\w.-]+\.go:\d+: |panic: ")


def escape(text):
    return text.replace("%", "%25").replace("\r", "%0D").replace("\n", "%0A")


def title(text):
    return escape(text).replace(":", "%3A").replace(",", "%2C")


def failures(path, offset):
    failed, output, running = [], {}, {}
    with open(path, "rb") as source:
        source.seek(offset)
        for line in source:
            try:
                event = json.loads(line)
            except ValueError:
                continue
            if not isinstance(event, dict):
                continue
            key = (event.get("Package", ""), event.get("Test", ""))
            action = event.get("Action")
            if action == "output":
                output.setdefault(key, collections.deque(maxlen=400)).append(event.get("Output", ""))
            elif action in ("run", "cont"):
                running[key] = True
            elif action == "pause":
                # A waiting parallel test did not cause a time limit.
                running.pop(key, None)
            elif action in ("pass", "skip"):
                output.pop(key, None)
                running.pop(key, None)
            elif action == "fail":
                running.pop(key, None)
                failed.append(key)
    # A test that a time limit or a crash cut off has no result of its own.
    ended = {package for package, test in failed if not test}
    failed.extend(key for key in running if key[0] in ended and key not in failed)
    # A parent fails with its subtests: report the deepest ones, and a package only without any test.
    for package, test in failed:
        if not any(owner == package and other != test and other.startswith(test + "/" if test else "") for owner, other in failed):
            yield package, test, "".join(output.get((package, test), []))


def message(text):
    lines = [line for line in text.splitlines() if line.strip() and not NOISE.match(line)]
    # The message that ended a test is the last one that names a source line.
    start = max((index for index, line in enumerate(lines) if SOURCE.match(line)), default=0)
    return "\n".join(lines[start:start + 6])[:1500] or "failed without a message"


def main():
    label, path, offset = sys.argv[1], sys.argv[2], int(sys.argv[3]) if len(sys.argv) > 3 else 0
    if os.environ.get("GITHUB_ACTIONS") != "true":
        return
    found = list(failures(path, offset))
    for package, test, text in found[:LIMIT]:
        print(f"::error title={title(f'{label}: {test or package}')}::{escape(message(text))}")
    if len(found) > LIMIT:
        print(f"::error title={title(label)}::{len(found) - LIMIT} more failed tests")


if __name__ == "__main__":
    main()
