package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/runartifact"
)

const longFailureTail = "END-OF-LONG-FAILURE"

// The assertion exceeds the native result length, as in the grid approval rows.
// Character 3976 of "Assertion Failed: ..." is a space. Full reports also
// retain the trailing tabs.
func writeLongFailureProject(t *testing.T, root string) string {
	t.Helper()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/classes/LongFailureTest.cls"), `
@isTest
private class LongFailureTest {
  @isTest static void fails() {
    System.assert(false, 'x'.repeat(3957) + ' ' + 'y'.repeat(123) + '`+longFailureTail+`\t\t');
  }
}
`)
	return "Assertion Failed: " + strings.Repeat("x", 3957) + " " + strings.Repeat("y", 123) + longFailureTail + "\t\t"
}

type longFailureProblem struct {
	Problem struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"problem"`
}

type longFailureRun struct {
	Suites []struct {
		Cases []longFailureProblem `json:"cases"`
	} `json:"suites"`
}

// glade test --json "tests" rows are native test results, so the message has
// the native length. The run under "data" keeps the full message.
// A completed assertion failure exits 100 (docs/CLI_OUTPUT_CONTRACT.md and
// docs/native-evidence/approval_preflight/native-run.md, step 3).
func TestTestJSONRowsCapNativeResultMessage(t *testing.T) {
	root := t.TempDir()
	full := writeLongFailureProject(t, root)

	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"test", "--project", root, "--json", "--no-progress"}, &stdout, &stderr)
	if code != 100 {
		t.Fatalf("exit code = %d, want 100; stderr=%q", code, stderr.String())
	}
	var envelope struct {
		Status   string               `json:"status"`
		ExitCode int                  `json:"exitCode"`
		Tests    []longFailureProblem `json:"tests"`
		Data     longFailureRun       `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Status != "failed" || envelope.ExitCode != code {
		t.Fatalf("reported status and exit code = %q and %d, want failed and %d", envelope.Status, envelope.ExitCode, code)
	}
	if len(envelope.Tests) != 1 || len(envelope.Data.Suites) != 1 || len(envelope.Data.Suites[0].Cases) != 1 {
		t.Fatalf("unexpected envelope shape: %d tests", len(envelope.Tests))
	}
	row := envelope.Tests[0].Problem
	if row.Type != "System.AssertException" {
		t.Fatalf("problem type = %q", row.Type)
	}
	if want := full[:3975]; row.Message != want {
		t.Errorf("tests row message is %d characters, want the native 3975", len(row.Message))
	}
	if got := envelope.Data.Suites[0].Cases[0].Problem.Message; got != full {
		t.Errorf("data message is %d characters, want the full %d", len(got), len(full))
	}
}

// dev test artifacts and report show --json keep the whole failure message.
func TestDevTestAndReportShowKeepFullFailureMessage(t *testing.T) {
	root := t.TempDir()
	full := writeLongFailureProject(t, root)
	runsDir := filepath.Join(root, ".glade", "runs")

	var devOut, devErr bytes.Buffer
	code := Run(context.Background(), []string{"dev", "test", "--project", root, "--out", runsDir}, &devOut, &devErr)
	if code != 100 {
		t.Fatalf("dev test exit code = %d, want 100; stderr=%q stdout=%q", code, devErr.String(), devOut.String())
	}
	if !strings.Contains(devOut.String(), longFailureTail) {
		t.Errorf("dev test console output lost the end of the failure message")
	}

	latestData, err := os.ReadFile(filepath.Join(runsDir, "latest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var latest runartifact.Latest
	if err := json.Unmarshal(latestData, &latest); err != nil {
		t.Fatal(err)
	}
	resultsData, err := os.ReadFile(latest.ResultsPath)
	if err != nil {
		t.Fatal(err)
	}
	var saved longFailureRun
	if err := json.Unmarshal(resultsData, &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved.Suites) != 1 || len(saved.Suites[0].Cases) != 1 {
		t.Fatalf("unexpected results.json shape: %s", resultsData[:min(len(resultsData), 200)])
	}
	if got := saved.Suites[0].Cases[0].Problem.Message; got != full {
		t.Errorf("results.json message is %d characters, want the full %d", len(got), len(full))
	}
	entries, err := os.ReadDir(latest.RunDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".xml") {
			junit, err := os.ReadFile(filepath.Join(latest.RunDir, entry.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(junit, []byte(longFailureTail)) {
				t.Errorf("%s lost the end of the failure message", entry.Name())
			}
		}
	}

	var jsonOut, jsonErr bytes.Buffer
	code = Run(context.Background(), []string{"report", "show", "latest", "--runs-dir", runsDir, "--json"}, &jsonOut, &jsonErr)
	if code != 0 {
		t.Fatalf("report show exit code = %d, stderr=%q", code, jsonErr.String())
	}
	var shown struct {
		Result longFailureRun `json:"result"`
	}
	if err := json.Unmarshal(jsonOut.Bytes(), &shown); err != nil {
		t.Fatal(err)
	}
	if len(shown.Result.Suites) != 1 || len(shown.Result.Suites[0].Cases) != 1 {
		t.Fatalf("unexpected report show shape")
	}
	if got := shown.Result.Suites[0].Cases[0].Problem.Message; got != full {
		t.Errorf("report show --json message is %d characters, want the full %d", len(got), len(full))
	}

	var ghOut, ghErr bytes.Buffer
	code = Run(context.Background(), []string{"report", "github", "latest", "--runs-dir", runsDir}, &ghOut, &ghErr)
	if code != 0 {
		t.Fatalf("report github exit code = %d, stderr=%q", code, ghErr.String())
	}
	if !strings.Contains(ghOut.String(), longFailureTail) {
		t.Errorf("GitHub annotations lost the end of the failure message")
	}
}

func TestWatchStoppedPreservesLongCompletedFailure(t *testing.T) {
	for _, route := range []string{"local", "daemon"} {
		t.Run(route, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
			writeTestFile(t, filepath.Join(root, "force-app/main/classes/LongFailureTest.cls"), `
@isTest private class LongFailureTest {
    @isTest static void fails() { System.assert(false, 'x'.repeat(4482) + 'END'); }
}`)
			want := "Assertion Failed: " + strings.Repeat("x", 4482) + "END"
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			output := &cancelAfterWatchFinish{cancel: cancel}
			_, err := runGracefulStopWatchRoute(t, ctx, root, route, apextest.Options{Parallelism: 1}, false, output)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("watch returned %v", err)
			}
			decoder := json.NewDecoder(bytes.NewReader(output.Bytes()))
			for decoder.More() {
				var event struct {
					Event string
					Tests []longFailureProblem
				}
				if err := decoder.Decode(&event); err != nil {
					t.Fatal(err)
				}
				if event.Event == "watch.stopped" {
					if len(event.Tests) != 1 {
						t.Fatalf("got %d stopped rows, want 1", len(event.Tests))
					}
					if got := event.Tests[0].Problem.Message; got != want {
						t.Fatalf("watch.stopped message has %d characters, want all %d", len(got), len(want))
					}
					return
				}
			}
			t.Fatal("missing watch.stopped")
		})
	}
}
