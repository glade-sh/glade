"""Shared manifest validation and deterministic result normalization."""
import hashlib
import json
import re
from pathlib import Path

VERSIONS = tuple(f'{n}.0' for n in range(50, 69))
_ID = re.compile(r'\b(?:00D|005|001|01p|707|7tf|750|08P|09S|01q)[A-Za-z0-9]{12}(?:[A-Za-z0-9]{3})?\b')
_EMAIL = re.compile(r'\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b')
_HOST = re.compile(r'\b[A-Za-z0-9.-]+\.(?:salesforce|force)\.com\b', re.I)
_TOKEN = re.compile(r'\b00D[A-Za-z0-9]{12,15}![A-Za-z0-9._~%+/-]+')
IDENTIFIER = re.compile(r'[A-Za-z][A-Za-z0-9_]*')


def scrub(value):
    if isinstance(value, str):
        return _HOST.sub('<host>', _EMAIL.sub('<user>', _ID.sub('<id>', _TOKEN.sub('<token>', value))))
    if isinstance(value, list):
        return [scrub(v) for v in value]
    if isinstance(value, dict):
        return {scrub(k): scrub(v) for k, v in value.items()}
    return value


def load_manifest(path):
    path = Path(path).resolve()
    probes, ids = [], set()
    with path.open(encoding='utf-8') as source:
        return parse_manifest(source, path, probes, ids)


def parse_manifest(lines, path, probes, ids):
    checked_sources = set()
    for line_no, line in enumerate(lines, 1):
        if not line.strip():
            continue
        try:
            p = json.loads(line)
            if not isinstance(p, dict):
                raise ValueError('expected an object')
            unknown = set(p) - {'id', 'kind', 'sources', 'channel', 'normalize', 'shape', 'entry',
                                'requirements', 'versions_of_interest', 'status'}
            if unknown:
                raise ValueError(f'unknown fields: {sorted(unknown)}')
            if not isinstance(p.get('id'), str) or not re.fullmatch(r'[A-Za-z][A-Za-z0-9_-]*', p['id']):
                raise ValueError('invalid id')
            if p['id'] in ids:
                raise ValueError('duplicate id')
            if (p.get('kind'), p.get('channel')) != ('apex-test', 'exception') or p.get('normalize') != {}:
                raise ValueError('clock replay requires an Apex assertion with empty normalization')
            if p.get('status', 'runnable') != 'runnable':
                raise ValueError('clock replay requires a runnable probe')
            if not isinstance(p.get('sources'), list) or not p['sources'] or not all(isinstance(x, str) and x for x in p['sources']):
                raise ValueError('sources must be a nonempty array of paths')
            test_entry(p)
            p.setdefault('shape', 'default')
            shape_definition(p)
            dependencies = p.get('requirements', {}).get('dependency_sources', [])
            if not isinstance(dependencies, list) or not all(isinstance(x, str) and x for x in dependencies):
                raise ValueError('dependency_sources must be an array of nonempty strings')
            preferred = p.get('versions_of_interest', [])
            if (not isinstance(preferred, list) or any(v not in VERSIONS for v in preferred)
                    or len(set(preferred)) != len(preferred)):
                raise ValueError('versions_of_interest must contain distinct versions from 50.0 through 68.0')
            for source in p['sources'] + dependencies:
                if source not in checked_sources:
                    relative = Path(source)
                    if relative.is_absolute() or '..' in relative.parts:
                        raise ValueError('source must be a relative path within manifest directory')
                    resolved = (path.parent / source).resolve()
                    if not resolved.is_relative_to(path.parent) or not resolved.is_file():
                        raise ValueError('source must be a file within manifest directory')
                    checked_sources.add(source)
            ids.add(p['id'])
            probes.append(p)
        except (ValueError, KeyError, TypeError) as e:
            raise ValueError(f'{path.name}:{line_no}: {e}') from e
    if not probes:
        raise ValueError('empty manifest')
    return probes


def requirements_key(probe):
    requirements = dict(probe.get('requirements', {}))
    if 'dependency_sources' in requirements:
        requirements['dependency_sources'] = sorted(set(requirements['dependency_sources']))
    return probe['shape'], json.dumps(requirements, sort_keys=True)


def org_shape(probe):
    shape, requirements = requirements_key(probe)
    if requirements == '{}':
        return shape
    return shape + '-' + hashlib.sha256(requirements.encode()).hexdigest()[:16]


def shape_definition(probe):
    requirements = probe.get('requirements', {})
    if probe['shape'] != 'default' or not isinstance(requirements, dict) or requirements.keys() - {'dependency_sources'}:
        raise ValueError('clock replay requires the default shape and fixture dependencies')
    return {'orgName': 'Version Oracle', 'edition': 'Developer'}


def test_entry(probe):
    entry = probe.get('entry')
    if not isinstance(entry, str):
        raise ValueError('invalid Apex test entry')
    names = entry.split('.')
    if len(names) != 2 or not all(IDENTIFIER.fullmatch(name) for name in names):
        raise ValueError('clock replay requires a named Apex test method')
    return names[0], names[1]


def exception_parts(message, exception_type=None):
    first_line = (message or '').partition('\n')[0].rstrip('\r')
    prefix, separator, rest = first_line.partition(': ')
    if separator and (prefix.endswith('Exception') or prefix == exception_type):
        return exception_type or prefix, rest
    return exception_type, first_line or None


def method_outcome(method, status, message=None, exception_type=None):
    error_type, first_line = exception_parts(message, exception_type)
    return {'method': method, 'status': status, 'exception_type': error_type, 'message': first_line}


def test_outcome(rows):
    if len(rows) != 1:
        raise RuntimeError('missing or duplicate Apex test method results')
    return scrub(rows)
