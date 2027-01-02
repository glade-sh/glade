package scripts

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestLWCRuntimeNPMTestIncludesBrowserSessionRegression(t *testing.T) {
	data, err := os.ReadFile("../lwcruntime/package.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	runner, err := os.ReadFile("../lwcruntime/test/run.sh")
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob("../lwcruntime/test/*.test.mjs")
	if err != nil || len(files) == 0 {
		t.Fatalf("browser suite inventory: %v (%d files)", err, len(files))
	}
	wantFiles := []string{"test/support/browser-session.test.mjs"}
	for _, file := range files {
		wantFiles = append(wantFiles, "test/"+filepath.Base(file))
	}
	slices.Sort(wantFiles)
	for _, tc := range []struct {
		route, concurrency, want string
		prebuilt, interrupt      bool
		buildExit, testExit      int
	}{
		{route: "default", want: "2"},
		{route: "sequential", concurrency: "1", want: "1"},
		{route: "explicit-concurrency", concurrency: "3", want: "3"},
		{route: "prebuilt", prebuilt: true, want: "2"},
		{route: "build-failure", buildExit: 23},
		{route: "test-failure", testExit: 42, want: "2"},
		{route: "interruption", interrupt: true, want: "2"},
	} {
		t.Run(tc.route, func(t *testing.T) {
			if tc.interrupt && runtime.GOOS == "windows" {
				t.Skip("process group interruption requires Unix signals")
			}
			root := t.TempDir()
			work := filepath.Join(root, "lwcruntime")
			bin := filepath.Join(root, "bin")
			if err := os.MkdirAll(bin, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, file := range wantFiles {
				path := filepath.Join(work, file)
				if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(work, "test", "run.sh"), runner, 0o600); err != nil {
				t.Fatal(err)
			}
			callerBinary := filepath.Join(bin, "glade")
			if err := os.WriteFile(callerBinary, []byte("caller binary"), 0o700); err != nil {
				t.Fatal(err)
			}
			// Run the actual npm script, replacing expensive builds and Node with
			// isolated commands that expose shell-expanded test arguments.
			for name, script := range map[string]string{
				"npm": "#!/bin/sh\nexit 0\n",
				"go": `#!/bin/sh
set -eu
test "$CGO_ENABLED" = 1
test "$1 $2 $4" = "build -o ./cmd/glade"
printf 'build\n' >> "$BUILD_RECORD"
printf 'test binary\n' > "$3"
chmod +x "$3"
exit "$BUILD_EXIT"
`,
				"node": `#!/bin/sh
set -eu
test -x "$GLADE_LWCRUNTIME_TEST_BINARY"
printf '%s\n' "$GLADE_LWCRUNTIME_TEST_BINARY" > "$NODE_BINARY_FILE"
if [ "$INTERRUPT" = true ]; then
	trap 'printf "%s\n" terminated > "$TERM_RECORD"; exit 99' TERM
fi
printf '%s\n' "$@" > "$NODE_ARGS_FILE.tmp"
mv "$NODE_ARGS_FILE.tmp" "$NODE_ARGS_FILE"
if [ "$INTERRUPT" = true ]; then
	sleep 15 &
	wait "$!"
fi
exit "$TEST_EXIT"
`,
			} {
				if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			argsPath := filepath.Join(root, "node-args")
			testBinaryPath := filepath.Join(root, "node-binary")
			buildRecord := filepath.Join(root, "builds")
			termRecord := filepath.Join(root, "terminated")
			tmpDir := filepath.Join(root, "scratch with spaces")
			if err := os.Mkdir(tmpDir, 0o700); err != nil {
				t.Fatal(err)
			}
			prebuilt := ""
			if tc.prebuilt {
				prebuilt = "bin/glade"
			}
			cmd := exec.Command("sh", "-c", "exec "+manifest.Scripts["test"])
			cmd.Dir = work
			cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
				"NODE_ARGS_FILE="+argsPath, "NODE_BINARY_FILE="+testBinaryPath, "BUILD_RECORD="+buildRecord,
				"TERM_RECORD="+termRecord, "TMPDIR="+tmpDir, "BUILD_EXIT="+strconv.Itoa(tc.buildExit),
				"TEST_EXIT="+strconv.Itoa(tc.testExit), "INTERRUPT="+strconv.FormatBool(tc.interrupt),
				"GLADE_LWCRUNTIME_TEST_CONCURRENCY="+tc.concurrency, "GLADE_LWCRUNTIME_TEST_BINARY="+prebuilt)
			wantExit := tc.buildExit + tc.testExit
			switch {
			case tc.interrupt:
				wantExit = 143
				if err := cmd.Start(); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if cmd.ProcessState == nil {
						_ = cmd.Process.Kill()
						_ = cmd.Wait()
					}
				})
				deadline := time.Now().Add(5 * time.Second)
				for {
					if _, err := os.Stat(argsPath); err == nil {
						break
					}
					if time.Now().After(deadline) {
						t.Fatal("test process did not start")
					}
					time.Sleep(10 * time.Millisecond)
				}
				if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
					t.Fatal(err)
				}
				err = cmd.Wait()
				if _, readErr := os.Stat(termRecord); readErr != nil {
					t.Fatalf("test process did not receive TERM: %v", readErr)
				}
			default:
				var output []byte
				output, err = cmd.CombinedOutput()
				if err != nil && wantExit == 0 {
					t.Fatalf("npm test script: %v\n%s", err, output)
				}
			}
			if cmd.ProcessState == nil {
				t.Fatalf("could not run the npm test script: %v", err)
			}
			if got := cmd.ProcessState.ExitCode(); got != wantExit {
				t.Fatalf("npm test exit = %d, want %d (%v)", got, wantExit, err)
			}
			remaining, err := os.ReadDir(tmpDir)
			if err != nil || len(remaining) != 0 {
				t.Fatalf("scratch not cleaned: %v (%v)", remaining, err)
			}
			if original, err := os.ReadFile(callerBinary); err != nil || string(original) != "caller binary" {
				t.Fatalf("caller binary changed: %q (%v)", original, err)
			}
			builds, err := os.ReadFile(buildRecord)
			if tc.prebuilt {
				if !os.IsNotExist(err) {
					t.Fatalf("prebuilt invocation unexpectedly built a binary: %q (%v)", builds, err)
				}
			} else if err != nil || string(builds) != "build\n" {
				t.Fatalf("expected one shared CGO build, got %q (%v)", builds, err)
			}
			if tc.buildExit != 0 {
				if _, err := os.Stat(argsPath); !os.IsNotExist(err) {
					t.Fatalf("Node launched after failed build: %v", err)
				}
				return
			}
			binary, err := os.ReadFile(testBinaryPath)
			if err != nil {
				t.Fatal(err)
			}
			binaryPath := strings.TrimSpace(string(binary))
			if tc.prebuilt {
				first, firstErr := os.Stat(binaryPath)
				second, secondErr := os.Stat(callerBinary)
				if firstErr != nil || secondErr != nil || !os.SameFile(first, second) {
					t.Fatalf("wrong prebuilt binary used: %q (%v, %v)", binary, firstErr, secondErr)
				}
			} else if _, err := os.Stat(binaryPath); !os.IsNotExist(err) {
				t.Fatalf("built binary survived cleanup: %q (%v)", binary, err)
			}
			data, err := os.ReadFile(argsPath)
			if err != nil {
				t.Fatal(err)
			}
			args := strings.Split(strings.TrimSpace(string(data)), "\n")
			wantFlags := []string{"--test", "--test-concurrency=" + tc.want}
			if len(args) < len(wantFlags) || !reflect.DeepEqual(args[:len(wantFlags)], wantFlags) {
				t.Fatalf("Node flags = %v, want %v", args, wantFlags)
			}
			gotFiles := args[len(wantFlags):]
			slices.Sort(gotFiles)
			if !reflect.DeepEqual(gotFiles, wantFiles) {
				t.Errorf("suite selects %d files, want %d; missing %s", len(gotFiles), len(wantFiles), "test/support/browser-session.test.mjs")
				t.Logf("got %v\nwant %v", gotFiles, wantFiles)
			}
		})
	}
}
