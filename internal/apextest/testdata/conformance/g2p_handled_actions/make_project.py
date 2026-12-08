"""Materialize the mixed-version Salesforce source project in a new directory."""

import argparse
import json
from pathlib import Path

FIXTURE = Path(__file__).resolve().parent
XMLNS = 'http://soap.sforce.com/2006/04/metadata'


def metadata(kind, version, fields=''):
    return (f'<{kind} xmlns="{XMLNS}"><apiVersion>{version}.0</apiVersion>'
            f'{fields}</{kind}>\n')


def generate(root):
    root.mkdir(parents=True, exist_ok=False)
    source = root / 'force-app/main/default'

    def write(rel, text):
        path = source / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding='utf-8')

    def template(name, version):
        return (FIXTURE / name).read_text(encoding='utf-8').replace('@VERSION@', str(version))

    children = []
    classes = []
    pages = []
    for v in range(50, 69):
        controller = f'G2ActionV{v}'
        page = f'G2PageV{v}'
        aura = f'G2AuraV{v}'
        lwc = f'g2LwcV{v}'

        write(f'classes/{controller}.cls', template('Controller.cls.in', v))
        write(f'classes/{controller}.cls-meta.xml', metadata('ApexClass', v, '<status>Active</status>'))
        write(f'pages/{page}.page', template('Action.page.in', v))
        write(f'pages/{page}.page-meta.xml', metadata('ApexPage', v, f'<label>{page}</label>'))

        bundle = f'aura/{aura}/{aura}'
        write(bundle + '.cmp', template('client/Action.cmp.in', v))
        write(bundle + '.cmp-meta.xml', metadata('AuraDefinitionBundle', 67))
        write(bundle + 'Controller.js', template('client/ActionController.js', v))
        bundle = f'lwc/{lwc}/{lwc}'
        write(bundle + '.html', template('client/Action.html.in', v))
        write(bundle + '.js', template('client/Action.js.in', v))
        write(bundle + '.js-meta.xml', metadata('LightningComponentBundle', 67, '<isExposed>false</isExposed>'))

        children.extend([f'<c:{aura}/>', f'<c:{lwc}/>'])
        classes.append(f'<classAccesses><apexClass>{controller}</apexClass><enabled>true</enabled></classAccesses>')
        pages.append(f'<pageAccesses><apexPage>{page}</apexPage><enabled>true</enabled></pageAccesses>')

    host = 'aura/G2MessageHost/G2MessageHost.app'
    app = (FIXTURE / 'client/Host.app.in').read_text(encoding='utf-8')
    write(host, app.replace('@CHILDREN@', '\n'.join(children)))
    write(host + '-meta.xml', metadata('AuraDefinitionBundle', 67))
    write('permissionsets/G2ActionAccess.permissionset-meta.xml',
          f'<PermissionSet xmlns="{XMLNS}">' + ''.join(classes) +
          '<label>G2 Action Access</label>' + ''.join(pages) + '</PermissionSet>')
    project = {'sourceApiVersion': '68.0', 'packageDirectories': [{'path': 'force-app', 'default': True}]}
    (root / 'sfdx-project.json').write_text(json.dumps(project) + '\n', encoding='utf-8')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('directory', type=Path, help='new project directory')
    generate(parser.parse_args().directory)
