#!/usr/bin/env python3
"""Print capture assertions for generated projects in API/state order."""
import argparse
import json
import re
import subprocess
from pathlib import Path

from project import STATES, VERSIONS


def sanitize(text):
    # Generated test results can contain record IDs and generated login names.
    text = re.sub(r"\b(?=[a-zA-Z0-9]*[0-9])[a-zA-Z0-9]{15}(?:[a-zA-Z0-9]{3})?\b", "<id>", text)
    text = re.sub(r"[\w.+-]+@[\w.-]+", "<login>", text)
    return " ".join(text.splitlines())


def observe(glade, root):
    tests = {}
    for source in sorted(root.glob("force-app/main/default/classes/*Test.cls")):
        for method in re.findall(r"@IsTest\s+static void (\w+)\(", source.read_text()):
            tests[(source.stem, method)] = None
    if not tests:
        raise ValueError(f"no probe methods in {root}")
    proc = subprocess.run([glade, "test", "--project", str(root), "--runtime-rest-api-version", "67.0",
                           "--parallelism", "1", "--json"],
                          capture_output=True, text=True)
    report = json.loads(proc.stdout)
    if report["data"]["runtimeRestApiVersion"] != "67.0":
        raise ValueError(f"unexpected runtime REST API in {root}")
    for suite in report["data"]["suites"]:
        for case in suite["cases"]:
            key = (case["className"].split(".")[-1], case["methodName"])
            if key not in tests or tests[key] is not None:
                raise ValueError(f"unexpected or duplicate method {key}")
            problem = case.get("problem") or {}
            message = problem.get("message", "")
            marker = "APPROVAL_ROW|"
            if problem.get("type") == "System.AssertException" and marker in message:
                tests[key] = message.split(marker, 1)[1]
            elif case["status"] == "unsupported" and problem.get("type") == "UnsupportedFeature":
                tests[key] = f"{case['status']}|{problem.get('type', '')}|{message}"
            else:
                raise ValueError(f"{root.name}/{key} yielded no approval observation")
    for (cls, method), row in tests.items():
        if row is None:
            raise ValueError(f"missing method {cls}.{method}")
        print(root.parent.name, root.name, method, sanitize(row), sep="\t", flush=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("glade", help="path to the glade executable")
    parser.add_argument("projects", type=Path, help="output from project.py")
    parser.add_argument("--api", choices=VERSIONS)
    parser.add_argument("--state", choices=STATES)
    args = parser.parse_args()
    for api in (args.api,) if args.api else VERSIONS:
        for state in (args.state,) if args.state else STATES:
            observe(args.glade, args.projects / api / state)
