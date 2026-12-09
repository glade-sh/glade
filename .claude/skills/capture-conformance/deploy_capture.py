"""Saved-class driver for capture-run.sh. All CLI output stays in its private run directory."""

import csv
from datetime import datetime, timezone
import json
from pathlib import Path
import runpy
import subprocess
import sys
from xml.etree import ElementTree


APEX_TYPES = {"cls": "ApexClass", "trigger": "ApexTrigger"}


def prepare_project(root, api, namespace):
    package = root / "force-app"
    config = {"packageDirectories": [{"path": package.name, "default": True}],
              "sourceApiVersion": api, "namespace": namespace}
    (root / "sfdx-project.json").write_text(json.dumps(config))
    for suffix, metadata in APEX_TYPES.items():
        for source in package.rglob(f"*.{suffix}"):
            sidecar = source.with_name(source.name + "-meta.xml")
            if not sidecar.exists():
                sidecar.write_text(
                    f'<{metadata} xmlns="http://soap.sforce.com/2006/04/metadata">'
                    f'<apiVersion>{api}</apiVersion><status>Active</status></{metadata}>\n')


def attempted_source_api(package, failure):
    filename = Path(failure.get("fileName") or "").name.removesuffix("-meta.xml")
    matches = []
    for ext, kind in APEX_TYPES.items():
        if failure.get("componentType") and failure["componentType"] != kind:
            continue
        name = filename or f"{failure['fullName']}.{ext}"
        if name.endswith("." + ext):
            matches.extend(package.rglob(name + "-meta.xml"))
    if len(matches) == 1:
        try:
            return ElementTree.parse(matches[0]).findtext("{*}apiVersion", "")
        except ElementTree.ParseError:
            pass  # A rejected sidecar can itself be malformed.
    return ""


def test_selector(name, namespace):
    return f"{namespace}.{name}" if namespace else name


def capture(module, root, target, api):
    def sf(log, *args):
        proc = subprocess.run(["sf", *args, "--target-org", target, "--json"],
                              cwd=root, capture_output=True, text=True)
        (root / (log + ".json")).write_text(proc.stdout)
        (root / (log + ".stderr")).write_text(proc.stderr)
        return json.loads(proc.stdout)

    def query(log, soql, *flags):
        result = sf(log, "data", "query", *flags, "--query", soql)
        if result["status"]:
            raise RuntimeError(f"{log} query failed")
        return result["result"]["records"]

    started = datetime.now(timezone.utc).isoformat()
    namespace = query("namespace", "SELECT NamespacePrefix FROM Organization")[0]["NamespacePrefix"] or ""
    case = runpy.run_path(module)
    if case.get("REQUIRE_NAMESPACE") and not namespace:
        raise ValueError("Case module requires a namespaced scratch org")
    package = root / "force-app"
    package.mkdir()
    test_class = case["stage"](package, api)
    prepare_project(root, api, namespace)
    deployment = sf("deploy", "project", "deploy", "start", "--source-dir", "force-app", "--ignore-conflicts",
                    "--api-version", api, "--wait", "30")
    header = ["case", "api", "route", "status", "message"]
    rows = []
    source_versions = set()
    if deployment["status"]:
        result = deployment.get("result") or {}
        version_faults = ("INVALID_VERSION", "UNSUPPORTED_API_VERSION")
        pre_job_rejection = not result and any(
            str(deployment.get(key)).rpartition(":")[2] in version_faults for key in ("name", "code"))
        state = result.get("status")
        terminal_failure = state == "Failed" or (
            result.get("done") is True and state in ("FinalizingDeployFailed", "FinalizingFailed"))
        if not (terminal_failure or pre_job_rejection):
            raise RuntimeError("Deployment did not return a terminal failure")
        failures = (result.get("details") or {}).get("componentFailures")
        if failures:
            header.append("source_api")
            for failure in [failures] if isinstance(failures, dict) else failures:
                severity = (failure.get("problemType") or "Error").lower()
                rows.append([failure["fullName"], api, "deploy", severity, failure.get("problem") or "",
                             attempted_source_api(package, failure)])
        diagnostic = result.get("errorMessage") or deployment.get("message")
        if diagnostic:
            rows.append(["deployment", api, "deploy", "error", diagnostic] + ([""] if failures else []))
        if not rows:
            raise RuntimeError("Failed deployment did not return a diagnostic")
    else:
        # Check what actually compiled, including the namespace of the caller.
        for ext, kind in APEX_TYPES.items():
            sources = list(package.rglob(f"*.{ext}"))
            if not sources:
                continue
            versions = {p.stem: float(ElementTree.parse(str(p) + "-meta.xml").findtext("{*}apiVersion"))
                        for p in sources}
            names = ", ".join("'" + name + "'" for name in versions)
            actual = query(kind, f"SELECT Name, ApiVersion, NamespacePrefix FROM {kind} WHERE Name IN ({names})",
                           "--use-tooling-api")
            observed = {row["Name"]: row["ApiVersion"] for row in actual
                        if (row["NamespacePrefix"] or "") == namespace}
            if observed != versions:
                raise RuntimeError(f"Deployed {kind} version or namespace mismatch")
            source_versions.update(observed.values())
        result = sf("test", "apex", "run", "test", "--synchronous", "--tests",
                    test_selector(test_class, namespace), "--api-version", api, "--result-format", "json")
        cases = result.get("result", {}).get("tests")
        if not cases:
            raise RuntimeError("No saved test outcomes returned")
        for test in cases:
            caller = test["ApexClass"]
            if caller["Name"] != test_class or (caller.get("NamespacePrefix") or "") != namespace:
                raise RuntimeError("Test report names a different saved caller")
            rows.append([test["MethodName"], api, "istest", test["Outcome"], test.get("Message") or ""])
    with (root / "org.tsv").open("w", newline="") as output:
        writer = csv.writer(output, delimiter="\t", lineterminator="\n")
        writer.writerow(header)
        writer.writerows(sorted(rows))
    with (root / "ORG-RUN.txt").open("w") as summary:
        summary.write(f"run api version: {api}\nrun start: {started}\n")
        for version in sorted(source_versions):
            summary.write(f"api version: {float(version)}\n")


if __name__ == "__main__":
    _, command, module, root, target, api = sys.argv
    if command != "org":
        raise ValueError("Expected org command")
    capture(module, Path(root), target, api)
