from contextlib import contextmanager, redirect_stderr, redirect_stdout
import fcntl
import importlib.machinery
import importlib.util
import io
import json
import os
import pathlib
import pty
import re
import select
import shlex
import shutil
import signal
import subprocess
import sys
import tempfile
import termios
import threading
import time
import unittest
from unittest import mock

ROOT = pathlib.Path(__file__).resolve().parents[1]
loader = importlib.machinery.SourceFileLoader('ci_local_all', str(ROOT / 'scripts/ci_local_all.py'))
spec = importlib.util.spec_from_loader(loader.name, loader)
runner = importlib.util.module_from_spec(spec)
loader.exec_module(runner)


# Hang guard for the apextest-shards.sh timeout fixtures. The dispatcher may
# legitimately spend shard setup, the shard timeout and kill-after grace, the
# wrapper's bounded detached cleanup (10s discovery plus a 2s snapshot) and its
# own 15s+5s drain watchdog before it exits, so a guard near 20s fails on
# loaded hosts before the script reaches its own deadlines.
APEX_DISPATCHER_HANG_SECONDS = 60


class LocalAllTest(unittest.TestCase):
    def test_required_mapping_tracks_workflow(self):
        required = runner.required_jobs((ROOT / '.github/workflows/ci.yml').read_text())
        self.assertEqual(required, set(runner.MAPPING))
        self.assertEqual(runner.MAPPING['pr-authority-union'], 'scripts tests and full-suite shard validation')
        with self.assertRaisesRegex(ValueError, 'unmapped'):
            runner.check_mapping(required | {'new-required-job'})

    def test_check_mapping_through_external_symlink(self):
        with tempfile.TemporaryDirectory() as directory:
            launcher = pathlib.Path(directory) / 'ci-local-all'
            launcher.symlink_to(ROOT / 'scripts/ci-local-all')
            output = subprocess.check_output([str(launcher), '--check-mapping'], cwd=directory, timeout=10)
            self.assertEqual(json.loads(output), sorted(runner.MAPPING))

    def test_external_symlink_loads_runner_from_launcher_directory(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            scripts = root / 'project/scripts'
            scripts.mkdir(parents=True)
            shutil.copy(ROOT / 'scripts/ci-local-all', scripts)
            workflow = root / 'project/.github/workflows'
            workflow.mkdir(parents=True)
            shutil.copy(ROOT / '.github/workflows/ci.yml', workflow)
            (scripts / 'ci_local_all.py').write_text(
                "import json, sys\n"
                "assert __name__ == '__main__'\n"
                "print(json.dumps(sys.argv[1:]))\n"
            )
            launcher = root / 'ci-local-all'
            launcher.symlink_to(scripts / 'ci-local-all')
            output = subprocess.check_output([str(launcher), '--check-mapping'], cwd=root, timeout=10)
            self.assertEqual(json.loads(output), ['--check-mapping'])

    def test_parse_needs_fails_closed(self):
        with self.assertRaises(ValueError):
            runner.required_jobs('jobs:\n  required-ci:\n    needs: expression\n')

    def test_skip_is_not_success(self):
        self.assertNotEqual(runner.exit_status(['PASS', 'SKIP-ENV']), 0)
        self.assertNotEqual(runner.exit_status(['PASS', 'FAIL']), 0)
        self.assertEqual(runner.exit_status(['PASS', 'PASS']), 0)

    def test_go_toolchain_matches_module_version_exactly(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            (root / 'go.mod').write_text('module fixture\n\ngo 1.99.22 // fixture pin\n')
            go = root / 'go'
            go.write_text('#!/bin/sh\n[ "$*" = "env GOVERSION" ] || exit 2\nprintf "%s\\n" "$FIXTURE_VERSION"\nexit "$FIXTURE_RC"\n')
            go.chmod(0o755)
            for version, rc, want in [
                ('go1.99.22', 0, True),
                ('go1.99.2', 0, False),
                ('go1.99.220', 0, False),
                ('go1.99.22-custom', 0, False),
                ('go1.99.22', 1, False),
            ]:
                with self.subTest(version=version, rc=rc), mock.patch.object(runner, 'ROOT', root), mock.patch.dict(
                    os.environ, PATH=directory, FIXTURE_VERSION=version, FIXTURE_RC=str(rc),
                ):
                    self.assertEqual(runner.Runner(root, 1, root / "scratch").go, want)

    def test_first_failure(self):
        with tempfile.TemporaryDirectory() as directory:
            log = pathlib.Path(directory) / 'lane.log'
            log.write_text('starting\n--- FAIL: TestA\nother failure\n')
            self.assertIn('FAIL: TestA', runner.first_failure(log))

    def test_missing_prerequisite_is_skip_without_running_command(self):
        with tempfile.TemporaryDirectory() as directory:
            r = runner.Runner(pathlib.Path(directory), 1, pathlib.Path(directory) / "scratch")
            with mock.patch.object(runner.subprocess, 'run', side_effect=AssertionError('must not run')):
                r.command('missing', ['unused'], prerequisites=[(False, 'Node 22')])
            self.assertEqual(r.results['missing'][0], 'SKIP-ENV')
            self.assertIn('Node 22', r.results['missing'][1].read_text())

    def test_failed_dependency_is_failure_not_environment_skip(self):
        with tempfile.TemporaryDirectory() as directory:
            r = runner.Runner(pathlib.Path(directory), 1, pathlib.Path(directory) / "scratch")
            r.command('dependent', ['unused'], prerequisites=[(False, 'npm ci failed', 'FAIL')])
            self.assertEqual(r.results['dependent'][0], 'FAIL')

    def test_main_cleans_scratch_and_reports_retained_evidence(self):
        for outcome, want in [('PASS', 0), ('FAIL', 1), ('interrupt', 130)]:
            with self.subTest(outcome=outcome), tempfile.TemporaryDirectory() as directory:
                parent = pathlib.Path(directory)
                evidence = parent / 'logs with spaces'
                sibling = parent / 'unrelated'
                sibling.write_text('untouched')
                output = io.StringIO()

                def run(local):
                    scratch = local.scratch
                    self.assertTrue(scratch.is_dir())
                    self.assertTrue(scratch.is_relative_to(parent.resolve()))
                    self.assertFalse(scratch.is_relative_to(evidence))
                    (scratch / 'temporary-binary').write_text('discard')
                    self.assertEqual(local.root, evidence)
                    report = local.root / 'lane.log'
                    report.write_text('evidence')
                    if outcome == 'interrupt':
                        os.kill(os.getpid(), signal.SIGTERM)
                    local.results['lane'] = outcome, report

                with mock.patch.object(sys, 'argv', ['ci-local-all', '--log-dir', str(evidence)]), \
                     mock.patch.object(tempfile, 'tempdir', str(parent)), \
                     mock.patch.object(runner.shutil, 'which', return_value=None), \
                     mock.patch.object(runner.Runner, 'run', run), \
                     redirect_stdout(output), redirect_stderr(output):
                    prior_handler = signal.getsignal(signal.SIGTERM)
                    self.assertEqual(runner.main(), want)
                    self.assertIs(signal.getsignal(signal.SIGTERM), prior_handler)

                self.assertEqual((evidence / 'lane.log').read_text(), 'evidence')
                self.assertEqual(sibling.read_text(), 'untouched')
                self.assertEqual(set(parent.iterdir()), {evidence, sibling})
                self.assertIn(f'Logs and evidence: {evidence}', output.getvalue())

    def test_ci_routes_temporary_binaries_and_databases_to_scratch(self):
        with tempfile.TemporaryDirectory() as directory:
            evidence = pathlib.Path(directory) / 'evidence'
            evidence.mkdir()
            scratch = pathlib.Path(directory) / 'scratch'
            calls = self.capture_plan(evidence, scratch=scratch)
            codeql, options = calls['codeql']
            self.assertIn('CI_LOCAL_SCRATCH_ROOT', codeql)
            self.assertIn('CI_LOCAL_LOG_ROOT/codeql.sarif', codeql)
            self.assertEqual(options['env']['CODEQL_ACTION_TEMP'], str(scratch))
            self.assertEqual(calls['site'][1]['env']['TMPDIR'], str(scratch / 'site-tmp'))
            for name in ['sema-0', 'lwc-compile-0', 'visualforce-0']:
                environment = calls[name][1]['env']
                self.assertFalse(pathlib.Path(environment['CI_TEST_BIN_DIR']).is_relative_to(evidence))
                self.assertFalse(pathlib.Path(environment['GLADE_HOME']).is_relative_to(evidence))
            environment = calls['apextest-dispatch'][1]['env']
            self.assertFalse(pathlib.Path(environment['CI_TEST_BIN_DIR']).is_relative_to(evidence))
            self.assertFalse(pathlib.Path(environment['CI_APEXTEST_GLADE_HOME_ROOT']).is_relative_to(evidence))

    def test_failed_command_is_fail(self):
        with tempfile.TemporaryDirectory() as directory:
            r = runner.Runner(pathlib.Path(directory), 1, pathlib.Path(directory) / "scratch")
            r.command('bad', ['python3', '-c', 'import sys; print("error: sample"); sys.exit(7)'])
            self.assertEqual(r.results['bad'][0], 'FAIL')
            self.assertIn('error: sample', runner.first_failure(r.results['bad'][1]))

    def test_command_uses_gate_umask(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            r = runner.Runner(root, 1, root / "scratch")
            old = os.umask(0o077)
            try:
                r.command('umask', [sys.executable, '-c', 'import pathlib, sys; pathlib.Path(sys.argv[1]).touch()',
                                    str(root / 'artifact')])
            finally:
                os.umask(old)
            self.assertEqual(r.results['umask'][0], 'PASS')
            self.assertEqual((root / 'artifact').stat().st_mode & 0o777, 0o644)

    def capture_plan(self, root, statuses=None, browsers_missing=(), scratch=None):
        r = runner.Runner(root, 1, scratch or root / 'scratch')
        r.go = r.node = True
        r.browser_available = lambda package: package not in browsers_missing
        statuses = statuses or {}
        calls = {}
        def command(name, cmd, **kwargs):
            calls[name] = (cmd, kwargs)
            log = root / (name + '.log')
            log.write_text('fake pass\n')
            r.results[name] = (statuses.get(name, 'PASS'), log)
        def shell(name, script, **kwargs):
            command(name, script, **kwargs)
        r.command, r.shell = command, shell
        r.run()
        return calls

    def test_browser_setup_uses_candidate_lockfiles(self):
        with tempfile.TemporaryDirectory() as directory:
            calls = self.capture_plan(pathlib.Path(directory), {'playwright-runtime': 'FAIL'})
        for prefix, label in [('lwcruntime', 'runtime'), ('site', 'site')]:
            install = 'playwright-' + label
            npm = 'npm-ci-' + label
            self.assertEqual(calls[npm][0], ['npm', 'ci', '--include=dev', '--prefix', prefix])
            self.assertIn(install, calls)
            self.assertLess(list(calls).index(npm), list(calls).index(install))
            self.assertEqual(calls[install][0], [
                'scripts/ci-install-playwright.sh', './' + prefix + '/node_modules/.bin/playwright', 'install', 'chromium',
            ])
            self.assertIn((True, 'npm ci ' + label + ' did not pass', 'PASS'), calls[install][1]['prerequisites'])
        self.assertIn((False, 'Playwright Chromium for lwcruntime', 'FAIL'), calls['browser'][1]['prerequisites'])
        self.assertIn((True, 'Playwright Chromium for site', 'PASS'), calls['site'][1]['prerequisites'])

    def test_browser_setup_rejects_missing_executable_after_install(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            calls = self.capture_plan(root, browsers_missing=('lwcruntime',))
            self.assertIn('Playwright Chromium for lwcruntime is unavailable after install',
                          (root / 'playwright-runtime.log').read_text())
            self.assertIn((False, 'Playwright Chromium for lwcruntime', 'FAIL'), calls['browser'][1]['prerequisites'])

    def test_candidate_gate_clears_host_lwc_override(self):
        with tempfile.TemporaryDirectory() as directory, mock.patch.dict(os.environ, GLADE_LWC_DEPS_DIR='/stale-lwc'):
            r = runner.Runner(pathlib.Path(directory), 1, pathlib.Path(directory) / "scratch")
        self.assertEqual(r.env.get('GLADE_LWC_DEPS_DIR'), '')

    def test_package_commands_match_workflow_jobs(self):
        with tempfile.TemporaryDirectory() as directory:
            calls = self.capture_plan(pathlib.Path(directory))
        workflow = (ROOT / '.github/workflows/ci.yml').read_text()
        for job, workflow_job, lane in [('server-and-playground', 'server-and-playground', 'server-and-playground'), ('test-guard', 'test', 'repoguard'), ('test-remaining-go', 'test', 'remaining-go')]:
            match = re.search(r'(?ms)^  ' + re.escape(workflow_job) + r':\n(.*?)(?=^  [a-z0-9-]+:|\Z)', workflow)
            self.assertIsNotNone(match, workflow_job)
            self.assertIn('scripts/ci-go-test.sh lane ' + lane, match.group(1))
            self.assertEqual(calls[job][0], ['scripts/ci-go-test.sh', 'lane', lane])

    def test_remaining_go_command_routes_match_workflow(self):
        with tempfile.TemporaryDirectory() as directory:
            calls = self.capture_plan(pathlib.Path(directory))
        workflow = (ROOT / '.github/workflows/ci.yml').read_text()
        for local, job, argument in [
            ('vet', 'vet', 'local-release-lane vet'),
            ('node-integration', 'node-integration', 'node-integration'),
            ('sema-0', 'sema', 'sema-shard'),
            ('gladecli-0', 'gladecli', 'gladecli-shard'),
            ('vm-0', 'vm', 'vm-shard'),
            ('lwc-compile-0', 'lwc-vf', 'lwc-compile-shard'),
            ('visualforce-0', 'lwc-vf', 'visualforce-shard'),
        ]:
            block = re.search(r'(?ms)^  ' + re.escape(job) + r':\n(.*?)(?=^  [a-z0-9-]+:|\Z)', workflow)
            self.assertIsNotNone(block, job)
            self.assertIn('scripts/ci-go-test.sh ' + argument, block.group(1))
            self.assertEqual(calls[local][0][:len(argument.split()) + 1], ['scripts/ci-go-test.sh', *argument.split()])
        self.assertEqual(calls['apextest-dispatch'][0][0], 'scripts/apextest-shards.sh')
        helper = (ROOT / 'scripts/apextest-shards.sh').read_text()
        apex = re.search(r'(?ms)^  apextest:\n(.*?)(?=^  [a-z0-9-]+:|\Z)', workflow).group(1)
        self.assertIn('ci-go-test.sh apex-shard', apex)
        self.assertIn('"${repo_root}/scripts/ci-go-test.sh" apex-shard', helper)

    def test_workflow_lint_runs_gofmt(self):
        with tempfile.TemporaryDirectory() as directory:
            calls = self.capture_plan(pathlib.Path(directory))
        workflow = (ROOT / '.github/workflows/ci.yml').read_text()
        block = re.search(r'(?ms)^  workflow-lint:\n(.*?)(?=^  [a-z0-9-]+:|\Z)', workflow).group(1)
        self.assertIn('scripts/ci-gofmt.sh', block)
        self.assertIn('scripts/ci-gofmt.sh', ' '.join(calls['workflow-lint'][0]))

    def leak_scan_project(self, base):
        project = base / 'project'
        (project / 'scripts').mkdir(parents=True)
        shutil.copy(ROOT / 'scripts/leak-scan.sh', project / 'scripts/leak-scan.sh')
        shutil.copy(ROOT / 'scripts/leak-scan-expand-gzip.py', project / 'scripts/leak-scan-expand-gzip.py')
        env = {**os.environ, 'GIT_AUTHOR_NAME': 't', 'GIT_AUTHOR_EMAIL': 't@example.invalid',
               'GIT_COMMITTER_NAME': 't', 'GIT_COMMITTER_EMAIL': 't@example.invalid'}
        subprocess.run(['git', 'init', '-q'], cwd=project, check=True, capture_output=True, env=env)
        (project / 'README.md').write_text('base\n')
        subprocess.run(['git', 'add', '-A'], cwd=project, check=True, capture_output=True, env=env)
        subprocess.run(['git', 'commit', '-qm', 'base'], cwd=project, check=True, capture_output=True, env=env)
        return project

    def run_leak_scan_lane(self, project, line, denylist):
        # One commit holding the scanned line, then the lane's own command
        # against the fixture project. The denylist variable is removed from
        # the environment before each capture so a value set on the host
        # cannot choose the route; every case supplies a synthetic entry.
        env = {**os.environ, 'GIT_AUTHOR_NAME': 't', 'GIT_AUTHOR_EMAIL': 't@example.invalid',
               'GIT_COMMITTER_NAME': 't', 'GIT_COMMITTER_EMAIL': 't@example.invalid'}
        (project / 'docs').mkdir(exist_ok=True)
        (project / 'docs/notes.md').write_text(line)
        subprocess.run(['git', 'add', '-A'], cwd=project, check=True, capture_output=True, env=env)
        subprocess.run(['git', 'commit', '-qm', 'change'], cwd=project, check=True, capture_output=True, env=env)
        with tempfile.TemporaryDirectory() as directory:
            logs = pathlib.Path(directory)
            with mock.patch.dict(os.environ):
                os.environ.pop('LEAK_SCAN_DENYLIST', None)
                os.environ.pop('LEAK_SCAN_ALLOW_EMPTY_DENYLIST', None)
                os.environ.pop('LEAK_SCAN_RANGE', None)
                if denylist is not None:
                    os.environ['LEAK_SCAN_DENYLIST'] = denylist
                calls = self.capture_plan(logs)
            command, options = calls['leak-scan']
            r = runner.Runner(logs, 1, logs / "scratch")
            r.env.pop('LEAK_SCAN_DENYLIST', None)
            if denylist is not None:
                r.env['LEAK_SCAN_DENYLIST'] = denylist
            with mock.patch.object(runner, 'ROOT', project):
                r.command('leak-scan-check', command, **options)
            status, log = r.results['leak-scan-check']
            return status, options, log.read_text()

    def test_leak_scan_lane_warns_and_passes_without_denylist(self):
        with tempfile.TemporaryDirectory() as directory:
            project = self.leak_scan_project(pathlib.Path(directory))
            status, options, log = self.run_leak_scan_lane(project, 'plain documentation line\n', None)
            self.assertEqual(status, 'PASS', log)
            self.assertEqual(options['env'], {'LEAK_SCAN_ALLOW_EMPTY_DENYLIST': '1'})
            self.assertIn('leak-scan: WARNING denylist check skipped', log)
            self.assertIn('leak-scan: clean', log)

    def test_leak_scan_lane_enforces_a_set_denylist(self):
        with tempfile.TemporaryDirectory() as directory:
            project = self.leak_scan_project(pathlib.Path(directory))
            status, options, log = self.run_leak_scan_lane(project, 'plain documentation line\n', 'glade-synthetic-unmatched-entry')
            self.assertEqual(status, 'PASS', log)
            self.assertEqual(options['env'], {'LEAK_SCAN_ALLOW_EMPTY_DENYLIST': '0'})
            self.assertIn('1 denylist entries', log)
            self.assertNotIn('WARNING', log)
            status, options, log = self.run_leak_scan_lane(project, 'tested against glade-synthetic-matched-entry\n', 'glade-synthetic-matched-entry')
            self.assertEqual(status, 'FAIL', log)
            self.assertIn('file 1:1: denylist', log)
            self.assertNotIn('glade-synthetic-matched-entry', log)

    def test_cancel_shard_pool_stops_active_and_queued_work(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            (root / 'scripts').mkdir()
            worker = root / 'scripts/ci-go-test.sh'
            worker.write_text('#!/bin/bash\nsleep 60 &\necho "$!" > "$MARKER.child"\necho "$*" >> "$MARKER"\nwait\n')
            worker.chmod(0o755)
            shutil.copy(ROOT / 'go.mod', root / 'go.mod')
            harness = root / 'harness.py'
            harness.write_text('''import importlib.machinery, importlib.util, pathlib, sys
loader = importlib.machinery.SourceFileLoader('runner', sys.argv[1])
spec = importlib.util.spec_from_loader(loader.name, loader)
m = importlib.util.module_from_spec(spec); loader.exec_module(m)
m.ROOT = pathlib.Path(sys.argv[2])
r = m.Runner(m.ROOT, 1, m.ROOT / "scratch"); r.go = r.node = True
r.browser_available = lambda package: True
real = r.command
def command(name, cmd, **kw):
    if name.startswith('sema-'):
        return real(name, cmd, **kw)
    log = r.root / (name + '.log'); log.write_text('pass')
    r.results[name] = ('PASS', log)
r.command = command
r.run()
''')
            env = {**os.environ, 'MARKER': str(root / 'calls')}
            proc = subprocess.Popen([sys.executable, str(harness), str(ROOT / 'scripts/ci_local_all.py'), str(root)], env=env, start_new_session=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            try:
                self.wait_for(root / 'calls')
                proc.send_signal(signal.SIGINT)
                proc.wait(timeout=5)
                self.assertNotEqual(proc.returncode, 0)
                self.assertEqual((root / 'calls').read_text().splitlines(), ['sema-shard 0'])
                self.assert_process_stopped(root / 'calls.child')
            finally:
                try: os.killpg(proc.pid, signal.SIGKILL)
                except ProcessLookupError: pass
                if (root / 'calls.child').exists():
                    try: os.kill(int((root / 'calls.child').read_text()), signal.SIGKILL)
                    except ProcessLookupError: pass
                proc.wait()

    @staticmethod
    def wait_for(path):
        deadline = time.monotonic() + 10
        while not path.exists():
            if time.monotonic() > deadline:
                raise AssertionError(f'fixture did not start: {path}')
            time.sleep(0.05)

    def assert_process_stopped(self, path, timeout=5):
        self.wait_for(path)
        pid = int(path.read_text())
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            state = subprocess.run(['ps', '-o', 'stat=', '-p', str(pid)], capture_output=True, text=True).stdout.strip()
            if not state or state.startswith('Z'):
                return
            time.sleep(0.05)
        self.fail(f'child {pid} survived cancellation')

    @contextmanager
    def drained_terminal(self):
        """Yield a pty whose master side is read for as long as it is open.

        macOS holds a process that exits with unread terminal output, the
        Ctrl+C echo included, so an unread master leaves it unreapable.
        A failing body gets the terminal output on stderr.
        """
        master, slave = pty.openpty()
        output, closing = bytearray(), threading.Event()

        def drain():
            while not closing.is_set():
                if not select.select([master], [], [], 0.05)[0]:
                    continue
                try:
                    chunk = os.read(master, 4096)
                except OSError:
                    return
                if not chunk:
                    return
                output.extend(chunk)

        reader = threading.Thread(target=drain, daemon=True)
        reader.start()
        try:
            yield master, slave
        except BaseException:
            time.sleep(0.2)
            sys.stderr.write('terminal output:\n' + output.decode(errors='replace') + '\n')
            raise
        finally:
            closing.set()
            reader.join()
            os.close(master)
            os.close(slave)

    def test_apex_helper_terminal_interrupt_stops_both_shards(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            scripts = root / 'scripts'
            scripts.mkdir()
            dispatcher = scripts / 'apextest-shards.sh'
            shutil.copy(ROOT / 'scripts/apextest-shards.sh', dispatcher)
            worker = scripts / 'ci-go-test.sh'
            worker.write_text('#!/bin/sh\necho $$ > "$CI_APEXTEST_ARTIFACT_DIR/pid"\nexec /bin/sleep 60\n')
            worker.chmod(0o755)
            # Hold the first poll open so Ctrl+C reaches the terminal's foreground group.
            timer = scripts / 'sleep'
            timer.write_text('#!/bin/sh\nif [ "$1" = 0.05 ] && [ ! -f "$POLL" ]; then\n'
                             '  touch "$POLL"\n  exec /bin/sleep 10\nfi\nexec /bin/sleep "$@"\n')
            timer.chmod(0o755)
            env = {**os.environ, 'PATH': f"{scripts}:{os.environ['PATH']}", 'POLL': str(root / 'poll'),
                   'CI_APEXTEST_SHARDS': '2', 'GLADE_APEXTEST_SHARD_JOBS': '2'}

            def enter_terminal():
                os.setsid()
                fcntl.ioctl(0, termios.TIOCSCTTY, 0)

            with self.drained_terminal() as (master, slave):
                proc = subprocess.Popen(['bash', dispatcher, root / 'evidence'], env=env,
                                        stdin=slave, stdout=slave, stderr=slave, preexec_fn=enter_terminal)
                workers = [root / 'evidence' / f'shard-{i}' / 'pid' for i in range(2)]
                try:
                    for marker in [*workers, root / 'poll']:
                        self.wait_for(marker)
                    os.write(master, b'\x03')
                    self.assertEqual(proc.wait(timeout=6), 130)
                    for marker in workers:
                        self.assert_process_stopped(marker)
                finally:
                    for marker in workers:
                        if marker.exists():
                            try: os.kill(int(marker.read_text()), signal.SIGKILL)
                            except ProcessLookupError: pass
                    if proc.poll() is None:
                        proc.kill()
                        proc.wait()

    def test_apex_helper_term_stops_active_and_queued_shards(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            (root / 'scripts').mkdir()
            shutil.copy(ROOT / 'scripts/apextest-shards.sh', root / 'scripts/apextest-shards.sh')
            worker = root / 'scripts/ci-go-test.sh'
            worker.write_text('#!/bin/bash\nsleep 60 &\necho "$!" > "$MARKER.child"\necho "$*" >> "$MARKER"\nwait\n')
            worker.chmod(0o755)
            env = {**os.environ, 'MARKER': str(root / 'calls'), 'CI_APEXTEST_SHARDS': '12', 'GLADE_APEXTEST_SHARD_JOBS': '1'}
            proc = subprocess.Popen(['bash', str(root / 'scripts/apextest-shards.sh'), str(root / 'evidence')], env=env, start_new_session=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            try:
                self.wait_for(root / 'calls')
                proc.terminate()
                proc.wait(timeout=5)
                self.assertNotEqual(proc.returncode, 0)
                self.assertEqual((root / 'calls').read_text().splitlines(), ['apex-shard 0'])
                self.assert_process_stopped(root / 'calls.child')
            finally:
                try: os.killpg(proc.pid, signal.SIGKILL)
                except ProcessLookupError: pass
                if (root / 'calls.child').exists():
                    try: os.kill(int((root / 'calls.child').read_text()), signal.SIGKILL)
                    except ProcessLookupError: pass
                proc.wait()

    def test_apex_helper_timeout_stops_foreground_descendants(self):
        if not (shutil.which('gtimeout') or shutil.which('timeout')):
            self.skipTest('timeout executable is not installed')
        for count in (2, 6, 12):
            with self.subTest(shards=count), tempfile.TemporaryDirectory() as directory:
                root = pathlib.Path(directory)
                (root / 'scripts').mkdir()
                shutil.copy(ROOT / 'scripts/apextest-shards.sh', root / 'scripts/apextest-shards.sh')
                worker = root / 'scripts/ci-go-test.sh'
                worker.write_text('#!/bin/bash\nif [[ "$1" == apex-shard && "$2" == 0 ]]; then\n  bash -c \'echo "$$" > "$MARKER"; exec sleep 60\'\nfi\n')
                worker.chmod(0o755)
                env = {**os.environ, 'MARKER': str(root / 'child'), 'CI_APEXTEST_SHARDS': str(count), 'GLADE_APEXTEST_SHARD_JOBS': '1', 'GLADE_APEXTEST_SHARD_TIMEOUT_SECONDS': '1'}
                proc = subprocess.Popen(['bash', str(root / 'scripts/apextest-shards.sh'), str(root / 'evidence')], env=env, start_new_session=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
                try:
                    self.wait_for(root / 'child')
                    proc.wait(timeout=10)
                    self.assertNotEqual(proc.returncode, 0)
                    self.assert_process_stopped(root / 'child')
                finally:
                    try: os.killpg(proc.pid, signal.SIGKILL)
                    except ProcessLookupError: pass
                    if (root / 'child').exists():
                        try: os.kill(int((root / 'child').read_text()), signal.SIGKILL)
                        except ProcessLookupError: pass
                    proc.wait()

    def test_apex_helper_timeout_stops_json_worker_with_unreaped_child(self):
        self.run_apex_timeout_fixture(startup_delay=2)

    def test_apex_helper_timeout_stops_json_worker_when_discovery_outlives_grace(self):
        # Cleanup that outlasts kill-after must hold the shard slot.
        self.run_apex_timeout_fixture(discovery='slow')

    def test_apex_helper_timeout_stops_json_worker_when_discovery_blocks(self):
        self.run_apex_timeout_fixture(discovery='blocked')

    def test_apex_helper_term_waits_for_detached_json_worker_when_discovery_blocks(self):
        self.run_apex_timeout_fixture(discovery='blocked', terminate=True)

    def test_apex_helper_stops_json_worker_when_shard_wrapper_is_killed(self):
        self.run_apex_timeout_fixture(kill_wrapper=True)

    def test_apex_helper_group_term_after_shard_wrapper_exits(self):
        self.run_apex_timeout_fixture(kill_wrapper=True, terminate=True)

    def test_apex_helper_cleans_killed_shard_while_sibling_is_active(self):
        for failed_shard in (0, 1):
            with self.subTest(failed_shard=failed_shard):
                self.run_apex_timeout_fixture(kill_wrapper=True, active_sibling=True,
                                              failed_shard=failed_shard)

    @staticmethod
    def gnu_timeout():
        # The fixture fires the timeout with SIGALRM while its duration is 0.
        # GNU timeout honors that; uutils timeout ignores it and never expires.
        for name in ('gtimeout', 'gnutimeout', 'timeout'):
            path = shutil.which(name)
            if not path:
                continue
            version = subprocess.run([path, '--version'], capture_output=True, text=True).stdout
            if 'GNU coreutils' in version:
                return path
        return None

    def run_apex_timeout_fixture(self, discovery=None, terminate=False, kill_wrapper=False,
                                 active_sibling=False, failed_shard=0, startup_delay=0):
        real_timeout = self.gnu_timeout()
        if not real_timeout:
            self.skipTest('GNU timeout executable is not installed')
        real_pgrep = shutil.which('pgrep')
        if discovery == 'slow' and not real_pgrep:
            self.skipTest('pgrep is not installed')
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            evidence = root / 'evidence'
            marker = root / 'worker.pid'
            discovery_marker = root / 'discovery.pid'
            wrapper_marker = root / 'wrapper.pid'
            sibling_marker = root / 'sibling.pid'
            release_sibling = root / 'release-sibling'
            package = 'github.com/glade-sh/glade/internal/apextest'
            fake_go = root / 'go'
            fake_go.write_text(fr"""#!/usr/bin/env python3
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import time

shard_dir = Path(os.environ['CI_APEXTEST_ARTIFACT_DIR'])
active_sibling = os.environ['ACTIVE_SIBLING'] == '1'
if '-list' in sys.argv:
    if shard_dir.name == 'shard-' + os.environ['FAILED_SHARD']:
        # Model shard setup taking longer than the fixture's one-second timeout.
        time.sleep({startup_delay})
    if shard_dir.name == 'shard-1' and not active_sibling:
        pid = Path(os.environ['MARKER']).read_text()
        state = subprocess.run(['ps', '-o', 'stat=', '-p', pid],
                               capture_output=True, text=True).stdout.strip()
        (shard_dir / 'previous-worker-state').write_text(state)
    print('TestAlpha\nTestBeta\nok  \t{package}')
    sys.exit(0)
if shard_dir.name != 'shard-' + os.environ['FAILED_SHARD']:
    if active_sibling:
        Path(os.environ['SIBLING_MARKER']).write_text(str(os.getpid()))
        while not Path(os.environ['RELEASE_SIBLING']).exists():
            time.sleep(0.05)
        test = 'TestAlpha' if shard_dir.name == 'shard-0' else 'TestBeta'
        print(json.dumps(dict(Action='run', Package='{package}', Test=test)))
        print(json.dumps(dict(Action='pass', Package='{package}', Test=test)))
        print(json.dumps(dict(Action='pass', Package='{package}')))
        sys.exit(0)
    sys.exit(1)
child = subprocess.Popen(['sleep', '60'])
marker = Path(os.environ['MARKER'])
marker.with_suffix('.child').write_text(str(child.pid))
marker.with_suffix('.tmp').write_text(str(os.getpid()))
marker.with_suffix('.tmp').replace(marker)
if timeout_pid := os.environ.get('FIXTURE_TIMEOUT_PID'):
    os.kill(int(timeout_pid), signal.SIGALRM)
# Leave the child unreaped after cancellation kills it.
time.sleep(60)
""")
            fake_go.chmod(0o755)
            planner = root / 'planner'
            plan = {'version': 1, 'package': package, 'historyUsed': False, 'shards': [
                {'index': index, 'tests': [name], 'estimatedDurationMillis': 0, 'regex': f'^(?:{name})$'}
                for index, name in enumerate(('TestAlpha', 'TestBeta'))
            ]}
            planner.write_text(f"#!/bin/bash\nprintf '%s\\n' {shlex.quote(json.dumps(plan))}\n")
            planner.chmod(0o755)
            pgrep = root / 'pgrep'
            if discovery == 'slow':
                pgrep.write_text(f"#!/bin/sh\nsleep 1.3\nexec {shlex.quote(real_pgrep)} \"$@\"\n")
                pgrep.chmod(0o755)
            if discovery == 'blocked':
                pgrep.write_text(f'''#!{sys.executable}
import os
from pathlib import Path
import signal

Path({str(discovery_marker)!r}).write_text(str(os.getpid()))
signal.pause()
''')
                pgrep.chmod(0o755)
            env = {
                **os.environ, 'PATH': f"{root}:{os.environ['PATH']}", 'MARKER': str(marker),
                'CI_TEST_BIN_DIR': '', 'CI_TESTLOG_RENDERER': '/bin/true', 'CI_SHARD_PLANNER': str(planner),
                'CI_APEXTEST_SHARDS': '2', 'GLADE_APEXTEST_SHARD_JOBS': '2' if active_sibling else '1',
                'ACTIVE_SIBLING': '1' if active_sibling else '0', 'FAILED_SHARD': str(failed_shard),
                'SIBLING_MARKER': str(sibling_marker), 'RELEASE_SIBLING': str(release_sibling),
                'GLADE_APEXTEST_SHARD_TIMEOUT_SECONDS': '60' if terminate or kill_wrapper else '1',
            }
            if not (terminate or kill_wrapper):
                # Signal the real timeout at readiness. Slow or blocked discovery
                # keeps the dispatcher's one-second kill-after so the wrapper is
                # killed mid-cleanup. The plain case checks that the wrapper's own
                # TERM cleanup stops the worker, so a loaded host must not turn
                # that into a race with the one-second grace. The duration must be
                # nonzero: uutils timeout (Ubuntu 26.04) treats 0 as a plain wait
                # with SIGALRM blocked, so the readiness signal would never fire.
                kill_after = '"$1"' if discovery else '--kill-after=10s'
                timeout = root / 'gtimeout'
                timeout.write_text(
                    f'#!/bin/bash\nexport FIXTURE_TIMEOUT_PID=$$\n'
                    f'exec {shlex.quote(real_timeout)} {kill_after} 3600 "${{@:3}}"\n'
                )
                timeout.chmod(0o755)
            if kill_wrapper:
                bash_env = root / 'capture-wrapper.sh'
                bash_env.write_text('''if [[ "$0" == */ci-go-test.sh && "$*" == "apex-shard $FAILED_SHARD" ]]; then
    printf '%s\\n' "$$" > "$WRAPPER_MARKER"
fi
''')
                env.update(BASH_ENV=str(bash_env), WRAPPER_MARKER=str(wrapper_marker))
            command = ['bash', ROOT / 'scripts/apextest-shards.sh', evidence]
            try:
                if terminate or kill_wrapper:
                    with (root / 'dispatcher.log').open('w') as log:
                        proc = subprocess.Popen(command, env=env, stdout=log, stderr=log, start_new_session=True)
                        try:
                            self.wait_for(marker)
                            if kill_wrapper:
                                self.wait_for(wrapper_marker)
                                if active_sibling:
                                    self.wait_for(sibling_marker)
                                os.kill(int(wrapper_marker.read_text()), signal.SIGKILL)
                                if terminate:
                                    # The dispatcher records the exit after starting the drain watchdog.
                                    self.wait_for(evidence / f'shard-{failed_shard}' / 'exit-status.txt')
                                    os.killpg(proc.pid, signal.SIGTERM)
                                if active_sibling:
                                    try:
                                        self.assert_process_stopped(marker, timeout=18)
                                        self.assert_process_stopped(marker.with_suffix('.child'))
                                        self.assertIsNone(proc.poll())
                                    finally:
                                        release_sibling.touch()
                            else:
                                proc.terminate()
                            rc = proc.wait(timeout=APEX_DISPATCHER_HANG_SECONDS)
                            state = subprocess.run(['ps', '-o', 'stat=', '-p', marker.read_text()],
                                                   capture_output=True, text=True).stdout.strip()
                        finally:
                            if active_sibling and proc.poll() is None:
                                proc.terminate()
                                try:
                                    proc.wait(timeout=22)
                                except subprocess.TimeoutExpired:
                                    pass
                            if proc.poll() is None:
                                proc.kill()
                                proc.wait()
                    self.assertEqual(rc, 143 if terminate else 1, (root / 'dispatcher.log').read_text())
                    self.assertTrue(not state or state.startswith('Z'),
                                    f'dispatcher exited while the JSON worker was {state}')
                    if kill_wrapper:
                        status = (evidence / f'shard-{failed_shard}' / 'exit-status.txt').read_text().strip()
                        self.assertEqual(status, '137')
                        self.assert_process_stopped(marker.with_suffix('.child'))
                        if active_sibling:
                            sibling_status = (evidence / f'shard-{1 - failed_shard}' /
                                              'exit-status.txt').read_text().strip()
                            self.assertEqual(sibling_status, '0')
                    else:
                        self.assertFalse((evidence / 'shard-1').exists())
                        self.assert_process_stopped(discovery_marker)
                    return

                result = subprocess.run(command, env=env, capture_output=True, text=True,
                                        timeout=APEX_DISPATCHER_HANG_SECONDS)
                self.assertEqual(result.returncode, 1, result.stderr)
                self.assertTrue(marker.is_file(), 'JSON worker did not publish its PID before timeout')
                status = (evidence / 'shard-0' / 'exit-status.txt').read_text().strip()
                state = subprocess.run(['ps', '-o', 'stat=', '-p', marker.read_text()],
                                       capture_output=True, text=True).stdout.strip()
                # Slow or blocked discovery outlasts the wrapper's kill-after.
                self.assertEqual(status, '137' if discovery else '124',
                                 f'JSON worker state after timeout: {state or "gone"}')
                previous_state = (evidence / 'shard-1' / 'previous-worker-state').read_text()
                self.assertTrue(not previous_state or previous_state.startswith('Z'),
                                f'shard 1 started while shard 0 worker was {previous_state}')
                self.assert_process_stopped(marker)
                if discovery == 'blocked':
                    self.assert_process_stopped(discovery_marker)
            finally:
                for process_marker in (marker, marker.with_suffix('.child'), discovery_marker, sibling_marker):
                    if process_marker.exists() and (pid := process_marker.read_text()):
                        try: os.kill(int(pid), signal.SIGKILL)
                        except ProcessLookupError: pass

    def test_cancellation_kills_separate_group_after_reap_budget_expires(self):
        self.run_separate_group_cancellation(discovery_delay=None)

    def test_cancellation_kills_separate_group_with_slow_discovery(self):
        self.run_separate_group_cancellation(discovery_delay='0.65')

    def test_cancellation_kills_separate_session_when_discovery_exceeds_deadline(self):
        self.run_separate_group_cancellation(discovery_delay='11')

    def test_cancellation_kills_separate_session_when_pgrep_fails(self):
        self.run_separate_group_cancellation(discovery_delay=None, discovery_failure=2)

    def run_separate_group_cancellation(self, discovery_delay, discovery_failure=None):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            env = os.environ.copy()
            if discovery_delay or discovery_failure:
                if discovery_failure:
                    body = f'exit {discovery_failure}'
                else:
                    real_pgrep = shutil.which('pgrep')
                    if not real_pgrep:
                        self.skipTest('pgrep is not installed')
                    body = f'sleep {discovery_delay}\nexec {shlex.quote(real_pgrep)} "$@"'
                pgrep = root / 'pgrep'
                pgrep.write_text(f'#!/bin/sh\n{body}\n')
                pgrep.chmod(0o755)
                env['PATH'] = f"{root}:{env['PATH']}"
            worker = root / 'worker.py'
            worker.write_text('''import os
from pathlib import Path
import time

root = Path(__file__).parent
(root / 'worker.pid').write_text(str(os.getpid()))
if os.fork() == 0:
    if os.fork() == 0:
        time.sleep(60)
        os._exit(0)
    # Keep the first branch's killed child unreaped until the budget expires.
    (root / 'unreaped.ready').touch()
    time.sleep(60)
    os._exit(0)
while not (root / 'unreaped.ready').exists():
    time.sleep(0.01)
if os.fork() == 0:
    os.setsid()
    (root / 'separate.pid').write_text(str(os.getpid()))
    (root / 'ready').touch()
time.sleep(60)
''')
            command = [
                'bash', '-c', 'source "$1"; run_with_heartbeat fixture "$2" "$3"',
                'signal-fixture', ROOT / 'scripts/ci-go-test.sh', sys.executable, worker,
            ]
            proc = subprocess.Popen(command, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            try:
                self.wait_for(root / 'ready')
                proc.terminate()
                self.assertEqual(proc.wait(timeout=15 if discovery_delay else 5), 143)
                self.assert_process_stopped(root / 'separate.pid')
            finally:
                if proc.poll() is None:
                    proc.kill()
                proc.wait()
                for name in ('worker.pid', 'separate.pid'):
                    marker = root / name
                    if marker.exists() and (pid := marker.read_text()):
                        try: os.killpg(int(pid), signal.SIGKILL)
                        except ProcessLookupError: pass

    @unittest.skipUnless(sys.platform == 'linux', 'requires Linux child subreaping')
    def test_cancellation_reaps_cleanup_timers(self):
        import ctypes

        # Adopt any orphaned timer so the test can detect and reap it even on
        # hosts where PID 1 normally reaps orphans immediately.
        libc = ctypes.CDLL(None, use_errno=True)
        previous = ctypes.c_int()
        self.assertEqual(libc.prctl(37, ctypes.byref(previous), 0, 0, 0), 0)  # PR_GET_CHILD_SUBREAPER
        self.assertEqual(libc.prctl(36, 1, 0, 0, 0), 0)  # PR_SET_CHILD_SUBREAPER
        try:
            with tempfile.TemporaryDirectory() as directory:
                root = pathlib.Path(directory)
                timer_pids = root / 'timers'
                sleep = root / 'sleep'
                sleep.write_text(f'''#!{sys.executable}
import os
import signal
import sys
import time

if sys.argv[1] not in ('0.25', '0.5'):
    os.execv('/bin/sleep', ['/bin/sleep', *sys.argv[1:]])

def on_term(*_):
    # Keep running long enough for an early wrapper exit to orphan the timer.
    time.sleep(1)
    sys.exit(0)

signal.signal(signal.SIGTERM, on_term)
with open(os.environ['TIMER_PIDS'], 'a') as markers:
    print(os.getpid(), file=markers)
if sys.argv[1] == '0.25':
    open(os.environ['REAP_READY'], 'w').close()
time.sleep(60)
''')
                sleep.chmod(0o755)
                pgrep = root / 'pgrep'
                real_pgrep = shutil.which('pgrep')
                if not real_pgrep:
                    self.skipTest('pgrep is not installed')
                pgrep.write_text(f'''#!/bin/sh
while [ ! -f "$REAP_READY" ]; do /bin/sleep 0.01; done
/bin/sleep 0.05
exec {shlex.quote(real_pgrep)} "$@"
''')
                pgrep.chmod(0o755)
                env = {**os.environ, 'PATH': f"{root}:{os.environ['PATH']}",
                       'TIMER_PIDS': str(timer_pids), 'REAP_READY': str(root / 'reap-ready')}
                command = [
                    'bash', '-c', 'source "$1"; run_with_heartbeat fixture bash -c \'touch "$1"; exec /bin/sleep 60\' bash "$2"',
                    'signal-fixture', ROOT / 'scripts/ci-go-test.sh', str(root / 'ready'),
                ]
                proc = subprocess.Popen(command, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
                try:
                    self.wait_for(root / 'ready')
                    proc.terminate()
                    self.assertEqual(proc.wait(timeout=5), 143)
                    self.assertTrue(timer_pids.exists(), 'fixture did not observe a cleanup timer')
                finally:
                    if proc.poll() is None:
                        proc.kill()
                        proc.wait()
                remaining = []
                for pid in map(int, timer_pids.read_text().splitlines()):
                    try:
                        os.kill(pid, signal.SIGKILL)
                    except ProcessLookupError:
                        continue
                    remaining.append(pid)
                    try:
                        os.waitpid(pid, 0)
                    except ChildProcessError:
                        pass
                self.assertEqual(remaining, [], 'cancellation left cleanup timers behind')
        finally:
            libc.prctl(36, previous.value, 0, 0, 0)

    def test_cancellation_kills_term_resistant_child_after_leader_exit(self):
        child = "import os,signal,time; signal.signal(signal.SIGTERM,signal.SIG_IGN); open(os.environ['MARKER'],'w').write(str(os.getpid())); time.sleep(60)"
        for route in ('runner', 'helper-term', 'helper-timeout'):
            if route == 'helper-timeout' and not (shutil.which('gtimeout') or shutil.which('timeout')):
                continue
            with self.subTest(route=route), tempfile.TemporaryDirectory() as directory:
                root = pathlib.Path(directory)
                (root / 'scripts').mkdir()
                worker = root / 'scripts/ci-go-test.sh'
                worker.write_text('#!/bin/bash\nif [[ "$1" == apex-shard && "$2" != 0 ]]; then exit 0; fi\n' + shlex.quote(sys.executable) + ' -c ' + shlex.quote(child) + ' &\nwait\n')
                worker.chmod(0o755)
                env = {**os.environ, 'MARKER': str(root / 'child'), 'CI_APEXTEST_SHARDS': '12', 'GLADE_APEXTEST_SHARD_JOBS': '1', 'GLADE_APEXTEST_SHARD_TIMEOUT_SECONDS': '1'}
                if route == 'runner':
                    shutil.copy(ROOT / 'go.mod', root / 'go.mod')
                    harness = root / 'harness.py'
                    harness.write_text('''import importlib.machinery,importlib.util,pathlib,sys
loader=importlib.machinery.SourceFileLoader('runner',sys.argv[1]); spec=importlib.util.spec_from_loader(loader.name,loader)
m=importlib.util.module_from_spec(spec); loader.exec_module(m); m.ROOT=pathlib.Path(sys.argv[2])
r=m.Runner(m.ROOT, 1, m.ROOT / "scratch")
try: r.command('test',['scripts/ci-go-test.sh'])
except KeyboardInterrupt: sys.exit(130)
''')
                    command = [sys.executable, str(harness), str(ROOT / 'scripts/ci_local_all.py'), str(root)]
                else:
                    shutil.copy(ROOT / 'scripts/apextest-shards.sh', root / 'scripts/apextest-shards.sh')
                    command = ['bash', str(root / 'scripts/apextest-shards.sh'), str(root / 'evidence')]
                proc = subprocess.Popen(command, env=env, start_new_session=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
                try:
                    self.wait_for(root / 'child')
                    if route != 'helper-timeout':
                        proc.send_signal(signal.SIGINT if route == 'runner' else signal.SIGTERM)
                    proc.wait(timeout=15)
                    self.assertNotEqual(proc.returncode, 0)
                    self.assert_process_stopped(root / 'child')
                finally:
                    try: os.killpg(proc.pid, signal.SIGKILL)
                    except ProcessLookupError: pass
                    if (root / 'child').exists():
                        try: os.kill(int((root / 'child').read_text()), signal.SIGKILL)
                        except ProcessLookupError: pass
                    proc.wait()

    def test_runner_cancel_kills_worker_group_when_ps_fails(self):
        import threading

        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            local = runner.Runner(root, 1, root / "scratch")
            local.CANCEL_GRACE_SECONDS = 0.1
            ps = root / 'ps'
            ps.write_text('#!/bin/sh\nexit 1\n')
            ps.chmod(0o755)
            worker = """import signal
import subprocess
import sys
from pathlib import Path
signal.signal(signal.SIGTERM, signal.SIG_IGN)
child = subprocess.Popen(['sleep', '60'])
Path(sys.argv[1]).write_text(str(child.pid))
signal.pause()
"""
            marker = root / 'child.pid'
            process = subprocess.Popen([sys.executable, '-c', worker, marker],
                                       start_new_session=True)
            local.processes.add(process)
            cancellation = threading.Thread(target=local.cancel)
            try:
                self.wait_for(marker)
                with mock.patch.dict(os.environ, PATH=f"{root}:{os.environ['PATH']}"):
                    cancellation.start()
                    cancellation.join(timeout=5)
                    self.assertFalse(cancellation.is_alive(), 'cancel hung after ps failed')
                self.assertEqual(process.returncode, -signal.SIGKILL)
                self.assert_process_stopped(marker)
            finally:
                try: os.killpg(process.pid, signal.SIGKILL)
                except ProcessLookupError: pass
                process.wait(timeout=5)
                if cancellation.ident is not None:
                    cancellation.join(timeout=5)

    def test_procfs_session_members_from_stat(self):
        with tempfile.TemporaryDirectory() as directory:
            proc = pathlib.Path(directory)
            for pid, stat in {
                101: b'101 (worker ) name) S 1 51 70 0 -1\n',
                102: b'102 (defunct) Z 1 52 70 0 -1\n',
                103: b'103 (other session) R 1 70 53 0 -1\n',
            }.items():
                entry = proc / str(pid)
                entry.mkdir()
                (entry / 'stat').write_bytes(stat)
            (proc / '104').mkdir()  # The stat file is unavailable.
            (proc / 'self').mkdir()
            with (mock.patch.object(os, 'getpid', return_value=99),
                  mock.patch.object(os, 'getsid', return_value=70) as getsid):
                members = runner.Runner.procfs_session_members(70, 5, proc.iterdir)
            self.assertCountEqual(members, [101, 104])
            getsid.assert_called_once_with(104)

    def test_ps_session_members_from_pid_stat_columns(self):
        listing = '  101  S+\n  102  ZN\n\n  103  R\n  104  Ss\n'
        read = mock.Mock(return_value=subprocess.CompletedProcess([], 0, stdout=listing))
        with (mock.patch.object(os, 'getpid', return_value=99),
              mock.patch.object(os, 'getsid', side_effect={101: 70, 103: 53, 104: 70}.__getitem__)):
            self.assertEqual(runner.Runner.session_members(70, 5, read), [101, 104])
        read.assert_called_once_with(['ps', '-A', '-o', 'pid=,stat='], 5)

    def test_pgrep_session_members_from_pid_list(self):
        read = mock.Mock(return_value=subprocess.CompletedProcess([], 0, stdout='101\n  103\n104\n'))
        with (mock.patch.object(os, 'getpid', return_value=99),
              mock.patch.object(os, 'getsid', side_effect={101: 70, 103: 53, 104: 70}.__getitem__)):
            self.assertEqual(runner.Runner.pgrep_session_members(70, 5, read), [101, 104])
        read.assert_called_once_with(['pgrep', '.*'], 5)
        read.return_value = subprocess.CompletedProcess([], 1, stdout='')
        self.assertEqual(runner.Runner.pgrep_session_members(70, 5, read), [])
        read.return_value = subprocess.CompletedProcess([], 2, stdout='')
        with self.assertRaises(subprocess.CalledProcessError):
            runner.Runner.pgrep_session_members(70, 5, read)

    @unittest.skipUnless(sys.platform == 'linux', 'requires procfs')
    def test_runner_finds_session_worker_when_proc_stat_is_unreadable(self):
        with subprocess.Popen(['sleep', '60'], start_new_session=True) as worker:
            try:
                with mock.patch.object(pathlib.Path, 'read_bytes', side_effect=PermissionError):
                    self.assertEqual(runner.Runner.fallback_session_members(worker.pid, 5), [worker.pid])
            finally:
                worker.kill()

    @contextmanager
    def runner_session_workers(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            local = runner.Runner(root, 1, root / "scratch")
            leader = """
import os
from pathlib import Path
import signal
import sys
import time

for name in ('original', 'separate'):
    if os.fork() == 0:
        if name == 'separate':
            os.setpgid(0, 0)
        signal.signal(signal.SIGTERM, signal.SIG_IGN)
        marker = Path(sys.argv[1]) / name
        temporary = marker.with_suffix('.tmp')
        temporary.write_text(str(os.getpid()))
        temporary.replace(marker)
        time.sleep(60)
        sys.exit(0)
signal.pause()
"""
            process = subprocess.Popen([sys.executable, '-c', leader, root],
                                       start_new_session=True)
            local.processes.add(process)
            original = root / 'original'
            separate = root / 'separate'
            try:
                self.wait_for(original)
                self.wait_for(separate)
                original_pid = int(original.read_text())
                separate_pid = int(separate.read_text())
                self.assertEqual(os.getpgid(original_pid), process.pid)
                self.assertEqual(os.getsid(separate_pid), process.pid)
                self.assertEqual(os.getpgid(separate_pid), separate_pid)
                yield local, original, separate
            finally:
                for pid in runner.Runner.session_members(process.pid, 5):
                    try:
                        os.kill(pid, signal.SIGKILL)
                    except ProcessLookupError:
                        pass
                process.wait(timeout=5)

    @unittest.skipUnless(sys.platform == 'linux', 'requires procfs')
    def test_runner_cancel_kills_separate_worker_when_getsid_is_denied(self):
        with self.runner_session_workers() as (local, _, separate):
            pid = int(separate.read_text())
            with (mock.patch.object(local, 'session_members', side_effect=FileNotFoundError),
                  mock.patch.object(os, 'getsid', side_effect=PermissionError)):
                local.cancel()
            state = subprocess.run(['ps', '-o', 'stat=', '-p', str(pid)],
                                   capture_output=True, text=True).stdout.strip()
            self.assertTrue(not state or state.startswith('Z'),
                            f'worker was {state} when cancellation returned')

    @unittest.skipUnless(sys.platform == 'linux', 'requires procfs')
    def test_runner_excludes_pid_when_proc_stat_disagrees_with_getsid(self):
        pid = os.getpid() + 1
        sid = pid + 1
        entry = pathlib.Path('/proc') / str(pid)
        stat = f'{pid} (worker ) name) S 1 {pid} {pid}'.encode()
        with (mock.patch.object(pathlib.Path, 'iterdir', return_value=[entry]),
              mock.patch.object(pathlib.Path, 'read_bytes', return_value=stat),
              mock.patch.object(os, 'getsid', return_value=sid)):
            self.assertEqual(runner.Runner.fallback_session_members(sid, 5), [])

    @unittest.skipUnless(sys.platform == 'linux', 'requires procfs')
    def test_runner_cancel_kills_original_group_after_partial_proc_scan(self):
        with self.runner_session_workers() as (local, original, separate):
            with mock.patch.object(runner, 'time', wraps=time) as clock:
                clock.monotonic.return_value = 0

                def proc_entries():
                    yield pathlib.Path('/proc') / separate.read_text()
                    clock.monotonic.return_value = 6
                    yield pathlib.Path('/proc') / original.read_text()

                with (mock.patch.object(local, 'session_members', side_effect=OSError),
                      mock.patch.object(pathlib.Path, 'iterdir', return_value=proc_entries())):
                    local.cancel()
            for marker in (separate, original):
                with self.subTest(worker=marker.name):
                    self.assert_process_stopped(marker, timeout=1)

    @unittest.skipUnless(sys.platform == 'linux', 'requires procfs')
    def test_runner_cancel_continues_after_worker_signal_is_denied(self):
        with self.runner_session_workers() as (local, original, separate):
            original_entry = pathlib.Path('/proc') / original.read_text()
            separate_entry = pathlib.Path('/proc') / separate.read_text()
            read_bytes = pathlib.Path.read_bytes
            kill = os.kill

            def read_stat(path):
                if path == original_entry / 'stat':
                    raise PermissionError
                return read_bytes(path)

            with mock.patch.object(runner, 'time', wraps=time) as clock:
                clock.monotonic.return_value = 0

                def signal_worker(pid, sig):
                    if pid == int(original_entry.name):
                        raise PermissionError
                    kill(pid, sig)
                    # End the sweep once it has signaled the later worker.
                    clock.monotonic.return_value = 6

                with (mock.patch.object(local, 'session_members', side_effect=OSError),
                      mock.patch.object(pathlib.Path, 'iterdir', return_value=[original_entry, separate_entry]),
                      mock.patch.object(pathlib.Path, 'read_bytes', autospec=True, side_effect=read_stat),
                      mock.patch.object(os, 'kill', side_effect=signal_worker)):
                    local.cancel()
            self.assert_process_stopped(separate, timeout=1)

    def test_runner_cancel_kills_original_group_when_both_listings_fail(self):
        with self.runner_session_workers() as (local, original, _):
            with (mock.patch.object(local, 'session_members', side_effect=FileNotFoundError),
                  mock.patch.object(local, 'fallback_session_members', side_effect=PermissionError)):
                local.cancel()
            self.assert_process_stopped(original, timeout=1)

    def test_runner_cancel_rescans_session_after_ps_fails(self):
        with self.runner_session_workers() as (local, original, separate):
            discover = local.fallback_session_members
            original_pid = int(original.read_text())
            separate_pid = int(separate.read_text())
            first_scan = True

            def scan(sid, timeout):
                nonlocal first_scan
                members = discover(sid, timeout)
                if first_scan:
                    first_scan = False
                    self.assertIn(original_pid, members)
                    # Model a worker forked just after the first snapshot.
                    return [pid for pid in members if pid != separate_pid]
                return members

            with (mock.patch.object(local, 'session_members', side_effect=FileNotFoundError),
                  mock.patch.object(local, 'fallback_session_members', side_effect=scan)):
                local.cancel()
            self.assert_process_stopped(original, timeout=1)
            self.assert_process_stopped(separate, timeout=1)

    def test_runner_cancel_kills_separate_worker_when_ps_fails(self):
        self.run_runner_cancel_failed_ps_fixture('exit 1')

    def test_runner_cancel_kills_separate_worker_when_ps_hangs(self):
        self.run_runner_cancel_failed_ps_fixture('exec sleep 60')

    def run_runner_cancel_failed_ps_fixture(self, ps_command):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            local = runner.Runner(root, 1, root / "scratch")
            ps = root / 'ps'
            ps.write_text(f'#!/bin/sh\n{ps_command}\n')
            ps.chmod(0o755)
            marker = root / 'worker.pid'
            worker = "import os,sys,time; open(sys.argv[1],'w').write(str(os.getpid())); time.sleep(60)"
            command = [
                'bash', '-c', 'source "$1"; run_with_heartbeat fixture "$2" -c "$3" "$4"',
                'cancel-fixture', str(ROOT / 'scripts/ci-go-test.sh'), sys.executable, worker, str(marker),
            ]
            process = subprocess.Popen(command, start_new_session=True,
                                       stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            local.processes.add(process)
            try:
                self.wait_for(marker)
                worker_pid = int(marker.read_text())
                self.assertEqual(os.getsid(worker_pid), process.pid)
                self.assertNotEqual(os.getpgid(worker_pid), process.pid)
                process.kill()
                self.assertEqual(process.wait(timeout=5), -signal.SIGKILL)
                with mock.patch.dict(os.environ, PATH=f"{root}:{os.environ['PATH']}"):
                    local.cancel()
                state = subprocess.run(['ps', '-o', 'stat=', '-p', str(worker_pid)],
                                       capture_output=True, text=True).stdout.strip()
                self.assertTrue(not state or state.startswith('Z'),
                                f'worker was {state} when cancellation returned')
            finally:
                for pid in runner.Runner.session_members(process.pid, 5):
                    try:
                        os.kill(pid, signal.SIGKILL)
                    except ProcessLookupError:
                        pass
                process.wait(timeout=5)

    def test_runner_cancel_stops_wrapper_workers_when_discovery_blocks(self):
        self.run_runner_cancel_wrapper_fixture(suspend=False)

    def test_runner_cancel_stops_wrapper_workers_when_wrapper_is_suspended(self):
        self.run_runner_cancel_wrapper_fixture(suspend=True)

    def run_runner_cancel_wrapper_fixture(self, suspend):
        import threading
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            marker = root / 'worker.pid'
            discovery_marker = root / 'discovery.pid'
            pgrep = root / 'pgrep'
            pgrep.write_text(f'''#!{sys.executable}
import os
from pathlib import Path
import signal

Path({str(discovery_marker)!r}).write_text(str(os.getpid()))
signal.pause()
''')
            pgrep.chmod(0o755)
            worker = f"import os,time; open({str(marker)!r},'w').write(str(os.getpid())); time.sleep(60)"
            local = runner.Runner(root, 1, root / "scratch")
            thread = threading.Thread(target=local.command, args=('fixture', [
                'bash', '-c', 'source "$1"; run_with_heartbeat fixture "$2" -c "$3"',
                'cancel-fixture', str(ROOT / 'scripts/ci-go-test.sh'), sys.executable, worker,
            ]), kwargs={'env': {'PATH': f"{root}:{os.environ['PATH']}"}})
            thread.start()
            try:
                self.wait_for(marker)
                if suspend:
                    with local.process_lock:
                        for process in local.processes:
                            os.kill(process.pid, signal.SIGSTOP)
                local.cancel()
                state = subprocess.run(['ps', '-o', 'stat=', '-p', marker.read_text()],
                                       capture_output=True, text=True).stdout.strip()
                self.assertTrue(not state or state.startswith('Z'),
                                f'worker was {state} when cancellation returned')
                thread.join(timeout=5)
                self.assertFalse(thread.is_alive())
            finally:
                for process_marker in (marker, discovery_marker):
                    if process_marker.exists() and (pid := process_marker.read_text()):
                        try: os.kill(int(pid), signal.SIGKILL)
                        except ProcessLookupError: pass
                thread.join(timeout=5)

    def test_codeql_cancellation_reaps_separate_evaluator(self):
        for sig in (signal.SIGINT, signal.SIGTERM):
            with self.subTest(signal=sig), tempfile.TemporaryDirectory() as directory:
                root = pathlib.Path(directory)
                (root / 'scripts').mkdir()
                shutil.copy(ROOT / 'scripts/ci-codeql.py', root / 'scripts/ci-codeql.py')
                (root / '.github').mkdir()
                shutil.copy(ROOT / '.github/codeql-budget.json', root / '.github/codeql-budget.json')
                fake = root / 'codeql'
                fake.write_text("#!/usr/bin/env python3\nimport os,signal,subprocess,time\nif 'finalize' in os.sys.argv:\n signal.signal(signal.SIGTERM, signal.SIG_IGN)\n child=subprocess.Popen(['sleep','60'])\n open(os.environ['MARKER'], 'w').write(str(os.getpid()))\n open(os.environ['MARKER']+'.child', 'w').write(str(child.pid))\n time.sleep(60)\n")
                fake.chmod(0o755)
                shutil.copy(ROOT / 'go.mod', root / 'go.mod')
                harness = root / 'harness.py'
                harness.write_text("""import importlib.machinery,importlib.util,pathlib,signal,sys
loader=importlib.machinery.SourceFileLoader('runner',sys.argv[1]); spec=importlib.util.spec_from_loader(loader.name,loader)
m=importlib.util.module_from_spec(spec); loader.exec_module(m); m.ROOT=pathlib.Path(sys.argv[2])
r=m.Runner(m.ROOT, 1, m.ROOT / "scratch")
def interrupt(signum,frame): raise KeyboardInterrupt
signal.signal(signal.SIGTERM,interrupt)
try:
 r.shell('codeql', 'python3 scripts/ci-codeql.py analyze --profile fast --codeql ./codeql --database db --output result.sarif')
except KeyboardInterrupt:
 r.cancel(); sys.exit(130)
""")
                # A GitHub pull_request runner exports RUNNER_TEMP and GITHUB_EVENT_NAME,
                # which send ci-codeql.py to compute local PR diff ranges in this
                # git-less fixture before the fake evaluator ever starts.
                env = {k: v for k, v in os.environ.items() if not k.startswith(("GITHUB_", "RUNNER_", "CODEQL_"))}
                env["MARKER"] = str(root / "evaluator")
                proc = subprocess.Popen([sys.executable, str(harness), str(ROOT / 'scripts/ci_local_all.py'), str(root)], env=env, start_new_session=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
                try:
                    self.wait_for(root / 'evaluator.child')
                    proc.send_signal(sig)
                    proc.wait(timeout=12)
                    self.assertNotEqual(proc.returncode, 0)
                    # Cancellation must not report completion while either
                    # evaluator process is still running.
                    for path in (root / 'evaluator', root / 'evaluator.child'):
                        pid = int(path.read_text())
                        state = subprocess.run(['ps', '-o', 'stat=', '-p', str(pid)], capture_output=True, text=True).stdout.strip()
                        self.assertTrue(not state or state.startswith('Z'), f'process {pid} still running when cancellation returned')
                finally:
                    try: os.killpg(proc.pid, signal.SIGKILL)
                    except ProcessLookupError: pass
                    for path in (root / 'evaluator', root / 'evaluator.child'):
                        if path.exists():
                            try: os.kill(int(path.read_text()), signal.SIGKILL)
                            except ProcessLookupError: pass
                    proc.wait()

    def test_apex_ci_complete_history_flag_route(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            calls = self.capture_plan(root)
            env = calls['apextest-dispatch'][1]['env']
            self.assertEqual(env.get('CI_APEXTEST_HISTORY_COMPLETE'), '1')
            self.assertEqual(env['CI_APEXTEST_SHARDS'], '24')

    def test_apex_ci_history_collects_deferred_union(self):
        package = 'github.com/glade-sh/glade/internal/apextest'
        names = ['TestA%02d' % i for i in range(runner.SHARDS['apextest'] - 1)] + ['TestRunDataWeaveTypedAdmitted']
        shards = [dict(index=i, tests=[name], estimatedDurationMillis=0, regex='^(?:' + name + ')$') for i, name in enumerate(names)]
        plan = dict(version=1, package=package, historyUsed=False, shards=shards)
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            (root / 'scripts').mkdir()
            shutil.copy(ROOT / 'scripts/apextest-shards.sh', root / 'scripts/apextest-shards.sh')
            for i, name in enumerate(names):
                fixture = root / ('fixture-%d' % i)
                fixture.mkdir()
                (fixture / 'discovery.txt').write_text('\n'.join(names) + '\n')
                (fixture / 'plan.json').write_text(json.dumps(plan))
                (fixture / 'selected-shard.json').write_text(json.dumps(shards[i]))
                deferred = i == len(names) - 1
                (fixture / 'validation-summary.json').write_text(json.dumps(dict(valid=True, expected=[name], passed=[] if deferred else [name], errors=[], deferred=[name] if deferred else [])))
                events = []
                if deferred:
                    events.append(dict(Action='output', Package=package, Test=name, Output='    deferred_test.go:1: requires explicitly installed DataWeave toolchain\n'))
                events += [dict(Action='skip' if deferred else 'pass', Package=package, Test=name, Elapsed=2), dict(Action='pass', Package=package, Elapsed=2)]
                (fixture / 'events.json').write_text(''.join(json.dumps(row) + '\n' for row in events))
            worker = root / 'scripts/ci-go-test.sh'
            worker.write_text('''#!/bin/bash
set -e
if [ "$1" = apex-shard ]; then
    mkdir -p "$GLADE_HOME"
    touch "$GLADE_HOME/temporary"
    cp "$FIXTURES/fixture-$2/"* "$CI_APEXTEST_ARTIFACT_DIR/"
else
    printf "%s" "${CI_APEXTEST_HISTORY_COMPLETE:-}" > "$FLAG"
    exec bash "$REAL" "$@"
fi
''')
            worker.chmod(0o755)
            options = self.capture_plan(root)['apextest-dispatch'][1]['env']
            env = {**os.environ, **options, 'FIXTURES': str(root), 'FLAG': str(root / 'flag'), 'REAL': str(ROOT / 'scripts/ci-go-test.sh'), 'GITHUB_EVENT_NAME': 'pull_request'}
            env.pop('GLADE_DATAWEAVE_APEX_TEST_HOME', None)
            # Exercise the helper's default history path inside this fixture,
            # even when the surrounding CI job supplies a shared history path.
            env.pop('CI_APEXTEST_HISTORY_PATH', None)
            result = subprocess.run(['bash', str(root / 'scripts/apextest-shards.sh'), str(root / 'evidence')], env=env, capture_output=True, text=True)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual((root / 'flag').read_text(), '1')
            homes = pathlib.Path(options['CI_APEXTEST_GLADE_HOME_ROOT'])
            self.assertTrue((homes / 'shard-0/glade-home/temporary').exists())
            self.assertFalse((root / 'evidence/shard-0/glade-home').exists())
            history = json.loads((root / 'evidence/duration-history.json').read_text())
            self.assertTrue(history['complete'])
            self.assertEqual([item['name'] for item in history['tests']], names)
            self.assertEqual(history['tests'][-1]['durationMillis'], 0)

    def test_browser_shards_use_the_workflow_count(self):
        with tempfile.TemporaryDirectory() as directory:
            calls = self.capture_plan(pathlib.Path(directory))
            for group, setting in (('lwc-compile', 'CI_LWC_COMPILE_SHARDS'), ('visualforce', 'CI_VISUALFORCE_SHARDS')):
                count = runner.SHARDS[group]
                for index in range(count):
                    self.assertEqual(calls[f'{group}-{index}'][1]['env'][setting], str(count))
                self.assertNotIn(f'{group}-{count}', calls)

    def test_new_shards_and_history_use_workflow_routes(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            calls = self.capture_plan(root)
            for group in ('gladecli', 'vm'):
                count = runner.SHARDS[group]
                for index in range(count):
                    command, options = calls[f'{group}-{index}']
                    self.assertEqual(command, ['scripts/ci-go-test.sh', group + '-shard', str(index)])
                    self.assertEqual(options['env'][f'CI_{group.upper()}_ARTIFACT_DIR'], str(root / f'{group}-{index}'))
                    self.assertNotIn('CI_TEST_BIN_DIR', options['env'])
                    self.assertEqual(options['env'][f'CI_{group.upper()}_SHARDS'], str(count))
                self.assertNotIn(f'{group}-{count}', calls)
                command, options = calls[group + '-history']
                self.assertEqual(command, ['scripts/ci-go-test.sh', group + '-history-refresh', str(root / (group + '-history.json')), *[str(root / f'{group}-{i}') for i in range(count)]])
                if group == 'vm':
                    self.assertEqual(options['env']['CI_VM_HISTORY_COMPLETE'], '1')

    def test_smoke_runtime_handles_log_paths_with_spaces(self):
        with tempfile.TemporaryDirectory(prefix='ci local ') as directory:
            base = pathlib.Path(directory)
            logroot = base / 'logs with spaces'
            logroot.mkdir()
            calls = self.capture_plan(logroot)
            script, kwargs = calls['smoke-runtime']
            fake = base / 'project'
            (fake / 'scripts').mkdir(parents=True)
            (fake / 'bin').mkdir()
            go = fake / 'bin/go'
            go.write_text('#!/bin/bash\nprintf binary > "$3"\n')
            go.chmod(0o755)
            smoke = fake / 'scripts/smoke-runtime.sh'
            smoke.write_text('#!/bin/bash\ntest "$#" -eq 1 && test -f "$1"\n')
            smoke.chmod(0o755)
            actual = runner.Runner(logroot, 1, logroot / "scratch")
            actual.env['PATH'] = str(fake / 'bin') + os.pathsep + os.environ['PATH']
            with mock.patch.object(runner, 'ROOT', fake):
                actual.shell('smoke-check', script, **kwargs)
            self.assertEqual(actual.results['smoke-check'][0], 'PASS', actual.results['smoke-check'][1].read_text())

    def test_candidate_toolchain_is_selected_for_browser_and_shards(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            calls = self.capture_plan(root)
            r = runner.Runner(root, 1, root / "scratch")
            self.assertEqual(r.env['GLADE_ROOT'], str(ROOT))
            self.assertEqual(r.env['GLADE_LWC_PLAYWRIGHT_MODULE'], str(ROOT / 'lwcruntime/node_modules/playwright'))
            self.assertEqual(r.env['XDG_DATA_HOME'], str(root / 'scratch/xdg-data'))
            for name in ['lwc-compile-0', 'visualforce-0']:
                self.assertNotEqual(calls[name][1]['env'].get('GLADE_HOME'), str(ROOT))
                self.assertEqual(r.env['GLADE_ROOT'], str(ROOT))

    def test_site_rejects_existing_server_and_failed_preview(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            calls = self.capture_plan(root)
            script, kwargs = calls['site']
            self.assertIn('CI=1', script)
            self.assertIn('NODE_OPTIONS=', script)
            self.assertIn('kill -0', script)
            self.assertIn('Built site served at', script)
            self.assertIn('scripts/ci-site-preview.cjs', script)
            self.assertIn('preview.log', script)

    def test_site_smoke_fails_when_preview_cannot_start(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            calls = self.capture_plan(root)
            script, kwargs = calls['site']
            bindir = root / 'bin'
            bindir.mkdir()
            for name, body in [('npm', 'exit 0'), ('node', 'echo port-busy >&2; exit 1'), ('curl', 'exit 0'), ('sleep', 'exit 0')]:
                executable = bindir / name
                executable.write_text('#!/bin/bash\n' + body + '\n')
                executable.chmod(0o755)
            actual = runner.Runner(root, 1, root / "scratch")
            actual.env['PATH'] = str(bindir) + os.pathsep + os.environ['PATH']
            actual.shell('site-check', script, **kwargs)
            self.assertEqual(actual.results['site-check'][0], 'FAIL')

    def test_site_browser_preload_handles_checkout_path_with_spaces(self):
        with tempfile.TemporaryDirectory(prefix='checkout space ') as directory:
            project = pathlib.Path(directory)
            logs = project / 'logs'
            logs.mkdir()
            script, kwargs = self.capture_plan(logs)['site']
            bindir = project / 'bin'
            bindir.mkdir()
            npm = bindir / 'npm'
            npm.write_text('#!/bin/bash\nif [[ "$*" == *test:browser* ]]; then printf "%s" "$NODE_OPTIONS" > "$CI_LOCAL_LOG_ROOT/node-options"; fi\n')
            npm.chmod(0o755)
            node = bindir / 'node'
            node.write_text('#!/bin/bash\nexit 1\n')
            node.chmod(0o755)
            actual = runner.Runner(logs, 1, logs / "scratch")
            actual.env['PATH'] = str(bindir) + os.pathsep + os.environ['PATH']
            with mock.patch.object(runner, 'ROOT', project):
                actual.shell('site-check', script, **kwargs)
            self.assertEqual((logs / 'node-options').read_text(), '--require="' + str(project.resolve() / 'scripts/ci-site-preview.cjs') + '"')

    def test_browser_check_does_not_resolve_parent_playwright(self):
        with tempfile.TemporaryDirectory() as directory:
            project = pathlib.Path(directory)
            (project / 'lwcruntime/node_modules').mkdir(parents=True)
            r = runner.Runner(project, 1, project / "scratch")
            r.node = True
            with mock.patch.object(runner, 'ROOT', project), mock.patch.object(runner.subprocess, 'run', side_effect=AssertionError('must not resolve outside checkout')):
                self.assertFalse(r.browser_available('lwcruntime'))

    def test_shard_inventory_matches_workflow(self):
        self.assertEqual(runner.SHARDS, {'apextest': 24, 'sema': 2, 'lwc-compile': 4, 'visualforce': 2, 'gladecli': 2, 'vm': 3})


class ReleaseGateScratchTest(unittest.TestCase):
    INTERRUPTIONS = ('interrupt-group', 'interrupt-launcher')
    BLOCKING_FIXTURE = """bash -c 'trap "" TERM
    printf "%s\\n" "$$" > "$GATE_MARKER.tmp"
    mv "$GATE_MARKER.tmp" "$GATE_MARKER"
    exec sleep 60
' &
wait
"""

    def run_fixture(self, command, directory, env, marker, outcome):
        with subprocess.Popen(command, env=env, cwd=directory, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                              start_new_session=True, text=True) as process:
            try:
                if outcome in self.INTERRUPTIONS:
                    LocalAllTest.wait_for(marker)
                    if outcome == 'interrupt-group':
                        os.killpg(process.pid, signal.SIGTERM)
                    else:
                        process.terminate()
                output, _ = process.communicate(timeout=4 if outcome in self.INTERRUPTIONS else 15)
                if outcome in self.INTERRUPTIONS:
                    LocalAllTest().assert_process_stopped(marker)
                return process.returncode, output
            finally:
                if process.poll() is None:
                    os.killpg(process.pid, signal.SIGKILL)
                    process.wait()
                if marker.is_file():
                    try:
                        pid = int(marker.read_text())
                        if os.getsid(pid) == process.pid:
                            os.kill(pid, signal.SIGKILL)
                    except ProcessLookupError:
                        pass

    def run_gate(self, root, outcome):
        scripts = root / 'scripts'
        scripts.mkdir()
        shutil.copy(ROOT / 'scripts/release-gate.sh', scripts)
        workflow = root / '.github/workflows'
        workflow.mkdir(parents=True)
        shutil.copy(ROOT / '.github/workflows/codeql.yml', workflow)
        (root / 'third_party/glade-apex-parser').mkdir(parents=True)
        (root / 'contrib/vscode-glade').mkdir(parents=True)
        (root / 'internal/playground/static').mkdir(parents=True)
        (root / 'internal/playground/static/index.html').write_text('fixture')
        bin_dir = root / 'bin'
        bin_dir.mkdir()
        for name in ('scripts/ci-gofmt.sh', 'scripts/ci-cache-check.sh', 'scripts/ci-actionlint.sh',
                     'scripts/ci-go-test.sh'):
            (root / name).write_text('#!/bin/sh\nexit 0\n')
            (root / name).chmod(0o755)
        for name, script in {
            'git': 'if [[ $1 == rev-parse ]]; then printf "fixture-base\n"; fi',
            'go': """until (( $# < 2 )); do
    if [[ $1 == -out || $1 == -o ]]; then printf 'fixture' > "$2"; break; fi
    shift
done""",
            'actionlint': 'printf "1.7.12\n"',
            'uname': 'printf "Darwin\n"',
            'npm': """if [[ $* == *--outDir* ]]; then
    mkdir -p -- "${@: -1}"
    printf 'fixture' > "${@: -1}/index.html"
fi""",
            'codeql': """case "$1 $2" in
    'version --format=terse') printf '2.27.5\n' ;;
    'database init')
        mkdir -p -- "${@: -1}"
        printf 'database' > "${@: -1}/facts"
        printf 'child temp' > "$TMPDIR/child-fixture"
        if [[ $GATE_OUTCOME == interrupt-* ]]; then
""" + self.BLOCKING_FIXTURE + """
        fi
        ;;
    'database trace-command') shift 4; "$@" ;;
esac""",
        }.items():
            (bin_dir / name).write_text('#!/bin/bash\nset -eu\n' + script + '\n')
            (bin_dir / name).chmod(0o755)
        (scripts / 'ci-codeql.py').write_text(
            "import os, pathlib, sys\n"
            "if sys.argv[1] == 'analyze':\n"
            "    pathlib.Path(sys.argv[sys.argv.index('--output') + 1]).write_text('SARIF evidence')\n"
            "elif os.environ['GATE_OUTCOME'] == 'fail':\n"
            "    raise SystemExit(1)\n"
        )
        temp = root / 'run output'
        temp.mkdir()
        sibling = temp / 'existing'
        sibling.write_text('untouched')
        marker = root / 'started'
        env = {**os.environ, 'PATH': str(bin_dir) + os.pathsep + os.environ['PATH'],
               'TMPDIR': str(temp), 'GATE_MARKER': str(marker), 'GATE_OUTCOME': outcome}
        rc, output = self.run_fixture(['bash', str(scripts / 'release-gate.sh')], root, env, marker, outcome)
        self.assertEqual(sibling.read_text(), 'untouched')
        evidence, = temp.glob('glade-release-gate.*')
        self.assertEqual(set(temp.iterdir()), {evidence, sibling})
        self.assertIn(f'Logs: {evidence.resolve()}', output)
        self.assertEqual(sorted(path.name for path in evidence.iterdir() if path.is_dir()), [])
        self.assertFalse((evidence / 'glade-codeql').exists())
        self.assertFalse((evidence / 'child-fixture').exists())
        self.assertTrue((evidence / 'codeql-fast.log').exists())
        if outcome not in self.INTERRUPTIONS:
            self.assertEqual((evidence / 'codeql-fast.sarif').read_text(), 'SARIF evidence')
            self.assertEqual((evidence / 'codeql-full.sarif').read_text(), 'SARIF evidence')
        self.assertEqual(rc, 143 if outcome in self.INTERRUPTIONS else {'pass': 0, 'fail': 1}[outcome], output)

    def test_gate_cleans_scratch_and_retains_evidence(self):
        for outcome in ('pass', 'fail', *self.INTERRUPTIONS):
            with self.subTest(outcome=outcome), tempfile.TemporaryDirectory() as directory:
                self.run_gate(pathlib.Path(directory), outcome)

    def test_trusted_gate_removes_clean_worktrees_and_preserves_changed_ones(self):
        for outcome in ('pass', 'fail', *self.INTERRUPTIONS, 'dirty'):
            with self.subTest(outcome=outcome), tempfile.TemporaryDirectory() as directory:
                root = pathlib.Path(directory).resolve()
                source = root / 'repository'
                scripts = source / 'scripts'
                scripts.mkdir(parents=True)
                (source / '.gitignore').write_text('ignored.txt\n')
                (scripts / 'leak-scan.sh').write_text("""#!/bin/bash
printf 'leak scan ran\n'
case "$GATE_OUTCOME" in
    fail) exit 1 ;;
    interrupt-*)
""" + self.BLOCKING_FIXTURE + """
        ;;
    dirty) touch ignored.txt ;;
esac
""")
                (scripts / 'release-gate.sh').write_text("printf 'candidate gate ran\n'\n")
                def git(*args):
                    return subprocess.check_output(['git', '-c', 'user.name=Fixture', '-c',
                                                    'user.email=fixture@example.invalid', '-c',
                                                    'core.hooksPath=/dev/null', '-c',
                                                    'commit.gpgSign=false', *args], cwd=source, text=True)
                git('init', '-q')
                git('add', '.')
                git('commit', '-qm', 'base')
                temp = root / 'gate output'
                temp.mkdir()
                marker = root / 'started'
                env = {**os.environ, 'TMPDIR': str(temp), 'GATE_MARKER': str(marker),
                       'GATE_OUTCOME': outcome, 'LEAK_SCAN_DENYLIST': 'synthetic-fixture'}
                rc, output = self.run_fixture(['bash', str(ROOT / 'scripts/release-gate-trusted.sh'), 'HEAD'], source, env, marker, outcome)
                evidence, = temp.glob('glade-release-trusted.*')
                report = evidence / 'leak-scan.log'
                self.assertIn(f'Leak scan log: {report}', output)
                self.assertIn('leak scan ran', report.read_text())
                self.assertEqual('candidate gate ran' in output, outcome == 'pass')
                self.assertEqual(rc, 143 if outcome in self.INTERRUPTIONS else {'pass': 0, 'fail': 1, 'dirty': 1}[outcome], output)
                worktrees = git('worktree', 'list', '--porcelain')
                checkout = evidence / 'scratch/base'
                self.assertEqual(str(checkout) in worktrees, outcome == 'dirty')
                if outcome == 'dirty':
                    self.assertTrue((checkout / 'ignored.txt').is_file())
                    self.assertIn('needs attention', output)
                    (checkout / 'ignored.txt').unlink()
                    git('worktree', 'remove', str(checkout))
                else:
                    self.assertEqual(set(evidence.iterdir()), {report})


if __name__ == '__main__':
    unittest.main()
