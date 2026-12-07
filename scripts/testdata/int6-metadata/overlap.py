import fcntl
import runpy
import subprocess
import sys
from pathlib import Path


# Resume the first publisher when the second has actually contended for
# its lock or finished publishing under a different lock.
def report_contention(fd, operation):
    try:
        flock(fd, operation | fcntl.LOCK_NB)
    except BlockingIOError:
        print("waiting", flush=True)
        flock(fd, operation)


second = None


def overlap(event, args):
    global second
    if event == "open" and args[0] == sys.argv[2] and second is None:
        manifest = Path(sys.argv[3])
        replacement = manifest.with_suffix(".replacement")
        replacement.write_bytes(manifest.read_bytes())
        replacement.replace(manifest)
        second = subprocess.Popen([sys.executable, "-E", "-B", __file__, sys.argv[1]], stdout=subprocess.PIPE)
        if second.stdout.readline().strip() not in (b"waiting", b"published"):
            raise AssertionError("concurrent publisher did not reach the import")


if len(sys.argv) == 2:
    flock = fcntl.flock
    fcntl.flock = report_contention
    runpy.run_path(sys.argv[1], run_name="__main__")
    print("published", flush=True)
else:
    sys.addaudithook(overlap)
    runpy.run_path(sys.argv[1], run_name="__main__")
    if second is None or second.wait(timeout=10) != 0:
        raise AssertionError("concurrent publisher did not complete")
