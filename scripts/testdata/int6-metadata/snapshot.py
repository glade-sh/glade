"""Copy one INT6 fixture snapshot for the checked-in metadata test."""

import fcntl
import io
import os
from pathlib import Path
import shutil
import subprocess
import sys
import zipfile


repo = Path(__file__).resolve().parents[3]
source = repo / "internal/gladecli/testdata/conformance/int6-probes"
target = Path(sys.argv[1])

if (repo / ".git").exists():
    archive = subprocess.check_output(["git", "archive", "--format=zip", "HEAD", "."], cwd=source)
    with zipfile.ZipFile(io.BytesIO(archive)) as snapshot:
        snapshot.extractall(target)
else:
    # Source exports have no Git objects. Hold the publisher's directory lock
    # for the whole copy so its index and XML cannot change between reads.
    directory = os.open(source, os.O_RDONLY | os.O_DIRECTORY)
    try:
        fcntl.flock(directory, fcntl.LOCK_SH)
        shutil.copytree(source, target)
    finally:
        os.close(directory)
