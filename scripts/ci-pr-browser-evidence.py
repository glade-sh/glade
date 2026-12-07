#!/usr/bin/env python3
"""Merge PR worker browser evidence and run the Browser workflow validator."""
import json
import os
from pathlib import Path
import re
import subprocess
import sys
from ci_pr_browser_authorities import expected_tests, node_package, validator_source
from ci_worker_jobs import artifact_identity, latest_worker_artifacts

source, target, jobs_path = map(Path, sys.argv[1:])
validator = validator_source()
expected = expected_tests()
packages = {package for package, _ in expected}
producers = {
    worker['shard']: packages.intersection(worker['packages'])
    for worker in json.loads(os.environ['PR_PLAN'])['include']
    if packages.intersection(worker['packages'])
}

candidates = []
for directory in source.iterdir():
    match = re.fullmatch(r'pr-browser-\d+-(\d+)-(-?\d+)', directory.name)
    if directory.is_dir() and match:
        attempt, shard = map(int, match.groups())
        candidates.append((shard, attempt, directory))

# download-artifact extracts a sole match directly into the input directory.
if any((source / name).exists() for name in ('identity.json', 'events.jsonl', 'node-test.log')):
    if candidates:
        raise ValueError('mixed flattened and named browser artifacts')
    shard, attempt = artifact_identity(source)
    candidates.append((shard, attempt, source))

latest = latest_worker_artifacts(candidates, source, producers, jobs_path)
missing = sorted(producers.keys() - latest.keys())
missing_packages = set()
for shard in missing:
    missing_packages.update(producers[shard])
for shard in latest:
    missing_packages.difference_update(producers[shard])
allow_missing_node = node_package(packages) in missing_packages
events = []
for path in sorted(path for root in latest.values() for path in root.rglob('events.jsonl')):
    for line in path.read_text().splitlines():
        event = json.loads(line)
        key = (event.get('Package'), event.get('Test', '').split('/', 1)[0])
        if key in expected:
            events.append(line)
node_logs = [path for root in latest.values() for path in root.rglob('node-test.log')]
if len(node_logs) > 1 or (not node_logs and not allow_missing_node):
    raise SystemExit(f'expected one Node test log, found {len(node_logs)}')
artifacts = target / 'ci-artifacts/browser'
artifacts.mkdir(parents=True, exist_ok=True)
(artifacts / 'go-test.json').write_text(''.join(line + '\n' for line in events))
node_artifact = artifacts / 'node-test.log'
if node_logs:
    node_artifact.write_bytes(node_logs[0].read_bytes())
else:
    node_artifact.unlink(missing_ok=True)
env = dict(os.environ, GITHUB_WORKSPACE=str(target.resolve()))
scope = json.dumps([sorted(missing_packages), allow_missing_node])
subprocess.run([sys.executable, '-c', validator, scope], env=env, check=True)
# Publish cancellation evidence only after every available payload passes.
if missing:
    if os.environ.get('GITHUB_OUTPUT'):
        with open(os.environ['GITHUB_OUTPUT'], 'a', encoding='utf-8') as output:
            output.write(f'missing-shards={json.dumps(missing)}\n')
    raise SystemExit(f'missing planned browser worker evidence: {missing}')
