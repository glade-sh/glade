package scripts

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// This owned module checks discovery, working directory, subtests and exit status
// through both Go's normal runner and the shared binary runner.
func TestCISharedBinaryPreservesExecution(t *testing.T) {
	helper, err := filepath.Abs("ci-test-binary.py")
	if err != nil {
		t.Fatal(err)
	}
	pythonOutput, err := exec.Command("python3", "-c", "import sys; print(sys.executable)").Output()
	if err != nil {
		t.Fatal(err)
	}
	python := strings.TrimSpace(string(pythonOutput))
	root := t.TempDir()
	files := map[string]string{
		"go.mod":   "module example.test/check\n\ngo 1.26\n",
		"rows.txt": "alpha\nbeta\ngamma\n",
		"rows_test.go": `package check
import("os";"strings";"testing")
func TestMain(m *testing.M) { os.Exit(m.Run()) }
func TestRows(t *testing.T) { b,e:=os.ReadFile("rows.txt"); if e!=nil {t.Fatal(e)}; for _,r:= range strings.Fields(string(b)) { t.Run(r,func(t *testing.T){if len(r)<4 {t.Fatal(r)}}) } }
func TestFailure(t *testing.T) { if os.Getenv("FIXTURE_FAIL")=="1" {t.Fatal("owned failure")} }
`,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(env []string, name string, args ...string) ([]byte, error, time.Duration) {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), env...)
		start := time.Now()
		out, err := cmd.CombinedOutput()
		return out, err, time.Since(start)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=Fixture", "-c", "user.email=fixture@example.test", "commit", "-qm", "Owned fixture"}} {
		if out, err, _ := run(nil, "git", args...); err != nil {
			t.Fatalf("git: %v %s", err, out)
		}
	}
	binaries := filepath.Join(root, "binaries")
	if out, err, _ := run(nil, python, helper, "build", binaries, "test", "."); err != nil {
		t.Fatalf("build shared binary: %v\n%s", err, out)
	}
	terminal := func(raw []byte) []string {
		t.Helper()
		var result []string
		for _, line := range strings.Split(string(raw), "\n") {
			var e struct{ Action, Test string }
			if json.Unmarshal([]byte(line), &e) == nil && (e.Action == "pass" || e.Action == "fail" || e.Action == "skip") {
				result = append(result, e.Action+":"+e.Test)
			}
		}
		return result
	}
	for _, failure := range []string{"0", "1"} {
		env := []string{"FIXTURE_FAIL=" + failure}
		before, beforeErr, beforeTime := run(env, realGoCommand(t), "test", "-json", "-vet=off", "-trimpath", "-count=1", "-timeout=30s", ".")
		after, afterErr, afterTime := run(append(env, "CI_TEST_BIN_DIR="+binaries), python, helper, "test", "-json", "-vet=off", "-trimpath", "-count=1", "-timeout=30s", ".")
		if (beforeErr == nil) != (afterErr == nil) || !reflect.DeepEqual(terminal(before), terminal(after)) {
			t.Fatalf("execution changed: before=%v after=%v\n%s\n%s", beforeErr, afterErr, before, after)
		}
		if len(terminal(after)) != 6 {
			t.Fatalf("want three rows, two parents and package terminal: %s", after)
		}
		t.Logf("failure=%s: same 6 terminal assertions; go test %.3fs, shared binary %.3fs", failure, beforeTime.Seconds(), afterTime.Seconds())
		// Several processes share an exact selection out. The stream still has
		// each test once and ends with one result for the package.
		selection := "^(?:TestFailure|TestRows)$"
		one, oneErr, _ := run(append(env, "CI_TEST_BIN_DIR="+binaries), python, helper, "test", "-json", "-count=1", "-run", selection, ".")
		many, manyErr, _ := run(append(env, "CI_TEST_BIN_DIR="+binaries, "CI_TEST_PROCESSES=4"), python, helper, "test", "-json", "-count=1", "-run", selection, ".")
		want, got := terminal(one), terminal(many)
		if len(got) != 6 || got[5] != want[5] || strings.Contains(got[5], "Test") {
			t.Fatalf("package result with several processes: %v, want %v\n%s", got, want, many)
		}
		slices.Sort(want)
		slices.Sort(got)
		if (oneErr == nil) != (manyErr == nil) || !slices.Equal(want, got) {
			t.Fatalf("several processes changed the outcome: %v %v, want %v %v", manyErr, got, oneErr, want)
		}
		if starts := strings.Count(string(many), `"Action":"start"`); starts != 1 {
			t.Fatalf("the package starts %d times\n%s", starts, many)
		}
		// So do more processes than run at a time.
		few, fewErr, _ := run(append(env, "CI_TEST_BIN_DIR="+binaries, "CI_TEST_PROCESSES=2", "CI_TESTS_PER_PROCESS=1"), python, helper, "test", "-json", "-count=1", "-run", "^(?:TestFailure|TestRows|TestMissing)$", ".")
		got = terminal(few)
		slices.Sort(got)
		if (oneErr == nil) != (fewErr == nil) || !slices.Equal(want, got) || strings.Count(string(few), `"Action":"start"`) != 1 {
			t.Fatalf("one test per process changed the outcome: %v %v, want %v %v\n%s", fewErr, got, oneErr, want, few)
		}
	}
	before, err, _ := run(nil, realGoCommand(t), "test", "-list", "^Test", ".")
	if err != nil {
		t.Fatal(err)
	}
	after, err, _ := run([]string{"CI_TEST_BIN_DIR=" + binaries}, python, helper, "test", "-list", "^Test", ".")
	if err != nil {
		t.Fatalf("discovery: %v %s", err, after)
	}
	names := func(b []byte) []string {
		var n []string
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "Test") {
				n = append(n, line)
			}
		}
		return n
	}
	if !reflect.DeepEqual(names(before), names(after)) {
		t.Fatalf("discovery changed: %s / %s", before, after)
	}
	// Exercise the actual shell wrapper and its discovery/result validators too.
	planner := filepath.Join(root, "cishard")
	if out, err := exec.Command(realGoCommand(t), "build", "-o", planner, "./internal/cishard").CombinedOutput(); err != nil {
		t.Fatalf("planner build: %v %s", err, out)
	}
	wrapper, err := filepath.Abs("ci-go-test.sh")
	if err != nil {
		t.Fatal(err)
	}
	renderer := filepath.Join(root, "renderer")
	if err := os.WriteFile(renderer, []byte("#!/bin/sh\ncat >/dev/null\n"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, index := range []string{"0", "1"} {
		artifacts := filepath.Join(root, "shard-"+index)
		env := []string{"CI_TEST_BIN_DIR=" + binaries, "CI_SHARD_PLANNER=" + planner, "CI_TESTLOG_RENDERER=" + renderer, "FIXTURE_FAIL=0"}
		out, err, _ := run(env, "bash", "-c", `source "$1"; run_test_matrix_shard "$2" example.test/check . fixture fixture "$3" "" 1 test 2`, "fixture", wrapper, index, artifacts)
		if err != nil {
			t.Fatalf("shared matrix wrapper: %v %s", err, out)
		}
		raw, err := os.ReadFile(filepath.Join(artifacts, "validation-summary.json"))
		if err != nil {
			t.Fatal(err)
		}
		var result struct {
			Valid  bool
			Passed []string
		}
		if err := json.Unmarshal(raw, &result); err != nil || !result.Valid || len(result.Passed) != 1 {
			t.Fatalf("matrix validation: %v %s", err, raw)
		}
	}
	raceBinaries := filepath.Join(root, "race-binaries")
	if out, err, _ := run(nil, python, helper, "build", raceBinaries, "race", "."); err != nil {
		t.Fatalf("race build: %v %s", err, out)
	}
	raceEvents, err, _ := run([]string{"CI_TEST_BIN_DIR=" + raceBinaries}, python, helper, "test", "-json", "-race", "-count=1", ".")
	if err != nil || len(terminal(raceEvents)) != 6 {
		t.Fatalf("race coverage: %v %s", err, raceEvents)
	}
	copied := filepath.Join(root, "copied.test")
	if out, err, _ := run([]string{"CI_TEST_BIN_DIR=" + raceBinaries}, python, helper, "copy-race", ".", copied); err != nil {
		t.Fatalf("race copy: %v %s", err, out)
	}
	if out, err, _ := run(nil, copied, "-test.run=TestRows"); err != nil {
		t.Fatalf("copied race binary: %v %s", err, out)
	}
	for _, mutation := range []string{"binary", "revision", "race"} {
		t.Run(mutation, func(t *testing.T) {
			isolated := filepath.Join(root, mutation)
			if out, err, _ := run(nil, python, helper, "build", isolated, "test", "."); err != nil {
				t.Fatalf("build: %v %s", err, out)
			}
			switch mutation {
			case "binary":
				entries, _ := filepath.Glob(filepath.Join(isolated, "*.test"))
				if len(entries) != 1 {
					t.Fatal(entries)
				}
				if err := os.WriteFile(entries[0], []byte("corrupt"), 0700); err != nil {
					t.Fatal(err)
				}
			case "revision":
				if out, err, _ := run(nil, "git", "-c", "user.name=Fixture", "-c", "user.email=fixture@example.test", "commit", "--allow-empty", "-qm", "Next fixture"); err != nil {
					t.Fatalf("commit: %v %s", err, out)
				}
			}
			args := []string{helper, "test", "-json", "-count=1"}
			if mutation == "race" {
				args = append(args, "-race")
			}
			args = append(args, ".")
			if out, err, _ := run([]string{"CI_TEST_BIN_DIR=" + isolated}, python, args...); err == nil {
				t.Fatalf("accepted %s mismatch: %s", mutation, out)
			}
		})
	}
}

func TestCISharedBinaryWorkflowWiring(t *testing.T) {
	_, jobs := readCIWorkflow(t)
	for _, producer := range []string{"test-binaries", "test-binaries-apextest"} {
		if !strings.Contains(jobs[producer], "ci-test-binary.py build") {
			t.Fatalf("%s must build its shared test binaries once", producer)
		}
	}
	// Each package binary has exactly one producer, and each consumer waits only on its own.
	if strings.Contains(jobs["test-binaries"], "./internal/apextest") || strings.Contains(jobs["test-binaries"], "for package in apextest") ||
		!strings.Contains(jobs["test-binaries"], "for package in sema lwc/compile visualforce; do") ||
		!strings.Contains(jobs["test-binaries-apextest"], "ci-test-binary.py build /tmp/glade-test-binaries/apextest test ./internal/apextest") {
		t.Fatal("apextest binary must have its own producer apart from sema, lwc/compile and visualforce")
	}
	helper, err := os.ReadFile("ci-test-binary.py")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(helper), `command = [GO, "test", "-trimpath", "-vet=off", "-c"`) {
		t.Fatal("shared test binaries must be built with -trimpath")
	}
	for name, producer := range map[string]string{"lwc-vf": "needs: [history-input, test-binaries]", "sema": "needs: test-binaries", "apextest": "needs: [history-input, test-binaries-apextest]"} {
		if !strings.Contains(jobs[name], producer) || !strings.Contains(jobs[name], "CI_TEST_BIN_DIR") {
			t.Errorf("%s does not consume only its shared binaries", name)
		}
	}
	for _, name := range []string{"test"} {
		if !strings.Contains(jobs[name], "    needs: tree-reuse-gate\n") || strings.Count(jobs[name], "    needs:") != 1 {
			t.Errorf("%s must wait only for the reuse decision, not a shared binary or history input", name)
		}
	}
	for _, producer := range []string{"test-binaries", "test-binaries-apextest"} {
		if !strings.Contains(jobs["required-ci"], "      - "+producer+"\n") {
			t.Fatalf("shared build %s must remain required", producer)
		}
	}
}

func TestCISharedBinaryRemainingLaneKeepsOrdinaryGoExecution(t *testing.T) {
	_, jobs := readCIWorkflow(t)
	// This lane executes many packages and downloads no package binary artifact.
	if strings.Contains(jobs["test"], "CI_TEST_BIN_DIR") || strings.Contains(jobs["test"], "download-artifact") {
		t.Fatal("remaining-go has no shared artifact and must keep the ordinary multi-package Go runner")
	}
}

// A shard's tests go to its processes by recorded duration, each test once.
func TestCISharedBinaryProcessesShareTestsOut(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "testdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	table := `{"version":1,"tests":[{"name":"TestLong","durationMillis":900},{"name":"TestA","durationMillis":300},{"name":"TestB","durationMillis":300},{"name":"TestC","durationMillis":300}]}`
	if err := os.WriteFile(filepath.Join(root, "testdata", "shard_durations.json"), []byte(table), 0o600); err != nil {
		t.Fatal(err)
	}
	share := func(processes, selection string) [][]string {
		t.Helper()
		out, err := exec.Command("python3", "-B", "-c", `import json, runpy, sys
helper = runpy.run_path("ci-test-binary.py")
processes, _, limit = sys.argv[1].partition("/")
print(json.dumps(helper["share_out"](["-test.count=1", "-test.run=" + sys.argv[2]], sys.argv[3], int(processes), int(limit or 0))))
`, processes, selection, root).CombinedOutput()
		if err != nil {
			t.Fatalf("share out: %v\n%s", err, out)
		}
		var groups [][]string
		if err := json.Unmarshal(out, &groups); err != nil {
			t.Fatal(err)
		}
		return groups
	}
	want := [][]string{{"-test.count=1", "-test.run=^(?:TestLong)$"}, {"-test.count=1", "-test.run=^(?:TestA|TestB|TestC)$"}}
	if got := share("2", "^(?:TestA|TestB|TestC|TestLong)$"); !reflect.DeepEqual(got, want) {
		t.Fatalf("two processes: %q, want %q", got, want)
	}
	if got := share("4", "^(?:TestNew|TestA)$"); len(got) != 2 {
		t.Fatalf("two tests in %d processes", len(got))
	}
	// With a limit there are as many lists as it takes, the longest first.
	want = [][]string{{"-test.count=1", "-test.run=^(?:TestC|TestLong)$"}, {"-test.count=1", "-test.run=^(?:TestA|TestNew)$"}, {"-test.count=1", "-test.run=^(?:TestB)$"}}
	got := share("2/2", "^(?:TestA|TestB|TestC|TestLong|TestNew)$")
	count := 0
	for _, group := range got {
		names := strings.Split(strings.TrimSuffix(strings.TrimPrefix(group[1], "-test.run=^(?:"), ")$"), "|")
		count += len(names)
		if len(names) > 2 {
			t.Errorf("%d tests in one process", len(names))
		}
	}
	if len(got) != 3 || count != 5 || !strings.Contains(got[0][1], "TestLong") {
		t.Fatalf("two tests per process: %q, want lists like %q", got, want)
	}
	// A pattern that is not a list of exact names stays in one process.
	for _, selection := range []string{"^Test", "^(?:TestA|TestB.*)$", "^(?:TestA)$|^TestB$"} {
		if got := share("4", selection); len(got) != 1 || got[0][1] != "-test.run="+selection {
			t.Errorf("%s became %q", selection, got)
		}
	}
	if got := share("1", "^(?:TestA|TestB)$"); len(got) != 1 {
		t.Errorf("one process became %q", got)
	}
}

// When nobody reads the event stream any more, the processes are stopped and
// the shard fails. It must not wait for a process that can no longer write.
func TestCISharedBinaryProcessesStopWithTheirReader(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "python3", "-B", "-c", `import runpy
helper = runpy.run_path("ci-test-binary.py")
run_together = helper["run_together"]
run_together.__globals__["converter"] = lambda package, path, flags: ["yes", '{"Action":"output","Test":"TestA","Output":"more"}']
raise SystemExit(run_together([("unused", "fixture", ".", [flag]) for flag in "abc"], 2))
`)
	stream, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(stream, make([]byte, 100)); err != nil {
		t.Fatal(err)
	}
	stream.Close()
	if err := cmd.Wait(); ctx.Err() != nil {
		t.Fatal("the run waits for processes nobody reads from")
	} else if err == nil {
		t.Fatal("a run without a reader passed")
	}
}

// The PR and full server lanes share this launcher. Only one playground test
// process may be active, with no server workers competing for its CPU.
func TestCISharedBinaryIsolatesPlayground(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-c", `import os, runpy
test = runpy.run_path("ci-test-binary.py")["test"]
def resolve(directory, package, race):
    return "binary", {"ImportPath": "github.com/glade-sh/glade/" + package[2:], "Dir": directory}
def run(jobs, processes):
    packages = [job[1].split("/")[-1] for job in jobs]
    calls.append((packages, processes))
    return int(failing in packages)
test.__globals__.update(resolve=resolve, run_together=run)
playground = (["playground"], 1)
server = (["server", "server"], 4)
for order, expected in [
    (["server", "playground"], [playground, server]),
    (["playground", "server"], [playground, server]),
    (["playground"], [playground]),
    (["server"], [server]),
]:
    for failing in ["", *order]:
        calls = []
        try:
            test(["-json", "-run", "^(?:TestA|TestB)$", *["./internal/" + p for p in order]])
        except SystemExit as result:
            if calls != expected or result.code != int(bool(failing)):
                raise AssertionError((order, failing, calls, result.code))
        else:
            raise AssertionError("no test result")
`)
	cmd.Env = append(os.Environ(), "CI_TEST_BIN_DIR="+t.TempDir(), "CI_TEST_PROCESSES=4", "CI_TESTS_PER_PROCESS=40")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("service scheduling: %v\n%s", err, out)
	}
}

// A lane of several packages with a skip pattern runs exactly the tests that
// go test would run, each once, and reports each package once.
func TestCISharedBinariesRunLanePackages(t *testing.T) {
	helper, err := filepath.Abs("ci-test-binary.py")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	source := `package %[1]s
import("fmt";"os";"testing")
func TestKeep(t *testing.T) { t.Logf("process %%d", os.Getpid()); if b,_:=os.ReadFile("%[1]s.txt"); string(b)!="%[1]s" {t.Fatal("wrong directory")}; t.Run("row", func(t *testing.T){}) }
func TestOther(t *testing.T) { t.Logf("process %%d", os.Getpid()); if os.Getenv("FIXTURE_FAIL")=="%[1]s" {t.Fatal("owned failure")} }
func TestKeepLonger(t *testing.T) { t.Skip("owned skip") }
func TestDropHosts(t *testing.T) { t.Fatal("must be skipped by the pattern") }
func TestDrop(t *testing.T) { t.Fatal("must be skipped by the pattern") }
func FuzzSeed(f *testing.F) { f.Add(1); f.Fuzz(func(*testing.T, int){}) }
func Shown() {}
func ExampleShown() { fmt.Println("shown"); // Output: shown
}
func BenchmarkNever(b *testing.B) { b.Fatal("benchmarks do not run") }
`
	files := map[string]string{"go.mod": "module example.test/lane\n\ngo 1.26\n"}
	for _, name := range []string{"one", "two"} {
		files[name+"/"+name+".txt"] = name
		files[name+"/rows_test.go"] = fmt.Sprintf(source, name)
	}
	for name, body := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(env []string, name string, args ...string) ([]byte, error) {
		cmd := exec.Command(name, args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), env...)
		return cmd.CombinedOutput()
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=Fixture", "-c", "user.email=fixture@example.test", "commit", "-qm", "Owned fixture"}} {
		if out, err := run(nil, "git", args...); err != nil {
			t.Fatalf("git: %v %s", err, out)
		}
	}
	binaries := filepath.Join(root, "binaries")
	if out, err := run(nil, "python3", helper, "build", binaries, "test", "./one", "./two"); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	outcomes := func(raw []byte) (result []string, processes int) {
		t.Helper()
		ids := map[string]bool{}
		for _, line := range strings.Split(string(raw), "\n") {
			var e struct{ Action, Package, Test, Output string }
			if json.Unmarshal([]byte(line), &e) != nil {
				continue
			}
			if e.Action == "start" || e.Action == "pass" || e.Action == "fail" || e.Action == "skip" {
				result = append(result, e.Package+" "+e.Test+" "+e.Action)
			}
			if _, id, found := strings.Cut(e.Output, "process "); found {
				ids[id] = true
			}
		}
		slices.Sort(result)
		return result, len(ids)
	}
	args := []string{"test", "-json", "-vet=off", "-trimpath", "-count=1", "-timeout=30s", "-skip", "^(?:TestDrop|Test.*Hosts)$", "./one", "./two"}
	for _, failing := range []string{"", "one", "two"} {
		env := []string{"FIXTURE_FAIL=" + failing}
		before, beforeErr := run(env, realGoCommand(t), args...)
		after, afterErr := run(append(env, "CI_TEST_BIN_DIR="+binaries, "CI_TEST_PROCESSES=3", "CI_TESTS_PER_PROCESS=2"), "python3", append([]string{helper}, args...)...)
		want, _ := outcomes(before)
		got, processes := outcomes(after)
		// In each package: its start and result, three tests, a row, a fuzz test, its seed and an example.
		if len(want) != 18 || !slices.Equal(want, got) || (beforeErr == nil) != (failing == "") || (afterErr == nil) != (failing == "") {
			t.Fatalf("failing %q: got %v %v\nwant %v %v\n%s", failing, afterErr, got, beforeErr, want, after)
		}
		if processes < 3 {
			t.Fatalf("the lane ran in %d processes", processes)
		}
	}
	t.Run("PR service runs every test", func(t *testing.T) {
		// The PR has no separate host test job. Both TestDrop cases must
		// run and fail here and the browser evidence must retain every event.
		events := filepath.Join(root, "events.json")
		before, beforeErr := run(nil, realGoCommand(t), "test", "-json", "-count=1", "./one", "./two")
		after, afterErr := run([]string{"CI_TEST_PROCESSES=4", "CI_TESTS_PER_PROCESS=1"}, "bash",
			filepath.Join(filepath.Dir(helper), "ci-pr-browser-go-test.sh"), events, "./one", "./two")
		saved, err := os.ReadFile(events)
		want, _ := outcomes(before)
		got, processes := outcomes(saved)
		if beforeErr == nil || afterErr == nil || err != nil || processes < 3 || !slices.Equal(want, got) {
			t.Fatalf("PR service ran %d processes, got %v (%v, %v), want %v (%v)\n%s", processes, got, afterErr, err, want, beforeErr, after)
		}
	})
	for _, bad := range [][]string{
		{"test", "-json", "-skip", "TestDrop/row", "./one", "./two"},
		{"test", "-vet=off", "./one", "./two"},
	} {
		if out, err := run([]string{"CI_TEST_BIN_DIR=" + binaries, "CI_TEST_PROCESSES=3"}, "python3", append([]string{helper}, bad...)...); err == nil {
			t.Fatalf("%v was accepted\n%s", bad, out)
		}
	}
}
