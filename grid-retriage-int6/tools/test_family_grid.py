"""Fail-closed tests for the family replay evidence gate."""
import argparse
import copy
import json
from pathlib import Path
import sys
import tempfile
import types
import unittest
from unittest.mock import patch

import family_grid as grid
from test_deployment_gate import _deploy, _native


def check_receipt(diagnostics):
    count = len(diagnostics)
    return {'exit_code': int(bool(count)),
            'result': {'schemaVersion': '1.0', 'command': 'check', 'exitCode': int(bool(count)),
                       'project': {'sourceApiVersion': '50.0'}, 'summary': {'diagnostics': count},
                       'status': 'failed' if count else 'passed', 'diagnostics': diagnostics}}


def result_from_evidence(native, binding, receipt=None):
    kwargs = {} if receipt is None else {'deploy_receipt': receipt}
    status, detail = grid.classify(native, None, None, **kwargs)
    return dict(probe=native['probe'], version=native['version'], status=status, binding=binding,
                **detail, **kwargs)


class FamilyGridEvidenceTest(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)
        self.args = argparse.Namespace(stage=self.root, parent=self.root / 'parent',
                                       candidate=self.root / 'candidate', out=self.root / 'pair',
                                       parent_build=self.root / 'parent-build', candidate_build=self.root / 'candidate-build',
                                       parent_execution=self.root / 'exec-parent', candidate_execution=self.root / 'exec-head',
                                       diff_tool=self.root / 'oracle-diff.py',
                                       integration_parent='a' * 40, candidate_head='b' * 40)
        self.stage = {'native_snapshot': 'native', 'native_subset': 'subset', 'roster': 'roster',
                      'staged_inputs': 'inputs'}
        self.tools = {'oracle_transport.py': 'same'}
        self.runner = 'runner'
        self.expected = {(probe, api): dict(probe=probe, version=api, status='unobserved')
                         for probe in ('first', 'second') for api in grid.APIS}
        self.native_deploy = self.expected['first', '50.0']
        self.native_deploy.update(native_binding={'manifest': 'm'}, status='different',
                                  native=_deploy([_native('ApexClass', 'Probe', 'classes/Probe.cls', 'm', 1, 1)]))
        self.match = {'severity': 'error', 'file': 'force-app/main/default/classes/Probe.cls',
                      'message': 'm', 'line': 1, 'column': 1}
        self.parent = self.records(self.args.parent_build, self.args.parent_execution, self.args.integration_parent)
        self.candidate = self.records(self.args.candidate_build, self.args.candidate_execution, self.args.candidate_head)
        for name, value in (('stage_inputs', (self.stage, {}, self.expected, {})),
                            ('comparison_tool', (None, self.tools)), ('execution_runner', self.runner)):
            verifier = patch.object(grid, name, return_value=value)
            verifier.start()
            self.addCleanup(verifier.stop)

    def records(self, build_file, execution, commit):
        build = {'commit': commit, 'tree': 'c' * 40, 'recipe': {name: '1' * 64 for name in grid.BUILD_TOOLS},
                 'execute_binary': '2' * 64, 'deploy_binary': '3' * 64, 'go': 'go version go1.27.4 linux/amd64'}
        build_file.write_text(json.dumps(build))
        execution.mkdir()
        data = execution / 'rows.jsonl'
        data.touch()
        receipt = dict(self.stage, build=build, runner=self.runner, rows=grid.file_digest(data))
        (execution / 'execution.json').write_text(json.dumps(receipt))
        binding = dict(self.stage, build=build, tools=copy.deepcopy(self.tools), execution=receipt)
        return [result_from_evidence(row, binding, check_receipt([self.match]) if row is self.native_deploy else None)
                for row in self.expected.values()]

    def pair(self, parent=None, candidate=None):
        grid.write_rows(self.args.parent, self.parent if parent is None else parent)
        grid.write_rows(self.args.candidate, self.candidate if candidate is None else candidate)
        grid.pair(self.args)

    def test_valid_pair(self):
        self.pair()
        self.assertEqual(len(self.args.out.read_text().splitlines()), 39)

    def test_complete_probe_missing_on_both_sides(self):
        with self.assertRaisesRegex(ValueError, 'requested roster'):
            self.pair(self.parent[:19], self.candidate[:19])

    def test_candidate_cannot_reuse_parent_result(self):
        with self.assertRaisesRegex(ValueError, 'independent build'):
            self.pair(candidate=self.parent)

    def test_candidate_cannot_reuse_parent_execution_even_with_identical_binary(self):
        self.args.candidate_execution = self.args.parent_execution
        with self.assertRaisesRegex(ValueError, 'execution receipt does not match the exact build'):
            self.pair()

    def test_execution_rows_cannot_change_after_receipt(self):
        (self.args.candidate_execution / 'rows.jsonl').write_text('{}\n')
        with self.assertRaisesRegex(ValueError, 'execution receipt does not match'):
            self.pair()

    def test_raw_execution_rows_are_bound_to_the_build(self):
        build = json.loads(self.args.parent_build.read_text())
        other = json.loads(self.args.candidate_build.read_text())
        row = {'probe': 'first', 'version': '50.0', 'kind': 'apex-test', 'org_shape': 'shape',
               'build_receipt': grid.digest(build),
               'binding': {'binary': build['execute_binary'], 'runner': self.runner,
                           'manifest': 'm', 'shapes': 's'}}
        wanted = {('first', '50.0')}
        bindings = {'first': ('m', 's', 'apex-test', 'shape')}
        self.assertTrue(grid.verify_execution_rows([row], build, self.runner, wanted, bindings))
        with self.assertRaisesRegex(ValueError, 'different build, binary or runner'):
            grid.verify_execution_rows([row], other, self.runner, wanted, bindings)

    def test_rejects_missing_build_digests(self):
        receipt = json.loads(self.args.candidate_build.read_text())
        del receipt['deploy_binary']
        self.args.candidate_build.write_text(json.dumps(receipt))
        with self.assertRaisesRegex(ValueError, 'incomplete exact-tree build receipt'):
            self.pair()

    def test_rejects_claimed_equality_without_native_outcome(self):
        for rows in (self.parent, self.candidate):
            rows[1].update(status='equal', native_observed=True, glade_observed=True)
        with self.assertRaisesRegex(ValueError, 'unsupported by its receipts'):
            self.pair()

    def test_rejects_claimed_equality_with_different_deploy_outcome(self):
        self.candidate[0]['deploy_receipt'] = check_receipt([])
        with self.assertRaisesRegex(ValueError, 'unsupported by its receipts'):
            self.pair()

    def test_lost_observation_is_rejected_even_if_parent_was_unverified(self):
        unmapped = dict(self.match, file='lwc/bundle/bundle.js')
        self.parent[0] = result_from_evidence(self.native_deploy, self.parent[0]['binding'], check_receipt([unmapped]))
        malformed = dict(self.match, line=True)
        self.candidate[0] = result_from_evidence(self.native_deploy, self.candidate[0]['binding'],
                                                 check_receipt([malformed]))
        self.assertFalse(self.candidate[0]['glade_observed'])
        with self.assertRaisesRegex(ValueError, 'lost observation'):
            self.pair()

    def test_compile_failure_cannot_replace_observed_test_methods(self):
        key = ('second', '50.0')
        method = {'method': 'testProbe', 'status': 'pass', 'exception_type': None, 'message': None}
        native = self.expected[key]
        native.update(kind='apex-test', org_shape='shape', status='observed', native_binding={'manifest': 'm'},
                      native=[method])
        method_result = {'status': 'observed', 'outcome': [method]}
        compile_result = {'status': 'observed',
                          'outcome': {'phase': 'compile', 'success': False, 'errors': ['Missing type']}}
        compare = lambda *_args, **_kwargs: [{'status': 'different'}]
        with patch.object(grid, 'comparison_tool', return_value=(compare, self.tools)), \
                patch.object(grid, 'exec_results') as execution:
            raw_receipts = []
            for rows, result in ((self.parent, method_result), (self.candidate, compile_result)):
                index = list(self.expected).index(key)
                binding = rows[index]['binding']
                status, detail = grid.classify(native, result, compare)
                self.assertEqual(status, 'different')
                self.assertTrue(detail['glade_observed'])
                rows[index] = dict(probe=key[0], version=key[1], status=status, binding=binding, **detail)
                raw_receipts.append(({key: result}, binding['execution']))
            execution.side_effect = raw_receipts
            with self.assertRaisesRegex(ValueError, 'lost observation'):
                self.pair()

    def test_equal_to_different_is_rejected(self):
        self.candidate[0] = result_from_evidence(self.native_deploy, self.candidate[0]['binding'], check_receipt([]))
        with self.assertRaisesRegex(ValueError, 'regressed'):
            self.pair()

    def test_altered_transport_tool_is_rejected(self):
        candidate = copy.deepcopy(self.candidate)
        for row in candidate:
            row['binding']['tools']['oracle_transport.py'] = 'changed'
        with self.assertRaisesRegex(ValueError, 'staging or runner receipts'):
            self.pair(candidate=candidate)

    def test_source_shape_binding_is_checked_before_comparison(self):
        row = {'probe': 'one', 'version': '68.0', 'kind': 'apex-test', 'org_shape': 'shape'}
        binding = {'manifest': 'good-manifest', 'shapes': 'good-shape'}
        expected = ('good-manifest', 'good-shape', 'apex-test', 'shape')
        grid.capture_binding(row, binding, expected)
        for key in binding:
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, 'source or shape binding'):
                grid.capture_binding(row, dict(binding, **{key: 'wrong'}), expected)

    def test_missing_or_partial_apex_test_outcome_is_unobserved(self):
        first, second = ({'method': name, 'status': 'pass', 'exception_type': None, 'message': None}
                         for name in ('testFirst', 'testSecond'))
        first_with_debug = dict(first, debug=[])
        native_with_debug = [first_with_debug, second]
        native = {'probe': 'one', 'version': '68.0', 'kind': 'apex-test', 'status': 'observed',
                  'native': native_with_debug, 'native_binding': {'manifest': 'm'}}
        for invalid in (None, [], [first], [first, first], [first, second],
                        {'phase': 'compile', 'success': False, 'errors': []}):
            with self.subTest(outcome=invalid):
                status, evidence = grid.classify(native, {'status': 'observed', 'outcome': invalid}, None)
                self.assertEqual(status, 'harness-refusal')
                self.assertFalse(evidence['glade_observed'])


class ComparatorLocationTest(unittest.TestCase):
    def test_comparator_cannot_import_a_transport_from_a_different_runner(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for name in (*grid.EXECUTION_TOOLS, 'oracle_transport.py', 'family_grid.py'):
                (root / name).touch()
            diff = root / 'oracle-diff.py'
            diff.write_text('import oracle_common\nimport oracle_transport\n')
            common = types.ModuleType('oracle_common')
            common.__file__ = str(root / 'oracle_common.py')
            shadow = types.ModuleType('oracle_transport')
            shadow.__file__ = str(root / 'different' / 'oracle_transport.py')
            modules = {'oracle_common': common, 'oracle_transport': shadow}
            with patch.object(grid, '__file__', root / 'family_grid.py'), patch.dict(sys.modules, modules):
                with self.assertRaisesRegex(ValueError, 'dependency outside the isolated runner'):
                    grid.comparison_tool(diff)

    def test_comparator_must_be_colocated_with_runner(self):
        with tempfile.TemporaryDirectory() as directory:
            diff = Path(directory) / 'oracle-diff.py'
            diff.touch()
            with self.assertRaisesRegex(ValueError, 'must be beside'):
                grid.comparison_tool(diff)
