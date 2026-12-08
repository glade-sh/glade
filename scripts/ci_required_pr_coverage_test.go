package scripts

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCIRequiredPRPlanCoversSelectedRoutes(t *testing.T) {
	_, jobs := readCIWorkflow(t)
	script := requiredAggregateShell(t, jobs["required-ci"])
	selector := jobs["pr-select"]
	validation := strings.Index(selector, "python3 scripts/ci-pr-validate-plan.py")
	emit := strings.Index(selector, `echo "matrix=$matrix"`)
	if validation < 0 || emit < 0 || validation > emit {
		t.Fatal("selector must validate the selected packages and matrix before emitting it")
	}
	results := `{"pr-select":{"result":"success"},"pr-tests":{"result":"success"},"pr-authority-union":{"result":"success"},"early-guards":{"result":"success"},"pr-guards":{"result":"success"},"workflow-lint":{"result":"success"},"site":{"result":"success"},"vet":{"result":"success"},"leak-scan":{"result":"success"}}`
	for _, result := range []string{"failure", "cancelled", "skipped"} {
		withoutUnion := strings.Replace(results, `"pr-authority-union":{"result":"success"}`, `"pr-authority-union":{"result":"`+result+`"}`, 1)
		cmd := exec.Command("bash", "-c", script)
		cmd.Env = append(os.Environ(), "REQUIRED_RESULTS="+withoutUnion, "EVENT_NAME=pull_request", "SMOKE_REQUIRED=false", "PR_BROWSER=false", `PR_PLAN={"include":[{"shard":-1,"packages":[],"pool":[],"browser":false}]}`, `PR_VALIDATED_PLAN={"include":[{"shard":-1,"packages":[],"pool":[],"browser":false}]}`, `PR_SELECTION=[]`)
		if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "pr-authority-union="+result) {
			t.Fatalf("union %s: %v %s", result, err, out)
		}
	}
	const apex = "github.com/glade-sh/glade/internal/apextest"
	planner := exec.Command("python3", "ci-pr-plan.py")
	planner.Stdin = strings.NewReader(`["` + apex + `"]`)
	valid, err := planner.Output()
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Include []json.RawMessage `json:"include"`
	}
	if err := json.Unmarshal(valid, &decoded); err != nil || len(decoded.Include) < 2 {
		t.Fatalf("expected multi-shard Apex plan: %v", err)
	}
	decoded.Include = decoded.Include[1:]
	partial, err := json.Marshal(decoded)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, selected, plan string
		want                 bool
	}{
		{"valid", `["` + apex + `"]`, string(valid), true},
		{"misrouted", `["` + apex + `"]`, `{"include":[{"shard":44,"packages":["` + apex + `"],"pool":[],"browser":false}]}`, false},
		{"missing shard", `["` + apex + `"]`, string(partial), false},
		{"pool misroute", `["example/pkg"]`, `{"include":[{"shard":44,"packages":["example/pkg"],"pool":["example/pkg"],"browser":false}]}`, false},
		{"omitted", `["` + apex + `"]`, `{"include":[{"shard":-1,"packages":[],"pool":[],"browser":false}]}`, false},
		{"missing selection", ``, string(valid), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			validator := exec.Command("python3", "ci-pr-validate-plan.py", tc.selected, tc.plan)
			if err := validator.Run(); (err == nil) != tc.want {
				t.Fatalf("validator result %v, want success=%v", err, tc.want)
			}
			cmd := exec.Command("bash", "-c", script)
			cmd.Dir = ".."
			cmd.Env = append(os.Environ(), "REQUIRED_RESULTS="+results, "EVENT_NAME=pull_request", "HEAD_REF=", "SMOKE_REQUIRED=false", "PR_BROWSER=false", "PR_PLAN="+tc.plan, "PR_SELECTION="+tc.selected, "PR_VALIDATED_PLAN="+string(valid))
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.want {
				t.Fatalf("result %v, want success=%v: %s", err, tc.want, out)
			}
		})
	}
}

func TestCIValidatePRPlanSelectedRoutes(t *testing.T) {
	for _, selected := range []string{
		`[]`,
		`["github.com/glade-sh/glade/internal/gladecli","github.com/glade-sh/glade/internal/server","github.com/glade-sh/glade/internal/storage","github.com/glade-sh/glade/internal/repoguard","github.com/glade-sh/glade/scripts"]`,
	} {
		planner := exec.Command("python3", "ci-pr-plan.py")
		planner.Stdin = strings.NewReader(selected)
		plan, err := planner.CombinedOutput()
		if err != nil {
			t.Fatalf("plan %s: %v: %s", selected, err, plan)
		}
		validator := exec.Command("python3", "ci-pr-validate-plan.py", selected, string(plan))
		if out, err := validator.CombinedOutput(); err != nil {
			t.Fatalf("validate %s: %v: %s", selected, err, out)
		}
	}
}

func TestCIValidatePRPlanRequiresBrowserEvidence(t *testing.T) {
	const selected = `["github.com/glade-sh/glade/internal/server"]`
	planner := exec.Command("python3", "ci-pr-plan.py")
	planner.Stdin = strings.NewReader(selected)
	plan, err := planner.Output()
	if err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(string(plan), `"browser":true`, `"browser":false`, 1)
	if bad == string(plan) {
		t.Fatal("server plan lacks browser worker")
	}
	cmd := exec.Command("python3", "ci-pr-validate-plan.py", selected, bad)
	if err := cmd.Run(); err == nil {
		t.Fatal("validator accepted a browser worker without browser evidence")
	}
}

func TestCIValidatePRPlanTracksWorkflowWorkerRoutes(t *testing.T) {
	workflow, err := os.ReadFile("../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, selected, old, replacement string }{
		{"service", `["github.com/glade-sh/glade/internal/server"]`, `SHARD == 44`, `SHARD == 43`},
		{"cli", `["github.com/glade-sh/glade/internal/gladecli"]`, `"$SHARD" == 22`, `"$SHARD" == 21`},
		{"pool", `["github.com/glade-sh/glade/internal/storage"]`, `SHARD >= 12 && SHARD < 24`, `SHARD >= 24 && SHARD < 25`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mutated := strings.Replace(string(workflow), tc.old, tc.replacement, 1)
			if mutated == string(workflow) {
				t.Fatal("workflow route fixture did not change")
			}
			path := filepath.Join(t.TempDir(), "ci.yml")
			if err := os.WriteFile(path, []byte(mutated), 0600); err != nil {
				t.Fatal(err)
			}
			planner := exec.Command("python3", "ci-pr-plan.py")
			planner.Stdin = strings.NewReader(tc.selected)
			plan, err := planner.Output()
			if err != nil {
				t.Fatal(err)
			}
			if err := exec.Command("python3", "ci-pr-validate-plan.py", tc.selected, string(plan), path).Run(); err == nil {
				t.Fatal("validator accepted a plan for a different workflow route")
			}
		})
	}
}

func TestCIRequiredPRWorkerCancellation(t *testing.T) {
	_, jobs := readCIWorkflow(t)
	job := jobs["required-ci"]
	script := requiredAggregateShell(t, job)
	const plan = `{"include":[{"shard":12,"packages":["x"],"pool":["x"],"browser":true}]}`
	const cancelledWorker = `{"cancelled":["pr-tests (12)"]}`
	const mixedWorkers = `{"cancelled":["pr-tests (12)"],"failed":["pr-tests (13)"]}`
	for _, tc := range []struct {
		name, matrix, union, browser, site, classification, missingUnion, missingBrowser, upload, want string
	}{
		{"passing plan", "success", "success", "success", "success", "", "", "", "", "passed"},
		{"cancelled matrix with skipped validators", "cancelled", "skipped", "skipped", "success", cancelledWorker, "", "", "", "failed"},
		{"cancelled matrix with only cancelled evidence missing", "cancelled", "failure", "failure", "success", cancelledWorker, "[12]", "[12]", "success", "cancelled"},
		{"cancelled matrix with invalid surviving union evidence", "cancelled", "failure", "failure", "success", cancelledWorker, "", "[12]", "", "failed"},
		{"cancelled matrix with invalid surviving browser evidence", "cancelled", "failure", "failure", "success", cancelledWorker, "[12]", "", "success", "failed"},
		{"cancelled matrix missing evidence from another worker", "cancelled", "failure", "success", "success", cancelledWorker, "[12,13]", "", "success", "failed"},
		{"cancelled worker masked by matrix success", "success", "success", "success", "success", cancelledWorker, "", "", "", "cancelled"},
		{"cancelled worker with missing union evidence", "success", "failure", "success", "success", cancelledWorker, "[12]", "", "success", "cancelled"},
		{"cancelled worker with missing browser evidence", "success", "success", "failure", "success", cancelledWorker, "", "[12]", "", "cancelled"},
		{"cancelled worker with both evidence jobs missing its artifact", "success", "failure", "failure", "success", cancelledWorker, "[12]", "[12]", "success", "cancelled"},
		{"union download failure with cancelled worker", "success", "failure", "success", "success", cancelledWorker, "", "", "", "failed"},
		{"union download failure with missing browser evidence", "success", "failure", "failure", "success", cancelledWorker, "", "[12]", "", "failed"},
		{"missing evidence from another worker", "success", "failure", "success", "success", cancelledWorker, "[12,13]", "", "success", "failed"},
		{"browser validation failure with cancelled worker", "success", "success", "failure", "success", cancelledWorker, "", "", "", "failed"},
		{"failed and cancelled matrix workers", "cancelled", "failure", "failure", "success", mixedWorkers, "[12]", "[12]", "success", "failed"},
		{"failed independent check", "success", "failure", "success", "failure", cancelledWorker, "[12]", "", "success", "failed"},
		{"failed union without worker cancellation", "success", "failure", "success", "success", "", "", "", "", "failed"},
		{"cancelled matrix with skipped browser validator", "cancelled", "failure", "skipped", "success", cancelledWorker, "[12]", "", "success", "failed"},
		{"unexplained skips", "success", "skipped", "skipped", "success", "", "", "", "", "failed"},
		{"authority diagnostics upload failed with a cancelled worker", "success", "failure", "success", "success", cancelledWorker, "[12]", "", "failure", "failed"},
		{"authority diagnostics upload did not complete with a cancelled worker", "success", "failure", "success", "success", cancelledWorker, "[12]", "", "", "failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			output := filepath.Join(dir, "output")
			artifact := filepath.Join(dir, "ci-required-outcome.json")
			results := `{"pr-select":{"result":"success"},"pr-tests":{"result":"MATRIX"},"pr-authority-union":{"result":"UNION","outputs":{"missing-shards":"MISSING_U","diagnostics-upload":"UPLOAD"}},"pr-browser-evidence":{"result":"BROWSER","outputs":{"missing-shards":"MISSING_B"}},"site":{"result":"SITE"}}`
			results = strings.NewReplacer("MATRIX", tc.matrix, "UNION", tc.union, "BROWSER", tc.browser, "SITE", tc.site, "MISSING_U", tc.missingUnion, "UPLOAD", tc.upload, "MISSING_B", tc.missingBrowser).Replace(results)
			cmd := exec.Command("bash", "-e", "-c", script)
			cmd.Env = append(os.Environ(), "REQUIRED_RESULTS="+results, "EVENT_NAME=pull_request", "HEAD_REF=", "SMOKE_REQUIRED=false",
				"PR_BROWSER=true", "PR_PLAN="+plan, "PR_VALIDATED_PLAN="+plan, `PR_SELECTION=["x"]`,
				"WORKER_CLASSIFICATION="+tc.classification, "GITHUB_OUTPUT="+output, "CI_REQUIRED_OUTCOME_PATH="+artifact)
			out, err := cmd.CombinedOutput()
			if (err == nil) != (tc.want == "passed") {
				t.Fatalf("gate result = %v, want %s\n%s", err, tc.want, out)
			}
			data, err := os.ReadFile(output)
			if err != nil || !strings.Contains(string(data), "outcome="+tc.want+"\n") ||
				strings.Contains(string(data), "coverage=") != (tc.want == "passed") {
				t.Fatalf("gate outputs = %q, %v, want outcome %s and coverage only on pass", data, err, tc.want)
			}
			var result struct{ Outcome string }
			data, err = os.ReadFile(artifact)
			if err != nil || json.Unmarshal(data, &result) != nil || result.Outcome != tc.want {
				t.Fatalf("gate artifact = %q, %v, want outcome %s", data, err, tc.want)
			}
		})
	}
	if !strings.Contains(jobs["pr-tests"], "name: pr-tests (${{ matrix.shard }})") {
		t.Error("PR matrix worker names must identify their shard")
	}
	for _, name := range []string{"pr-authority-union", "pr-browser-evidence"} {
		if !strings.Contains(jobs[name], "needs.pr-tests.result == 'cancelled'") {
			t.Errorf("%s must validate surviving evidence when the PR matrix is cancelled", name)
		}
		if !strings.Contains(jobs[name], "missing-shards: ${{ steps.validate.outputs.missing-shards }}") {
			t.Errorf("%s must publish missing worker shards to Required CI", name)
		}
	}
	for _, marker := range []string{
		"outcome: ${{ steps.require.outputs.outcome }}",
		"WORKER_CLASSIFICATION: ${{ steps.classify.outputs.classification }}",
		"${{ runner.temp }}/ci-required-outcome.json",
	} {
		if !strings.Contains(job, marker) {
			t.Errorf("Required CI workflow missing %q", marker)
		}
	}
}
