#!/usr/bin/env python3
"""Select changed Go packages and their transitive reverse-import consumers.

The graph inputs are `go list -json ./...` from the repository root and from
the nested Apex parser module. Production Go changes follow reverse production
imports transitively. Internal and external test imports add the package under
test, but cannot change what its importers link. A package's own *_test.go
files likewise affect only its tests. For fixtures, unclassified non-Go inputs
and the nested parser, retain the conservative walk through all import edges.
Known tooling inputs go to their readers. The separate guard, smoke and
browser selections still apply. Removed packages, unknown root paths and Go
module manifests select the full set. Invalid graphs or lane manifests fail
the selection.
"""
import argparse
import json
import os
import re
import sys

PARSER_MODULE = 'github.com/glade-sh/apex-parser'
PARSER_DIR = 'third_party/glade-apex-parser'


def fail(message):
    sys.exit(f'ci-pr-select: {message}')


def load_json(path, what):
    try:
        with open(path, encoding='utf-8') as handle:
            return json.load(handle)
    except (OSError, ValueError) as err:
        fail(f'cannot read the {what} {path}: {err}')


def import_paths(pkg):
    """Production, internal-test and external-test import paths of a package."""
    paths = []
    for key in ('Imports', 'TestImports', 'XTestImports'):
        value = pkg.get(key)
        if value is not None:
            paths.extend(value)
    return paths


def load_packages(path, what, root, restrict_dir=None, module=None):
    """Load one package graph, validated and mapped to repository directories."""
    data = load_json(path, what)
    if not isinstance(data, list):
        fail(f'the {what} is not a JSON list')
    packages = {}
    by_dir = {}
    for entry in data:
        if not isinstance(entry, dict):
            fail(f'a {what} entry is not an object')
        name = entry.get('ImportPath')
        directory = entry.get('Dir')
        if not isinstance(name, str) or not name:
            fail(f'a {what} entry has no ImportPath')
        if not isinstance(directory, str) or not directory:
            fail(f'{what} package {name} has no Dir')
        if name in packages:
            fail(f'the {what} lists {name} twice')
        if module is not None and name != module and not name.startswith(module + '/'):
            fail(f'{what} package {name} is outside the {module} module')
        for key in ('Imports', 'TestImports', 'XTestImports'):
            value = entry.get(key)
            if value is not None and (not isinstance(value, list)
                                      or not all(isinstance(item, str) for item in value)):
                fail(f'{what} package {name} has a malformed {key} list')
        relative = os.path.relpath(directory, root)
        if relative.startswith('..'):
            fail(f'{what} package {name} is outside the repository')
        if restrict_dir is not None and not (relative == restrict_dir
                                             or relative.startswith(restrict_dir + os.sep)):
            fail(f'{what} package {name} is outside {restrict_dir}')
        if relative in by_dir:
            fail(f'the {what} maps directory {relative} twice')
        packages[name] = entry
        by_dir[relative] = name
    if not packages:
        fail(f'the {what} lists no packages')
    return packages, by_dir


def load_manifest(path, packages):
    """Validate the CI lane manifest against the root package graph."""
    data = load_json(path, 'manifest')
    if not isinstance(data, dict) or not isinstance(data.get('lanes'), dict):
        fail('the manifest has no lanes object')
    owned = set()
    for lane, members in data['lanes'].items():
        if not isinstance(members, list) or not all(isinstance(member, str) for member in members):
            fail(f'manifest lane {lane} is not a list of package paths')
        for member in members:
            if member not in packages:
                fail(f'manifest lane {lane} lists unknown package {member}')
            owned.add(member)
    if owned != set(packages):
        fail('package graph does not match the CI lane manifest')


def docs_only(path):
    """Explicit docs-only allowlist: docs/** and Markdown files outside testdata."""
    parts = path.split('/')
    if 'testdata' in parts[:-1]:
        return False
    return parts[0] == 'docs' or path.endswith('.md')


def reverse_consumers(packages, parser_packages, changed, parser_changed, parser_unknown,
                      *, follow_tests):
    """Only a production import can carry a code change through a package."""
    if not (changed or parser_changed or parser_unknown):
        return set()
    reverse = {}
    tests = {}
    for pkg in list(packages.values()) + list(parser_packages.values()):
        for imported in pkg.get('Imports') or []:
            reverse.setdefault(imported, set()).add(pkg['ImportPath'])
        for key in ('TestImports', 'XTestImports'):
            for imported in pkg.get(key) or []:
                tests.setdefault(imported, set()).add(pkg['ImportPath'])
    seeds = set(changed) | set(parser_changed)
    if parser_changed or parser_unknown:
        # A parser change also seeds every root package that imports the
        # parser, so an untracked parser input cannot hide a consumer.
        for name, pkg in packages.items():
            if any(imported == PARSER_MODULE or imported.startswith(PARSER_MODULE + '/')
                   for imported in import_paths(pkg)):
                seeds.add(name)
    if parser_unknown:
        seeds |= set(parser_packages)
    seen = set(seeds)
    work = list(seeds)
    tested = set()
    while work:
        package = work.pop()
        consumers = reverse.get(package, set())
        if follow_tests:
            consumers = consumers | tests.get(package, set())
        else:
            # Keep leaves separate: another path may still reach the same
            # package via a production import and must then propagate.
            tested.update(tests.get(package, ()))
        for consumer in consumers - seen:
            seen.add(consumer)
            work.append(consumer)
    return (seen | tested) & set(packages)


def test_readers(path, package_dir, package):
    """Additional test inputs outside Go's import graph, by repository directory."""
    if package_dir == 'lwcruntime':
        # The Go package here embeds runtime sources. A future embed of test
        # files or manifests must take the normal production path instead.
        if any(not pattern.startswith('src/') for pattern in package.get('EmbedPatterns', [])):
            return None
        if path.removeprefix('lwcruntime/') in package.get('EmbedFiles', []):
            return None
        if path.startswith('lwcruntime/test/') and path.endswith(('.mjs', '.sh')):
            return ['lwcruntime', 'internal/lwcruntime', 'internal/lwc/compile']
        if path in ('lwcruntime/package.json', 'lwcruntime/package-lock.json'):
            # These also provision Playwright for all browser packages.
            return ['lwcruntime', 'internal/lwcruntime', 'internal/lwc/compile',
                    'internal/lwcbrowser', 'internal/server', 'internal/visualforce']
    if package_dir or path.endswith('.go'):
        return None
    if path.startswith('.do/'):
        return ['internal/playground']
    # A packaged VSIX is also consumed by the toolchain installer.
    if path.startswith('contrib/vscode-glade/') and not path.startswith('contrib/vscode-glade/dist/'):
        return ['internal/gladecli']
    if path in ('.github/workflows/codeql.yml', '.github/workflows/security.yml'):
        return ['scripts/codeql-budget', 'scripts/internal/cicache']
    # The guard worker covers skills and the build image. Dockerfile also
    # selects the runtime and distribution smoke jobs independently.
    if (path == 'Dockerfile' or re.fullmatch(r'\.agents/skills/[a-z0-9-]+', path)
            or re.fullmatch(r'\.claude/skills/[a-z0-9-]+/agents/openai\.yaml', path)):
        return []
    return None


def main():
    p = argparse.ArgumentParser()
    p.add_argument('--root', required=True)
    p.add_argument('--graph', required=True)
    p.add_argument('--parser-graph', required=True)
    p.add_argument('--manifest', required=True)
    a = p.parse_args()
    root = os.path.abspath(a.root)
    packages, by_dir = load_packages(a.graph, 'package graph', root)
    parser_packages, parser_by_dir = load_packages(
        a.parser_graph, 'parser graph', root, restrict_dir=PARSER_DIR, module=PARSER_MODULE)
    load_manifest(a.manifest, packages)

    changed = set()
    code_changed = set()
    test_changed = set()
    parser_changed = set()
    parser_unknown = False
    unmapped = []
    full = False
    for path in [line.rstrip('\n') for line in sys.stdin]:
        if not path:
            continue
        if path in ('go.mod', 'go.sum'):
            full = True
            continue
        directory = os.path.dirname(path)
        package_dir = directory in by_dir or directory in parser_by_dir
        mapped = None
        while directory and directory != '.':
            if directory in by_dir:
                mapped = by_dir[directory]
                break
            if directory in parser_by_dir:
                mapped = parser_by_dir[directory]
                break
            directory = os.path.dirname(directory)
        readers = test_readers(path, directory if mapped else None, packages.get(mapped, {}))
        if readers is not None:
            for owner in readers:
                if owner not in by_dir:
                    fail(f'no package for {owner}')
                test_changed.add(by_dir[owner])
            continue
        if mapped is not None:
            if package_dir and path.endswith('_test.go'):
                # A *_test.go file directly in a package directory compiles
                # only into that package's own test binary, as the internal
                # test package or the external <P>_test package, so no
                # importer can see the change. A parser module test file
                # reaches no root lane either; the pr-guards worker runs the
                # parser module's own tests whenever any parser path changes.
                if mapped not in parser_packages:
                    test_changed.add(mapped)
                continue
            if mapped in parser_packages:
                parser_changed.add(mapped)
            elif package_dir and path.endswith('.go'):
                code_changed.add(mapped)
            else:
                changed.add(mapped)
            continue
        if path.startswith(PARSER_DIR + '/'):
            # A parser path outside every parser package (a module manifest or
            # a removed parser package) still reaches every root package that
            # imports the parser.
            parser_unknown = True
            continue
        if (path.startswith('site/') or path.startswith('.github/ISSUE_TEMPLATE/')
                or path == '.gitattributes' or docs_only(path)):
            continue
        # Safe by default: a path outside every Go package (lwcruntime/**,
        # third_party/lwc/**, root testdata/**, workflows, root files, and the
        # deleted files of a removed or renamed package) may be read by any
        # test through a relative path, and a removed package must not hide
        # its former consumers, so select the full set.
        full = True
        unmapped.append(path)
    if full:
        if unmapped:
            print(f'ci-pr-select: {len(unmapped)} unmapped path(s) select the full set',
                  file=sys.stderr)
        selected = set(packages)
    else:
        selected = reverse_consumers(packages, parser_packages, changed,
                                     parser_changed, parser_unknown, follow_tests=True)
        selected |= reverse_consumers(packages, parser_packages, code_changed,
                                      set(), False, follow_tests=False)
        # A test-only change still selects the changed package itself, so its
        # own lane runs its tests.
        selected |= test_changed
    print(json.dumps(sorted(selected)))


if __name__ == '__main__':
    main()
