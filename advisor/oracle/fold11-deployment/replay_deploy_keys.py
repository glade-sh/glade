"""Replay selected deployment keys against the original native receipts."""
import argparse
from collections import Counter
import csv
from hashlib import sha256
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
from xml.etree import ElementTree as ET


HERE = Path(__file__).resolve().parent
FIXTURES = HERE / 'replay-fixtures'
NAMESPACE = 'http://soap.sforce.com/2006/04/metadata'
ET.register_namespace('', NAMESPACE)
VERSIONED_SIDECARS = ('.trigger-meta.xml', '.page-meta.xml', '.component-meta.xml')
METADATA_TYPES = {
    'classes': ('ApexClass', '.cls'),
    'triggers': ('ApexTrigger', '.trigger'),
    'pages': ('ApexPage', '.page'),
    'components': ('ApexComponent', '.component'),
    'flows': ('Flow', '.flow'),
    'permissionsetgroups': ('PermissionSetGroup', '.permissionsetgroup'),
    'permissionsets': ('PermissionSet', '.permissionset'),
    'mutingpermissionsets': ('MutingPermissionSet', '.mutingpermissionset'),
}


def read_jsonl(path):
    with path.open(encoding='utf-8') as stream:
        return [json.loads(line) for line in stream if line.strip()]


def indexed(rows, key):
    result = {}
    for row in rows:
        value = key(row)
        if value in result:
            raise ValueError(f'duplicate replay key {value}')
        result[value] = row
    return result


def probe_version(row):
    return row['probe'], row['version']


def load_keys(path):
    with path.open(encoding='utf-8', newline='') as stream:
        keys = indexed(csv.DictReader(stream, delimiter='\t'), probe_version)
    if not keys:
        raise ValueError('expected at least one probe/version key')
    return keys


def load_native(directory, keys):
    receipts = indexed(read_jsonl(directory / 'native.jsonl'), probe_version)
    if receipts.keys() != keys.keys():
        raise ValueError('native receipt coverage differs from the index')
    return receipts


def json_digest(value):
    return sha256(json.dumps(value, sort_keys=True, separators=(',', ':')).encode()).hexdigest()


def native_outcome(key, row, receipts):
    outcome = receipts[key]['native']
    if json_digest(outcome) != row['native_receipt_sha256']:
        raise ValueError(f'native receipt hash differs at {key}')
    return outcome


def version_metadata(path, version, metadata=None):
    if metadata is None:
        tree = ET.Element(f'{{{NAMESPACE}}}ApexClass')
    else:
        tree = ET.fromstring(metadata)
    namespace = tree.tag.rpartition('}')[0] + '}' if tree.tag.startswith('{') else ''
    element = tree.find(namespace + 'apiVersion')
    if element is None:
        element = ET.SubElement(tree, namespace + 'apiVersion')
    element.text = version
    if metadata is None:
        ET.SubElement(tree, namespace + 'status').text = 'Active'
    ET.ElementTree(tree).write(path, encoding='utf-8', xml_declaration=True)


def stage_project(project, fixture, version):
    definition = fixture['definition']
    config = {
        'sourceApiVersion': version,
        'packageDirectories': [{'path': 'force-app', 'default': True}],
    }
    if definition.get('namespace'):
        config['namespace'] = definition['namespace']
    (project / 'sfdx-project.json').write_text(json.dumps(config), encoding='utf-8')
    (project / 'config').mkdir()
    (project / 'config/project-scratch-def.json').write_text(json.dumps(definition), encoding='utf-8')

    source_root = project / 'force-app/main/default'
    for relative, fixture_file in fixture['files'].items():
        path = source_root / relative
        original = FIXTURES / 'source' / fixture_file
        path.parent.mkdir(parents=True, exist_ok=True)
        if path.suffix == '.cls':
            path.write_text(original.read_text(encoding='utf-8'), encoding='utf-8')
            version_metadata(path.with_name(path.name + '-meta.xml'), version)
        elif path.name.endswith(VERSIONED_SIDECARS):
            version_metadata(path, version, original.read_bytes())
        else:
            shutil.copyfile(original, path)
    return source_root


def verify_payload(source_root, fixture, row):
    if not row.get('staged_payload_sha256'):
        return
    files = {path.relative_to(source_root).as_posix(): sha256(path.read_bytes()).hexdigest()
             for path in source_root.rglob('*') if path.is_file()}
    if json_digest(files) != row['staged_payload_sha256']:
        raise ValueError(f'staged payload differs at {probe_version(row)}')
    if json_digest(fixture['definition']) != row['shape_sha256']:
        raise ValueError(f'scratch shape differs at {probe_version(row)}')


def check_deployment(binary, fixture, row):
    with tempfile.TemporaryDirectory(prefix='oracle-deploy-') as tmp:
        project = Path(tmp)
        source_root = stage_project(project, fixture, row['version'])
        verify_payload(source_root, fixture, row)
        proc = subprocess.run(
            [binary, 'check', '--project', project, '--json', '--no-cache', '--no-progress'],
            env=dict(os.environ, GLADE_ORACLE_DEPLOY_CHECK='1', GLADE_HOME=str(project / '.oracle-home')),
            capture_output=True, text=True, timeout=180,
        )
    try:
        result = json.loads(proc.stdout)
    except json.JSONDecodeError:
        raise RuntimeError('Glade deployment check did not return JSON') from None
    if proc.returncode == 0 and result.get('status') == 'passed':
        return {'success': True}
    fields = ('file', 'code', 'message', 'line', 'column')
    errors = [{field: d[field] for field in fields if field in d}
              for d in result.get('diagnostics', []) if d['severity'] == 'error']
    if proc.returncode == 1 and result.get('status') == 'failed' and errors:
        return {'success': False, 'errors': errors}
    raise RuntimeError(f'Glade check did not return a deployment outcome (exit {proc.returncode})')


def component_failures(outcome, *, native):
    if not isinstance(outcome, dict) or outcome.get('success') is not False:
        return None
    failures = Counter()
    for error in outcome['errors']:
        if native:
            if error['problemType'] != 'Error' or any(error[k] is not False for k in
                                                      ('success', 'created', 'changed', 'deleted')):
                raise ValueError('unexpected component failure state')
            component = (error['componentType'], error['fullName'], error['fileName'])
            failure = (error['problem'], error.get('lineNumber'), error.get('columnNumber'))
        else:
            if not isinstance(error, dict) or 'file' not in error:
                return None
            path = error['file'].removeprefix('force-app/main/default/')
            metadata = METADATA_TYPES.get(path.partition('/')[0])
            if metadata is None:
                return None
            kind, suffix = metadata
            path = path.removesuffix('-meta.xml')
            if not path.endswith(suffix):
                return None
            component = (kind, Path(path).name.removesuffix(suffix), path)
            failure = (error['message'], error.get('line'), error.get('column'))
        failures[component + failure] += 1
    return failures


def strict_status(native, glade):
    return 'equal' if native == glade else 'different'


def replay(keys_file, binary, out):
    captures, comparisons = [], []
    binary = binary.resolve(strict=True)
    keys = load_keys(keys_file)
    receipts = load_native(keys_file.parent, keys)
    fixtures = json.loads((FIXTURES / 'fixtures.json').read_text(encoding='utf-8'))
    for key, row in keys.items():
        native = native_outcome(key, row, receipts)
        glade = check_deployment(binary, fixtures[key[0]], row)
        receipt = receipts[key]
        identity = {field: receipt[field] for field in ('probe', 'version', 'kind', 'org_shape')}
        expected = component_failures(native, native=True)
        actual = component_failures(glade, native=False)
        captures.append(dict(identity, status='observed', outcome=glade))
        comparisons.append(dict(identity, status=strict_status(native, glade), native=native, glade=glade,
                                component_match=bool(expected) and expected == actual))
    out.mkdir(parents=True, exist_ok=True)
    for name, rows in (('glade.jsonl', captures), ('diff.jsonl', comparisons)):
        with (out / name).open('w', encoding='utf-8') as stream:
            for row in rows:
                print(json.dumps(row, sort_keys=True), file=stream)
    print(f'{len(comparisons)} compared, {sum(row["component_match"] for row in comparisons)} component matches')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('keys', type=Path)
    parser.add_argument('--binary', type=Path, required=True)
    parser.add_argument('--out', type=Path, required=True)
    args = parser.parse_args()
    replay(args.keys, args.binary, args.out)
