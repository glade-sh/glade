#!/usr/bin/env python3
"""Replay a v0.3.19 project's test history and caches with the two upgrade binaries."""

import argparse
import json
from pathlib import Path
import subprocess
import tempfile
import xml.etree.ElementTree as ET


def test(binary, project, failure_code, *args):
    result = subprocess.run(
        [binary, "test", *args, "--project", project, "--no-serve", "--parallelism", "1", "--json"],
        cwd=project, capture_output=True, check=False,
    )
    # The fixture includes one deliberately failing method so the saved selection is observable.
    assert result.returncode == failure_code, f"{binary.name}: expected one failed assertion, exit {result.returncode}"
    rows = json.loads(result.stdout)["tests"]
    failed = [row for row in rows if row["status"] == "fail"]
    assert len(failed) == 1 and failed[0]["methodName"] == "retainedFailure"
    assert "saved failure marker" in failed[0]["problem"]["message"]
    return {row["methodName"]: row["status"] for row in rows}


def replay(binaries, project):
    classes = project / "force-app/main/default/classes"
    classes.mkdir(parents=True)
    (project / "sfdx-project.json").write_text(
        '{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}\n'
    )
    (classes / "UpgradeTest.cls").write_text("""@IsTest private class UpgradeTest {
        @IsTest static void workingControl() { System.assertEquals(4, 2 + 2); }
        @IsTest static void retainedFailure() { System.assert(false, 'saved failure marker'); }
    }
""")
    (classes / "UpgradeTest.cls-meta.xml").write_text(
        '<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata">'
        '<apiVersion>67.0</apiVersion><status>Active</status></ApexClass>\n'
    )
    report = project / "v0319-junit.xml"
    saved_report = None
    previous_abi = None
    for binary, failure_code in zip(binaries, (1, 100, 100)):
        if saved_report is not None:
            selected = test(binary, project, failure_code, "failed", "--no-cache")
            assert selected == {"retainedFailure": "fail"}, "saved selection changed on upgrade"
        for warm in (False, True):
            perf_path = project / "upgrade-perf.json"
            args = ["--class", "UpgradeTest", "--perf-json", perf_path]
            if saved_report is None:
                args.extend(["--junit", report])
            assert test(binary, project, failure_code, *args) == {"workingControl": "pass", "retainedFailure": "fail"}
            if saved_report is None:
                saved_report = report.read_bytes()
                xml = ET.fromstring(saved_report)
                assert len(xml.findall(".//testcase")) == 2 and len(xml.findall(".//failure")) == 1
            assert report.read_bytes() == saved_report, "archived v0.3.19 report changed"
            perf = json.loads(perf_path.read_text())["apexPerf"]
            phases = perf["phases"]
            assert phases.get("diskCacheHits", 0) == int(warm), "unexpected startup cache reuse"
            assert phases.get("semanticDiskCacheHits", 0) == int(warm), "unexpected semantic cache reuse"
            assert phases.get("cacheMisses", 0) == int(not warm)
            assert phases.get("semanticBuilds", 0) == int(not warm)
            abi = perf["semanticCache"]["identity"]["semanticABI"]
            if warm:
                assert abi == previous_abi
            else:
                assert abi != previous_abi, "expected a change of semantic ABI between releases"
            previous_abi = abi
        print(f"{binary.name}: saved results, cold rebuild and warm disk hits passed")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", nargs=3, type=Path, metavar="BINARY",
                        help="paths to v0.3.19, the v0.4.0 fold, and the v0.4.1 merge, in order")
    with tempfile.TemporaryDirectory(prefix="glade-upgrade-") as directory:
        replay([binary.resolve(strict=True) for binary in parser.parse_args().binary], Path(directory))
