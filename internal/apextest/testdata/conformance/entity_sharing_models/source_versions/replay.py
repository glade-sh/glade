"""Replay the owned Apex fixture against exact, same-version native assertions."""

import csv
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile


HERE = Path(__file__).resolve().parent
SOURCE = HERE.parent / "force-app"
TEST = "EntitySharingProbe67Test"
# Reconstruct the two versioned entry points from the same owned fixture.
WRAPPERS = ("VersionProbe3720259533eb", "VersionProbe53f39c5f33c3")


def replay(glade, project, api):
    shutil.copytree(SOURCE, project / "force-app")
    classes = project / "force-app/main/default/classes"
    for path in classes.glob("*62*"):
        path.unlink()
    for path in classes.glob("*.cls-meta.xml"):
        path.write_text(path.read_text().replace("67.0", api))
    for wrapper in WRAPPERS:
        source = (classes / f"{TEST}.cls").read_text()
        (classes / f"{wrapper}.cls").write_text(
            source.replace(TEST, wrapper).replace("void observe()", "void probe()")
        )
        shutil.copyfile(classes / f"{TEST}.cls-meta.xml", classes / f"{wrapper}.cls-meta.xml")
    (project / "sfdx-project.json").write_text(json.dumps({
        "packageDirectories": [{"path": "force-app", "default": True}], "sourceApiVersion": api,
    }))
    run = subprocess.run(
        [glade, "test", "--project", project, "--no-serve", "--no-cache", "--parallelism", "1", "--json"],
        capture_output=True, text=True,
    )
    tests = json.loads(run.stdout)["tests"]
    entries = {(t["className"], t["methodName"]) for t in tests}
    expected = {(TEST, "observe"), *((name, "probe") for name in WRAPPERS)}
    if len(tests) != len(expected) or entries != expected:
        raise ValueError(f"{api} unexpected test selection: {entries}")
    for test in tests:
        problem = test["problem"]
        yield test["name"], problem["type"] + ": " + problem["message"]


def main(glade):
    with (HERE / "org.tsv").open() as table:
        rows = list(csv.DictReader(table, delimiter="\t"))
    failed = 0
    for version in range(50, 69):
        api = f"{version}.0"
        messages = {row["message"] for row in rows if row["api"] == api}
        with tempfile.TemporaryDirectory() as temp:
            for name, actual in replay(glade, Path(temp), api):
                if actual not in messages:
                    print(f"{api} {name}: {actual}")
                    failed += 1
    print(f"{57 - failed}/57 matched a complete native assertion at the same API version")
    return bool(failed)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1]))
