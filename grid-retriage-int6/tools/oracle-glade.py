"""Read Apex assertion outcomes for the fast clock replay."""
import json
import os
import subprocess

from oracle_common import method_outcome, scrub, test_entry, test_outcome


def json_command(binary, *args, **kwargs):
    proc = subprocess.run([str(binary), *args], capture_output=True, text=True, timeout=180, **kwargs)
    try:
        result = json.loads(proc.stdout)
    except json.JSONDecodeError:
        raise RuntimeError('Glade did not return JSON') from None
    if not isinstance(result, dict):
        raise RuntimeError('Glade did not return a JSON result object')
    return proc.returncode, result


def run_test(binary, project, probe, version):
    class_name, selected = test_entry(probe)
    args = ['test', '--project', str(project), '--class', class_name, '--json',
            '--no-progress', '--read-only', '--no-cache', '--no-parallel-methods', '--parallelism', '1']
    env = dict(os.environ)
    env.pop('GLADE_ORACLE_TEST_DEBUG_FILE', None)
    rc, result = json_command(binary, *args, env=env)
    status = result.get('status')
    # Newer Glade CLIs use 100 for test failures; older builds used 1.
    test_failed = rc == 100 and status == 'failed' and result.get('exitCode') == rc
    if not test_failed and (rc not in (0, 1) or status not in ('passed', 'failed')):
        raise RuntimeError('Glade did not return terminal Apex test results')
    results = result.get('tests') or []
    # A failed rollback invalidates the whole class run, including passing siblings.
    if any(row.get('status') == 'fail' and (row.get('problem') or {}).get('type') == 'InternalError'
           for row in results):
        raise RuntimeError('Glade Apex test class had an internal error')
    compile_errors = [row.get('problem', {}).get('message', 'Compilation failed') for row in results
                      if row['status'] == 'compile_error']
    if compile_errors:
        return scrub({'success': False, 'phase': 'compile', 'errors': sorted(set(compile_errors))})
    rows = []
    for result in results:
        method = result['methodName']
        if not method or result['className'].lower() != class_name.lower():
            raise RuntimeError('Glade did not run the requested test class')
        if selected.lower() != method.lower():
            continue
        if result.get('reason') in ('timeout', 'cancelled') or result['status'] not in ('pass', 'fail', 'runtime_error', 'unsupported'):
            raise RuntimeError('Glade Apex test did not finish')
        problem = result.get('problem') or {}
        rows.append(method_outcome(method, 'pass' if result['status'] == 'pass' else 'fail',
                                   problem.get('message'), problem.get('type')))
    return test_outcome(rows)
