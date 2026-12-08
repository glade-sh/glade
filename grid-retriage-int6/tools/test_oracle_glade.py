"""Check that the oracle runner reads terminal Apex assertion outcomes."""
import importlib.util
from pathlib import Path
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('oracle_glade', Path(__file__).with_name('oracle-glade.py'))
glade = importlib.util.module_from_spec(spec)
spec.loader.exec_module(glade)


class TestOracleGlade(unittest.TestCase):
    probe = {'entry': 'Probe.observe', 'sources': ['Probe.cls'], 'channel': 'exception', 'normalize': {}}
    test_row = {
        'className': 'Probe', 'methodName': 'observe', 'status': 'fail',
        'problem': {'type': 'System.AssertException', 'message': 'Assertion Failed: observation'},
    }

    expected = [{'method': 'observe', 'status': 'fail',
                 'exception_type': 'System.AssertException', 'message': 'Assertion Failed: observation'}]

    def test_exit_100_requires_failed_envelope_with_matching_code(self):
        for code in (1, 100):
            with self.subTest(process_exit=code, status='failed', code=code):
                result = {'status': 'failed', 'exitCode': code, 'tests': [self.test_row]}
                with patch.object(glade, 'json_command', return_value=(code, result)):
                    self.assertEqual(glade.run_test('glade', Path('.'), self.probe, '50.0'), self.expected)

        for status, code in (('failed', 1), ('stopped', 100), ('passed', 100)):
            with self.subTest(status=status, code=code):
                result = {'status': status, 'exitCode': code, 'tests': [self.test_row]}
                with patch.object(glade, 'json_command', return_value=(100, result)):
                    with self.assertRaisesRegex(RuntimeError, 'did not return terminal Apex test results'):
                        glade.run_test('glade', Path('.'), self.probe, '50.0')

    def test_isolation_rollback_rejects_all_methods(self):
        rollback = {
            'className': 'Probe', 'methodName': 'rollback', 'status': 'fail',
            'problem': {'type': 'InternalError', 'message': 'isolation journal rollback failed'},
        }
        passing = {'className': 'Probe', 'methodName': 'observe', 'status': 'pass'}
        result = {'status': 'failed', 'exitCode': 1, 'tests': [passing, rollback]}
        with patch.object(glade, 'json_command', return_value=(1, result)):
            for entry in ('Probe.rollback', 'Probe.observe'):
                with self.subTest(entry=entry):
                    probe = dict(self.probe, entry=entry)
                    with self.assertRaisesRegex(RuntimeError, 'Glade Apex test class had an internal error'):
                        glade.run_test('glade', Path('.'), probe, '50.0')
