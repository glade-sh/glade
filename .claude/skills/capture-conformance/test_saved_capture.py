import csv
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest


TOOLS = Path(__file__).resolve().parent


class SavedCaptureTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        root = Path(tmp.name)
        self.private = root / "runs"
        self.private.mkdir()
        module = root / "cases.py"
        module.write_text(
            "REQUIRE_NAMESPACE = True\n"
            "def stage(package, api):\n"
            "    (package / 'Caller.cls').touch()\n"
            "    (package / 'Hook.trigger').touch()\n"
            "    (package / 'Hook.trigger-meta.xml').write_text("
            "'<ApexTrigger><apiVersion>50.0</apiVersion></ApexTrigger>')\n"
            "    return 'Caller'\n")
        sf = root / "sf"
        sf.write_text("""#!/usr/bin/env python3
import json, os, sys
from pathlib import Path
args = sys.argv[1:]
command = args[:2]
status = 0
namespace = os.environ['PROBE_NS']
if command == ['data', 'query']:
    query = args[args.index('--query')+1]
    if 'FROM Organization' in query:
        records = [{'NamespacePrefix': namespace}]
    else:
        assert '--use-tooling-api' in args
        api = json.loads(Path('sfdx-project.json').read_text())['sourceApiVersion']
        name, version = ('Caller', float(api)) if 'FROM ApexClass' in query else ('Hook', 50)
        records = [{'Name': name, 'ApiVersion': version, 'NamespacePrefix': namespace}]
    result = {'records': records}
elif args[:3] == ['project', 'deploy', 'start']:
    assert '--ignore-conflicts' in args  # each phase uses a fresh private DX project
    assert json.loads(Path('sfdx-project.json').read_text())['namespace'] == namespace
    if args[args.index('--api-version') + 1] == os.environ['PROBE_REJECT_API']:
        fault = json.loads(os.environ['PROBE_FAULT'])
        if fault:
            print(json.dumps({'status': 1, 'message': 'synthetic API rejection', **fault}))
            sys.exit(1)
        status = 1
        result = {'status': 'Failed', 'errorMessage': 'synthetic API rejection'}
    elif os.environ['PROBE_DEPLOY'] == 'reject':
        status = 1
        result = {'status': 'Failed', 'errorMessage': 'deployment rejected', 'details': {'componentFailures': [
            {'fullName': 'Hook', 'problemType': 'Warning', 'problem': 'component warning'},
            {'fullName': 'Caller', 'problemType': 'Error'},
            {'fullName': 'Hook', 'problem': 'synthetic deploy diagnostic'},
            *[{'fullName': 'Hook', 'fileName': 'triggers/' + filename, 'problem': 'synthetic deploy diagnostic'}
              for filename in ('Hook.trigger', 'Hook.trigger-meta.xml')],
            {'fullName': 'Hook', 'componentType': 'CustomLabel', 'problem': 'synthetic deploy diagnostic'}]}}
    else:
        result = {'status': 'Succeeded'}
else:
    assert args[:3] == ['apex', 'run', 'test']
    assert args[args.index('--tests') + 1] == 'sample.Caller'
    assert args[args.index('--api-version') + 1] == os.environ['PROBE_TEST_API']
    status = 100
    result = {'tests': [{'MethodName': 'probe', 'Outcome': 'Fail', 'Message': 'observed',
                         'ApexClass': {'Name': 'Caller', 'NamespacePrefix': namespace}}]}
print(json.dumps({'status': status, 'result': result}))
""")
        sf.chmod(0o700)
        self.command = ["bash", TOOLS / "capture.sh", self.private, module, "private-target"]
        self.env = dict(os.environ, PATH=str(root) + os.pathsep + os.environ["PATH"])

    def capture(self, namespace, deploy, *apis):
        existing = set(self.private.iterdir())
        env = dict(self.env, PROBE_NS=namespace, PROBE_DEPLOY=deploy, PROBE_TEST_API=apis[-1],
                   PROBE_REJECT_API=apis[0] if deploy == "sweep" else "")
        result = subprocess.run([*self.command, *apis], capture_output=True, env=env)
        return result, sorted(set(self.private.iterdir()) - existing)

    def test_private_deploy_and_test_protocol(self):
        for namespace, deploy in [("", "unused"), ("sample", "reject"), ("sample", "ok")]:
            with self.subTest(namespace=namespace, deploy=deploy):
                result, runs = self.capture(namespace, deploy, "68.0")
                if not namespace:
                    self.assertNotEqual(result.returncode, 0)
                else:
                    self.assertEqual(result.returncode, 0, result.stderr)
                run, = runs
                if not namespace:
                    self.assertFalse((run / "deploy.json").exists())
                    self.assertFalse((run / "org.tsv").exists())
                    self.assertIn("requires a namespaced scratch org", (run / "driver.log").read_text())
                    continue
                with (run / "org.tsv").open() as output:
                    header, *rows = csv.reader(output, delimiter="\t")
                columns = ["case", "api", "route", "status", "message"]
                self.assertEqual(header, columns + (["source_api"] if deploy == "reject" else []))
                facts = (run / "RUN-FACTS.txt").read_text()
                self.assertIn("Run API versions: 68.0", facts.splitlines())
                if deploy == "reject":
                    self.assertNotIn("Source API versions:", facts)
                    self.assertFalse((run / "test.json").exists())
                    diagnostic = ["Hook", "68.0", "deploy", "error", "synthetic deploy diagnostic"]
                    self.assertEqual(rows, [
                        ["Caller", "68.0", "deploy", "error", "", "68.0"],
                        diagnostic + [""], *[diagnostic + ["50.0"]] * 3,
                        ["Hook", "68.0", "deploy", "warning", "component warning", "50.0"],
                        ["deployment", "68.0", "deploy", "error", "deployment rejected", ""],
                    ])
                else:
                    self.assertIn("Source API versions: 50.0, 68.0", facts.splitlines())
                    self.assertEqual(rows, [["probe", "68.0", "istest", "Fail", "observed"]])
                self.assertNotIn("private-target", facts)

    def test_api_rejection_continues_sweep(self):
        for fault in ({}, {"name": "INVALID_VERSION"}, {"code": "UNSUPPORTED_API_VERSION"},
                      {"name": "sf:UNSUPPORTED_API_VERSION"}):
            with self.subTest(fault=fault):
                self.env["PROBE_FAULT"] = json.dumps(fault)
                self.check_sweep("50.0", "51.0")

        self.env["PROBE_FAULT"] = json.dumps({"name": "INVALID_SESSION_ID"})
        result, runs = self.capture("sample", "sweep", "50.0", "51.0")
        self.assertNotEqual(result.returncode, 0)
        rejected, = runs
        self.assertFalse((rejected / "org.tsv").exists())

    def test_finalization_rejection_continues_sweep(self):
        for state in ("FinalizingDeployFailed", "FinalizingFailed"):
            with self.subTest(state=state):
                self.env["PROBE_FAULT"] = json.dumps({"message": "CLI wrapper", "result": {
                    "status": state, "done": True, "errorMessage": "synthetic API rejection"}})
                self.check_sweep("65.0", "66.0")

    def check_sweep(self, first, second):
        result, runs = self.capture("sample", "sweep", first, second)
        self.assertEqual(result.returncode, 0, result.stderr)
        rejected, accepted = runs
        for run, api, row in [
            (rejected, first, ["deployment", first, "deploy", "error", "synthetic API rejection"]),
            (accepted, second, ["probe", second, "istest", "Fail", "observed"]),
        ]:
            with (run / "org.tsv").open() as output:
                self.assertEqual(list(csv.reader(output, delimiter="\t")),
                                 [["case", "api", "route", "status", "message"], row])
            self.assertIn(f"Run API versions: {api}", (run / "RUN-FACTS.txt").read_text().splitlines())
        self.assertFalse((rejected / "test.json").exists())
