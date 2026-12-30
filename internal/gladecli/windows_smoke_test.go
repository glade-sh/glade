package gladecli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The first Windows release run must not be the first run of its own script.
// This runs the part of scripts/windows-smoke.py that needs no Windows, with
// this test binary as the program.
func TestWindowsSmokeProgramChecks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the Windows workflow runs the whole script")
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not found")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "windows-smoke.py"))
	if err != nil {
		t.Fatal(err)
	}
	const program = `
import importlib.util, os, pathlib, sys
spec = importlib.util.spec_from_file_location("smoke", sys.argv[1])
smoke = importlib.util.module_from_spec(spec)
spec.loader.exec_module(smoke)
work = pathlib.Path(sys.argv[2])
smoke.check_program([sys.argv[3]], dict(os.environ), work / "project", work)
print("smoke program checks: OK")
`
	cmd := exec.Command(python, "-c", program, script, t.TempDir(), exe)
	home := t.TempDir()
	cmd.Env = append(os.Environ(), gladeCLITestBinaryEnv+"=1", "HOME="+home, "XDG_DATA_HOME="+filepath.Join(home, "data"), "XDG_CACHE_HOME="+filepath.Join(home, "cache"))
	if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "smoke program checks: OK") {
		t.Fatalf("smoke program checks: %v\n%s", err, out)
	}
}
