"""Compare a Glade JSON test report with the saved native permutation observations."""
import json
import sys
from collections import Counter
from pathlib import Path

base = Path(__file__).resolve().parent
native = [json.loads(line) for line in (base / 'native.jsonl').read_text().splitlines()]
report = json.loads(Path(sys.argv[1]).read_text())
messages = {}
for suite in report['data']['suites']:
    for case in suite['cases']:
        key = int(case['className'][-2:]), case['methodName']
        assert key not in messages
        msg = case['problem']['message']
        assert msg.startswith('Assertion Failed: OBS|'), key
        payload = json.loads(msg.split('OBS|', 1)[1])
        ids = {payload['ownerControl']: '<owner>', payload['nonownerControl']: '<nonowner>', payload['userId']: '<actor>'}
        assert len(ids) == 3 and payload['queriedUserId'] == payload['userId'], key
        for r in payload['records']:
            assert r['Id'] == r['RecordId'], (key, 'UserRecordAccess.Id differs from RecordId')
            assert r['attributes']['url'].endswith('/' + r['Id']), (key, 'URL differs from record identity')
        text = json.dumps(payload)
        for ident, role in ids.items():
            text = text.replace(ident, role)
        messages[key] = json.loads(text)
assert len(messages) == 57 and len(native) == 66
assert set(messages) == {(r['api'], r['method']) for r in native}
orders = Counter()
for n in native:
    key = n['api'], n['method']
    want, got = n['payload'], messages[key]
    assert len(want['records']) == 2 and len(got['records']) == 2, key
    assert {r['RecordId'] for r in want['records']} == {'<owner>', '<nonowner>'}
    assert all(r['Id'] == r['RecordId'] and r['attributes']['url'].endswith('/'+r['Id']) for r in want['records'])
    if got['records'][0]['RecordId'] != want['records'][0]['RecordId']:
        orders['reversed'] += 1
        got = {**got, 'records': list(reversed(got['records']))}
    else:
        orders['identical'] += 1
    assert json.dumps(got, separators=(',', ':')) == json.dumps(want, separators=(',', ':')), key
print('Matched all 66 native payloads across 57 API/method pairs. Native/Glade record ordering:', dict(orders))
