#!/usr/bin/env python3
"""Select fast CodeQL for non-documentation changes from a NUL-delimited diff."""
import importlib.util
import os
import pathlib
import sys

sys.dont_write_bytecode = True
root = pathlib.Path(__file__).resolve().parent.parent
spec = importlib.util.spec_from_file_location('race_select', root / 'scripts/ci-pr-race-select.py')
selector = importlib.util.module_from_spec(spec)
spec.loader.exec_module(selector)
data = sys.stdin.buffer.read()
if data and not data.endswith(b'\0'):
    raise ValueError('incomplete NUL-delimited diff')
paths = [os.fsdecode(path) for path in data.split(b'\0') if path]
# These go:embed inputs affect the binary even when a file has been deleted.
embedded_notice = 'internal/dataweave/THIRD-PARTY-NOTICES.md'
embedded_asset_dirs = ('internal/playground/static/assets/', 'internal/dbmanager/web/')
docs_only = bool(paths) and all(
    path != embedded_notice and not path.startswith(embedded_asset_dirs) and (
        (path.endswith('.md') and 'testdata' not in path.split('/')[:-1])
        or selector.docs_only([path], root)
    )
    for path in paths
)
print(str(not docs_only).lower())
