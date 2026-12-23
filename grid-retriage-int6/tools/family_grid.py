"""Stage and verify a complete family grid against a pinned native snapshot."""
import argparse
import csv
from hashlib import sha256
import importlib.util
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
from xml.etree.ElementTree import ParseError

import replay_deploy_keys as deployment


APIS = tuple(f'{number}.0' for number in range(50, 69))
BUILD_TOOLS = ('build-oracle-glade.py', 'build-oracle-deploy.py', 'overlay/deployment.go.txt')
EXECUTION_TOOLS = ('oracle-glade-fast.py', 'oracle-glade.py', 'oracle_shard.py', 'oracle_common.py',
                   'oracle_metadata.py')
DEPLOYMENT_ERRORS = (OSError, ValueError, RuntimeError, KeyError, TypeError, ParseError,
                     subprocess.TimeoutExpired)


def file_digest(path):
    with path.open('rb') as stream:
        return sha256_stream(stream)


def sha256_stream(stream):
    fingerprint = sha256()
    for block in iter(lambda: stream.read(1024 * 1024), b''):
        fingerprint.update(block)
    return fingerprint.hexdigest()


def tree_digest(root):
    return digest({file.relative_to(root).as_posix(): file_digest(file)
                   for file in root.rglob('*') if file.is_file()})


def digest(value):
    return sha256(json.dumps(value, sort_keys=True, separators=(',', ':')).encode()).hexdigest()


def write_rows(path, rows):
    with path.open('w', encoding='utf-8') as stream:
        for row in rows:
            print(json.dumps(row, sort_keys=True), file=stream, flush=True)


def stage(args):
    if args.out.exists():
        raise ValueError('staged output already exists')
    with tempfile.TemporaryDirectory(dir=args.out.parent, prefix='.stage-') as temporary:
        out = Path(temporary) / 'stage'
        write_stage(args, out)
        out.rename(args.out)


def write_stage(args, out):
    probes = set(args.probes.read_text().split())
    snapshots = out / 'inputs'
    snapshots.mkdir(parents=True)
    expected = {(probe, version) for probe in probes for version in APIS}
    manifest = deployment.indexed(
        (row for row in deployment.read_jsonl(args.manifest) if row['id'] in probes),
        lambda row: row['id'],
    )
    if manifest.keys() != probes or not probes:
        raise ValueError('probe manifest does not cover the requested family')
    root = args.manifest.resolve().parent
    sources = {name for probe in manifest.values() for name in deployment.source_files(root, probe)}
    for name in sorted(sources):
        target = snapshots / name
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(root / name, target)
    write_rows(snapshots / 'manifest.jsonl', manifest.values())
    shutil.copytree(args.shapes, out / 'shapes')

    fingerprint = sha256()
    native = {}
    with args.native.open('rb') as stream:
        for line in stream:
            fingerprint.update(line)
            row = json.loads(line)
            key = deployment.probe_version(row)
            if key in expected:
                if key in native:
                    raise ValueError(f'multiple native rows for {key}')
                native[key] = row
    if fingerprint.hexdigest() != args.native_sha:
        raise ValueError('native snapshot does not match its pin')
    write_rows(out / 'native.jsonl',
               (native.get(key, {'probe': key[0], 'version': key[1], 'status': 'unobserved'})
                for key in sorted(expected)))
    (out / 'probes.txt').write_text(''.join(f'{probe}\n' for probe in sorted(probes)))
    record = stage_evidence(out, args.native_sha)
    (out / 'stage.json').write_text(json.dumps(record, sort_keys=True) + '\n')
    stage_inputs(out)


def stage_evidence(stage, snapshot_hash):
    return {
        'native_snapshot': snapshot_hash,
        'native_subset': file_digest(stage / 'native.jsonl'),
        'roster': file_digest(stage / 'probes.txt'),
        'staged_inputs': digest({'sources': tree_digest(stage / 'inputs'), 'shapes': tree_digest(stage / 'shapes')}),
    }


def stage_inputs(stage):
    import oracle_common
    import oracle_shard

    record = json.loads((stage / 'stage.json').read_text())
    if record != stage_evidence(stage, record['native_snapshot']):
        raise ValueError('staged snapshot, roster or source inputs differ from their pins')
    root, shapes = stage / 'inputs', stage / 'shapes'
    manifests = deployment.indexed(oracle_common.load_manifest(root / 'manifest.jsonl'), lambda row: row['id'])
    probes = (stage / 'probes.txt').read_text().splitlines()
    if not probes or len(probes) != len(set(probes)) or set(probes) != manifests.keys():
        raise ValueError('staged manifest does not match the requested probe roster')
    expected = {(probe, api) for probe in probes for api in APIS}
    native = deployment.indexed(deployment.read_jsonl(stage / 'native.jsonl'), deployment.probe_version)
    if native.keys() != expected:
        raise ValueError('staged native subset does not match the requested grid')
    declared = {name for probe in manifests.values() for name in deployment.source_files(root, probe)}
    actual = {path.relative_to(root).as_posix() for path in root.rglob('*') if path.is_file()}
    if actual != declared | {'manifest.jsonl'}:
        raise ValueError('staged inputs contain undeclared source bytes')
    cache = {}
    bindings = {
        key: (oracle_shard.probe_fingerprint(root, probe, cache), oracle_shard.shape_hash(probe, shapes),
              probe['kind'], oracle_common.org_shape(probe))
        for key, probe in manifests.items()
    }
    for key, row in native.items():
        if observed_native(row):
            capture_binding(row, row['native_binding'], bindings[key[0]])
    return record, manifests, native, bindings


def capture_binding(row, binding, expected):
    if (not isinstance(binding, dict)
            or (binding.get('manifest'), binding.get('shapes'), row.get('kind'), row.get('org_shape')) != expected):
        raise ValueError(f'capture source or shape binding differs for {deployment.probe_version(row)}')


def git_output(repo, *args):
    return subprocess.check_output(['git', '-C', repo, *args], text=True).strip()


def build(args):
    repo = args.repo.resolve(strict=True)
    commit = git_output(repo, 'rev-parse', '--verify', args.commit + '^{commit}')
    if commit != args.commit:
        raise ValueError('build needs the exact commit SHA')
    tree = git_output(repo, 'rev-parse', commit + '^{tree}')
    args.out.mkdir()
    source = args.out / 'source'
    source.mkdir()
    with subprocess.Popen(['git', '-C', repo, 'archive', commit], stdout=subprocess.PIPE) as archive:
        try:
            subprocess.run(['tar', '-xf', '-', '-C', source], stdin=archive.stdout, check=True)
        finally:
            archive.stdout.close()
        if archive.wait():
            raise RuntimeError('could not export the exact build tree')
    runner = args.runner.resolve(strict=True)
    recipe = {path: file_digest(runner / path) for path in BUILD_TOOLS}
    for script, binary in (('build-oracle-glade.py', 'glade'), ('build-oracle-deploy.py', 'glade-deploy')):
        subprocess.run(['python3', runner / script, source, '--out', args.out / 'bin' / binary], check=True)
    if recipe != {path: file_digest(runner / path) for path in BUILD_TOOLS}:
        raise ValueError('a build tool changed during compilation')
    build_receipt = {'commit': commit, 'tree': tree, 'recipe': recipe,
                     'execute_binary': file_digest(args.out / 'bin/glade'),
                     'deploy_binary': file_digest(args.out / 'bin/glade-deploy'),
                     'go': subprocess.check_output(['go', 'version'], text=True).strip()}
    (args.out / 'build.json').write_text(json.dumps(build_receipt, sort_keys=True) + '\n')


def build_receipt(path):
    receipt = json.loads(path.read_text())
    if (not isinstance(receipt, dict)
            or not all(isinstance(receipt.get(key), str) and re.fullmatch('[0-9a-f]{40}', receipt[key])
                       for key in ('commit', 'tree'))
            or not all(isinstance(receipt.get(key), str) and re.fullmatch('[0-9a-f]{64}', receipt[key])
                       for key in ('execute_binary', 'deploy_binary'))
            or not isinstance(receipt.get('recipe'), dict)
            or receipt['recipe'].keys() != set(BUILD_TOOLS)
            or not all(isinstance(value, str) and re.fullmatch('[0-9a-f]{64}', value)
                       for value in receipt['recipe'].values())
            or not isinstance(receipt.get('go'), str) or not receipt['go'].startswith('go version ')):
        raise ValueError('incomplete exact-tree build receipt')
    return receipt


def validate_build(root):
    receipt = build_receipt(root / 'build.json')
    if (receipt['execute_binary'] != file_digest(root / 'bin/glade')
            or receipt['deploy_binary'] != file_digest(root / 'bin/glade-deploy')):
        raise ValueError('replay binaries differ from the exact-tree build receipt')
    return receipt


def native_deployment(row):
    outcome = row.get('native')
    return isinstance(outcome, dict) and outcome.get('success') is False and 'errors' in outcome


def observed_native(row):
    return (row.get('native') is not None and bool(row.get('native_binding'))
            and row['status'] in ('observed', 'equal', 'different'))


def runner_path(tool, name):
    path = Path(__file__).resolve().with_name(name)
    if tool.resolve(strict=True) != path:
        raise ValueError(f'{name} must be beside the isolated replay driver')
    return path


def execution_runner():
    root = Path(__file__).resolve().parent
    return sha256(b''.join((root / name).read_bytes() for name in EXECUTION_TOOLS)).hexdigest()


def comparison_tool(tool):
    path = runner_path(tool, 'oracle-diff.py')
    root = path.parent
    files = [Path(__file__), Path(deployment.__file__), path]
    files.extend(root / name for name in (*EXECUTION_TOOLS, 'oracle_transport.py'))
    tool_hashes = {entry.name: file_digest(entry) for entry in files}
    spec = importlib.util.spec_from_file_location('oracle_diff', path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    for dependency in (module.oracle_common, module.oracle_transport):
        if Path(dependency.__file__).resolve() != root / (dependency.__name__ + '.py'):
            raise ValueError('comparator loaded a dependency outside the isolated runner')
    return module.compare, tool_hashes


def execution_keys(rows):
    return {key for key, row in rows.items() if observed_native(row) and not native_deployment(row)}


def execute(args):
    tool = runner_path(args.tool, 'oracle-glade-fast.py')
    manifest = args.stage / 'inputs/manifest.jsonl'
    shapes = args.stage / 'shapes'
    staged, _, native, bindings = stage_inputs(args.stage)
    build = validate_build(args.build)
    runner = execution_runner()
    expected = execution_keys(native)
    if args.out.exists():
        raise ValueError('execution output already exists')
    with tempfile.TemporaryDirectory(dir=args.out.parent, prefix='.execution-') as temporary:
        run = Path(temporary)
        rows = []
        # The fast runner can resume existing lanes. Use empty lanes and label
        # the output with this build so row files from an earlier run cannot resume.
        label = '-' + digest(build)
        for api in APIS:
            probes = sorted(probe for probe, version in expected if version == api)
            if not probes:
                continue
            lane = run / api
            lane.mkdir()
            ids = lane / 'probes.txt'
            ids.write_text(''.join(f'{probe}\n' for probe in probes))
            subprocess.run([sys.executable, '-E', '-s', tool, manifest, '--shape-dir', shapes,
                            '--binary', (args.build / 'bin/glade').resolve(), '--ids', ids,
                            '--out-dir', lane, '--versions', api, f'--label={label}'], check=True)
            rows.extend(deployment.read_jsonl(lane / f'glade-s0of1{label}.jsonl'))
        for row in rows:
            row['build_receipt'] = digest(build)
        verify_execution_rows(rows, build, runner, expected, bindings)
        if (validate_build(args.build) != build or execution_runner() != runner
                or stage_evidence(args.stage, staged['native_snapshot']) != staged):
            raise ValueError('execution inputs changed during replay')
        output = run / 'bound'
        output.mkdir()
        data = output / 'rows.jsonl'
        write_rows(data, rows)
        receipt = dict(staged, build=build, runner=runner, rows=file_digest(data))
        (output / 'execution.json').write_text(json.dumps(receipt, sort_keys=True) + '\n')
        output.rename(args.out)


def verify_execution_rows(rows, build, runner, expected, bindings):
    rows = deployment.indexed(rows, deployment.probe_version)
    if rows.keys() != expected:
        raise ValueError('execution replay must contain exactly one row per requested cell')
    build_id = digest(build)
    for key, row in rows.items():
        binding = row.get('binding', {})
        if (row.get('build_receipt'), binding.get('binary'), binding.get('runner')) != (
                build_id, build['execute_binary'], runner):
            raise ValueError('execution row used a different build, binary or runner')
        capture_binding(row, binding, bindings[key[0]])
    return rows


def exec_results(root, staged, build, runner, expected, bindings):
    receipt = json.loads((root / 'execution.json').read_text())
    data = root / 'rows.jsonl'
    if receipt != dict(staged, build=build, runner=runner, rows=file_digest(data)):
        raise ValueError('execution receipt does not match the exact build, inputs, runner or rows')
    return verify_execution_rows(deployment.read_jsonl(data), build, runner, expected, bindings), receipt


def test_method_names(outcome):
    if not isinstance(outcome, list) or not outcome:
        return set()
    names = set()
    for row in outcome:
        if (not isinstance(row, dict) or not isinstance(row.get('method'), str) or not row['method']
                or row.get('status') not in ('pass', 'fail')
                or any(key not in row or (row[key] is not None and not isinstance(row[key], str))
                       for key in ('exception_type', 'message'))
                or ('debug' in row and not isinstance(row['debug'], list))):
            return set()
        names.add(row['method'].casefold())
    return names if len(names) == len(outcome) else set()


def complete_execution(native, local):
    if local.get('status') != 'observed' or local.get('outcome') is None:
        return False
    if native['kind'] != 'apex-test':
        return True
    expected = test_method_names(native['native'])
    actual = local['outcome']
    if isinstance(actual, dict) and actual.get('phase') == 'compile':
        errors = actual.get('errors')
        return (actual.get('success') is False and isinstance(errors, list) and bool(errors)
                and all(isinstance(error, str) and error for error in errors))
    if not expected or not expected <= test_method_names(actual):
        return False
    local_methods = {row['method'].casefold(): row for row in actual}
    return all('debug' not in row or 'debug' in local_methods[row['method'].casefold()]
               for row in native['native'])


def classify(native, local, compare, *, deploy_receipt=None, refusal=None):
    if not observed_native(native):
        return 'missing-native', {'native_observed': False, 'glade_observed': False}
    outcome = native['native']
    detail = {'native_receipt_sha256': digest(outcome), 'native_observed': True, 'glade_observed': False}
    if native_deployment(native):
        if refusal is not None:
            return 'harness-refusal', dict(detail, refusal=refusal)
        try:
            glade = deployment.check_outcome(deploy_receipt, native['version'])
            verdict, comparison = deployment.compare(outcome, glade)
        except DEPLOYMENT_ERRORS as exc:
            return 'harness-refusal', dict(detail, refusal=type(exc).__name__)
        detail.update(verdict=verdict, outcome=glade, comparison=comparison, glade_observed=True)
        if comparison.get('uncompared') or comparison['unmapped_glade_rows']:
            return 'unverified-component', detail
        return ('equal' if verdict == 'COMPONENT_MATCH' else 'different'), detail
    if not complete_execution(native, local):
        return 'harness-refusal', dict(detail, refusal='execution')
    detail['glade_observed'] = True
    if native['kind'] == 'apex-test':
        # A compiler diagnostic is an observation, but contains no method results.
        detail['glade_methods'] = sorted(test_method_names(local['outcome']))
    key = deployment.probe_version(native)
    expected = {key: dict(kind=native['kind'], org_shape=native['org_shape'], status='observed', outcome=outcome)}
    status = compare(expected, {key: local}, None, record_incompatible=True)[0]['status']
    if status in ('equal', 'different'):
        return status, detail
    return 'unverified-execution', dict(detail, verdict=status)


def replay(args):
    root = args.stage / 'inputs'
    shapes = args.stage / 'shapes'
    staged, manifests, native, bindings = stage_inputs(args.stage)
    build = validate_build(args.build)
    deploy = (args.build / 'bin/glade-deploy').resolve(strict=True)
    compare, tools = comparison_tool(args.diff_tool)
    runner = execution_runner()
    expected = execution_keys(native)
    local, execution = exec_results(args.execution, staged, build, runner, expected, bindings)
    binding = dict(staged, build=build, tools=tools, execution=execution)

    def results():
        import oracle_common

        for key, row in native.items():
            evidence = {}
            if observed_native(row) and native_deployment(row):
                probe = manifests[key[0]]
                try:
                    definition = oracle_common.shape_definition(probe, shapes)
                    evidence['deploy_receipt'] = deployment.invoke_deployment(
                        deploy, probe, row['version'], source_root=root, definition=definition)
                except DEPLOYMENT_ERRORS as exc:
                    evidence['capture_refusal'] = type(exc).__name__
            status, detail = classify(row, local.get(key), compare, deploy_receipt=evidence.get('deploy_receipt'),
                                      refusal=evidence.get('capture_refusal'))
            yield dict(probe=key[0], version=key[1], status=status, binding=binding, **detail, **evidence)

    with tempfile.TemporaryDirectory(dir=args.out.parent, prefix='.replay-') as temporary:
        output = Path(temporary) / args.out.name
        write_rows(output, results())
        if validate_build(args.build) != build:
            raise ValueError('a build receipt changed during replay')
        if stage_evidence(args.stage, staged['native_snapshot']) != staged:
            raise ValueError('a staged input changed during replay')
        if comparison_tool(args.diff_tool)[1] != tools or execution_runner() != runner:
            raise ValueError('a replay tool changed during replay')
        os.replace(output, args.out)


def validate_results(path, execution_path, staged, build, tools, runner, native, bindings, compare):
    rows = deployment.indexed(deployment.read_jsonl(path), deployment.probe_version)
    if rows.keys() != native.keys():
        raise ValueError('paired replay does not cover the requested roster and APIs')
    local, execution = exec_results(execution_path, staged, build, runner, execution_keys(native), bindings)
    binding = dict(staged, build=build, tools=tools, execution=execution)
    for key, row in rows.items():
        if row.get('binding') != binding:
            raise ValueError('replay does not match its independent build, staging or runner receipts')
        evidence = {name: row[name] for name in ('deploy_receipt', 'capture_refusal') if name in row}
        captured = native[key]
        if (len(evidence) != int(bool(observed_native(captured) and native_deployment(captured)))
                or ('capture_refusal' in evidence and not isinstance(evidence['capture_refusal'], str))):
            raise ValueError(f'invalid deployment receipt state for {key}')
        status, detail = classify(captured, local.get(key), compare, deploy_receipt=evidence.get('deploy_receipt'),
                                  refusal=evidence.get('capture_refusal'))
        expected = dict(probe=key[0], version=key[1], status=status, binding=binding, **detail, **evidence)
        if row != expected:
            raise ValueError(f'replay verdict or observation is unsupported by its receipts for {key}')
    return rows


def pair(args):
    staged, _, native, bindings = stage_inputs(args.stage)
    build_parent = build_receipt(args.parent_build)
    build_candidate = build_receipt(args.candidate_build)
    if (build_parent['commit'] != args.integration_parent or build_candidate['commit'] != args.candidate_head
            or build_parent['commit'] == build_candidate['commit'] or build_parent['recipe'] != build_candidate['recipe']
            or build_parent['go'] != build_candidate['go']):
        raise ValueError('the supplied builds do not match the intended trees and shared overlay recipe')
    compare, tools = comparison_tool(args.diff_tool)
    runner = execution_runner()
    parent = validate_results(args.parent, args.parent_execution, staged, build_parent, tools, runner,
                              native, bindings, compare)
    candidate = validate_results(args.candidate, args.candidate_execution, staged, build_candidate, tools, runner,
                                 native, bindings, compare)

    regressed = []
    with args.out.open('w', encoding='utf-8') as stream:
        writer = csv.writer(stream, delimiter='\t', lineterminator='\n')
        writer.writerow(('probe', 'api', 'parent', 'candidate', 'parent_verdict', 'candidate_verdict'))
        for key in sorted(parent):
            base, head = parent[key], candidate[key]
            before, after = base['status'], head['status']
            if (before == 'equal' and after != 'equal'
                    or (before == 'different' and after not in ('equal', 'different'))
                    or any(base[field] and not head[field] for field in ('native_observed', 'glade_observed'))
                    or not set(base.get('glade_methods', ())).issubset(head.get('glade_methods', ()))):
                regressed.append(key)
            writer.writerow((*key, before, after, base.get('verdict', ''), head.get('verdict', '')))
    if regressed:
        raise ValueError(f'{len(regressed)} cells regressed or lost observation')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(required=True)
    prepare = commands.add_parser('stage')
    for option in ('probes', 'manifest', 'shapes', 'native', 'out'):
        prepare.add_argument(f'--{option}', type=Path, required=True)
    prepare.add_argument('--native-sha', required=True)
    prepare.set_defaults(run=stage)
    builder = commands.add_parser('build')
    for option in ('repo', 'out', 'runner'):
        builder.add_argument(f'--{option}', type=Path, required=True)
    builder.add_argument('--commit', required=True)
    builder.set_defaults(run=build)
    execution = commands.add_parser('execute')
    for option in ('stage', 'out', 'build', 'tool'):
        execution.add_argument(f'--{option}', type=Path, required=True)
    execution.set_defaults(run=execute)
    run = commands.add_parser('replay')
    for option in ('stage', 'out', 'build', 'diff-tool'):
        run.add_argument(f'--{option}', type=Path, required=True)
    run.add_argument('--execution', type=Path, required=True)
    run.set_defaults(run=replay)
    check = commands.add_parser('pair')
    for option in ('parent', 'candidate', 'out', 'stage', 'diff-tool', 'parent-build', 'candidate-build',
                   'parent-execution', 'candidate-execution'):
        check.add_argument(f'--{option}', type=Path, required=True)
    check.add_argument('--integration-parent', required=True)
    check.add_argument('--candidate-head', required=True)
    check.set_defaults(run=pair)
    args = parser.parse_args()
    args.run(args)


if __name__ == '__main__':
    main()
