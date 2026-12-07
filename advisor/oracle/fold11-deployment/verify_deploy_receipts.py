"""Verify indexed deployment evidence against the original native receipts."""
import argparse
from collections import Counter
from pathlib import Path

from replay_deploy_keys import (component_failures, indexed, load_keys, load_native,
                                native_outcome, probe_version, read_jsonl, strict_status)


def verify(directory, capture=None):
    keys = load_keys(directory / 'keys.tsv')
    receipts = load_native(directory, keys)
    paths = {'baseline': directory / 'baseline.jsonl',
             'candidate': capture or directory / 'candidate.jsonl'}
    captures = {phase: indexed(read_jsonl(path), probe_version) for phase, path in paths.items()}
    for phase, rows in captures.items():
        if rows.keys() != keys.keys():
            raise ValueError(f'{phase} key coverage differs from the index')
    fixed = 0
    for key, row in keys.items():
        receipt = receipts[key]
        original = native_outcome(key, row, receipts)
        for phase, rows in captures.items():
            observed = rows[key]
            if observed['status'] != 'observed' or any(
                    observed[field] != receipt[field] for field in ('kind', 'org_shape')):
                raise ValueError(f'{phase} incompatible capture at {key}')
            if strict_status(original, observed['outcome']) != row[phase + '_strict']:
                raise ValueError(f'{phase} strict comparison differs at {key}')

        expected = component_failures(original, native=True)
        actual = component_failures(captures['candidate'][key]['outcome'], native=False)
        if not expected:
            raise ValueError(f'no native deployment failure at {key}')
        counts = (str(sum(expected.values())), '' if actual is None else str(sum(actual.values())),
                  str(sum((expected & (actual or Counter())).values())))
        matches = expected == actual
        if (counts != tuple(row[k] for k in ('native_failures', 'candidate_failures', 'matching_failures'))
                or matches != (row['deployment'] == 'component match')):
            raise ValueError(f'component evidence differs at {key}')
        fixed += matches
    print(f'{len(keys)} compared, {fixed} component matches, {len(keys) - fixed} open')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('directory', type=Path)
    parser.add_argument('--capture', type=Path)
    args = parser.parse_args()
    verify(args.directory, args.capture)
