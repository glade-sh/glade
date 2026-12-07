"""Check staged fixtures and saved compilation against native receipts."""
import json
import os
from pathlib import Path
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
