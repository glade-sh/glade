package scripts

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// GitHub withholds the log of a failed job until the whole run has ended. The
// reason must therefore reach an annotation, and only on GitHub.
func TestCIFailuresReachAnnotations(t *testing.T) {
	const pkg = "github.com/glade-sh/glade/internal/gladecli"
	event := func(action, test, output string) string {
		line := `{"Action":"` + action + `","Package":"` + pkg + `"`
		if test != "" {
			line += `,"Test":"` + test + `"`
		}
		if output != "" {
			line += `,"Output":"` + output + `"`
		}
		return line + "}\n"
	}
	failing := event("output", "TestGood", "noise of a passing test\\n") + event("pass", "TestGood", "") +
		event("output", "TestRows/case,1:a", "=== RUN   TestRows\\n") +
		event("output", "TestRows/case,1:a", "    rows_test.go:7: want 100%\\n") +
		event("output", "TestRows/case,1:a", "    got 90\\n") +
		event("fail", "TestRows/case,1:a", "") + event("fail", "TestRows", "") + event("fail", "", "")
	skipping := event("output", "TestGap", "    gap_test.go:3: not captured yet\\n") + event("skip", "TestGap", "") + event("pass", "", "")
	run := func(t *testing.T, events, status, actions string) string {
		t.Helper()
		dir := t.TempDir()
		for name, body := range map[string]string{
			"events":  events,
			"go":      "#!/usr/bin/env bash\ncat \"$FIXTURE_EVENTS\"\nexit $FIXTURE_STATUS\n",
			"testlog": "#!/usr/bin/env bash\ncat >/dev/null\n",
		} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.Command("bash", "ci-go-test.sh", "lane", "gladecli")
		cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "FIXTURE_EVENTS="+filepath.Join(dir, "events"),
			"FIXTURE_STATUS="+status, "GITHUB_ACTIONS="+actions, "CI_GO_COMMAND="+realGoCommand(t),
			"CI_TESTLOG_RENDERER="+filepath.Join(dir, "testlog"), "CI_GO_TEST_ARTIFACT_DIR="+filepath.Join(dir, "artifacts"))
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatalf("the lane passed\n%s", out)
		}
		var annotations []string
		for _, line := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(line, "::error") {
				annotations = append(annotations, line)
			}
		}
		return strings.Join(annotations, "\n")
	}
	want := "::error title=go test gladecli%3A TestRows/case%2C1%3Aa::    rows_test.go:7: want 100%25%0A    got 90"
	if got := run(t, failing, "1", "true"); !strings.Contains(got, want) || strings.Contains(got, "noise") || strings.Contains(got, "TestRows::") {
		t.Errorf("annotations of a failed test:\n%s\nwant\n%s", got, want)
	}
	if got := run(t, skipping, "0", "true"); !strings.Contains(got, "::error title=CI gladecli result check::") || !strings.Contains(got, "TestGap") {
		t.Errorf("annotations of an undeclared skip:\n%s", got)
	}
	if got := run(t, failing, "1", ""); got != "" {
		t.Errorf("annotations outside GitHub:\n%s", got)
	}
	// GitHub keeps ten annotations of a step, so the last one counts the rest.
	var many strings.Builder
	for index := range 12 {
		name := fmt.Sprintf("TestMany%02d", index)
		many.WriteString(event("output", name, "    many_test.go:9: broken\\n") + event("fail", name, ""))
	}
	got := run(t, many.String()+event("fail", "", ""), "1", "true")
	if lines := strings.Split(got, "\n"); len(lines) < 10 || !strings.Contains(lines[8], "TestMany08::") || lines[9] != "::error title=go test gladecli::3 more failed tests" {
		t.Errorf("annotations of twelve failed tests:\n%s", got)
	}
	// The message is at the end, after any amount of logging.
	noisy := strings.Repeat(event("output", "TestNoisy", "    noisy_test.go:4: step\\n"), 600) +
		event("output", "TestNoisy", "    noisy_test.go:8: the reason\\n") + event("fail", "TestNoisy", "") + event("fail", "", "")
	if got := run(t, noisy, "1", "true"); !strings.Contains(got, "TestNoisy::    noisy_test.go:8: the reason") {
		t.Errorf("annotations after much logging:\n%s", got)
	}
	// A time limit ends a test without a result of its own.
	stuck := event("run", "TestWaiting", "") + event("pause", "TestWaiting", "") + event("run", "TestStuck", "") + event("output", "TestStuck", "panic: test timed out after 30m0s\\n") + event("fail", "", "")
	if got := run(t, stuck, "1", "true"); !strings.Contains(got, "TestStuck::panic: test timed out after 30m0s") || strings.Contains(got, "TestWaiting") {
		t.Errorf("annotations of a time limit:\n%s", got)
	}
}

// A shard of several selections appends to one event file. Each call reports
// only what its own run added.
func TestCIFailureAnnotationsSkipReportedEvents(t *testing.T) {
	first := `{"Action":"fail","Package":"p","Test":"TestFirst"}` + "\n"
	path := filepath.Join(t.TempDir(), "events.json")
	if err := os.WriteFile(path, []byte(first+`{"Action":"fail","Package":"p","Test":"TestSecond"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", "ci-annotate-failures.py", "shard", path, fmt.Sprint(len(first)))
	cmd.Env = append(os.Environ(), "GITHUB_ACTIONS=true")
	out, err := cmd.CombinedOutput()
	if err != nil || strings.Contains(string(out), "TestFirst") || !strings.Contains(string(out), "TestSecond") {
		t.Fatalf("second report: %v\n%s", err, out)
	}
	wrapper, err := os.ReadFile("ci-go-test.sh")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(wrapper), `ci-annotate-failures.py" "${label}" "${artifact}" "${events_before}"`) {
		t.Error("the test runner does not pass on what it has reported")
	}
	packages, err := os.ReadFile("ci-pr-packages.sh")
	if err != nil {
		t.Fatal(err)
	}
	names := strings.Index(string(packages), "ci-annotate-failures.py 'PR packages'")
	if names < 0 || names > strings.Index(string(packages), "ci-go-test.sh package-summary") {
		t.Error("the pull request packages must name their failures before the summary uses up the annotations")
	}
}
