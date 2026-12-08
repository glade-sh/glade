#!/usr/bin/env python3
"""Drop custom-entity and placeholder picklist entries from the broad describe input.

Restore the reviewed Knowledge entries from the previous catalog at their
original field slots. They stay outside the public allowlist used to sanitize
org exports. Run the pack and field-order generators afterwards.
"""
import gzip
import importlib.util
import json
from collections import defaultdict
from pathlib import Path

root = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location('allowlist', root / 'scripts/generate-standard-picklist-allowlist.py')
allowlist = importlib.util.module_from_spec(spec)
spec.loader.exec_module(allowlist)

catalog = root / 'internal/storage'
baseline = defaultdict(list)
for line in (catalog / 'testdata/knowledge_entity_picklists/catalog-baseline.tsv').read_text().splitlines():
    object_name, field_name, value, label, predecessor = line.split('\t')
    baseline[object_name, field_name].append((value, None if label == '-' else label, predecessor))

path = catalog / 'standard_describe_catalog.json.gz'
with gzip.open(path, 'rt') as f:
    bundle = json.load(f)
removed = 0
for object_name, describe in bundle['describes'].items():
    for field in describe.get('fields', []):
        entries = field.get('picklistValues') or []
        restored = baseline.get((object_name, field['name']), [])
        if not entries and not restored:
            continue
        preserve = {value for value, _, _ in restored}
        kept = [entry for entry in entries if allowlist.standard_value(entry.get('value') or '') or entry.get('value') in preserve]
        removed += len(entries) - len(kept)
        for value, label, predecessor in restored:
            values = [entry['value'] for entry in kept]
            if value in values:
                continue
            index = values.index(predecessor) + 1 if predecessor != '-' else 0
            kept.insert(index, {'active': True, 'defaultValue': False, 'label': label, 'validFor': None, 'value': value})
        field['picklistValues'] = kept
with path.open('wb') as f:
    with gzip.GzipFile(fileobj=f, mode='wb', filename='', mtime=0) as out:
        out.write(json.dumps(bundle, separators=(',', ':'), ensure_ascii=False).encode())
print(f'removed {removed} custom-entity or placeholder picklist entries')
