package scripts

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCILocalAllApexHelperSixShards(t *testing.T) {
	testCILocalAllApexHelper(t, 6)
}

func TestCILocalAllApexHelperTwelveShards(t *testing.T) {
	testCILocalAllApexHelper(t, 12)
}

func TestCILocalAllApexHelperSixteenShards(t *testing.T) {
	testCILocalAllApexHelper(t, 16)
}

func TestCILocalAllApexHelperTwentyFourShards(t *testing.T) {
	testCILocalAllApexHelper(t, 24)
}

func testCILocalAllApexHelper(t *testing.T, count int) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "scripts")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("apextest-shards.sh")
	if err != nil {
		t.Fatal(err)
	}
	writeApexFixtureExecutable(t, filepath.Join(dir, "apextest-shards.sh"), string(data))
	writeApexFixtureExecutable(t, filepath.Join(dir, "ci-go-test.sh"), "#!/bin/bash\nprintf '%s HOME=%s\\n' \"$*\" \"${GLADE_HOME:-}\" >>\"$CALLS\"\n")
	calls := filepath.Join(root, "calls")
	cmd := exec.Command("bash", filepath.Join(dir, "apextest-shards.sh"), filepath.Join(root, "evidence"))
	cmd.Env = append(os.Environ(), fmt.Sprintf("CI_APEXTEST_SHARDS=%d", count), "GLADE_APEXTEST_SHARD_JOBS=1", "CALLS="+calls)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("helper: %v %s", err, out)
	}
	b, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "apex-history-refresh") {
		t.Errorf("missing history refresh: %s", b)
	}
	for i := 0; i < count; i++ {
		want := fmt.Sprintf("apex-shard %d HOME=%s", i, filepath.Join(root, "evidence", fmt.Sprintf("shard-%d", i), "glade-home"))
		if !strings.Contains(string(b), want) {
			t.Errorf("missing isolated home %s: %s", want, b)
		}
	}
}

func TestCILocalAllApexHelperTerminalInterrupt(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "scripts")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("apextest-shards.sh")
	if err != nil {
		t.Fatal(err)
	}
	writeApexFixtureExecutable(t, filepath.Join(dir, "apextest-shards.sh"), string(data))
	writeApexFixtureExecutable(t, filepath.Join(dir, "ci-go-test.sh"), `#!/bin/sh
echo $$ > "$CI_APEXTEST_ARTIFACT_DIR/pid"
exec /bin/sleep 30
`)
	// Hold the polling interval long enough to interrupt that exact wait.
	writeApexFixtureExecutable(t, filepath.Join(dir, "sleep"), `#!/bin/sh
if [ "$1" = "0.05" ]; then
    touch polling
    exec /bin/sleep 1
fi
exec /bin/sleep "$@"
`)
	// A hung fixture must fail this test, not hold the package until go's own timeout.
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "python3", "-E", "-c", `
import os, pathlib, pty, select, signal, subprocess, sys, threading, time
def timeout(*_):
    raise TimeoutError("terminal interrupt fixture timed out")

pid, fd = pty.fork()
if pid == 0:
    os.execlp("bash", "bash", "scripts/apextest-shards.sh", "art")
# Keep reading the terminal. macOS holds a process that exits with unread
# terminal output, the Ctrl+C echo included, so it could never be reaped.
output, closing = bytearray(), threading.Event()
def drain():
    while not closing.is_set():
        if not select.select([fd], [], [], 0.05)[0]:
            continue
        try:
            chunk = os.read(fd, 4096)
        except OSError:
            return
        if not chunk:
            return
        output.extend(chunk)
reader = threading.Thread(target=drain, daemon=True)
reader.start()
signal.signal(signal.SIGALRM, timeout)
signal.alarm(12)
workers = [pathlib.Path(f"art/shard-{i}/pid") for i in range(2)]
try:
    while not (pathlib.Path("polling").exists() and all(p.exists() for p in workers)):
        time.sleep(0.005)
    os.write(fd, b"\x03")
    _, status = os.waitpid(pid, 0)
    pid = None
    assert os.waitstatus_to_exitcode(status) == 130, status
    for path in workers:
        state = subprocess.run(["ps", "-o", "stat=", "-p", path.read_text().strip()],
                               capture_output=True, text=True).stdout.strip()
        assert not state or state.startswith("Z"), f"{path.parent.name} survived Ctrl+C ({state})"
except BaseException:
    time.sleep(0.2)
    sys.stderr.write("terminal output:\n" + output.decode(errors="replace") + "\n")
    raise
finally:
    signal.alarm(0)
    if pid is not None:
        try: os.kill(pid, signal.SIGKILL)
        except ProcessLookupError: pass
        os.waitpid(pid, 0)
    for path in workers:
        if path.exists():
            try: os.kill(int(path.read_text()), signal.SIGKILL)
            except ProcessLookupError: pass
    closing.set()
    reader.join()
    os.close(fd)
`)
	cmd.Dir = root
	cmd.WaitDelay = 5 * time.Second
	cmd.Env = append(os.Environ(), "CI_APEXTEST_SHARDS=2", "GLADE_APEXTEST_SHARD_JOBS=2", "PATH="+dir+":"+os.Getenv("PATH"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("terminal interrupt: %v\n%s", err, out)
	}
}
