"""Compare grid replays with their native observations."""
import collections
from dataclasses import dataclass
import hashlib
import json
import re
from typing import Callable


_SHA256 = re.compile(r'[0-9a-f]{64}')
_APIS = {f'{version}.0' for version in range(50, 69)}
_DEFAULT_SHAPES = '6d8f429bd762771168fc183238a04ccf8453deb2260ee0dd0e104ef235f8e3c1'


@dataclass(frozen=True)
class SavedMethodShape:
    method: str
    exception_type: str | None
    message_value: Callable[[str], str | bool | None]
    debug: bool = False
    exception_type_sha256: str | None = None

    def match(self, outcome):
        if not isinstance(outcome, list) or len(outcome) != 1 or not isinstance(outcome[0], dict):
            return None
        envelope = dict(outcome[0])
        message = envelope.pop('message', None)
        expected = {'method': self.method, 'exception_type': self.exception_type, 'status': 'fail'}
        if self.debug:
            expected['debug'] = []
        if self.exception_type_sha256 is not None:
            exception_type = envelope.get('exception_type')
            if not isinstance(exception_type, str):
                return None
            encoded = exception_type.encode('utf-8', errors='surrogatepass')
            envelope['exception_type'] = hashlib.sha256(encoded).hexdigest()
            expected['exception_type'] = self.exception_type_sha256
        if envelope == expected and isinstance(message, str):
            return self.message_value(message)
        return None


def incident_value(prefix, *causes):
    codes = '|'.join(str(cause) for cause in causes)
    pattern = re.compile(rf'{re.escape(prefix)}: [0-9]+-[0-9]+ \((?P<cause>{codes})\) \((?P=cause)\)')

    def value(message):
        match = pattern.fullmatch(message)
        return match['cause'] if match else None

    return value


_APEX_INTEGER_TOKEN = r'(?:0|-?[1-9][0-9]{0,9})'


def identity_hash_value(prefix):
    pattern = re.compile(
        re.escape(prefix + 'C126_RESULT|C126HASH_005|')
        + rf'\{{"other":({_APEX_INTEGER_TOKEN}),"sameAgain":(?P<same>{_APEX_INTEGER_TOKEN}),"sameFirst":(?P=same)\}}'
    )

    def value(message):
        match = pattern.fullmatch(message)
        if match:
            other, same = map(int, match.groups())
            if other != same and all(-(2**31) <= number < 2**31 for number in (other, same)):
                return True
        return None

    return value


_LIST_INCIDENT = incident_value('Internal Salesforce Error', -224041831)
_DECIMAL_INCIDENT = incident_value('Internal Salesforce Error', -224041831, 1451946182)
_FEATURE_INCIDENT = incident_value('Salesforce System Error', 1388168446)

# The saved fingerprints and complete native witnesses are described in
# docs/api68/api68-volatile-model.md. C refers to complete.jsonl.
_SAVED_SHAPES = {
    ('default', source, _DEFAULT_SHAPES): SavedMethodShape(method, None, _LIST_INCIDENT)
    for source, method in (
        ('fafecef7391c05b3c8f71f3b5531b21621dd520f030a52281b2f21ca89b123ea', 'probe'),    # C:18013–18031
        ('a1ddbf47ccae892daa56177c3f2e935d7363bb7fd37d5717f2d6a14d244fb0cf', 'observe'),  # C:20293–20311
        ('2c68c7f9bd45b9327b17d714931e1e40bbad36b0509d4a3d24e861d0d8a70438', 'probe'),    # C:21813–21831
        ('7b94d9c199a6eed3de48fbc22176771fa148e3c10443b3a104c63c11308c6124', 'observe'),  # C:25708–25726
        ('1f5c988fc72aaaebc94388a667549283e308b24e8ed78a6f9efc715a0ff22e2e', 'observe'),  # C:15163–15181
        ('ba25bf0ec0f659f38aff814b505bc2f4167fab754982b9239037d580687f05d9', 'probe'),    # C:25746–25764
        ('4b23c10c7c44a5a6101259e21a7b0f51c4fe389356359cf40e0b8dd0d923576e', 'probe'),    # C:22288–22306
        ('098003025a00c6c9fd601887e002e1c3c8e3e98da788e99494b509a86f7a9167', 'probe'),    # C:15771–15789
        ('1b092a4a6048dcc9a67e985547b16907ea959a38b4eff92f2e5953674ddba090', 'observe'),  # C:25290–25308
    )
}
_SAVED_SHAPES.update({
    # C:17899–17917
    ('default', 'de342de34e6511c5bf43946b2d92c0856907f7bc5f723413f82a551832a7dd18', _DEFAULT_SHAPES):
        SavedMethodShape('observe', None, incident_value('Internal Salesforce Error', 1451946182)),
    # C:1–19
    ('default', '66eab896267c31ef9750b6530b65cb0ef5116c123ebae21f2cb3b8815c483382', _DEFAULT_SHAPES):
        SavedMethodShape('probe', None, _DECIMAL_INCIDENT, debug=True),
    # C:128935–128953
    ('default-c727dd92a4741b98', 'd4d72c9523489c06f42436dfd3250e86eab142daccb0960e64778b91e06c2d74',
     'c6aa30f9a163a0ff8fad9e52966bc6c42c6a959e4849b4635aff44518ded0ab3'):
        SavedMethodShape('nullSet', 'System.UnexpectedException', _FEATURE_INCIDENT),
    # C:19400–19418
    ('default-e340bad75d3d39fd', 'e8696981dde1ae1a73e7378fdbababf3f6c8c5462c66ee281f50555354ac9d3a',
     '96a733956afaa31f069b4112c24a94b924d174e0571894f64ebec0ef7c94b99f'):
        SavedMethodShape('observe', 'System.AssertException', identity_hash_value('Assertion Failed: ')),
    # C:26449–26467
    ('default', '0c12fcda2330b5c25440840cb5221174ed8fe3440d5db077bfeb25b5ff2c825b', _DEFAULT_SHAPES):
        SavedMethodShape(
            'probe', None, identity_hash_value(''),
            exception_type_sha256='98e21e93ecdff2b5d67852ed1cf8ec74b0ffab34951d02426cd9bfbdfa4996d1',
        ),
})


def canonical_json(value):
    return json.dumps(value, sort_keys=True, ensure_ascii=False)


def equal_outcomes(native, local, shape):
    if canonical_json(native) == canonical_json(local):
        return True
    if shape is None:
        return False
    native_value = shape.match(native)
    return native_value is not None and native_value == shape.match(local)


def version_order(version):
    return tuple(int(part) for part in version.split('.')), version


def ranges(versions):
    groups = []
    for version in sorted(versions, key=version_order):
        major = int(version.split('.')[0])
        if groups and version == f'{major}.0' and groups[-1][-1] == f'{major - 1}.0':
            groups[-1].append(version)
        else:
            groups.append([version])
    return [group[0] if len(group) == 1 else f'{group[0]}–{group[-1]}' for group in groups]


def capture_digests(capture):
    binding = capture.get('binding')
    if isinstance(binding, dict):
        digests = binding.get('manifest'), binding.get('shapes')
        if all(isinstance(digest, str) and _SHA256.fullmatch(digest) for digest in digests):
            return digests
    return None


def compare(native, glade, *, record_incompatible=False):
    details = []
    for key in sorted(native.keys() | glade.keys(), key=lambda k: (k[0], version_order(k[1]))):
        n, g = native.get(key), glade.get(key)
        version = key[1]
        if any(capture is not None and capture.get('version', version) != version for capture in (n, g)):
            if not record_incompatible:
                raise ValueError(f'incompatible capture version for {key}')
            status = 'incompatible-capture'
        elif n and g and (n['kind'], n['org_shape']) != (g['kind'], g['org_shape']):
            if not record_incompatible:
                raise ValueError(f'incompatible kind or org shape for {key}')
            status = 'incompatible-capture'
        elif n is None or g is None:
            status = 'missing-native' if n is None else 'missing-glade'
        elif n['status'] != 'observed' or g['status'] != 'observed':
            status = 'unobserved'
        elif (digests := capture_digests(n)) is None or digests != capture_digests(g):
            if not record_incompatible:
                raise ValueError(f'incompatible source or scratch definition for {key}')
            status = 'incompatible-capture'
        else:
            shape = None
            if n['kind'] == 'apex-test' and version in _APIS and n.get('version') == g.get('version') == version:
                shape = _SAVED_SHAPES.get((n['org_shape'], *digests))
            status = 'equal' if equal_outcomes(n['outcome'], g['outcome'], shape) else 'different'
        details.append({'probe': key[0], 'version': key[1], 'kind': (n or g)['kind'], 'status': status})
    return details


def report(details):
    byprobe = collections.defaultdict(list)
    bykind = collections.defaultdict(collections.Counter)
    for d in details:
        byprobe[(d['probe'], d['kind'])].append(d)
        bykind[d['kind']][d['status']] += 1
    lines = [
        '# Version oracle diff', '', 'Counts cover keys present on either side.', '',
        '| Kind | Equal | Different | Missing native | Missing Glade | Unobserved | Incompatible captures |',
        '| --- | ---: | ---: | ---: | ---: | ---: | ---: |',
    ]
    for kind, c in sorted(bykind.items()):
        lines.append(f"| {kind} | {c['equal']} | {c['different']} | {c['missing-native']} | {c['missing-glade']}"
                     f" | {c['unobserved']} | {c['incompatible-capture']} |")
    lines += ['', '| Probe | Kind | Different versions | First difference B | Incomplete versions |',
              '| --- | --- | --- | --- | --- |']
    for (probe, kind), rows in sorted(byprobe.items()):
        differing = [r['version'] for r in rows if r['status'] == 'different']
        missing = [r['version'] for r in rows if r['status'] not in ('equal', 'different')]
        b = min(differing, key=version_order) if differing else '—'
        lines.append(f"| {probe} | {kind} | {', '.join(ranges(differing)) or '—'} | {b} | {', '.join(ranges(missing)) or '—'} |")
    return '\n'.join(lines) + '\n'
