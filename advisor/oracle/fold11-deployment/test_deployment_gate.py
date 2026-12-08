"""Check staged fixtures and saved compilation against native receipts."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

from replay_deploy_keys import (FIXTURES, HERE, check_deployment, component_failures,
                                indexed, load_keys, load_native, native_outcome,
                                read_jsonl, stage_project, verify_payload)


EVIDENCE = HERE / 'native-deploy-compile-both-rejected'
FIXTURE_INDEX = json.loads((FIXTURES / 'fixtures.json').read_text(encoding='utf-8'))


class DeploymentFixtureTest(unittest.TestCase):
    def test_indexed_native_and_staged_payloads(self):
        for index in sorted(HERE.glob('*/keys.tsv')):
            keys = load_keys(index)
            receipts = load_native(index.parent, keys)
            for key, row in keys.items():
                with self.subTest(cluster=index.parent.name, probe=key[0], api=key[1]):
                    native_outcome(key, row, receipts)
                    fixture = FIXTURE_INDEX[key[0]]
                    with tempfile.TemporaryDirectory() as tmp:
                        staged = stage_project(Path(tmp), fixture, key[1])
                        verify_payload(staged, fixture, row)


@unittest.skipUnless(os.environ.get('GLADE_ORACLE_BINARY'), 'requires a built oracle overlay')
class DeploymentOverlayTest(unittest.TestCase):
    def test_industries_relationship_deployment(self):
        binary = Path(os.environ['GLADE_ORACLE_BINARY']).resolve(strict=True)
        keys = load_keys(EVIDENCE / 'keys.tsv')
        receipts = load_native(EVIDENCE, keys)
        self.assertEqual({key[1] for key in keys}, {'51.0', '52.0'})
        for key, row in keys.items():
            with self.subTest(api=key[1]):
                native = native_outcome(key, row, receipts)
                actual = check_deployment(binary, FIXTURE_INDEX[key[0]], row)
                expected = component_failures(native, native=True)
                self.assertEqual(sum(expected.values()), 4)
                self.assertEqual(component_failures(actual, native=False), expected)

    def test_network_dependent_class_keeps_root_column(self):
        binary = Path(os.environ['GLADE_ORACLE_BINARY']).resolve(strict=True)
        evidence = HERE / 'native-deploy-compile-local-executed'
        keys = load_keys(evidence / 'keys.tsv')
        key = ('remaining-d2f7c79599c4b86ee16780f1', '53.0')
        row = keys[key]
        native = native_outcome(key, row, load_native(evidence, keys))
        actual = check_deployment(binary, FIXTURE_INDEX[key[0]], row)
        self.assertEqual(component_failures(actual, native=False), component_failures(native, native=True))

    def test_industries_deployment_boundaries(self):
        binary = Path(os.environ['GLADE_ORACLE_BINARY']).resolve(strict=True)
        controls = indexed(read_jsonl(EVIDENCE / 'controls.jsonl'), lambda row: row['version'])
        self.assertEqual(set(controls), {'50.0', '58.0', '59.0'})
        for version, count in [('50.0', 6), ('58.0', 4)]:
            with self.subTest(api=version):
                row = controls[version]
                actual = check_deployment(binary, FIXTURE_INDEX[row['probe']], row)
                expected = component_failures(row['native'], native=True)
                self.assertEqual(sum(expected.values()), count)
                self.assertEqual(component_failures(actual, native=False), expected)
        row = controls['59.0']
        self.assertIsInstance(row['native'], list)
        self.assertEqual(check_deployment(binary, FIXTURE_INDEX[row['probe']], row), {'success': True})

    def test_cedar_deployment_groups_each_helper_and_dependent(self):
        binary = Path(os.environ['GLADE_ORACLE_BINARY']).resolve(strict=True)
        evidence = HERE / 'native-deploy-dependency-both-rejected'
        keys = load_keys(evidence / 'keys.tsv')
        receipts = load_native(evidence, keys)
        tested = 0
        for key, row in keys.items():
            native = native_outcome(key, row, receipts)
            if key[1] != '50.0' or not any(e['fullName'] == 'CedarPb62' for e in native['errors']):
                continue
            tested += 1
            with self.subTest(probe=key[0]):
                actual = check_deployment(binary, FIXTURE_INDEX[key[0]], row)
                self.assertEqual(
                    [(Path(e['file']).stem, e['line'], e['column'], e['message']) for e in actual['errors']],
                    [(e['fullName'], e['lineNumber'], e['columnNumber'], e['problem']) for e in native['errors']],
                )
        self.assertEqual(tested, 2)

    def test_cedar_saved_test_reports_the_dependent_query_error(self):
        binary = Path(os.environ['GLADE_ORACLE_BINARY']).resolve(strict=True)
        evidence = HERE / 'native-deploy-dependency-both-rejected'
        keys = load_keys(evidence / 'keys.tsv')
        key = ('fixture-97c1e94e0c2e254a0f36', '50.0')
        native = native_outcome(key, keys[key], load_native(evidence, keys))
        expected, = [e for e in native['errors'] if e['fullName'] == 'CedarPb62Test']
        with tempfile.TemporaryDirectory() as tmp:
            project = Path(tmp)
            stage_project(project, FIXTURE_INDEX[key[0]], key[1])
            run = subprocess.run(
                [binary, 'test', '--project', project, '--class', 'CedarPb62Test', '--method', 'waits',
                 '--json', '--no-cache', '--no-progress', '--read-only'],
                env=dict(os.environ, GLADE_HOME=str(project / '.glade')),
                capture_output=True, text=True, timeout=180,
            )
        self.assertEqual(run.returncode, 1, run.stdout + run.stderr)
        case, = json.loads(run.stdout)['tests']
        self.assertEqual((case['className'], case['methodName'], case['status']),
                         ('CedarPb62Test', 'waits', 'compile_error'))
        self.assertEqual(case['problem']['message'], expected['problem'])

    def test_declarations_precede_body_errors_in_deployment(self):
        binary = Path(os.environ['GLADE_ORACLE_BINARY']).resolve(strict=True)
        archive = HERE.parents[2] / 'internal/apextest/testdata/conformance/compile_gate.json'
        cases = json.loads(archive.read_text(encoding='utf-8'))['rows']
        controls = {case['id']: case for case in cases}
        for name in ('GATE2-05P', 'GATE2-06', 'GATE4-02O'):
            control = controls[name]
            with tempfile.TemporaryDirectory() as tmp:
                files = {}
                for cls, body in control['classes'].items():
                    source = Path(tmp) / f'{cls}.cls'
                    source.write_text(body, encoding='utf-8')
                    files[f'classes/{source.name}'] = source
                fixture = {'definition': {'edition': 'Developer'}, 'files': files}
                for version, native in control['native'].items():
                    with self.subTest(case=name, api=version):
                        actual = check_deployment(binary, fixture, {'version': version})
                        reported = [(Path(e['file']).stem, e['line'], e['message']) for e in actual['errors']]
                        captured = [(e['name'], e['line'], e['problem']) for e in native['compile']]
                        if name == 'GATE4-02O':
                            # The base also reports a missing abstract method on LeafOwn.
                            # Check the position of every captured failure in the full report.
                            positions = [reported.index(failure) for failure in captured]
                            self.assertEqual(positions, sorted(positions))
                        else:
                            self.assertEqual(reported, captured)

    def test_saved_child_query_deployment_order(self):
        binary = Path(os.environ['GLADE_ORACLE_BINARY']).resolve(strict=True)
        internal = HERE.parents[2] / 'internal'
        evidence = internal / 'sema/testdata/saved_child_query_deployment'
        companions = internal / 'apextest/testdata/conformance/platform_relationships'
        classes = (evidence / 'VersionProbe707238586161.cls',
                   companions / 'PlatformRelationshipNativeTest.cls',
                   companions / 'PlatformRelationshipProbe.cls')
        fixture = {
            'definition': {'orgName': 'Version Oracle', 'edition': 'Developer'},
            'files': {f'classes/{source.name}': source for source in classes},
        }
        rows = read_jsonl(evidence / 'org.jsonl')
        self.assertEqual([row['api'] for row in rows], [f'{api}.0' for api in range(50, 69)])
        for row in rows:
            with self.subTest(api=row['api']):
                actual = check_deployment(binary, fixture, {'version': row['api']})
                self.assertEqual(
                    [(e['file'], e['line'], e['column'], e['message']) for e in actual['errors']],
                    [(f"force-app/main/default/classes/{e['fullName']}.cls",
                      e['lineNumber'], e['columnNumber'], e['problem']) for e in row['errors']],
                )
