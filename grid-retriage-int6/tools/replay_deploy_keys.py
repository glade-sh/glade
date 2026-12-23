"""Replay selected deployment keys against the original native receipts."""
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
DATA = Path(os.environ.get('GRID_DATA_ROOT', str(HERE)))
ROOT = DATA / 'oracle-root'
METADATA_FILES = {'classes': ('ApexClass', '.cls'), 'triggers': ('ApexTrigger', '.trigger'),
                  'pages': ('ApexPage', '.page'), 'components': ('ApexComponent', '.component')}
APEX_FOLDERS = ('classes', 'triggers')
APEX_MODELS = {METADATA_FILES[folder][1]: METADATA_FILES[folder] for folder in APEX_FOLDERS}
# Top-level metadata folders a probe source may sit under. A source is staged below
# force-app/main/default at its source-format path, so same-named files in
# different folders (record types, fields) stay distinct instead of being refused.
SOURCE_FOLDERS = {'classes', 'triggers', 'objects', 'permissionsets', 'flows', 'pages', 'lwc', 'aura',
                  'sharingRules', 'customMetadata', 'staticresources', 'layouts', 'profiles', 'tabs',
                  'applications', 'labels', 'workflows', 'components', 'roles', 'groups', 'queues',
                  'datacategorygroups', 'settings', 'flexipages', 'quickActions', 'customPermissions',
                  'permissionsetgroups', 'standardValueSets', 'globalValueSets', 'email'}
METADATA_NAMESPACE = 'http://soap.sforce.com/2006/04/metadata'
ET.register_namespace('', METADATA_NAMESPACE)


def staged_relative_path(source):
    """Where a probe source goes under force-app/main/default."""
    path = Path(source)
    if path.is_absolute() or '..' in path.parts or not path.parts:
        raise ValueError('deployment source must be relative to its manifest')
    parts = path.parts
    for index in range(len(parts) - 2):
        if parts[index:index + 2] == ('main', 'default'):
            return Path(*parts[index + 2:])
    for index, part in enumerate(parts[:-1]):
        if part in SOURCE_FOLDERS or part.casefold() in APEX_FOLDERS:
            return Path(*parts[index:])
    for folder, (_, suffix) in METADATA_FILES.items():
        if path.name.lower().endswith((suffix, suffix + '-meta.xml')):
            return Path(folder) / path.name
    raise ValueError(f'cannot place probe source {source}')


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


def load_native(chunk):
    return indexed(read_jsonl(DATA / 'chunks' / f'{chunk}.jsonl'), probe_version)


def load_manifest(chunk):
    return indexed(read_jsonl(ROOT / f'manifest-{chunk}.jsonl'), lambda row: row['id'])


def native_outcome(key, row, receipts):
    outcome = receipts[key]['native']
    encoded = json.dumps(outcome, sort_keys=True, separators=(',', ':')).encode()
    if sha256(encoded).hexdigest() != row['native_receipt_sha256']:
        raise ValueError(f'native receipt hash differs at {key}')
    return outcome


def source_files(root, manifest):
    """Only declared bytes are covered by the frozen native source binding."""
    root = root.resolve()
    declared = list(dict.fromkeys(manifest['sources'] + manifest.get('requirements', {}).get('dependency_sources', [])))
    paths = {Path(name) for name in declared}
    for name in declared:
        path = Path(name)
        source = (root / path).resolve(strict=True)
        if path.is_absolute() or '..' in path.parts or not source.is_relative_to(root) or not source.is_file():
            raise ValueError('source is outside its manifest root')
        companion = path.with_name(path.name + '-meta.xml')
        if companion in paths or not (root / companion).is_file():
            continue
        # Native write_classes generates active Apex class companions. Their
        # adjacent source-format copies aren't consumed by the native runner.
        if path.suffix.casefold() == '.cls':
            continue
        raise ValueError(f'unlisted source companion for {path}')
    return declared


def versioned_model(relative):
    suffix = relative.suffix.casefold()
    # Project discovery recognizes Apex sources by extension anywhere in the tree.
    if suffix in APEX_MODELS:
        return APEX_MODELS[suffix]
    model = METADATA_FILES.get(relative.parts[0])
    return model if model and model[1] == suffix else None


def stage_project(project, manifest, version, *, source_root=None, definition=None):
    if manifest.get('status') == 'skipped':
        raise ValueError('cannot deploy a skipped probe')
    root = Path(source_root if source_root is not None else ROOT).resolve()
    requirements = manifest.get('requirements', {})
    if definition is None:
        if manifest.get('shape', 'default') != 'default':
            raise ValueError('non-default probe needs its captured org definition')
        definition = {'orgName': 'Version Oracle', 'edition': 'Developer'}
        definition.update({key: requirements[key] for key in ('edition', 'features', 'settings', 'namespace')
                           if key in requirements})
    config = {'sourceApiVersion': version,
              'packageDirectories': [{'path': 'force-app', 'default': True}]}
    if definition.get('namespace'):
        config['namespace'] = definition['namespace']
    (project / 'sfdx-project.json').write_text(json.dumps(config), encoding='utf-8')
    (project / 'config').mkdir()
    (project / 'config/project-scratch-def.json').write_text(json.dumps(definition), encoding='utf-8')

    base = project / 'force-app/main/default'
    sources = source_files(root, manifest)
    if not sources:
        raise ValueError('cannot stage an empty deployment')
    staged = {}
    apex_identities = {}
    class_versions = {name.casefold(): api for name, api in requirements.get('class_api_versions', {}).items()}
    staged_classes = set()
    for path in dict.fromkeys(sources):
        relative = staged_relative_path(path)
        source = (root / path).resolve(strict=True)
        if not source.is_relative_to(root) or not source.is_file():
            raise ValueError('deployment source escaped its manifest root')
        previous = staged.get(relative)
        if previous is not None and previous != source:
            raise ValueError(f'two different sources for {relative}')
        staged[relative] = source
        model = versioned_model(relative)
        if model not in APEX_MODELS.values():
            continue
        kind, _ = model
        name = relative.stem.casefold()
        identity = (kind, name)
        if apex_identities.setdefault(identity, relative) != relative:
            raise ValueError(f'ambiguous Apex source identity for {relative}')
        if kind == 'ApexClass':
            staged_classes.add(name)
    if not class_versions.keys() <= staged_classes:
        raise ValueError('class version override lacks a staged declaration')

    for relative, source in staged.items():
        target = base / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source, target)
    for relative in staged:
        model = versioned_model(relative)
        if model is None:
            continue
        kind, _ = model
        source = base / relative
        companion = source.with_name(source.name + '-meta.xml')
        if companion.is_file() and kind != 'ApexClass':
            metadata = ET.parse(companion).getroot()
        else:
            metadata = ET.Element(f'{{{METADATA_NAMESPACE}}}{kind}')
            if kind in ('ApexClass', 'ApexTrigger'):
                ET.SubElement(metadata, f'{{{METADATA_NAMESPACE}}}status').text = 'Active'
        namespace = metadata.tag.rpartition('}')[0] + '}' if metadata.tag.startswith('{') else ''
        if metadata.tag != namespace + kind:
            raise ValueError(f'unexpected source companion root for {relative}')
        api = metadata.find(namespace + 'apiVersion')
        if api is None:
            api = ET.SubElement(metadata, namespace + 'apiVersion')
        api.text = class_versions.get(relative.stem.casefold(), version) if kind == 'ApexClass' else version
        ET.ElementTree(metadata).write(companion, encoding='utf-8')


def invoke_deployment(binary, manifest, version, *, source_root=None, definition=None):
    with tempfile.TemporaryDirectory(prefix='oracle-deploy-') as tmp:
        project = Path(tmp)
        stage_project(project, manifest, version, source_root=source_root, definition=definition)
        proc = subprocess.run(
            [binary, 'check', '--project', project, '--json', '--no-cache', '--no-progress'],
            env=dict(os.environ, GLADE_ORACLE_DEPLOY_CHECK='1', GLADE_HOME=str(project / '.oracle-home')),
            capture_output=True, text=True, timeout=180,
        )
    try:
        result = json.loads(proc.stdout)
    except json.JSONDecodeError:
        raise RuntimeError('Glade deployment check did not return JSON') from None
    return {'exit_code': proc.returncode, 'result': result}


def check_deployment(binary, manifest, version, **stage_options):
    return check_outcome(invoke_deployment(binary, manifest, version, **stage_options), version)


def check_outcome(receipt, version):
    code, result = receipt['exit_code'], receipt['result']
    if (type(code) is not int or not isinstance(result, dict) or result.get('schemaVersion') != '1.0'
            or result.get('command') != 'check' or type(result.get('exitCode')) is not int
            or result['exitCode'] != code
            or not isinstance(result.get('project'), dict)
            or result['project'].get('sourceApiVersion') != version):
        raise ValueError('Glade deployment receipt has an incompatible command, exit code or API')
    diagnostics = result.get('diagnostics')
    summary = result.get('summary')
    if (not isinstance(diagnostics, list)
            or any(not isinstance(row, dict) or row.get('severity') not in ('error', 'warning', 'info', 'hint')
                   for row in diagnostics)
            or not isinstance(summary, dict) or type(summary.get('diagnostics')) is not int
            or summary['diagnostics'] != len(diagnostics)):
        raise ValueError('Glade deployment diagnostics are incomplete or malformed')
    fields = ('file', 'code', 'message', 'line', 'column')
    errors = [{field: row[field] for field in fields if field in row}
              for row in diagnostics if row['severity'] == 'error']
    if code == 0 and result.get('status') == 'passed' and not errors:
        return {'success': True}
    if code == 1 and result.get('status') == 'failed' and errors:
        return {'success': False, 'errors': errors}
    raise RuntimeError(f'Glade check did not return a deployment outcome (exit {code})')


# Source-format metadata files -> the (componentType, fullName, fileName) a native deploy receipt
# names them by. Child components (fields, record types) report against their object's .object file.
# A wrong rule here can only cause a mismatch, never a match: native identity must still be equal.
CHILD_FILES = {'fields': ('CustomField', '.field-meta.xml'),
               'recordTypes': ('RecordType', '.recordType-meta.xml')}
TOP_FILES = {'permissionsets': ('PermissionSet', '.permissionset-meta.xml', '.permissionset'),
             'sharingRules': ('SharingRules', '.sharingRules-meta.xml', '.sharingRules'),
             'roles': ('Role', '.role-meta.xml', '.role'),
             'datacategorygroups': ('DataCategoryGroup', '.datacategorygroup-meta.xml', '.datacategorygroup'),
             'flows': ('Flow', '.flow-meta.xml', '.flow')}
UNMAPPED = 'UNMAPPED'  # never a native componentType, so an unmapped Glade row can never match


def native_component(path):
    """Native component identity of a Glade diagnostic file below force-app/main/default."""
    parts = Path(path).parts
    if len(parts) < 2 or Path(path).is_absolute() or '..' in parts:
        return UNMAPPED, path, path
    folder, name = parts[0], parts[-1]
    if folder in METADATA_FILES and len(parts) == 2 and name.endswith(METADATA_FILES[folder][1]):
        kind, suffix = METADATA_FILES[folder]
        return kind, name.removesuffix(suffix), path
    if folder in TOP_FILES and len(parts) == 2 and name.endswith(TOP_FILES[folder][1]):
        kind, suffix, native_suffix = TOP_FILES[folder]
        full = name.removesuffix(suffix)
        return kind, full, f'{folder}/{full}{native_suffix}'
    if folder == 'objects' and len(parts) == 3 and name == f'{parts[1]}.object-meta.xml':
        return 'CustomObject', parts[1], f'objects/{parts[1]}.object'
    if folder == 'objects' and len(parts) == 4 and parts[2] in CHILD_FILES \
            and name.endswith(CHILD_FILES[parts[2]][1]):
        kind, suffix = CHILD_FILES[parts[2]]
        return kind, f'{parts[1]}.{name.removesuffix(suffix)}', f'objects/{parts[1]}.object'
    return UNMAPPED, path, path


def compare(native, glade):
    """Verdict for one key. COMPONENT_MATCH only when every native and Glade row was compared and equal."""
    expected = component_failures(native, native=True)
    actual = component_failures(glade, native=False)
    detail = {'native_rows': None if expected is None else sum(expected.values()),
              'glade_rows': None if actual is None else sum(actual.values()),
              'matching_rows': None if expected is None or actual is None else sum((expected & actual).values()),
              'unmapped_glade_rows': sum(n for k, n in (actual or Counter()).items() if k[0] == UNMAPPED)}
    if not isinstance(glade, dict) or type(glade.get('success')) is not bool:
        raise ValueError('Glade receipt is missing its deployment success state')
    if glade['success'] and glade.get('errors'):
        raise ValueError('Glade receipt reports success and errors')
    if not isinstance(native, dict) or native.get('success') is not False:
        if not isinstance(native, list) and (not isinstance(native, dict) or native.get('success') is not True
                                             or native.get('errors')):
            raise ValueError('native receipt is missing its deployment success state')
        return ('BOTH_DEPLOY' if glade['success'] else 'NATIVE_DEPLOYS'), detail
    if expected is None:
        detail['uncompared'] = 'native failure without component identity'
    if expected and expected == actual and detail['unmapped_glade_rows'] == 0:
        return 'COMPONENT_MATCH', detail
    if glade.get('success'):
        return 'GLADE_DEPLOYS', detail
    native_messages = {e['problem'] for e in native.get('errors', []) if 'problem' in e
                       and not e['problem'].startswith('Dependent class is invalid')}
    glade_messages = {e.get('message') for e in glade['errors']}
    if native_messages and native_messages <= glade_messages:
        return 'BOTH_FAIL_SAME_MESSAGES', detail
    return 'BOTH_FAIL_OTHER_MESSAGE', detail


def diagnostic_data(row, message_key, line_key, column_key, *, glade=False):
    message = row.get(message_key)
    line = row.get(line_key)
    column = row.get(column_key)
    if (not isinstance(message, str) or not message
            or any(value is not None and (type(value) is not int or value < 0)
                   for value in (line, column))
            or (column is not None and line is None)
            or (glade and (line_key in row or column_key in row) and (line is None or column is None))):
        raise ValueError('malformed deployment diagnostic message or position')
    return message, line, column


def component_failures(outcome, *, native):
    if not isinstance(outcome, dict) or outcome.get('success') is not False:
        return None
    rows = outcome.get('errors')
    if not isinstance(rows, list) or not rows or any(not isinstance(row, dict) for row in rows):
        raise ValueError('deployment failure lacks a complete diagnostic array')
    failures = Counter()
    for error in rows:
        if native:
            if 'componentType' not in error:
                return None  # message-only native failure: no component to compare
            if error.get('problemType') != 'Error' or any(error.get(k) is not False for k in
                                                        ('success', 'created', 'changed', 'deleted')):
                raise ValueError('unexpected component failure state')
            component = tuple(error.get(k) for k in ('componentType', 'fullName', 'fileName'))
            if any(not isinstance(value, str) or not value for value in component):
                raise ValueError('native failure lacks full component identity')
            failure = diagnostic_data(error, 'problem', 'lineNumber', 'columnNumber')
        else:
            path = error.get('file')
            if not isinstance(path, str) or not path:
                raise ValueError('Glade failure lacks a source file')
            component = native_component(path.removeprefix('force-app/main/default/'))
            failure = diagnostic_data(error, 'message', 'line', 'column', glade=True)
        failures[component + failure] += 1
    return failures
