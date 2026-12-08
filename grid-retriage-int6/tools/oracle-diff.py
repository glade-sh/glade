"""Literal comparison of the clock replay and its native observations."""
import collections
import json


def ranges(versions):
    nums = sorted(int(v.split('.')[0]) for v in versions)
    groups = []
    for n in nums:
        if groups and n == groups[-1][-1] + 1:
            groups[-1].append(n)
        else:
            groups.append([n])
    return [f'{g[0]}.0' if len(g) == 1 else f'{g[0]}.0–{g[-1]}.0' for g in groups]


def compare(native, glade):
    details = []
    for key in sorted(native.keys() | glade.keys(), key=lambda k: (k[0], int(k[1].split('.')[0]))):
        n, g = native.get(key), glade.get(key)
        if n and g and (n['kind'], n['org_shape']) != (g['kind'], g['org_shape']):
            raise ValueError(f'incompatible kind or org shape for {key}')
        if n is None or g is None:
            status = 'missing-native' if n is None else 'missing-glade'
        elif n['status'] != 'observed' or g['status'] != 'observed':
            status = 'unobserved'
        else:
            native_value = json.dumps(n['outcome'], sort_keys=True, ensure_ascii=False)
            glade_value = json.dumps(g['outcome'], sort_keys=True, ensure_ascii=False)
            status = 'equal' if native_value == glade_value else 'different'
        details.append({'probe': key[0], 'version': key[1], 'kind': (n or g)['kind'], 'status': status})
    return details


def report(details):
    byprobe = collections.defaultdict(list)
    bykind = collections.defaultdict(collections.Counter)
    for d in details:
        byprobe[(d['probe'], d['kind'])].append(d)
        bykind[d['kind']][d['status']] += 1
    lines = ['# Version oracle diff', '', '| Kind | Equal | Different | Missing native | Missing Glade | Missing both | Unobserved | Skipped probes |',
             '| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |']
    for kind, c in sorted(bykind.items()):
        lines.append(f"| {kind} | {c['equal']} | {c['different']} | {c['missing-native']} | {c['missing-glade']} | {c['missing-both']} | {c['unobserved']} | {c['skipped']} |")
    lines += ['', '| Probe | Kind | Different versions | First difference B | Incomplete versions |',
              '| --- | --- | --- | --- | --- |']
    for (probe, kind), rows in sorted(byprobe.items()):
        differing = [r['version'] for r in rows if r['status'] == 'different']
        missing = [r['version'] for r in rows if r['status'] not in ('equal', 'different')]
        b = min(differing, key=lambda v: int(v.split('.')[0])) if differing else '—'
        lines.append(f"| {probe} | {kind} | {', '.join(ranges(differing)) or '—'} | {b} | {', '.join(ranges(missing)) or '—'} |")
    return '\n'.join(lines) + '\n'
