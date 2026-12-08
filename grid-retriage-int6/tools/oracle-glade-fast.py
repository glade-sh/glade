#!/usr/bin/env python3
"""Replay named Apex assertion methods sharing a staged test class."""
import argparse
from collections import defaultdict
import datetime
import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import time

import oracle_common as common
import oracle_shard as shard
from oracle_metadata import class_sources, project_config, stage_dependencies, write_classes

spec = importlib.util.spec_from_file_location('oracle_glade', Path(__file__).with_name('oracle-glade.py'))
glade = importlib.util.module_from_spec(spec)
spec.loader.exec_module(glade)

RUNNER_FILES = ('oracle-glade-fast.py', 'oracle-glade.py', 'oracle_shard.py', 'oracle_common.py', 'oracle_metadata.py')
ERRORS = (ValueError, RuntimeError, KeyError, TypeError, OSError, subprocess.TimeoutExpired)


def replay_unit(binary, root, definition, version, probes):
    """Yield (probe, status, outcome) for one staged project."""
    first = probes[0]
    with tempfile.TemporaryDirectory(prefix='glade-oracle-') as tmp:
        try:
            project = Path(tmp)
            srcroot = project / 'force-app/main/default'
            srcroot.mkdir(parents=True)
            project_config(project, version, definition)
            write_classes(srcroot, class_sources(root, first), version)
            stage_dependencies(root, first, srcroot)
        except ERRORS as exc:
            # A single-probe run records its own staging failure. Shared staging
            # failures abort the unit before it can publish any method results.
            if len(probes) > 1:
                raise
            yield first, 'harness-error', {'error': common.scrub(str(exc))}
            return
        memo, original = {}, glade.json_command

        def once(binary_path, *args, **kwargs):
            if args not in memo:
                memo[args] = original(binary_path, *args, **kwargs)
            return memo[args]
        glade.json_command = once
        try:
            for probe in probes:
                try:
                    yield probe, 'observed', glade.run_test(binary, project, probe, version)
                except ERRORS as exc:
                    yield probe, 'harness-error', {'error': common.scrub(str(exc))}
        finally:
            glade.json_command = original


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('manifest', type=Path)
    parser.add_argument('--binary', type=Path, required=True)
    parser.add_argument('--versions', choices=common.VERSIONS, required=True)
    parser.add_argument('--ids', type=Path, required=True)
    parser.add_argument('--results', type=Path, required=True)
    args = parser.parse_args()
    probes = common.load_manifest(args.manifest)
    root = args.manifest.resolve().parent
    version = args.versions
    wanted = set(args.ids.read_text().split())
    probes = [p for p in probes if p['id'] in wanted]
    binary = args.binary.resolve(strict=True)
    cache = {}
    units = defaultdict(list)
    for probe in probes:
        class_name, _ = common.test_entry(probe)
        # Share a class run only when all staged sources and requirements match.
        key = (class_name.lower(), tuple(probe['sources']), common.requirements_key(probe))
        units[key].append(probe)
    base = {'binary': hashlib.sha256(binary.read_bytes()).hexdigest(), 'path': 'fast',
            'runner': hashlib.sha256(b''.join(Path(__file__).with_name(n).read_bytes() for n in RUNNER_FILES)).hexdigest()}
    bindings = {p['id']: dict(base, manifest=shard.probe_fingerprint(root, p, cache), shapes=shard.shape_hash(p))
                for group in units.values() for p in group}
    rows = []
    for group in units.values():
        mark = time.monotonic()
        for probe, status, outcome in replay_unit(binary, root, common.shape_definition(group[0]), version, group):
            rows.append({
                'probe': probe['id'], 'version': version, 'kind': probe['kind'],
                'org_shape': common.org_shape(probe), 'status': status, 'outcome': outcome,
                'captured_at': datetime.datetime.now(datetime.timezone.utc).isoformat(),
                'elapsed_seconds': round(time.monotonic() - mark, 3), 'binding': bindings[probe['id']]})
    with args.results.open('w', encoding='utf-8') as output:
        for row in sorted(rows, key=lambda row: row['probe']):
            print(json.dumps(row, sort_keys=True), file=output)


if __name__ == '__main__':
    try:
        main()
    except (ValueError, RuntimeError, OSError) as exc:
        print('oracle-glade-fast: ' + str(common.scrub(str(exc))), file=sys.stderr)
        sys.exit(1)
