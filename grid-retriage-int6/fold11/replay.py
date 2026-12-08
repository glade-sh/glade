#!/usr/bin/env python3
"""Replay one row-key TSV with its original chunk manifests and literal oracle diff."""
import argparse
from collections import defaultdict
import csv
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory

GRID = Path(__file__).resolve().parents[1]
TOOLS = GRID / 'tools'


def verify_replay_binding(binding, manifest, shape):
    # Digests of the two independently built cloud overlays (identical) and
    # oracle-glade-fast's runner bundle used for the retained evidence.
    expected = {
        'binary': 'c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03',
        'runner': '4910c7356f4f2374f5177c6b529b52a65320fe8d9ff87a9058a96ae1e60aa215',
        'path': 'fast',
        'manifest': manifest,
        'shapes': shape,
    }
    if any(binding.get(field) != value for field, value in expected.items()):
        raise ValueError('wrong Glade executable, runner, fixture or shape')


def key(row):
    return row['probe'], row['version']


def selected_chunks(keys):
    native = {}
    groups = defaultdict(set)
    for chunk in sorted((GRID / 'chunks').glob('chunk-*.jsonl')):
        for line in chunk.read_text().splitlines():
            row = json.loads(line)
            pair = key(row)
            if pair not in keys:
                continue
            if pair in native:
                raise ValueError(f'duplicate native capture {pair}')
            native[pair] = dict(kind=row['kind'], org_shape=row['org_shape'],
                                status='observed', outcome=row['native'])
            groups[chunk.stem, row['version']].add(row['probe'])
    if native.keys() != keys:
        raise ValueError('missing native captures')
    return native, groups


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('keys', type=Path)
    parser.add_argument('binary', type=Path)
    parser.add_argument('out', type=Path)
    args = parser.parse_args()
    with args.keys.open() as source:
        pairs = [key(row) for row in csv.DictReader(source, delimiter='\t')]
    keys = set(pairs)
    if not keys or len(keys) != len(pairs):
        raise ValueError('empty or duplicate row selection')
    native, groups = selected_chunks(keys)
    replays = {}
    with TemporaryDirectory(prefix='fold11-replay-') as directory:
        for (chunk, version), probes in sorted(groups.items()):
            work = Path(directory) / chunk / version
            work.mkdir(parents=True)
            ids = work / 'ids.txt'
            ids.write_text(''.join(p + '\n' for p in sorted(probes)))
            results = work / 'results.jsonl'
            manifest = GRID / 'oracle-root' / f'manifest-{chunk}.jsonl'
            subprocess.run([sys.executable, TOOLS / 'oracle-glade-fast.py', manifest,
                            '--binary', args.binary, '--versions', version, '--ids', ids,
                            '--results', results], check=True)
            rows = [json.loads(line) for line in results.read_text().splitlines()]
            expected = {(p, version) for p in probes}
            if {key(row) for row in rows} != expected or len(rows) != len(probes):
                raise ValueError(f'incomplete or unexpected replay of {chunk} {version}')
            replays.update((key(row), row) for row in rows)
    # The archived chunks are projections without native manifest fingerprints.
    # Use the same exact-outcome comparison API as replay_chunk.py.
    sys.path.insert(0, str(TOOLS))
    spec = importlib.util.spec_from_file_location('oracle_diff', TOOLS / 'oracle-diff.py')
    diff = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(diff)
    details = diff.compare(native, replays)
    if len(details) != len(keys) or any(d['status'] not in ('equal', 'different') for d in details):
        raise ValueError('incomplete comparison')
    args.out.parent.mkdir(parents=True, exist_ok=True)
    with args.out.open('w') as stream:
        for pair in sorted(keys):
            print(json.dumps(replays[pair], sort_keys=True), file=stream)
    args.out.with_suffix('.diff.md').write_text(diff.report(details))


if __name__ == '__main__':
    main()
