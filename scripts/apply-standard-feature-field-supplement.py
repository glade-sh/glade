#!/usr/bin/env python3
"""Add fields that only some org shapes describe to the broad describe input.

Input is internal/storage/testdata/standard_feature_fields:
  describes.json.gz  REST describe field entries (object -> fields) from the
                     feature-enabled scratch orgs, after the reviewed sanitizer
                     (glade-tools scripts/sanitize-standard-describe-catalog.mjs)
                     and the complete-list picklist rule below.
  feature_fields.tsv object, field, groups, since, until, type, versions, developer.
                     groups are alternative feature groups separated by "|",
                     the features of one group by "+"; "-" is a field that
                     needs no feature. developer is "0" for a no-feature field
                     that a plain Developer-edition org does not describe
                     (listed under plain_developer_absent), "1" when it does,
                     and "-" for feature-gated rows.

Every field is added to the catalog and listed under feature_enabled_fields in
standard_field_surfaces.json. The storage policy adds the catalog field to a
definition only for an org shape that has one of its groups, and an empty group
(an ungated field) always applies. The
versions column (one bit per API version 50.0 to 68.0) is read by
generate-standard-feature-describes.py into fieldVersions.

Run the pack and field-order generators afterwards (docs/STANDARD_OBJECT_SCHEMA.md).
"""
import csv
import gzip
import json
from pathlib import Path

root = Path(__file__).resolve().parents[1]
storage = root / 'internal/storage'
fixture = storage / 'testdata/standard_feature_fields'
with gzip.open(storage / 'standard_describe_catalog.json.gz', 'rt') as f:
    bundle = json.load(f)
with gzip.open(fixture / 'describes.json.gz', 'rt') as f:
    native = json.load(f)['describes']
with (fixture / 'feature_fields.tsv').open() as f:
    rows = list(csv.DictReader(f, delimiter='\t'))

surface_path = storage / 'standard_field_surfaces.json'
surface = json.loads(surface_path.read_text())
added = gated = 0
seen = set()
for row in rows:
    obj, name = row['object'], row['field']
    if (obj, name) in seen:
        raise ValueError(f'duplicate row {obj}.{name}')
    seen.add((obj, name))
    fields = bundle['describes'][obj]['fields']
    source = next((item for item in native[obj]['fields'] if item['name'] == name), None)
    if source is None:
        raise ValueError(f'{obj}.{name} has no describe entry')
    if str(source['type']) != row['type']:
        raise ValueError(f'{obj}.{name} type differs from the evidence row')
    if not any(item['name'] == name for item in fields):
        fields.append(json.loads(json.dumps(source)))
        added += 1
    # An empty group is always satisfied: the field is described with no feature.
    groups = [[]] if row['groups'] == '-' else [group.split('+') for group in row['groups'].split('|')]
    surface['objects'].setdefault(obj, {}).setdefault('feature_enabled_fields', {})[name] = groups
    if row['developer'] == '0':
        absent = surface['objects'][obj].setdefault('plain_developer_absent', [])
        if name not in absent:
            absent.append(name)
    gated += 1

path = storage / 'standard_describe_catalog.json.gz'
with path.open('wb') as f:
    with gzip.GzipFile(fileobj=f, mode='wb', filename='', mtime=0) as out:
        out.write(json.dumps(bundle, separators=(',', ':'), ensure_ascii=False).encode())


def dump(value, depth=0):
    pad = ' ' * (depth + 1)
    if isinstance(value, dict):
        if not value:
            return '{}'
        body = ',\n'.join(f'{pad}{json.dumps(key)}: {dump(item, depth + 1)}' for key, item in value.items())
        return '{\n' + body + '\n' + ' ' * depth + '}'
    if isinstance(value, list):
        if value and all(isinstance(item, list) and all(isinstance(x, str) for x in item) for item in value):
            return '[' + ', '.join(json.dumps(item, ensure_ascii=False) for item in value) + ']'
        if not value:
            return '[]'
        body = ',\n'.join(f'{pad}{dump(item, depth + 1)}' for item in value)
        return '[\n' + body + '\n' + ' ' * depth + ']'
    return json.dumps(value, ensure_ascii=False)


surface_path.write_text(dump(surface) + '\n')
print(f'added {added} catalog fields; {gated} feature-enabled entries')
