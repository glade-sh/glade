package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/testutil"
)

func TestTuneExecGC(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		gogc string
		want int
	}{
		{name: "exec", args: []string{"exec"}, want: 400},
		{name: "explicit", args: []string{"exec"}, gogc: "73", want: 73},
		{name: "disabled", args: []string{"exec"}, gogc: "off", want: 73},
		{name: "other command", args: []string{"test"}, want: 73},
		{name: "no command", want: 73},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("GOGC", test.gogc)
			old := debug.SetGCPercent(73)
			defer debug.SetGCPercent(old)
			tuneExecGC(test.args)
			if got := debug.SetGCPercent(73); got != test.want {
				t.Fatalf("GC percent = %d, want %d", got, test.want)
			}
		})
	}
}

func TestHeapIsSampledOnlyForAProfile(t *testing.T) {
	defer func(rate int) { runtime.MemProfileRate = rate }(runtime.MemProfileRate)
	for _, test := range []struct {
		args    []string
		sampled bool
	}{
		{nil, false},
		{[]string{"test", "--project", "."}, false},
		{[]string{"test", "--cpu-profile", "cpu.pprof", "mem-profile"}, false},
		{[]string{"test", "--mem-profile", "mem.pprof"}, true},
		{[]string{"exec", "--mem-profile=mem.pprof", "Integer i = 1;"}, true},
		{[]string{"test", "-mem-profile", "mem.pprof"}, true},
	} {
		runtime.MemProfileRate = 512 * 1024
		tuneHeapSampling(test.args)
		if sampled := runtime.MemProfileRate != 0; sampled != test.sampled {
			t.Errorf("%q: heap sampled %v, want %v", test.args, sampled, test.sampled)
		}
	}
}

func TestRootContextStopCancelsContext(t *testing.T) {
	ctx, stop := rootContext()
	stop()
	select {
	case <-ctx.Done():
	default:
		t.Fatal("root context was not canceled by stop")
	}
}

func TestDoctorOutsideProject(t *testing.T) {
	checkDoctorOutsideProject(t, t.TempDir())
}

func checkDoctorOutsideProject(t *testing.T, dir string) {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, coldStartChildArg, "doctor")
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GLADE_HOME=", "GLADE_ROOT=", "GLADE_ALLOW_PROJECT_TOOLCHAIN=", "XDG_DATA_HOME="+t.TempDir())
	// Keep stdin open and silent, as it would be in an unattended shell.
	if _, err := cmd.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("doctor did not finish before the deadline: %v", ctx.Err())
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("doctor returned %v, want exit code 1; output:\n%s", err, out)
	}
	for _, want := range []string{"no Salesforce DX project found", "no glade.yml found", "Parser", "LWC tools", "Runtime", "not contacted"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("doctor output missing %q:\n%s", want, out)
		}
	}
}

func TestCLIHelperRedirection(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("helper fixtures use sh")
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	t.Setenv("TERM", "dumb")
	t.Setenv("HOME", root)
	t.Setenv("SF_CONFIG_DIR", root)
	t.Setenv("GLADE_UPDATE_ALLOW_SHELL", "1")
	const secret = "helper-redirection-fixture"
	t.Setenv("SF_SESSION_ID", secret)
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, name := range []string{"sf", "sh"} {
		script := "#!/bin/sh\nprintf 'first %s\\n' \"$HELPER_VALUE\" >&2\nprintf 'second %s\\n' \"$HELPER_VALUE\"\nprintf 'third %s/log\\n' \"$HELPER_PREFIX\" >&2\n"
		if err := os.WriteFile(filepath.Join(root, name), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/services/oauth2/userinfo" {
			// The org status probe requires the userinfo body a Glade server writes.
			fmt.Fprint(w, `{"user_id":"fixture-user","organization_id":"fixture-org","profile":"http://127.0.0.1:1789/id/fixture-org/fixture-user"}`)
			return
		}
		fmt.Fprintf(w, `{"access_token":%q}`, secret)
	}))
	defer srv.Close()
	cfg := filepath.Join(root, ".glade", "orgs", "demo")
	if err := os.MkdirAll(cfg, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg, "org.json"), []byte(fmt.Sprintf(`{"alias":"demo","instanceUrl":%q}`, srv.URL)), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"update"}, {"org", "auth", "demo", "--project", root}} {
		var banner []byte
		if args[0] == "update" {
			banner, err = exec.CommandContext(t.Context(), binary, coldStartChildArg, "update", "--dry-run").Output()
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, tc := range []struct {
			name, redirect string
		}{
			{"stdout file", `exec "$@" >output`},
			{"stderr file", `exec "$@" 2>output`},
			{"shared pipe", `exec "$@" 2>&1`},
			{"independent terminal", `exec python3 -c "$PTY_RUN" /bin/sh -c 'exec "$@" >/dev/tty 2>"$(tty)"' redirect "$@"`},
			{"shared file", `exec "$@" >output 2>&1`},
			{"overlapping offsets", `exec "$@" >output 2>output`},
			{"independent offsets", `exec 3>output; printf '%8192s' '' >&3; exec "$@" >output 2>&3`},
		} {
			t.Run(args[0]+"/"+tc.name, func(t *testing.T) {
				if tc.name == "independent terminal" {
					if _, err := exec.LookPath("python3"); err != nil {
						t.Skip("pty fixture needs python3")
					}
				}
				run := func(argv []string, env ...string) ([]byte, []byte) {
					shell := append([]string{"-c", `: >output; ` + tc.redirect, "redirect"}, argv...)
					ctx, cancel := context.WithTimeout(t.Context(), testutil.Deadline(20*time.Second))
					defer cancel()
					cmd := exec.CommandContext(ctx, "/bin/sh", shell...)
					cmd.WaitDelay = time.Second
					cmd.Dir = t.TempDir()
					cmd.Env = append(cmd.Environ(), env...)
					cmd.Env = append(cmd.Env, "PTY_RUN="+ptyRun(testutil.Deadline(15*time.Second)))
					pipe, err := cmd.CombinedOutput()
					if err != nil {
						t.Fatalf("redirected command: %v\n%s", err, pipe)
					}
					file, err := os.ReadFile(filepath.Join(cmd.Dir, "output"))
					if err != nil {
						t.Fatal(err)
					}
					return pipe, file
				}
				// Compare the surviving bytes and ordering with an already-masked helper.
				ordinary := []string{"HELPER_VALUE=status", "HELPER_PREFIX=relative"}
				for _, values := range []struct{ input, expected []string }{
					{ordinary, ordinary},
					{[]string{"HELPER_VALUE=" + secret, "HELPER_PREFIX=" + root}, []string{"HELPER_VALUE=[REDACTED]", "HELPER_PREFIX=~"}},
				} {
					gotPipe, gotFile := run(append([]string{binary, coldStartChildArg}, args...), values.input...)
					oracle := []string{"/bin/sh", "-c", `printf '%s' "$1"; exec "$2"`, "helper", string(banner), filepath.Join(root, "sf")}
					wantPipe, wantFile := run(oracle, values.expected...)
					if !bytes.Equal(gotPipe, wantPipe) || !bytes.Equal(gotFile, wantFile) {
						t.Fatal("redirected streams lost masking, file offsets, or write order")
					}
				}
			})
		}
	}
}

func TestPTYRunDeadline(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("pty fixture needs Unix and python3")
	}
	ctx, cancel := context.WithTimeout(t.Context(), testutil.Deadline(5*time.Second))
	defer cancel()
	child := `import signal; print("pty child ready", flush=True); signal.pause()`
	cmd := exec.CommandContext(ctx, python, "-c", ptyRun(testutil.Deadline(time.Second)), python, "-c", child)
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 ||
		!strings.Contains(string(out), "pty child ready") || !strings.Contains(string(out), "pty fixture deadline exceeded") {
		t.Fatalf("pty runner did not report a deadline: %v\n%s", err, out)
	}
}

// ptyRun runs argv on a fresh pty and exits with its status. It replaces
// pty.spawn, which never returns on macOS system Python 3.9 when stdin is
// already at EOF because its select loop keeps polling the closed stdin.
func ptyRun(timeout time.Duration) string {
	return fmt.Sprintf("fixture_timeout = %g\n", timeout.Seconds()) + ptyRunScript
}

const ptyRunScript = `import os, pty, signal, sys
pid, fd = pty.fork()
if pid == 0:
    os.execvp(sys.argv[1], sys.argv[1:])

def deadline(*_):
    try:
        os.killpg(pid, signal.SIGKILL)
    except ProcessLookupError:
        # The child may not have reached its new session yet.
        try: os.kill(pid, signal.SIGKILL)
        except ProcessLookupError: pass
    try: os.waitpid(pid, 0)
    except ChildProcessError: pass
    sys.exit("pty fixture deadline exceeded")

signal.signal(signal.SIGALRM, deadline)
signal.setitimer(signal.ITIMER_REAL, fixture_timeout)
while True:
    try:
        data = os.read(fd, 65536)
    except OSError:
        break
    if not data:
        break
    os.write(1, data)
_, status = os.waitpid(pid, 0)
signal.setitimer(signal.ITIMER_REAL, 0)
sys.exit(os.waitstatus_to_exitcode(status))
`
