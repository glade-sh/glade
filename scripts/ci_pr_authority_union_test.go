package scripts

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func prWorkerJobsFixture(t *testing.T, dir string, shards ...int) string {
	t.Helper()
	jobs := make([]map[string]any, 0, len(shards))
	for _, shard := range shards {
		jobs = append(jobs, map[string]any{"name": fmt.Sprintf("pr-tests (%d)", shard)})
	}
	path := filepath.Join(dir, "jobs.json")
	writeJSONFixture(t, path, []map[string]any{{"attempt": 1, "jobs": jobs}})
	return path
}

func TestCIPRAuthorityUnion(t *testing.T) {
	for _, tc := range []struct {
		name, mutation    string
		missing, flat, ok bool
	}{
		{"complete", "", false, false, true},
		{"missing worker", "", true, false, false},
		{"missing worker and surviving nested skip", "nested", true, false, false},
		{"missing worker and invalid surviving shard plan", "plan", true, false, false},
		{"flattened survivor", "", true, true, false},
		{"flattened survivor with nested skip", "nested", true, true, false},
		{"divergent discovery", "discovery", false, false, false},
		{"divergent plan", "plan", false, false, false},
		{"duplicate terminal", "duplicate", false, false, false},
		{"skipped terminal", "skip", false, false, false},
		{"nested skip", "nested", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := semaPairFixture(t)
			root := filepath.Join(f.root, "input")
			plan := map[string]any{"include": []any{
				map[string]any{"shard": 20, "packages": []string{semaFixturePackage}, "pool": []string{}, "browser": false},
				map[string]any{"shard": 21, "packages": []string{semaFixturePackage}, "pool": []string{}, "browser": false},
			}}
			for i, src := range f.shards {
				worker := root
				if !tc.flat {
					worker = filepath.Join(root, fmt.Sprintf("pr-authority-1-1-%d", 20+i))
				}
				dst := filepath.Join(worker, "shard")
				if tc.missing && i == 0 {
					continue
				}
				if err := os.MkdirAll(dst, 0700); err != nil {
					t.Fatal(err)
				}
				entries, err := os.ReadDir(src)
				if err != nil {
					t.Fatal(err)
				}
				for _, entry := range entries {
					b, err := os.ReadFile(filepath.Join(src, entry.Name()))
					if err != nil {
						t.Fatal(err)
					}
					if i == 1 {
						if tc.mutation == "discovery" && entry.Name() == "discovery.txt" {
							b = append(b, []byte("TestZExtra\n")...)
						}
						if tc.mutation == "plan" && entry.Name() == "plan.json" {
							b = []byte(`{}`)
						}
						if tc.mutation == "duplicate" && entry.Name() == "events.json" {
							b = append(b, b...)
						}
						if tc.mutation == "nested" && entry.Name() == "events.json" {
							b = append(b, []byte(`{"Action":"skip","Package":"`+semaFixturePackage+`","Test":"TestHistory000/unknown"}`+"\n")...)
						}
						if tc.mutation == "skip" && entry.Name() == "events.json" {
							b = []byte(strings.Replace(string(b), `"Action":"pass"`, `"Action":"skip"`, 1))
						}
					}
					if err := os.WriteFile(filepath.Join(dst, entry.Name()), b, 0600); err != nil {
						t.Fatal(err)
					}
				}
				writeJSONFixture(t, filepath.Join(filepath.Dir(dst), "identity.json"), map[string]any{"shard": 20 + i, "attempt": 1})
			}
			planPath := filepath.Join(f.root, "plan.json")
			writeJSONFixture(t, planPath, plan)
			jobs := prWorkerJobsFixture(t, f.root, 20, 21)
			cmd := exec.Command("python3", "ci-pr-authority-union.py", planPath, root, filepath.Join(f.root, "out"), jobs)
			jobOutput := filepath.Join(f.root, "job-output")
			cmd.Env = append(os.Environ(), "GITHUB_EVENT_NAME=pull_request", "GITHUB_HEAD_REF=feature/test", "GITHUB_OUTPUT="+jobOutput)
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.ok {
				t.Fatalf("union error=%v output=%s", err, out)
			}
			if tc.missing && tc.mutation == "" {
				data, err := os.ReadFile(jobOutput)
				if err != nil || string(data) != "missing-shards=[20]\n" {
					t.Fatalf("missing worker output = %q, %v", data, err)
				}
			} else if _, err := os.Stat(jobOutput); !os.IsNotExist(err) {
				t.Fatalf("unexpected missing worker output: %v", err)
			}
			if tc.missing {
				if _, err := os.Stat(filepath.Join(f.root, "out", "sema-history.json")); !os.IsNotExist(err) {
					t.Fatalf("incomplete route wrote history: %v", err)
				}
			}
			if tc.ok {
				data, err := os.ReadFile(filepath.Join(f.root, "out", "summary.json"))
				if err != nil || !json.Valid(data) {
					t.Fatalf("summary %s %v", data, err)
				}
			}
		})
	}
}

func TestCIPRAuthorityUnionMatchesLatestWorkerExecution(t *testing.T) {
	for _, tc := range []struct {
		name      string
		flattened bool
		latest    int
		missing   string
	}{
		{"superseded artifact with untouched survivor", false, 2, "[12]"},
		{"sole superseded artifact", true, 2, "[12, 13]"},
		{"invalid current artifact", false, 1, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			input := filepath.Join(root, "input")
			const pkg = "github.com/glade-sh/glade/internal/example"
			plan := filepath.Join(root, "plan.json")
			writeJSONFixture(t, plan, map[string]any{"include": []map[string]any{
				{"shard": 12, "pool": []string{pkg}, "packages": []string{pkg}},
				{"shard": 13, "pool": []string{}, "packages": []string{}},
			}})
			jobs := filepath.Join(root, "jobs.json")
			writeJSONFixture(t, jobs, []map[string]any{
				{"attempt": tc.latest, "jobs": []map[string]any{
					{"name": "pr-tests (12)", "status": "completed", "conclusion": "cancelled"},
				}},
				{"attempt": 1, "jobs": []map[string]any{
					{"name": "pr-tests (12)", "status": "completed", "conclusion": "failure"},
					{"name": "pr-tests (13)", "status": "completed", "conclusion": "success"},
				}},
			})
			worker12 := input
			if !tc.flattened {
				worker12 = filepath.Join(input, "pr-authority-1-1-12")
				worker13 := filepath.Join(input, "pr-authority-1-1-13")
				if err := os.MkdirAll(worker13, 0700); err != nil {
					t.Fatal(err)
				}
				writeJSONFixture(t, filepath.Join(worker13, "identity.json"), map[string]any{"shard": 13, "attempt": 1})
			}
			if err := os.MkdirAll(worker12, 0700); err != nil {
				t.Fatal(err)
			}
			// Worker 12 uploaded its identity before it had complete pool evidence.
			writeJSONFixture(t, filepath.Join(worker12, "identity.json"), map[string]any{"shard": 12, "attempt": 1})

			jobOutput := filepath.Join(root, "job-output")
			cmd := exec.Command("python3", "ci-pr-authority-union.py", plan, input, filepath.Join(root, "out"), jobs)
			cmd.Env = append(os.Environ(), "GITHUB_OUTPUT="+jobOutput)
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("incomplete union passed: %s", out)
			}
			data, err := os.ReadFile(jobOutput)
			if tc.missing == "" {
				if !os.IsNotExist(err) || !strings.Contains(string(out), "CalledProcessError") {
					t.Fatalf("current evidence did not fail validation: outputs=%q, %v\n%s", data, err, out)
				}
			} else if err != nil || string(data) != "missing-shards="+tc.missing+"\n" {
				t.Fatalf("missing shards = %q, %v, want %s\n%s", data, err, tc.missing, out)
			}
		})
	}
}

func TestCIPRAuthorityUnionUsesAttemptEndpoint(t *testing.T) {
	root := t.TempDir()
	gh := filepath.Join(root, "gh")
	program := `#!/bin/bash
set -eu
[[ "$1 $2 $3" == "api --paginate --slurp" ]]
case "$4" in
  'repos/test/glade/actions/runs/123/attempts/1/jobs?per_page=100')
    printf '%s\n' '[{"jobs":[{"name":"pr-tests (12)","status":"completed","conclusion":"failure"},{"name":"pr-tests (13)","status":"completed","conclusion":"success"}]}]'
    ;;
  'repos/test/glade/actions/runs/123/attempts/2/jobs?per_page=100')
    printf '%s\n' '[{"jobs":[{"name":"unrelated job"}]},{"jobs":[{"name":"pr-tests (12)","status":"completed","conclusion":"success"}]}]'
    ;;
  *) exit 1 ;;
esac
`
	if err := os.WriteFile(gh, []byte(program), 0700); err != nil {
		t.Fatal(err)
	}
	jobs := filepath.Join(root, "jobs.json")
	fetch := exec.Command("python3", "ci_worker_jobs.py", jobs)
	fetch.Env = append(os.Environ(), "PATH="+root+":"+os.Getenv("PATH"),
		"GITHUB_REPOSITORY=test/glade", "GITHUB_RUN_ID=123", "GITHUB_RUN_ATTEMPT=2")
	if out, err := fetch.CombinedOutput(); err != nil {
		t.Fatalf("fetch job attempts: %v\n%s", err, out)
	}

	plan := filepath.Join(root, "plan.json")
	writeJSONFixture(t, plan, map[string]any{"include": []map[string]any{
		{"shard": 12, "pool": []string{}, "packages": []string{}},
		{"shard": 13, "pool": []string{}, "packages": []string{}},
	}})
	input := filepath.Join(root, "input")
	for shard, attempt := range map[int]int{12: 2, 13: 1} {
		dir := filepath.Join(input, fmt.Sprintf("pr-authority-123-%d-%d", attempt, shard))
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		writeJSONFixture(t, filepath.Join(dir, "identity.json"), map[string]int{"shard": shard, "attempt": attempt})
	}
	cmd := exec.Command("python3", "ci-pr-authority-union.py", plan, input, filepath.Join(root, "out"), jobs)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("validate attempt-2 artifact and untouched attempt-1 artifact: %v\n%s", err, out)
	}
}

func TestCIPRAuthorityUnionWritesDiagnosticsWithoutSurvivors(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input")
	if err := os.Mkdir(input, 0700); err != nil {
		t.Fatal(err)
	}
	plan := filepath.Join(dir, "plan.json")
	if err := os.WriteFile(plan, []byte(`{"include":[{"shard":-1,"packages":[],"pool":[],"browser":false}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "out")
	jobs := prWorkerJobsFixture(t, dir, -1)
	cmd := exec.Command("python3", "ci-pr-authority-union.py", plan, input, output, jobs)
	cmd.Env = append(os.Environ(), "GITHUB_OUTPUT="+filepath.Join(dir, "job-output"))
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "missing planned worker evidence: [-1]") {
		t.Fatalf("union error=%v output=%s", err, out)
	}
	data, err := os.ReadFile(filepath.Join(output, "missing-shards.json"))
	if err != nil || strings.TrimSpace(string(data)) != "[-1]" {
		t.Fatalf("missing shard diagnostics = %q, %v", data, err)
	}
}

func TestCIPRAuthorityWorkflow(t *testing.T) {
	_, jobs := readCIWorkflow(t)
	for _, marker := range []string{"pr-authority-${{ github.run_id }}-${{ github.run_attempt }}-${{ matrix.shard }}", "--argjson attempt \"$GITHUB_RUN_ATTEMPT\"", "ci-pr-packages.sh", "CI_SEMA_ARTIFACT_DIR"} {
		if !strings.Contains(jobs["pr-tests"], marker) {
			t.Errorf("PR worker missing %q", marker)
		}
	}
	if !strings.Contains(jobs["pr-authority-union"], "ci-pr-authority-union.py") || !strings.Contains(jobs["required-ci"], "      - pr-authority-union\n") {
		t.Fatal("PR authority union must gate Required CI")
	}
	validate := workflowStepBlockText(jobs["pr-authority-union"], "      - name: Validate worker evidence union")
	if !strings.Contains(jobs["pr-authority-union"], "actions: read") ||
		!strings.Contains(validate, "ci_worker_jobs.py \"$RUNNER_TEMP/pr-authority-jobs.json\"") ||
		!strings.Contains(validate, "ci-pr-authority-union.py \"$RUNNER_TEMP/pr-authority-plan.json\" \"$RUNNER_TEMP/pr-authority-input\" \"$RUNNER_TEMP/pr-authority-output\" \"$RUNNER_TEMP/pr-authority-jobs.json\"") {
		t.Error("PR authority union must validate artifacts against all job attempts")
	}
	upload := workflowStepBlockText(jobs["pr-authority-union"], "      - name: Upload PR authority union")
	if !strings.Contains(upload, "if: ${{ !cancelled() }}") {
		t.Error("PR authority union must upload diagnostics after validation failure")
	}
	if !strings.Contains(upload, "id: upload") || !strings.Contains(upload, "if-no-files-found: error") ||
		!strings.Contains(jobs["pr-authority-union"], "diagnostics-upload: ${{ steps.upload.outcome }}") {
		t.Error("PR authority union must publish the outcome of the required diagnostics upload")
	}
}

func TestCIPRAuthoritySingleWorker(t *testing.T) {
	var workflow struct {
		Jobs map[string]struct {
			Permissions map[string]string
			Steps       []struct {
				Name, If, Uses, Run string
				Env, With           map[string]string
			}
		}
	}
	if err := yaml.Unmarshal([]byte(readWorkflowFile(t, "ci.yml")), &workflow); err != nil {
		t.Fatal(err)
	}
	job := workflow.Jobs["pr-authority-union"]
	const secondWorker = "fromJSON(needs.pr-select.outputs.validated).include[1]"
	var download, validate string
	var multiWorkerDownload bool
	for _, step := range job.Steps {
		switch {
		case strings.HasPrefix(step.Uses, "actions/download-artifact@"):
			multiWorkerDownload = true
			if step.If != "${{ "+secondWorker+" != null }}" || step.With["pattern"] != "pr-authority-${{ github.run_id }}-*" || step.With["path"] != "${{ runner.temp }}/pr-authority-input" {
				t.Errorf("expected existing artifact download for multi-worker plans, got %+v", step)
			}
		case step.Name == "Download single-worker PR authority evidence":
			if step.If != "${{ "+secondWorker+" == null }}" || step.Env["GH_TOKEN"] != "${{ github.token }}" || job.Permissions["actions"] != "read" {
				t.Errorf("expected run-scoped single-worker download with actions read permission, got %+v", step)
			}
			download = step.Run
		case step.Name == "Validate worker evidence union":
			validate = step.Run
		}
	}
	if download == "" || validate == "" || !multiWorkerDownload {
		t.Fatal("expected both worker download routes and the union validator")
	}

	for _, tc := range []struct {
		name, artifact, identity, wantError string
		cancelled, downloadFails            bool
	}{
		{"docs only", "pr-authority-123-1--1", `{"shard":-1,"attempt":1}`, "", false, false},
		{"wrong identity", "pr-authority-123-1--1", `{"shard":0,"attempt":1}`, "worker -1 identity mismatch", false, false},
		{"unplanned worker", "pr-authority-123-1-0", `{"shard":-1,"attempt":1}`, "unplanned worker 0", false, false},
		{"cancelled before upload", "", "", "missing planned worker evidence: [-1]", true, false},
		{"download failed", "pr-authority-123-1--1", "", "", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmp := t.TempDir()
			// gh --pattern extracts each match into its own named directory.
			fakeGH := `#!/bin/bash
set -eu
case "$*" in
  "run download 123 --repo example/project --pattern pr-authority-123-* --dir $RUNNER_TEMP/pr-authority-input")
    if [[ -z "$FIXTURE_ARTIFACT" ]]; then
      echo 'no artifacts selected' >&2
      exit 1
    fi
    if [[ "$FIXTURE_DOWNLOAD_FAILS" == true ]]; then
      echo 'artifact download failed' >&2
      exit 1
    fi
    destination=$9
    mkdir -p "$destination/$FIXTURE_ARTIFACT"
    printf '%s\n' "$FIXTURE_IDENTITY" > "$destination/$FIXTURE_ARTIFACT/identity.json"
    ;;
  'api --paginate --slurp repos/example/project/actions/runs/123/artifacts?per_page=100')
    if [[ -z "$FIXTURE_ARTIFACT" ]]; then
      printf '%s\n' '[{"artifacts":[{"name":"other-artifact","expired":false}]},{"artifacts":[{"name":"pr-authority-123-1--1","expired":true}]}]'
    else
      printf '[{"artifacts":[{"name":"%s","expired":false}]}]\n' "$FIXTURE_ARTIFACT"
    fi
    ;;
  'api --paginate --slurp repos/example/project/actions/runs/123/attempts/1/jobs?per_page=100')
    printf '[{"jobs":[{"name":"pr-tests (-1)","status":"completed","conclusion":"%s"}]}]\n' "$FIXTURE_CONCLUSION"
    ;;
  *) exit 1 ;;
esac
`
			if err := os.WriteFile(filepath.Join(tmp, "gh"), []byte(fakeGH), 0700); err != nil {
				t.Fatal(err)
			}
			conclusion := "success"
			if tc.cancelled {
				conclusion = "cancelled"
			}
			jobOutput := filepath.Join(tmp, "job-output")
			env := append(os.Environ(), "PATH="+tmp+":"+os.Getenv("PATH"), "RUNNER_TEMP="+tmp,
				"GITHUB_OUTPUT="+jobOutput,
				"FIXTURE_CONCLUSION="+conclusion, fmt.Sprintf("FIXTURE_DOWNLOAD_FAILS=%t", tc.downloadFails),
				"GITHUB_RUN_ID=123", "GITHUB_RUN_ATTEMPT=1", "GITHUB_REPOSITORY=example/project",
				"FIXTURE_ARTIFACT="+tc.artifact, "FIXTURE_IDENTITY="+tc.identity,
				`PR_PLAN={"include":[{"shard":-1,"packages":[],"pool":[],"browser":false}]}`)
			cmd := exec.Command("bash", "-e", "-c", download)
			cmd.Env = env
			out, err := cmd.CombinedOutput()
			if tc.downloadFails {
				if err == nil || !strings.Contains(string(out), "artifact download failed") {
					t.Fatalf("download error=%v output=%s", err, out)
				}
				return
			}
			if err != nil {
				t.Fatalf("download error=%v output=%s", err, out)
			}
			cmd = exec.Command("bash", "-e", "-c", validate)
			cmd.Dir = ".."
			cmd.Env = env
			out, err = cmd.CombinedOutput()
			if tc.wantError != "" {
				if err == nil || !strings.Contains(string(out), tc.wantError) {
					t.Fatalf("wanted %q, got error=%v output=%s", tc.wantError, err, out)
				}
				if tc.cancelled {
					data, err := os.ReadFile(jobOutput)
					if err != nil || string(data) != "missing-shards=[-1]\n" {
						t.Fatalf("missing shard output = %q, %v", data, err)
					}
					data, err = os.ReadFile(filepath.Join(tmp, "pr-authority-output", "missing-shards.json"))
					if err != nil || strings.TrimSpace(string(data)) != "[-1]" {
						t.Fatalf("missing shard diagnostics = %q, %v", data, err)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("union error=%v output=%s", err, out)
			}
			summary, err := os.ReadFile(filepath.Join(tmp, "pr-authority-output", "summary.json"))
			if err != nil || strings.TrimSpace(string(summary)) != `{"deferred": [], "noTests": [], "valid": true, "workers": [-1]}` {
				t.Fatalf("summary=%s error=%v", summary, err)
			}
		})
	}
}

func TestCIPRPackageAudit(t *testing.T) {
	for _, tc := range []struct {
		name, action string
		ok           bool
	}{
		{"passed", "pass", true}, {"unexpected skip", "skip", false}, {"failed", "fail", false}, {"missing terminal", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			bin := filepath.Join(dir, "go")
			program := "#!/bin/bash\nif [[ $1 == list ]]; then printf '%s\\thas-tests\\n' github.com/glade-sh/glade/internal/example; exit; fi\nif [[ $* == *-list* ]]; then printf 'TestExample\\nok  \\tgithub.com/glade-sh/glade/internal/example\\t0.001s\\n'; exit; fi\nprintf '%s\\n' '{\"Action\":\"" + tc.action + "\",\"Package\":\"github.com/glade-sh/glade/internal/example\",\"Test\":\"TestExample\"}' '{\"Action\":\"pass\",\"Package\":\"github.com/glade-sh/glade/internal/example\"}'\n"
			if err := os.WriteFile(bin, []byte(program), 0700); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", "ci-pr-packages.sh", filepath.Join(dir, "evidence"), "github.com/glade-sh/glade/internal/example")
			cmd.Dir = ".."
			// The wrapper resolves scripts from the repository root.
			cmd.Args[1] = "scripts/ci-pr-packages.sh"
			cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.ok {
				t.Fatalf("audit error=%v output=%s", err, out)
			}
		})
	}
}

func TestCIPRDoctorAudit(t *testing.T) {
	for _, tc := range []struct {
		action string
		ok     bool
	}{{"pass", true}, {"skip", false}, {"fail", false}} {
		t.Run(tc.action, func(t *testing.T) {
			dir := t.TempDir()
			program := "#!/bin/bash\nprintf '%s\\n' '{\"Action\":\"" + tc.action + "\",\"Package\":\"github.com/glade-sh/glade/internal/gladecli\",\"Test\":\"TestDoctor\"}' '{\"Action\":\"pass\",\"Package\":\"github.com/glade-sh/glade/internal/gladecli\"}'\n"
			if err := os.WriteFile(filepath.Join(dir, "go"), []byte(program), 0700); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", "scripts/ci-pr-doctor-test.sh", filepath.Join(dir, "evidence"), "^(TestDoctor)$")
			cmd.Dir = ".."
			cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.ok {
				t.Fatalf("doctor audit error=%v output=%s", err, out)
			}
		})
	}
}

func TestCIPRDoctorUnion(t *testing.T) {
	const pkg = "github.com/glade-sh/glade/internal/gladecli"
	for _, omit := range []bool{false, true} {
		t.Run(fmt.Sprintf("omit=%v", omit), func(t *testing.T) {
			root := t.TempDir()
			input := filepath.Join(root, "input")
			shards := make([]map[string]any, 4)
			workers := make([]any, 0, 5)
			names := []string{"TestAlpha", "TestBeta", "TestDelta", "TestGamma"}
			for i, name := range names {
				shards[i] = map[string]any{"index": i, "tests": []string{name}, "estimatedDurationMillis": 0, "regex": "^(?:" + name + ")$"}
				workers = append(workers, map[string]any{"shard": 16 + i, "packages": []string{pkg}, "pool": []string{}, "browser": false})
			}
			workers = append(workers, map[string]any{"shard": 22, "packages": []string{pkg}, "pool": []string{}, "browser": false})
			for i := range shards {
				dir := filepath.Join(input, fmt.Sprintf("pr-authority-1-1-%d", 16+i))
				shard := filepath.Join(dir, "shard")
				if err := os.MkdirAll(shard, 0700); err != nil {
					t.Fatal(err)
				}
				writeJSONFixture(t, filepath.Join(dir, "identity.json"), map[string]any{"shard": 16 + i, "attempt": 1})
				writeJSONFixture(t, filepath.Join(shard, "plan.json"), map[string]any{"version": 1, "package": pkg, "historyUsed": false, "shards": shards})
				writeJSONFixture(t, filepath.Join(shard, "selected-shard.json"), shards[i])
				writeJSONFixture(t, filepath.Join(shard, "validation-summary.json"), map[string]any{"valid": true, "expected": []string{names[i]}, "passed": []string{names[i]}, "deferred": []string{}, "errors": []string{}})
				os.WriteFile(filepath.Join(shard, "discovery.txt"), []byte(strings.Join(names, "\n")+"\n"), 0600)
				os.WriteFile(filepath.Join(shard, "events.json"), []byte(fmt.Sprintf("{\"Action\":\"pass\",\"Package\":%q,\"Test\":%q,\"Elapsed\":0.1}\n{\"Action\":\"pass\",\"Package\":%q}\n", pkg, names[i], pkg)), 0600)
			}
			dir := filepath.Join(input, "pr-authority-1-1-22")
			doctor := filepath.Join(dir, "doctor")
			if err := os.MkdirAll(doctor, 0700); err != nil {
				t.Fatal(err)
			}
			writeJSONFixture(t, filepath.Join(dir, "identity.json"), map[string]any{"shard": 22, "attempt": 1})
			os.WriteFile(filepath.Join(doctor, "metadata.tsv"), []byte(pkg+"\thas-tests\n"), 0600)
			var events strings.Builder
			for i, name := range nodeIntegrationTests[pkg] {
				if omit && i == 0 {
					continue
				}
				fmt.Fprintf(&events, "{\"Action\":\"pass\",\"Package\":%q,\"Test\":%q}\n", pkg, name)
			}
			fmt.Fprintf(&events, "{\"Action\":\"pass\",\"Package\":%q}\n", pkg)
			os.WriteFile(filepath.Join(doctor, "events.json"), []byte(events.String()), 0600)
			planPath := filepath.Join(root, "plan.json")
			writeJSONFixture(t, planPath, map[string]any{"include": workers})
			jobs := prWorkerJobsFixture(t, root, 16, 17, 18, 19, 22)
			cmd := exec.Command("python3", "ci-pr-authority-union.py", planPath, input, filepath.Join(root, "out"), jobs)
			out, err := cmd.CombinedOutput()
			if (err == nil) == omit {
				t.Fatalf("doctor union err=%v output=%s", err, out)
			}
		})
	}
}
