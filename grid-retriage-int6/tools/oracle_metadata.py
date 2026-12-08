"""Stage versioned source in temporary Salesforce-format projects."""
import json
from pathlib import Path
from xml.etree import ElementTree as ET

from oracle_common import IDENTIFIER

NS = 'http://soap.sforce.com/2006/04/metadata'
ET.register_namespace('', NS)


def project_config(project, version, definition):
    config = {'packageDirectories': [{'path': 'force-app', 'default': True}], 'sourceApiVersion': version}
    (project / 'sfdx-project.json').write_text(json.dumps(config))
    (project / 'config').mkdir(exist_ok=True)
    path = project / 'config/project-scratch-def.json'
    path.write_text(json.dumps(definition))


def class_sources(root, probe):
    paths = probe['sources'] + probe.get('requirements', {}).get('dependency_sources', [])
    classes = {}
    for path in dict.fromkeys(paths):
        src = root / path
        if src.suffix != '.cls':
            continue
        name = src.stem
        if not IDENTIFIER.fullmatch(name) or name.lower() in classes:
            raise ValueError('invalid or ambiguous Apex class name')
        classes[name.lower()] = (name, src.read_text(encoding='utf-8'))
    return classes


def write_classes(srcroot, classes, version):
    if not classes:
        return
    dest = srcroot / 'classes'
    dest.mkdir(parents=True, exist_ok=True)
    for name, body in classes.values():
        (dest / (name + '.cls')).write_text(body)
        metadata = ET.Element(f'{{{NS}}}ApexClass')
        ET.SubElement(metadata, f'{{{NS}}}apiVersion').text = version
        ET.SubElement(metadata, f'{{{NS}}}status').text = 'Active'
        ET.ElementTree(metadata).write(dest / (name + '.cls-meta.xml'), encoding='utf-8', xml_declaration=True)


def stage_dependencies(root, probe, srcroot):
    """Copy the object metadata used by the Apex fixtures into the staged project."""
    items = probe.get('requirements', {}).get('dependency_sources', [])
    staged = set()
    for item in items:
        path = Path(item)
        if path.suffix == '.cls':
            continue
        parts = path.parts
        start = next((i for i in range(len(parts) - 2)
                      if parts[i:i + 3] == ('main', 'default', 'objects')), None)
        if start is None:
            raise ValueError('expected fixture dependency under main/default/objects')
        relative = Path(*parts[start + 2:])
        if relative in staged:
            raise ValueError('ambiguous dependency metadata path')
        staged.add(relative)
        dest = srcroot / relative
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_bytes((root / path).read_bytes())
