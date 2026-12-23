#!/usr/bin/env python3
"""Build the local standard permission inventory from owned native captures."""
import csv
import html
import json
import re
from pathlib import Path

root = Path(__file__).resolve().parent.parent
capture = root / 'internal/apextest/testdata/conformance/permission_set_inventory'
links = capture / 'profile-links'
with (capture / 'org.tsv').open() as f:
    rows = [json.loads(r['exact_json'])['record'] for r in csv.DictReader(f, delimiter='\t')
            if r['capture'] == 'a62_anonymous.validated.json' and r['kind'] == 'queryRow'
            and json.loads(r['exact_json'])['queryId'] == 'all']
fresh = json.loads((links / 'permissions-67.json').read_text())['result']['records']
by_name = {r['Name']: r for r in fresh}
user_licenses = {r['Id']: r for r in json.loads((links / 'licenses-67.json').read_text())['result']['records']}
set_licenses = {r['Id']: r for r in json.loads((links / 'permlicenses-67.json').read_text())['result']['records']}
# First map each old-org license to the matching fresh-org license through a
# permission set with a stable native Name. The two remaining profile names
# are org-specific; license-sharing relationships disambiguate them.
license_map = {}
for r in rows:
    if r['Name'] in by_name:
        new = by_name[r['Name']]['LicenseId']
        old = r['LicenseId']
        if old in license_map and license_map[old] != new:
            raise ValueError('native license mapping is ambiguous')
        license_map[old] = new
unmatched = [r for r in fresh if r['Name'] not in {x['Name'] for x in rows}]
for r in rows:
    if r['Name'] in by_name:
        continue
    options = [x for x in unmatched if r['LicenseId'] not in license_map or x['LicenseId'] == license_map[r['LicenseId']]]
    if len(options) != 1:
        continue
    by_name[r['Name']] = options[0]
    license_map[r['LicenseId']] = options[0]['LicenseId']
    unmatched.remove(options[0])
# Once shared-license cases are resolved, exactly one singleton remains.
missing = [r for r in rows if r['Name'] not in by_name]
if len(missing) == len(unmatched) == 1:
    by_name[missing[0]['Name']] = unmatched[0]
    license_map[missing[0]['LicenseId']] = unmatched[0]['LicenseId']
if len(rows) != 88 or any(r['Name'] not in by_name for r in rows):
    raise ValueError('unexpected inventory or profile mapping')
license_ids = sorted(set(r['LicenseId'] for r in rows))
# Profile.UserType per (profile name, user license key) from the fresh-org
# Profile inventory (profile_usertype, API 67.0 anonymous P1).
user_types = {}
with (capture.parent / 'profile_usertype' / 'org.tsv').open() as f:
    for r in csv.DictReader(f, delimiter='\t'):
        if r['api'] == '67.0' and r['route'] == 'anonymous' and r['probe'] == 'P1' and r['record_kind'] == 'ROW':
            row = json.loads(r['native_row_json'])
            user_types[(row['Name'], row['UserLicense']['LicenseDefinitionKey'])] = row['UserType']
licenses = []
for ident in license_ids:
    new = license_map[ident]
    if new in user_licenses:
        src = user_licenses[new]
        licenses.append({'kind': 'UserLicense', 'name': src['Name'], 'key': src['LicenseDefinitionKey']})
    elif new in set_licenses:
        src = set_licenses[new]
        licenses.append({'kind': 'PermissionSetLicense', 'name': src['MasterLabel'], 'key': src['DeveloperName']})
    else:
        raise ValueError('native license is absent from the queried license inventories')
sets = []
for r in rows:
    native = by_name[r['Name']]
    dynamic = r['Name'] != native['Name']
    sets.append({'name': r['Name'] if not dynamic else '', 'label': r['Label'] if not dynamic else '',
                 'type': r['Type'], 'namespace': r['NamespacePrefix'], 'custom': r['IsCustom'],
                 'profile': (native.get('Profile') or {}).get('Name'),
                 'apiOnly': r['PermissionsApiUserOnly'], 'modifyAll': r['PermissionsModifyAllData'],
                 'viewAll': r['PermissionsViewAllData'], 'license': license_ids.index(r['LicenseId'])})
    profile = sets[-1]['profile']
    if profile:
        sets[-1]['userType'] = user_types[(profile, licenses[sets[-1]['license']]['key'])]

# Salesforce adds standard permission sets to existing releases. The later
# listing (standard_catalog_additions, APIs 50.0 through 68.0) supplies the sets
# the original inventory lacks and the current labels. Seeded IDs derive from
# row position, so a new set goes to the end.
additions = capture.parent / 'standard_catalog_additions'
def carriers(name):
    """Map API and test method to the observed lines of one capture."""
    result = {}
    with (additions / name).open() as f:
        for r in csv.DictReader(f, delimiter='\t', quoting=csv.QUOTE_NONE):
            result[r['api']] = {
                part.split('=', 1)[0]: part.split('Assertion Failed: ', 1)[1].split('\\n')
                for part in re.split(r'; (?=\w+=Fail )', html.unescape(r['outcome']))}
    if sorted(result) != [f'{v}.0' for v in range(50, 69)]:
        raise ValueError(f'{name}: expected one row at every API')
    return result
listings, details, set_grants = carriers('org.tsv'), {}, {}
def listed_sets(api):
    return [line.split('|')[1:] for method in ('s0', 's1', 's2') for line in listings[api][method][1:]]
current = listed_sets('68.0')
if any(listed_sets(api) != current for api in listings):
    raise ValueError('permission set listing differs by API')
for captured in (listings, carriers('sets.tsv')):
    for method, lines in captured['68.0'].items():
        if lines[0].startswith('ONE|'):
            name = lines[0].split('|')[1]
            details[name] = dict(line.split('=', 1) for line in lines[1:] if '=' in line)
            set_grants[name] = [line.split(' ')[1:] for line in lines[1:] if line.startswith('OP ')]
with (root / 'internal/storage/seeddata/saved_permission_set_checkboxes.tsv').open() as f:
    checkbox_names = {r['name'].lower(): r['name'] for r in csv.DictReader(f, delimiter='\t')}
license_keys = {('U:' if r['kind'] == 'UserLicense' else 'P:') + r['key']: i for i, r in enumerate(licenses)}
standard = {seed['name']: seed for seed in sets if not seed['profile']}
if standard.keys() - {row[0] for row in current}:
    raise ValueError('the later listing lacks an original permission set')
for name, label, kind, namespace, custom, license in current:
    label = name if label == '=' else label
    if name in standard:
        seed = standard[name]
        if [seed['type'], seed['namespace'], seed['custom'], seed['license']] != [kind, namespace, custom == '1', license_keys[license]]:
            raise ValueError(f'permission set changed beyond its label: {name}')
        seed['label'] = label
        continue
    enabled = {key for key, value in details[name].items() if value == 'true'}
    if enabled - checkbox_names.keys():
        raise ValueError(f'unknown permission fields of {name}: {sorted(enabled - checkbox_names.keys())}')
    enabled = {checkbox_names[key] for key in enabled}
    sets.append({'name': name, 'label': label, 'type': kind, 'namespace': namespace, 'custom': custom == '1',
                 'profile': None, 'apiOnly': 'PermissionsApiUserOnly' in enabled,
                 'modifyAll': 'PermissionsModifyAllData' in enabled, 'viewAll': 'PermissionsViewAllData' in enabled,
                 'license': license_keys[license], 'enabled': sorted(enabled)})
out = {'licenses': licenses, 'permissionSets': sets}
(root / 'internal/storage/seeddata/permission_inventory.json').write_text(json.dumps(out, indent=2, ensure_ascii=False) + '\n')

with (capture.parent / 'profile_field_inventory' / 'org.tsv').open() as f:
    observations = list(csv.DictReader(f, delimiter='\t'))
def field_inventory(api):
    return sorted((r['profile'], r['object'], r['field'], r['read'], r['edit'])
                  for r in observations if r['source_api'] == api)
if field_inventory('62.0') != field_inventory('67.0'):
    raise ValueError('profile field inventory differs by source API')
captured_rows = [dict(profile=profile, object=obj, field=field,
                      read=read == 'true', edit=edit == 'true')
                 for profile, obj, field, read, edit in field_inventory('67.0')
                 if field != '<no rows>']
payload = json.loads((capture.parent / 'profile_permission_rows/native-payload/s0-62-anonymous-fields.json').read_text())
field_rows = []
for item in payload:
    if item['kind'] != 'permissionRow':
        continue
    row = item['row']
    profile = row['Parent']['Profile']['Name']
    if profile in ('System Administrator', 'Standard User'):
        field_rows.append(dict(profile=profile, object=row['SobjectType'], field=row['Field'],
                               read=row['PermissionsRead'], edit=row['PermissionsEdit']))
if len(field_rows) != 94 or any(row not in captured_rows for row in field_rows):
    raise ValueError('original profile field rows no longer match native inventory')
# Existing seeded IDs derive from row position. Keep the original prefix stable.
field_rows.extend(row for row in captured_rows if row not in field_rows)
if len(field_rows) != 224:
    raise ValueError('expected 224 native selected field rows')
(root / 'internal/storage/seeddata/profile_field_permissions.json').write_text(json.dumps(field_rows, indent=2) + '\n')

# Preserve the original profile/object seed order: IDs derive from this index.
object_flags = ('PermissionsRead', 'PermissionsCreate', 'PermissionsEdit',
                'PermissionsDelete', 'PermissionsViewAllRecords', 'PermissionsModifyAllRecords')
original = json.loads((capture.parent / 'profile_account_contact_rows/objperm-62.json').read_text())['result']['records']
object_rows = [{'profile': r['Parent']['Profile']['Name'], 'object': r['SobjectType'],
                'flags': [r[flag] for flag in object_flags]} for r in original]
if len(object_rows) != 56:
    raise ValueError('expected 56 original profile object rows')
with (capture.parent / 'profile_object_inventory/org.tsv').open() as f:
    object_capture = list(csv.DictReader(f, delimiter='\t'))
def object_inventory(api):
    return sorted((r['profile'], r['object'], r['read'], r['create'], r['edit'],
                   r['delete'], r['view_all'], r['modify_all'])
                  for r in object_capture if r['source_api'] == api)
if object_inventory('62.0') != object_inventory('67.0'):
    raise ValueError('profile object inventory differs by source API')
by_object = {(r['profile'], r['object']): r for r in object_rows}
for profile, obj, read, create, edit, delete, view_all, modify_all in object_inventory('67.0'):
    if read == '<no rows>':
        continue
    row = dict(profile=profile, object=obj,
               flags=[v == 'true' for v in (read, create, edit, delete, view_all, modify_all)])
    previous = by_object.get((profile, obj))
    if previous is not None and previous != row:
        raise ValueError(f'profile object permission differs: {profile} {obj}')
    if previous is None:
        object_rows.append(row)
        by_object[(profile, obj)] = row
if len(object_rows) != 66:
    raise ValueError('expected 66 native profile object rows')
(root / 'internal/storage/seeddata/profile_object_permissions.json').write_text(json.dumps(object_rows, indent=0) + '\n')

# A captured user-field axis can constrain an object operation independently
# of its profile's object grant. Derive affected objects from the paired native
# observations instead of listing object names in the runtime.
shape = capture.parent / 'load_defaults_shape'
axis = json.loads((shape / 'axis.json').read_text())
with (shape / 'org.tsv').open() as f:
    observations = list(csv.DictReader(f, delimiter='\t'))
by_shape = {(r['source_api'], r['profile'], r[axis['axis']], r['subject']): r['observation']
            for r in observations if '.' not in r['subject']}
subjects = sorted({key[3] for key in by_shape})
requirements = []
for obj in subjects:
    controls = []
    for api in ('62.0', '67.0'):
        for profile in ('admin', 'standard'):
            before = by_shape[(api, profile, 'false', obj)]
            after = by_shape[(api, profile, 'true', obj)]
            if before not in ('create=true', 'create=false') or after not in ('create=true', 'create=false'):
                raise ValueError(f'invalid object create observation: {obj}')
            controls.append((profile, before, after))
    admin_changes = [(before, after) for profile, before, after in controls if profile == 'admin']
    standard_changes = [(before, after) for profile, before, after in controls if profile == 'standard']
    if len(set(admin_changes)) != 1 or len(set(standard_changes)) != 1:
        raise ValueError(f'object create observations differ by API: {obj}')
    if admin_changes[0] == ('create=false', 'create=true'):
        if standard_changes[0][0] != standard_changes[0][1]:
            raise ValueError(f'unsupported object permission interaction: {obj}')
        requirements.append(dict(object=obj, method=axis['method'], userField=axis['user_field']))
    elif any(before != after for _, before, after in controls):
        raise ValueError(f'unsupported object permission axis change: {obj}')
(root / 'internal/storage/seeddata/object_permission_requirements.json').write_text(json.dumps(requirements, indent=2) + '\n')

# Account and Contact ObjectPermissions and FieldPermissions rows of the
# standard permission sets, and the field rows of profile-owned sets beyond
# the two profiles seeded above (standard_permission_set_rows, anonymous, APIs
# 50.0, 62.0, 63.0 and 68.0). A parent is P:<profile> for a profile-owned set,
# S:<name> for another set, and N:<prefix>:<license> for a license parent.
# License-parented rows appear only from API 63.0; the runtime hides them
# from queries at earlier APIs.
with (capture.parent / 'standard_permission_set_rows' / 'org.tsv').open() as f:
    stdperm = {r['api']: html.unescape(r['outcome']).removeprefix('OBS ').split(';OBS ')
               for r in csv.DictReader(f, delimiter='\t')}
def stdperm_rows(api, licenses):
    return sorted(line for line in stdperm[api]
                  if licenses == line.split('|')[1].startswith('N:') and not line.startswith(('OPTOTAL', 'FPTOTAL')))
if stdperm_rows('50.0', False) != stdperm_rows('62.0', False) or stdperm_rows('62.0', False) != stdperm_rows('63.0', False) \
        or stdperm_rows('63.0', False) != stdperm_rows('68.0', False):
    raise ValueError('permission set rows differ by API')
if stdperm_rows('62.0', True) or stdperm_rows('63.0', True) != stdperm_rows('68.0', True):
    raise ValueError('license-parented rows differ from the captured API split')
named = {}
for seed in sets:
    if seed['name'] and not seed['profile']:
        if seed['name'] in named:
            raise ValueError(f'standard permission set name is ambiguous: {seed["name"]}')
        named[seed['name']] = seed['namespace']
seeded_profiles = {row['profile'] for row in field_rows}
seeded_fields = {(row['profile'], row['field'], row['read'], row['edit']) for row in field_rows}
seeded_objects = {(row['profile'], row['object']): row['flags'] for row in object_rows}
set_objects, set_fields, later_objects = [], [], []
added = {seed['name'] for seed in sets if 'enabled' in seed}
for line in stdperm_rows('68.0', False):
    kind, parent, obj, *rest = line.split('|')
    owner, name = parent.split(':', 1)
    if owner == 'S' and name not in named:
        raise ValueError(f'permission set is absent from the inventory: {name}')
    if kind == 'OP':
        flags = [c == '1' for c in rest[0]]
        if owner == 'P':
            if seeded_objects.get((name, obj)) != flags:
                raise ValueError(f'profile object row differs from the profile seed: {name} {obj}')
            continue
        # Seeded row IDs derive from position; rows of a later set go last.
        (later_objects if name in added else set_objects).append(
            dict(set=name, namespace=named[name], object=obj, flags=flags))
        continue
    prefix, count, listed = rest
    entries = listed.split(',')
    if prefix != '0PS' or len(entries) != int(count):
        raise ValueError(f'unexpected field row group: {parent} {obj}')
    if owner == 'P' and name in seeded_profiles:
        for entry in entries:
            field, flags = entry.split(':')
            if (name, f'{obj}.{field}', flags[0] == '1', flags[1] == '1') not in seeded_fields:
                raise ValueError(f'profile field row differs from the profile seed: {name} {obj}.{field}')
        continue
    # Two profile-owned sets can share a profile name; each lists every row,
    # so the group holds each field once per set.
    unique = sorted(set(entries))
    if len(entries) % len(unique) or sorted(unique * (len(entries) // len(unique))) != sorted(entries):
        raise ValueError(f'profile-owned sets of one profile list different rows: {name} {obj}')
    for entry in unique:
        field, flags = entry.split(':')
        set_fields.append({'set': name if owner == 'S' else '', 'namespace': named.get(name, '') if owner == 'S' else '',
                           'profile': name if owner == 'P' else '', 'object': obj, 'field': f'{obj}.{field}',
                           'read': flags[0] == '1', 'edit': flags[1] == '1'})
inventory_profiles = {seed['profile'] for seed in sets if seed['profile']}
if any(row['profile'] and row['profile'] not in inventory_profiles for row in set_fields):
    raise ValueError('captured profile is absent from the permission inventory')
# The added sets list every object they grant, not just Account and Contact.
for name in (seed['name'] for seed in sets if 'enabled' in seed):
    listed = {row['object'] for row in later_objects if row['set'] == name}
    for obj, flags in set_grants[name]:
        if obj in listed:
            continue
        if obj in ('Account', 'Contact'):
            raise ValueError(f'captures disagree on {name} {obj}')
        later_objects.append(dict(set=name, namespace=named[name], object=obj, flags=[c == '1' for c in flags]))
set_objects += later_objects
# A license parent is N:0PL:PSL:<DeveloperName> or N:100:UL:<LicenseDefinitionKey>.
# Its label comes from the queried license inventories, so the seed can add a
# license the permission set inventory does not reference.
set_license_names = {r['DeveloperName']: r['MasterLabel'] for r in set_licenses.values()}
user_license_names = {r['LicenseDefinitionKey']: r['Name'] for r in user_licenses.values()}
license_objects = []
for line in stdperm_rows('68.0', True):
    kind, parent, obj, flags = line.split('|')
    _, prefix, license = parent.split(':', 2)
    source, key = license.split(':', 1)
    if kind != 'OP' or (prefix, source) not in (('0PL', 'PSL'), ('100', 'UL')):
        raise ValueError(f'unexpected license-parented row: {line}')
    names = set_license_names if source == 'PSL' else user_license_names
    if key not in names:
        raise ValueError(f'license is absent from the queried license inventories: {key}')
    license_objects.append({'kind': 'PermissionSetLicense' if source == 'PSL' else 'UserLicense',
                            'key': key, 'name': names[key], 'object': obj, 'flags': [c == '1' for c in flags]})
if len(license_objects) != 82:
    raise ValueError(f'expected 82 license-parented object rows, got {len(license_objects)}')
with (root / 'internal/storage/seeddata/standard_permission_set_rows.json').open('w') as f:
    f.write('{"objects": [\n' + ',\n'.join(json.dumps(r) for r in set_objects) + '\n],\n')
    f.write('"licenseObjects": [\n' + ',\n'.join(json.dumps(r) for r in license_objects) + '\n],\n')
    f.write('"fields": [\n' + ',\n'.join(json.dumps(r) for r in set_fields) + '\n]}\n')
