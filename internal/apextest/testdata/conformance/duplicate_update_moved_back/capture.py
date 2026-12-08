"""Run the moved-back edit cases in a fresh, authorized Developer scratch org."""

import argparse
import csv
import html
import json
import re
from pathlib import Path
import shutil
import subprocess
import tempfile


HERE = Path(__file__).resolve().parent
# Each inner tuple runs as one anonymous Apex transaction.
PHASES = {
    "same": [("seed", "moveAway", "edit")],
    "after_insert": [("seed",), ("moveAway", "edit")],
    "after_away": [("seed", "moveAway"), ("edit",)],
}


def capture(org, version, project):
    source = project / "force-app/main/default"
    for path in [project / "sfdx-project.json", *source.glob("classes/*.xml"), *source.glob("flows/*.xml")]:
        path.write_text(path.read_text().replace("62.0", version))

    def sf(context, *args):
        run = subprocess.run(
            ["sf", *args, "--target-org", org, "--api-version", version, "--json"],
            cwd=project, capture_output=True, text=True,
        )
        if run.returncode:
            raise SystemExit(f"{context} failed (sf exit {run.returncode})")
        # Some CLI versions print an update notice ahead of the JSON object.
        return json.loads(run.stdout[run.stdout.index("{"):])["result"]

    def apex(context, code):
        script = project / "transaction.apex"
        script.write_text(code + "\n")
        res = sf(context, "apex", "run", "--file", str(script))
        if not (res["compiled"] and res["success"]):
            raise SystemExit(f"{context} failed")
        return html.unescape(res["logs"]).splitlines()

    def run_steps(row, steps, *, repeat=False):
        key = row["case"]
        init = f"MovedBackProbe p = new MovedBackProbe('{key}', '{row['action']}', '{row['route']}');\n"
        context = f"{key} {','.join(steps)}"
        logs = apex(context, init + "\n".join(f"p.{step}();" for step in steps))
        if steps[-1] not in ("edit", "readCommitted"):
            return
        phase = "edit" if steps[-1] == "edit" else "committed"
        marker = f"|ERROR|MOVED_BACK {key} {phase} "
        payloads = [json.loads(line.split(marker, 1)[1]) for line in logs if marker in line]
        if len(payloads) != 1:
            raise SystemExit(f"Missing or ambiguous observation for {context}")
        label = "committed_repeat" if repeat else phase
        print(version, key, label, json.dumps(payloads[0], sort_keys=True), sep="\t", flush=True)

    with (HERE / "cases.tsv").open() as table:
        cases = list(csv.DictReader(table, delimiter="\t"))

    def deploy(*directories):
        sources = [arg for directory in directories for arg in ("--source-dir", str(source / directory))]
        sf("deploy " + ", ".join(directories), "project", "deploy", "start", *sources, "--wait", "30")

    deploy("matchingRules", "classes", "flows")
    for action in ("Block", "Report"):
        for name in ("Block", "Report"):
            rule = source / f"duplicateRules/Contact.MovedBack{name}.duplicateRule-meta.xml"
            active = str(name == action).lower()
            rule.write_text(re.sub(r"<isActive>(true|false)</isActive>",
                                   f"<isActive>{active}</isActive>", rule.read_text()))
        deploy("duplicateRules")
        apex("rule isolation", f"""
            Set<String> names = new Set<String>();
            for (DuplicateRule r : [SELECT DeveloperName FROM DuplicateRule
                WHERE SobjectType='Contact' AND IsActive=true]) names.add(r.DeveloperName);
            System.assertEquals(new Set<String>{{'MovedBack{action}'}}, names);
        """)
        action_cases = [row for row in cases if row["action"] == action]
        for row in action_cases:
            for steps in PHASES[row["boundary"]]:
                run_steps(row, steps)
            run_steps(row, ("readCommitted",))
        if action == "Report":
            for row in action_cases:
                run_steps(row, ("readCommitted",), repeat=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("scratch_alias")
    parser.add_argument("api_version", choices=["62.0", "67.0"])
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as temp:
        project = Path(temp) / "project"
        shutil.copytree(HERE / "project", project)
        capture(args.scratch_alias, args.api_version, project)
