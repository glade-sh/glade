package scripts

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCIPRBrowserSelection(t *testing.T) {
	for _, tc := range []struct {
		path string
		want bool
	}{
		{"internal/vm/example.go", true}, {"go.mod", true}, {"lwcruntime/package.json", true},
		{"scripts/ci-install-playwright.sh", true}, {".github/workflows/browser.yml", true},
		{"docs/guide.md", false}, {"site/index.md", false}, {"scripts/ci-go-test.sh", false},
	} {
		t.Run(strings.ReplaceAll(tc.path, "/", "_"), func(t *testing.T) {
			selected := filepath.Join(t.TempDir(), "selected.json")
			if err := os.WriteFile(selected, []byte(`[]`), 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("python3", "ci-pr-browser-select.py", selected)
			cmd.Stdin = strings.NewReader(tc.path + "\x00")
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("selector: %v: %s", err, out)
			}
			var got struct {
				Browser  bool     `json:"browser"`
				Selected []string `json:"selected"`
			}
			if err := json.Unmarshal(out, &got); err != nil {
				t.Fatal(err)
			}
			if got.Browser != tc.want || (tc.want && len(got.Selected) != 3) || (!tc.want && len(got.Selected) != 0) {
				t.Fatalf("selection %s", out)
			}
		})
	}
}

func TestCIPRBrowserEvidence(t *testing.T) {
	good := []string{
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcruntime","Test":"TestBrowserRuntimeSuite"}`,
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcbrowser","Test":"TestGeneratedPhase3BaseComponentsRunInBrowser"}`,
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcbrowser","Test":"TestLWCAPI67RegistrationRunsInBrowser"}`,
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcbrowser","Test":"TestLWCAPI68RegistrationRunsInBrowser"}`,
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/server","Test":"TestL08SalesforceConformance"}`,
	}
	for _, tc := range []struct {
		name    string
		events  []string
		node    string
		success bool
	}{
		{"complete", good, "# tests 2\n# pass 2\n# fail 0\n# skipped 0\n", true},
		{"missing", good[:3], "# tests 2\n# pass 2\n# fail 0\n# skipped 0\n", false},
		{"skipped", append(append([]string{}, good...), strings.Replace(good[0], `"pass"`, `"skip"`, 1)), "# tests 2\n# pass 2\n# fail 0\n# skipped 0\n", false},
		{"node skip", good, "# tests 2\n# pass 1\n# fail 0\n# skipped 1\n", false},
		{"missing node", good, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			input := filepath.Join(root, "input")
			output := filepath.Join(root, "output")
			if err := os.MkdirAll(input, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(input, "events.jsonl"), []byte(strings.Join(tc.events, "\n")+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			if tc.node != "" {
				if err := os.WriteFile(filepath.Join(input, "node-test.log"), []byte(tc.node), 0600); err != nil {
					t.Fatal(err)
				}
			}
			writeJSONFixture(t, filepath.Join(input, "identity.json"), map[string]int{"shard": 12, "attempt": 1})
			jobs := prWorkerJobsFixture(t, root, 12)
			cmd := exec.Command("python3", "ci-pr-browser-evidence.py", input, output, jobs)
			cmd.Env = append(os.Environ(), "GITHUB_OUTPUT="+filepath.Join(root, "job-output"),
				`PR_PLAN={"include":[{"shard":12,"packages":["github.com/glade-sh/glade/internal/lwcruntime","github.com/glade-sh/glade/internal/lwcbrowser","github.com/glade-sh/glade/internal/server"]}]}`)
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.success {
				t.Fatalf("evidence %v: %s", err, out)
			}
		})
	}
}

const prBrowserSplitPlan = `{"include":[
		{"shard":12,"packages":["github.com/glade-sh/glade/internal/lwcruntime","github.com/glade-sh/glade/internal/lwcbrowser"],"browser":true},
		{"shard":36,"packages":["github.com/glade-sh/glade/internal/visualforce"],"browser":true},
		{"shard":44,"packages":["github.com/glade-sh/glade/internal/server"],"browser":true}
	]}`

func TestCIPRBrowserEvidenceReportsMissingWorkers(t *testing.T) {
	const nodePass = "# tests 2\n# pass 2\n# fail 0\n# skipped 0\n"
	const nodeSkip = "# tests 2\n# pass 1\n# fail 0\n# skipped 1\n"
	poolEvents := []string{
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcruntime","Test":"TestBrowserRuntimeSuite"}`,
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcbrowser","Test":"TestGeneratedPhase3BaseComponentsRunInBrowser"}`,
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcbrowser","Test":"TestLWCAPI67RegistrationRunsInBrowser"}`,
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcbrowser","Test":"TestLWCAPI68RegistrationRunsInBrowser"}`,
	}
	serverEvents := []string{
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/server","Test":"TestL08SalesforceConformance"}`,
	}
	for _, tc := range []struct {
		name, shard, node, missing string
		events                     []string
		flat                       bool
	}{
		{"missing server", "12", nodePass, "[44]", poolEvents, false},
		{"missing server and Node skip", "12", nodeSkip, "", poolEvents, false},
		{"missing server and Node log", "12", "", "", poolEvents, false},
		{"missing server and surviving Go terminal", "12", nodePass, "", poolEvents[:3], false},
		{"missing Node producer", "44", "", "[12]", serverEvents, false},
		{"missing Node producer with invalid supplied TAP", "44", nodeSkip, "", serverEvents, false},
		{"flattened server survivor", "44", "", "[12]", serverEvents, true},
		{"flattened Node survivor", "12", nodePass, "[44]", poolEvents, true},
		{"flattened Node survivor with missing terminal", "12", nodePass, "", poolEvents[:3], true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			input := filepath.Join(root, "input")
			worker := input
			if !tc.flat {
				worker = filepath.Join(input, "pr-browser-1-1-"+tc.shard)
			}
			if err := os.MkdirAll(worker, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(worker, "events.jsonl"), []byte(strings.Join(tc.events, "\n")+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			writeJSONFixture(t, filepath.Join(worker, "identity.json"), map[string]any{"shard": json.Number(tc.shard), "attempt": 1})
			if tc.node != "" {
				if err := os.WriteFile(filepath.Join(worker, "node-test.log"), []byte(tc.node), 0600); err != nil {
					t.Fatal(err)
				}
			}
			jobOutput := filepath.Join(root, "job-output")
			jobs := prWorkerJobsFixture(t, root, 12, 44)
			cmd := exec.Command("python3", "ci-pr-browser-evidence.py", input, filepath.Join(root, "output"), jobs)
			cmd.Env = append(os.Environ(), "PR_PLAN="+prBrowserSplitPlan, "GITHUB_OUTPUT="+jobOutput)
			if out, err := cmd.CombinedOutput(); err == nil {
				t.Fatalf("accepted missing browser worker evidence: %s", out)
			}
			data, err := os.ReadFile(jobOutput)
			if tc.missing == "" {
				if !os.IsNotExist(err) {
					t.Fatalf("invalid evidence published cancellation output %q, %v", data, err)
				}
			} else if err != nil || string(data) != "missing-shards="+tc.missing+"\n" {
				t.Fatalf("missing browser worker output = %q, %v", data, err)
			}
		})
	}
}

func TestCIPRBrowserWorkflow(t *testing.T) {
	browser, err := os.ReadFile("../.github/workflows/browser.yml")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(browser), "  pull_request:\n") {
		t.Error("Browser still runs on PRs")
	}
	_, jobs := readCIWorkflow(t)
	if jobs["pr-browser-evidence"] == "" || !strings.Contains(jobs["required-ci"], "      - pr-browser-evidence\n") {
		t.Error("PR browser evidence is not required")
	}
	prepare := workflowStepBlockText(jobs["pr-tests"], "      - name: Prepare PR browser evidence")
	if !strings.Contains(prepare, "--argjson attempt \"$GITHUB_RUN_ATTEMPT\"") {
		t.Error("browser artifact identity must include the worker attempt")
	}
	validate := workflowStepBlockText(jobs["pr-browser-evidence"], "      - name: Validate PR browser evidence")
	if !strings.Contains(jobs["pr-browser-evidence"], "actions: read") ||
		!strings.Contains(validate, "ci_worker_jobs.py \"$RUNNER_TEMP/pr-browser-jobs.json\"") ||
		!strings.Contains(validate, "ci-pr-browser-evidence.py \"$RUNNER_TEMP/pr-browser-input\" \"$RUNNER_TEMP/pr-browser-output\" \"$RUNNER_TEMP/pr-browser-jobs.json\"") {
		t.Error("PR browser evidence must use the worker attempt history")
	}
}

func TestCIPRBrowserEvidenceUsesLatestWorkerAttempt(t *testing.T) {
	poolEvents := []string{
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcruntime","Test":"TestBrowserRuntimeSuite"}`,
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcbrowser","Test":"TestGeneratedPhase3BaseComponentsRunInBrowser"}`,
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcbrowser","Test":"TestLWCAPI67RegistrationRunsInBrowser"}`,
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcbrowser","Test":"TestLWCAPI68RegistrationRunsInBrowser"}`,
	}
	const serverEvent = `{"Action":"pass","Package":"github.com/glade-sh/glade/internal/server","Test":"TestL08SalesforceConformance"}`
	for _, tc := range []struct {
		name, missing string
		current, flat bool
	}{
		{"current and untouched artifacts pass", "", true, false},
		{"cancelled worker with stale TAP", "[12]", false, false},
		{"cancelled worker with sole stale TAP", "[12, 44]", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			input := filepath.Join(root, "input")
			writeArtifact := func(shard, attempt int, events, node string) {
				t.Helper()
				dir := input
				if !tc.flat {
					dir = filepath.Join(input, fmt.Sprintf("pr-browser-1-%d-%d", attempt, shard))
				}
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
				writeJSONFixture(t, filepath.Join(dir, "identity.json"), map[string]int{"shard": shard, "attempt": attempt})
				if err := os.WriteFile(filepath.Join(dir, "events.jsonl"), []byte(events+"\n"), 0600); err != nil {
					t.Fatal(err)
				}
				if node != "" {
					if err := os.WriteFile(filepath.Join(dir, "node-test.log"), []byte(node), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			writeArtifact(12, 1, strings.Join(poolEvents, "\n"), "# tests 2\n# pass 1\n# fail 0\n# skipped 1\n")
			if tc.current {
				writeArtifact(12, 2, strings.Join(poolEvents, "\n"), "# tests 2\n# pass 2\n# fail 0\n# skipped 0\n")
			}
			if !tc.flat {
				writeArtifact(44, 1, serverEvent, "")
			}
			conclusion := "cancelled"
			if tc.current {
				conclusion = "success"
			}
			jobs := filepath.Join(root, "jobs.json")
			writeJSONFixture(t, jobs, []map[string]any{
				{"attempt": 1, "jobs": []map[string]any{{"name": "pr-tests (12)"}, {"name": "pr-tests (44)"}}},
				{"attempt": 2, "jobs": []map[string]any{{"name": "pr-tests (12)", "status": "completed", "conclusion": conclusion}}},
			})
			jobOutput := filepath.Join(root, "job-output")
			cmd := exec.Command("python3", "ci-pr-browser-evidence.py", input, filepath.Join(root, "output"), jobs)
			cmd.Env = append(os.Environ(), "PR_PLAN="+prBrowserSplitPlan, "GITHUB_OUTPUT="+jobOutput)
			out, err := cmd.CombinedOutput()
			if tc.missing == "" {
				if err != nil {
					t.Fatalf("latest and untouched attempts: %v: %s", err, out)
				}
				return
			}
			data, readErr := os.ReadFile(jobOutput)
			if err == nil || readErr != nil || string(data) != "missing-shards="+tc.missing+"\n" {
				t.Fatalf("missing shards = %q, %v, want %s; validation error %v\n%s", data, readErr, tc.missing, err, out)
			}
		})
	}
}

func TestCIPRBrowserGoTestRetainsStatus(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		success    bool
	}{{"pass", "0", true}, {"failure", "7", false}} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "go"), []byte("#!/bin/sh\nprintf '%s\\n' '{\"Action\":\"pass\"}'\nexit "+tc.code+"\n"), 0700); err != nil {
				t.Fatal(err)
			}
			events := filepath.Join(root, "events.jsonl")
			cmd := exec.Command("bash", "ci-pr-browser-go-test.sh", events, "example/package")
			cmd.Env = append(os.Environ(), "PATH="+root+":"+os.Getenv("PATH"))
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.success {
				t.Fatalf("status %v: %s", err, out)
			}
			data, err := os.ReadFile(events)
			if err != nil || !strings.Contains(string(data), `"Action":"pass"`) {
				t.Fatalf("evidence %q: %v", data, err)
			}
		})
	}
}

func TestCIPRBrowserUsesBothMergeParents(t *testing.T) {
	data, err := os.ReadFile("ci-pr-select.sh")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "--name-only -z --diff-filter=ACDMRTUXB HEAD^1 HEAD^2") {
		t.Fatal("browser scope must compare base and head, including deleted paths")
	}
}

func TestCIPRBrowserEvidenceDoesNotRunOnPush(t *testing.T) {
	_, jobs := readCIWorkflow(t)
	if !strings.Contains(jobs["pr-browser-evidence"], "github.event_name == 'pull_request'") {
		t.Fatal("PR browser evidence must be explicitly limited to pull requests")
	}
}
