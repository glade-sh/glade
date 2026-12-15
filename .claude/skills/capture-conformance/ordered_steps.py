"""Capture ordered deployments and anonymous transactions in a private run directory."""
import csv
import html
import json
import os
import re
import shutil
import subprocess
import sys
from datetime import datetime, timezone
from pathlib import Path


_USER_DEBUG = re.compile(
    r"[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]+ \([0-9]+\)"
    r"\|USER_DEBUG\|\[[0-9]+\]\|\w+\|(.*)"
)


def actor_targets(steps, owner):
    targets = {"owner": owner}
    for step in steps:
        actor = step["actor"]
        if actor not in targets:
            targets[actor] = os.environ["SF_CAPTURE_" + actor.upper()]
    if len(targets) > 1:
        # Check the active organization before executing any mutating steps.
        ids = set()
        for target in targets.values():
            proc = subprocess.run(
                ["sf", "data", "query", "--query", "SELECT Id FROM Organization",
                 "--target-org", target, "--json"], capture_output=True,
            )
            if proc.returncode:
                raise ValueError("could not verify actor organization")
            records = json.loads(proc.stdout)["result"]["records"]
            if len(records) != 1 or not records[0].get("Id"):
                raise ValueError("missing actor organization")
            ids.add(records[0]["Id"])
        if len(ids) != 1:
            raise ValueError("actors belong to different organizations")
    return targets


def run(table, dest, owner, api):
    started = datetime.now(timezone.utc).isoformat()
    bindings = {"api": api}
    rows = []
    with table.open() as source:
        steps = list(csv.DictReader(source, delimiter="\t"))
    declared = set()
    for index, step in enumerate(steps, 1):
        probes = step["observations"].split()
        if step["action"] == "deploy" and probes:
            raise ValueError(f"deploy step {index} cannot declare observations")
        for probe in probes:
            key = (step["actor"], probe)
            if key in declared:
                raise ValueError(f"duplicate observation declaration in step {index}: {probe}")
            declared.add(key)
    targets = actor_targets(steps, owner)
    for index, step in enumerate(steps, 1):
        actor = step["actor"]
        target = targets[actor]
        path = table.parent / step["source"]
        cwd = dest
        if step["action"] == "deploy":
            cwd = dest / f"project-{index}"
            shutil.copytree(path, cwd)
            for meta in [cwd / "sfdx-project.json", *cwd.rglob("*.cls-meta.xml")]:
                meta.write_text(meta.read_text().replace("${api}", api))
            cmd = ["project", "deploy", "start", "--source-dir", ".", "--wait", "15"]
        elif step["action"] == "anonymous":
            apex = dest / f"step-{index}.apex"
            apex.write_text(re.sub(r"\$\{(\w+)\}", lambda m: bindings[m[1]], path.read_text()))
            cmd = ["apex", "run", "--file", str(apex)]
        else:
            raise ValueError("unknown step action")
        proc = subprocess.run(["sf", *cmd, "--target-org", target, "--api-version", api, "--json"],
                              cwd=cwd, stdout=subprocess.PIPE, check=False)
        (dest / f"step-{index}.json").write_bytes(proc.stdout)
        result = json.loads(proc.stdout)
        if proc.returncode or result["status"]:
            raise ValueError(f"Salesforce step {index} failed")
        result = result["result"]
        if step["action"] == "deploy":
            if result["status"] != "Succeeded":
                raise ValueError("incomplete deployment")
            continue
        if not (result["compiled"] and result["success"]):
            raise ValueError(f"anonymous step {index} failed")
        observed = {}
        for line in result["logs"].splitlines():
            debug = _USER_DEBUG.fullmatch(line)
            if not debug:
                continue
            kind, separator, payload = html.unescape(debug[1]).partition("|")
            if not separator or kind not in {"BIND", "OBS"}:
                continue
            key, value = payload.split("|")
            if kind == "BIND":
                if key in bindings or not re.fullmatch(r"[A-Za-z0-9]{15}(?:[A-Za-z0-9]{3})?", value):
                    raise ValueError("invalid or duplicate record binding")
                bindings[key] = value
            else:
                if key in observed or not re.fullmatch(r"true|false|[0-9]{1,9}", value):
                    raise ValueError("invalid or duplicate scalar observation")
                observed[key] = value
        if set(step["observations"].split()) != observed.keys():
            raise ValueError(f"incomplete observations from step {index}")
        rows.extend((api, actor, key, value) for key, value in observed.items())
    if not rows:
        raise ValueError("no observations")
    with (dest / "org.tsv").open("w") as out:
        writer = csv.writer(out, delimiter="\t", lineterminator="\n")
        writer.writerow(["api", "actor", "probe", "value"])
        writer.writerows(rows)
    (dest / "ORG-RUN.txt").write_text(f"api version: {api}\nrun start: {started}\n")


if __name__ == "__main__":
    table, dest, owner, api = sys.argv[1:]
    run(Path(table).resolve(), Path(dest).resolve(), owner, api)
