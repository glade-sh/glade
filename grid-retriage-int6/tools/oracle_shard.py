"""Fixture and shape bindings for the fast Apex test replay."""
import hashlib
import json
from pathlib import Path

from oracle_common import requirements_key, shape_definition

SCHEDULING_FIELDS = ('versions_of_interest', 'status')


def digest(*parts):
    h = hashlib.sha256()
    for part in parts:
        h.update(part if isinstance(part, bytes) else str(part).encode())
        h.update(b'\0')
    return h.hexdigest()


def file_sha(root, name, cache):
    if name not in cache:
        cache[name] = hashlib.sha256((Path(root) / name).read_bytes()).hexdigest()
    return cache[name]


def probe_input(probe):
    return {k: v for k, v in probe.items() if k not in SCHEDULING_FIELDS}


def probe_fingerprint(root, probe, cache):
    """Bind one probe's declared inputs and source bytes, independent of batching."""
    names = list(dict.fromkeys(probe['sources'] + probe.get('requirements', {}).get('dependency_sources', [])))
    return digest(json.dumps(probe_input(probe), sort_keys=True, separators=(',', ':')),
                  *(part for name in names for part in (name, file_sha(root, name, cache))))


def shape_hash(probe):
    definition = shape_definition(probe)
    return hashlib.sha256(json.dumps(sorted({requirements_key(probe): definition}.items()),
                                     sort_keys=True).encode()).hexdigest()
