"""Build the record-access project from this directory and its sibling fixtures."""
import argparse
from pathlib import Path
from shutil import copyfile, copytree

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('directory', type=Path, help='new SFDX project directory')
parser.add_argument('--identity', action='store_true', help='generate direct Id selection controls')
args = parser.parse_args()

here = Path(__file__).resolve().parent
fixtures = here.parent
extra = fixtures / 'permset_muting_multiple'
template = fixtures / 'permset_muting' / 'project'
copytree(template, args.directory)
metadata = args.directory / 'force-app' / 'main' / 'default'
classes = metadata / 'classes'
for name in ('PermMuteObserve.cls', 'PermMuteObserve.cls-meta.xml'):
    (classes / name).unlink()
for source, target in (
    ('Other.field-meta.xml', 'objects/SynthMute__c/fields/Other__c.field-meta.xml'),
    ('MuteGrant.permissionset-meta.xml', 'permissionsets/MuteGrant.permissionset-meta.xml'),
    ('mixed.xml', 'mutingpermissionsets/M01_FieldEditMute.mutingpermissionset-meta.xml'),
):
    copyfile(extra / source, metadata / target)

if args.identity:
    body = (here / 'G3RecordIds.cls').read_text()
    original, name = 'G3RecordIds', 'G3RecordIds'
else:
    body = (extra / 'PermMuteOther.cls').read_text()
    body = '\n'.join(line for line in body.splitlines()
                     if '@isTest static void' not in line or '_recordAccess()' in line) + '\n'
    body = body.replace("if(probeId=='actor'){",
                        "v.put('ownerControl',ownRecord);v.put('nonownerControl',otherRecord);\n            if(probeId=='actor'){")
    original, name = 'PermMuteOther', 'G3PermAccess'

metadata_template = (extra / 'PermMuteOther.cls-meta.xml').read_text()
for api in range(50, 69):
    target = f'{name}{api}'
    (classes / (target + '.cls')).write_text(body.replace(f'class {original} {{', f'class {target} {{'))
    (classes / (target + '.cls-meta.xml')).write_text(metadata_template.replace('67.0', f'{api}.0'))
descriptor = args.directory / 'sfdx-project.json'
descriptor.write_text(descriptor.read_text().replace('62.0','68.0'))
