"""Check saved compilation diagnostics against native deployment receipts."""
import os
from pathlib import Path
import tempfile
import unittest

from replay_deploy_keys import check_deployment


@unittest.skipUnless(os.environ.get('GLADE_ORACLE_BINARY'), 'requires a built oracle overlay')
class DeploymentOverlayTest(unittest.TestCase):
    def deployment(self, files):
        binary = Path(os.environ['GLADE_ORACLE_BINARY']).resolve(strict=True)
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for relative, text in files.items():
                file = root / relative
                file.parent.mkdir(parents=True, exist_ok=True)
                file.write_text(text, encoding='utf-8')
            return check_deployment(binary, {'sources': list(files)}, '68.0', source_root=root)

    def test_valid_project_is_accepted(self):
        self.assertEqual(self.deployment({'Probe.cls': 'public class Probe {}'}), {'success': True})

    def test_invalid_project_returns_source_diagnostic(self):
        result = self.deployment({'Probe.cls': 'public class Probe { public void run() { missing = 1; } }'})
        self.assertIs(result['success'], False)
        self.assertTrue(any(
            row['file'] == 'force-app/main/default/classes/Probe.cls'
            and row['message'] == 'Variable does not exist: missing'
            and row['line'] == 1 and row['column'] > 0
            for row in result['errors']
        ))

    def test_two_fields_with_same_basename_bind_to_their_own_objects(self):
        field = '<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Code__c</fullName><label>Code</label><type>Text</type><length>20</length></CustomField>'
        result = self.deployment({
            'force-app/main/default/objects/Account/fields/Code__c.field-meta.xml': field,
            'force-app/main/default/objects/Contact/fields/Code__c.field-meta.xml': field,
            'Probe.cls': 'public class Probe { public void run(Account a, Contact c) { String x = a.Code__c; String y = c.Code__c; } }',
        })
        self.assertEqual(result, {'success': True})


def _deploy(rows):
    return {'success': False, 'errors': rows}


def _native(kind, full, file, problem, line=None, column=None):
    return {'componentType': kind, 'fullName': full, 'fileName': file, 'problem': problem,
            'problemType': 'Error', 'lineNumber': line, 'columnNumber': column,
            'success': False, 'created': False, 'changed': False, 'deleted': False}


def _glade(path, message, line=None, column=None):
    row = {'file': 'force-app/main/default/' + path, 'message': message}
    row.update({k: v for k, v in (('line', line), ('column', column)) if v is not None})
    return row


class DeploymentStagingTest(unittest.TestCase):
    """Non-class sources and same-named files (hq-deploy-replay-tool 12-19). No binary needed."""

    def setUp(self):
        import replay_deploy_keys as rdk
        self.rdk = rdk
        self.tmp = tempfile.TemporaryDirectory()
        self.root = Path(self.tmp.name) / 'oracle-root'
        self._saved_root, rdk.ROOT = rdk.ROOT, self.root

    def tearDown(self):
        self.rdk.ROOT = self._saved_root
        self.tmp.cleanup()

    def _stage(self, files):
        for path, text in files.items():
            (self.root / path).parent.mkdir(parents=True, exist_ok=True)
            (self.root / path).write_text(text, encoding='utf-8')
        project = Path(self.tmp.name) / 'project'
        project.mkdir()
        self.rdk.stage_project(project, {'sources': list(files), 'requirements': {}}, '68.0')
        base = project / 'force-app/main/default'
        return sorted(str(p.relative_to(base)) for p in base.rglob('*') if p.is_file())

    def test_each_metadata_source_kind_is_staged_at_its_folder(self):
        p = 'src/probe-a/project/force-app/main/default/'
        staged = self._stage({
            p + 'classes/Probe.cls': 'public class Probe {}',
            p + 'objects/Thing__c/Thing__c.object-meta.xml': '<CustomObject/>',
            p + 'objects/Thing__c/fields/Size__c.field-meta.xml': '<CustomField/>',
            p + 'objects/Thing__c/recordTypes/RT.recordType-meta.xml': '<RecordType/>',
            p + 'datacategorygroups/Topics.datacategorygroup-meta.xml': '<DataCategoryGroup/>',
            p + 'roles/Lead.role-meta.xml': '<Role/>',
            p + 'permissionsets/Access.permissionset-meta.xml': '<PermissionSet/>',
            p + 'sharingRules/Thing__c.sharingRules-meta.xml': '<SharingRules/>',
        })
        self.assertEqual(staged, [
            'classes/Probe.cls', 'classes/Probe.cls-meta.xml',
            'datacategorygroups/Topics.datacategorygroup-meta.xml',
            'objects/Thing__c/Thing__c.object-meta.xml', 'objects/Thing__c/fields/Size__c.field-meta.xml',
            'objects/Thing__c/recordTypes/RT.recordType-meta.xml',
            'permissionsets/Access.permissionset-meta.xml', 'roles/Lead.role-meta.xml',
            'sharingRules/Thing__c.sharingRules-meta.xml'])

    def test_same_named_files_under_different_objects_stay_distinct(self):
        staged = self._stage({
            'src/p/objects/Account/recordTypes/RT.recordType-meta.xml': '<RecordType>a</RecordType>',
            'src/p/objects/Thing__c/recordTypes/RT.recordType-meta.xml': '<RecordType>b</RecordType>',
            'src/p/objects/Account/fields/Dt__c.field-meta.xml': '<CustomField>a</CustomField>',
            'src/p/objects/Thing__c/fields/Dt__c.field-meta.xml': '<CustomField>b</CustomField>',
        })
        self.assertEqual(len(staged), 4)

    def test_class_without_companion(self):
        self.assertEqual(self._stage({'src/p/classes/Same.cls': 'class Same {}'}),
                         ['classes/Same.cls', 'classes/Same.cls-meta.xml'])

    def test_duplicate_class_name_with_different_bodies_is_refused_not_guessed(self):
        with self.assertRaisesRegex(ValueError, 'two different sources'):
            self._stage({'src/p/one/Same.cls': 'class Same { Integer a; }',
                         'src/p/two/Same.cls': 'class Same { Integer b; }'})

    def test_metadata_paths_map_to_native_component_identity(self):
        cases = {
            'classes/Probe.cls': ('ApexClass', 'Probe', 'classes/Probe.cls'),
            'pages/View.page': ('ApexPage', 'View', 'pages/View.page'),
            'objects/Thing__c/Thing__c.object-meta.xml': ('CustomObject', 'Thing__c', 'objects/Thing__c.object'),
            'objects/Account/fields/Size__c.field-meta.xml': ('CustomField', 'Account.Size__c', 'objects/Account.object'),
            'objects/Account/recordTypes/RT.recordType-meta.xml': ('RecordType', 'Account.RT', 'objects/Account.object'),
            'permissionsets/Access.permissionset-meta.xml': ('PermissionSet', 'Access', 'permissionsets/Access.permissionset'),
            'sharingRules/Thing__c.sharingRules-meta.xml': ('SharingRules', 'Thing__c', 'sharingRules/Thing__c.sharingRules'),
            'roles/Lead.role-meta.xml': ('Role', 'Lead', 'roles/Lead.role'),
            'datacategorygroups/Topics.datacategorygroup-meta.xml':
                ('DataCategoryGroup', 'Topics', 'datacategorygroups/Topics.datacategorygroup'),
        }
        for path, identity in cases.items():
            with self.subTest(path=path):
                self.assertEqual(self.rdk.native_component(path), identity)
        self.assertEqual(self.rdk.native_component('classes/Probe.cls-meta.xml')[0], self.rdk.UNMAPPED)

    def test_metadata_component_match_requires_equal_rows(self):
        native = _deploy([_native('CustomField', 'Account.Size__c', 'objects/Account.object', 'Invalid data type.'),
                          _native('ApexClass', 'Probe', 'classes/Probe.cls', 'Variable does not exist: x', 4, 9)])
        glade = _deploy([_glade('objects/Account/fields/Size__c.field-meta.xml', 'Invalid data type.'),
                         _glade('classes/Probe.cls', 'Variable does not exist: x', 4, 9)])
        self.assertEqual(self.rdk.compare(native, glade)[0], 'COMPONENT_MATCH')
        # A native metadata position Glade does not report is a difference, never a match.
        native['errors'][0].update(lineNumber=3, columnNumber=13)
        verdict, detail = self.rdk.compare(native, glade)
        self.assertEqual(verdict, 'BOTH_FAIL_SAME_MESSAGES')
        self.assertEqual((detail['native_rows'], detail['glade_rows'], detail['matching_rows']), (2, 2, 1))

    def test_glade_diagnostic_position_is_omitted_or_an_integer_pair(self):
        expected = _native('ApexPage', 'View', 'pages/View.page', 'invalid page')
        del expected['lineNumber'], expected['columnNumber']
        native = _deploy([expected])
        omitted = _glade('pages/View.page', 'invalid page')
        self.assertEqual(self.rdk.compare(native, _deploy([omitted]))[0], 'COMPONENT_MATCH')
        for position in ({'line': None, 'column': None}, {'line': 3, 'column': None}, {'line': 3},
                         {'column': 4}):
            with self.subTest(position=position), self.assertRaisesRegex(ValueError, 'position'):
                self.rdk.compare(native, _deploy([dict(omitted, **position)]))

    def test_mixed_case_apex_folder_keeps_path_and_gets_active_companion(self):
        relative = 'Classes/nested/Probe.CLS'
        source = 'force-app/main/default/' + relative
        staged = self._stage({source: 'public class Probe {}'})
        self.assertEqual(staged, [relative, relative + '-meta.xml'])
        target = Path(self.tmp.name) / 'project' / (source + '-meta.xml')
        self.assertIn('<status>Active</status>', target.read_text())
        self.assertIn('<apiVersion>68.0</apiVersion>', target.read_text())

    def test_mixed_case_apex_folders_cannot_hide_duplicate_names(self):
        with self.assertRaisesRegex(ValueError, 'ambiguous Apex source identity'):
            self._stage({'classes/Probe.cls': 'public class Probe {}',
                         'force-app/main/default/Classes/nested/probe.CLS': 'public class probe {}'})

    def test_never_a_match_it_did_not_compare(self):
        native = _deploy([_native('ApexClass', 'Probe', 'classes/Probe.cls', 'm', 1, 1)])
        unmapped = _deploy([_glade('classes/Probe.cls', 'm', 1, 1), _glade('lwc/cmp/cmp.js', 'm')])
        self.assertNotEqual(self.rdk.compare(native, unmapped)[0], 'COMPONENT_MATCH')
        self.assertEqual(self.rdk.compare(native, unmapped)[1]['unmapped_glade_rows'], 1)
        message_only = _deploy([{'problem': 'm', 'problemType': 'Error'}])
        verdict, detail = self.rdk.compare(message_only, _deploy([_glade('classes/Probe.cls', 'm', 1, 1)]))
        self.assertEqual((verdict, detail['uncompared']),
                         ('BOTH_FAIL_SAME_MESSAGES', 'native failure without component identity'))
        self.assertEqual(self.rdk.compare([], {'success': True})[0], 'BOTH_DEPLOY')
        self.assertEqual(self.rdk.compare([], unmapped)[0], 'NATIVE_DEPLOYS')
        self.assertEqual(self.rdk.compare(native, {'success': True})[0], 'GLADE_DEPLOYS')

class DeploymentReceiptIntegrityTest(unittest.TestCase):
    setUp = DeploymentStagingTest.setUp
    tearDown = DeploymentStagingTest.tearDown

    def test_preserves_source_layout_and_generates_native_apex_companion(self):
        root = 'src/p/force-app/main/default/'
        class_file = root + 'classes/nested/Probe.cls'
        companion = class_file + '-meta.xml'
        files = {
            class_file: 'public class Probe {}',
            companion: '<ApexClass><apiVersion>66.0</apiVersion><status>Inactive</status></ApexClass>',
            root + 'objects/Account/fields/roles/Code__c.field-meta.xml': '<CustomField/>',
            root + 'customPermissions/Override.customPermission-meta.xml': '<CustomPermission/>',
        }
        for path, content in files.items():
            target = self.root / path
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(content)
        project = Path(self.tmp.name) / 'project'
        project.mkdir()
        manifest = {'sources': [p for p in files if p != companion], 'requirements': {}}
        self.rdk.stage_project(project, manifest, '68.0')
        staged = project / 'force-app/main/default'
        self.assertTrue((staged / 'classes/nested/Probe.cls').is_file())
        metadata = (staged / 'classes/nested/Probe.cls-meta.xml').read_text()
        self.assertIn('>Active</', metadata)
        self.assertNotIn('Inactive', metadata)
        self.assertIn('<apiVersion>68.0</apiVersion>', metadata)
        for path in files:
            self.assertTrue((staged / path.removeprefix(root)).is_file())

    def test_inconsistent_success_does_not_count_as_a_deploy(self):
        from unittest.mock import patch
        import json
        import subprocess

        self.root.mkdir()
        (self.root / 'Probe.cls').write_text('class Probe {}')
        payload = {'schemaVersion': '1.0', 'command': 'check', 'exitCode': 0,
                   'project': {'sourceApiVersion': '68.0'}, 'summary': {'diagnostics': 1},
                   'status': 'passed', 'diagnostics': [{'severity': 'error', 'message': 'failed'}]}
        with patch.object(self.rdk.subprocess, 'run',
                          return_value=subprocess.CompletedProcess([], 0, json.dumps(payload), '')):
            with self.assertRaises((ValueError, RuntimeError)):
                self.rdk.check_deployment(Path('/unused'), {'sources': ['Probe.cls'], 'requirements': {}}, '68.0')

    def test_position_preserves_zero_and_refuses_boolean(self):
        native = _deploy([_native('ApexClass', 'Probe', 'classes/Probe.cls', 'm')])
        glade = _deploy([_glade('classes/Probe.cls', 'm')])
        glade['errors'][0].update(line=23, column=0)
        self.assertEqual(self.rdk.compare(native, glade)[0], 'BOTH_FAIL_SAME_MESSAGES')
        glade['errors'][0]['line'] = True
        with self.assertRaises(ValueError):
            self.rdk.compare(native, glade)

    def test_all_rows_and_full_identity_are_required(self):
        expected = [_native('ApexClass', 'Probe', 'classes/Probe.cls', 'm', 1, 1)]
        partial = [_glade('classes/Probe.cls', 'm', 1, 1)]
        self.assertEqual(self.rdk.compare(_deploy(expected), _deploy(partial))[0], 'COMPONENT_MATCH')
        self.assertNotEqual(self.rdk.compare(_deploy(expected * 2), _deploy(partial))[0], 'COMPONENT_MATCH')
        self.assertNotEqual(self.rdk.compare(_deploy(expected), _deploy(partial * 2))[0], 'COMPONENT_MATCH')
        self.assertNotEqual(self.rdk.compare(_deploy(expected), _deploy([_glade('classes/Other.cls', 'm', 1, 1)]))[0],
                            'COMPONENT_MATCH')
        with self.assertRaises(ValueError):
            self.rdk.compare(_deploy(expected), {'success': True, 'errors': partial})

    def test_wrong_check_api_command_or_count_is_refused(self):
        from unittest.mock import patch
        import json
        import subprocess

        self.root.mkdir()
        (self.root / 'Probe.cls').write_text('class Probe {}')
        receipt = {'schemaVersion': '1.0', 'command': 'check', 'exitCode': 0,
                   'project': {'sourceApiVersion': '68.0'}, 'summary': {'diagnostics': 0}, 'status': 'passed', 'diagnostics': []}
        manifest = {'sources': ['Probe.cls']}
        receipt_without_diagnostics = {key: value for key, value in receipt.items() if key != 'diagnostics'}
        response = subprocess.CompletedProcess([], 0, json.dumps(receipt_without_diagnostics), '')
        with patch.object(self.rdk.subprocess, 'run', return_value=response):
            with self.assertRaisesRegex(ValueError, 'diagnostics are incomplete'):
                self.rdk.check_deployment(Path('/unused'), manifest, '68.0')
        for field, value in (('command', 'test'), ('exitCode', 1), ('summary', None),
                             ('summary', {'diagnostics': 1}), ('project', {'sourceApiVersion': '67.0'}),
                             ('diagnostics', None)):
            response = subprocess.CompletedProcess([], 0, json.dumps(dict(receipt, **{field: value})), '')
            with self.subTest(field=field, value=value), patch.object(self.rdk.subprocess, 'run', return_value=response):
                with self.assertRaises(ValueError):
                    self.rdk.check_deployment(Path('/unused'), manifest, '68.0')

    def test_component_companion_is_copied_and_versioned(self):
        source = self.root / 'components/Widget.component'
        source.parent.mkdir(parents=True)
        source.write_text('<apex:component/>')
        source.with_name(source.name + '-meta.xml').write_text(
            '<ApexComponent><apiVersion>65.0</apiVersion><label>Widget</label></ApexComponent>')
        project = Path(self.tmp.name) / 'project'
        project.mkdir()
        self.rdk.stage_project(project, {'sources': ['components/Widget.component', 'components/Widget.component-meta.xml']}, '68.0')
        companion = project / 'force-app/main/default/components/Widget.component-meta.xml'
        self.assertIn('<apiVersion>68.0</apiVersion>', companion.read_text())
        self.assertIn('<label>Widget</label>', companion.read_text())

    def test_bundle_companion_must_be_bound_and_keeps_its_path(self):
        source = 'lwc/sample/sample.js'
        companion = source + '-meta.xml'
        (self.root / source).parent.mkdir(parents=True)
        (self.root / source).write_text('export default class Sample {}')
        metadata = '<LightningComponentBundle><label>Sample</label></LightningComponentBundle>'
        (self.root / companion).write_text(metadata)
        with tempfile.TemporaryDirectory() as project:
            with self.assertRaisesRegex(ValueError, 'unlisted source companion'):
                self.rdk.stage_project(Path(project), {'sources': [source]}, '68.0')
        with tempfile.TemporaryDirectory() as project:
            self.rdk.stage_project(Path(project), {'sources': [source, companion]}, '68.0')
            target = Path(project) / 'force-app/main/default' / companion
            self.assertEqual(target.read_text(), metadata)

    def test_apex_name_collision_survives_neither_case_nor_folder_difference(self):
        for subfolder, name in (('', 'probe.cls'), ('nested/', 'probe.cls'), ('nested/', 'probe.CLS')):
            class_path = self.root / 'classes' / subfolder / name
            class_path.parent.mkdir(parents=True, exist_ok=True)
            class_path.write_text('class probe {}')
            (self.root / 'classes/Probe.cls').write_text('class Probe {}')
            with self.subTest(subfolder=subfolder, name=name), tempfile.TemporaryDirectory() as project:
                with self.assertRaisesRegex(ValueError, 'ambiguous Apex source identity'):
                    self.rdk.stage_project(Path(project),
                                           {'sources': ['classes/Probe.cls', f'classes/{subfolder}{name}']}, '68.0')
