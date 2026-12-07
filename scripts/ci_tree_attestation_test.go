package scripts

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCITreeAttestation(t *testing.T) {
	const push = "1111111111111111111111111111111111111111"
	const head = "2222222222222222222222222222222222222222"
	const merge = "3333333333333333333333333333333333333333"
	const base = "4444444444444444444444444444444444444444"
	const tree = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	cases := []struct {
		name, pushTree, conclusion, receipt, parent string
		ok                                          bool
	}{
		{"same tree", tree, "success", merge, head, true},
		{"squash merge", tree, "success", merge, head, true},
		{"API omits pull association", tree, "success", merge, head, true},
		{"API names another pull", tree, "success", merge, head, false},
		{"different tree", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "success", merge, head, false},
		{"failed run", tree, "failure", merge, head, false},
		{"missing receipt", tree, "success", "", head, false},
		{"wrong merge parent", tree, "success", merge, base, false},
		{"wrong checkout base", tree, "success", merge, head, false},
		{"receipt for another run", tree, "success", merge, head, false},
		{"fast-only pull request", tree, "success", merge, head, false},
		{"release pull request", tree, "success", merge, head, false},
		{"fork head", tree, "success", merge, head, false},
		{"changed run branch", tree, "success", merge, head, false},
		{"missing coverage", tree, "success", merge, head, false},
		{"failed coverage", tree, "success", merge, head, false},
		{"skipped required job", tree, "success", merge, head, false},
		{"missing job", tree, "success", merge, head, false},
		{"changed workflow", tree, "success", merge, head, false},
		{"wrong attempt", tree, "success", merge, head, false},
		{"stale receipt after targeted rerun", tree, "success", merge, head, false},
		{"current receipt after targeted rerun", tree, "success", merge, head, true},
		{"wrong push parent", tree, "success", merge, head, false},
		{"incomplete run", tree, "success", merge, head, false},
		{"missing receipt job", tree, "success", merge, head, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := t.TempDir()
			gh := `#!/usr/bin/env bash
case "$*" in
 *"/commits/` + push + `/pulls"*) printf '[{"number":7,"merged_at":"2026-01-01","merge_commit_sha":"` + push + `","base":{"ref":"main","repo":{"full_name":"glade-sh/glade"}},"head":{"sha":"` + head + `","ref":"%s","repo":{"full_name":"%s"}}}]' "$PR_REF" "$HEAD_REPO" ;;
 *"/contents/.github/workflows/ci.yml"*) if [[ "$*" == *".content"* ]]; then base64 < ../.github/workflows/ci.yml; elif [[ "$SCENARIO" == 'changed workflow' && "$*" == *"ref=` + push + `"* ]]; then printf 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb'; else printf 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'; fi ;;
 *"/actions/workflows/ci.yml/runs"*) printf '{"workflow_runs":[{"id":101,"run_attempt":%s,"head_sha":"` + head + `","head_branch":"%s","event":"pull_request","status":"%s","conclusion":"%s","pull_requests":%s}]}' "$RUN_ATTEMPT" "$RUN_BRANCH" "${RUN_STATUS:-completed}" "$CONCLUSION" "$RUN_PULLS" ;;
 *"/actions/runs/101/attempts/$RUN_ATTEMPT/jobs"*) if [[ "$SCENARIO" == "missing receipt job" ]]; then printf '[{"jobs":[{"name":"Required CI","status":"completed","conclusion":"success"}]}]'; else printf '[{"jobs":[{"name":"Required CI","status":"completed","conclusion":"success"},{"name":"Tree receipt","status":"completed","conclusion":"success"}]}]'; fi ;;
 *"/commits/` + push + `"*) if [[ "$SCENARIO" == 'squash merge' ]]; then printf '{"sha":"` + push + `","commit":{"tree":{"sha":"%s"}},"parents":[{"sha":"` + base + `"}]}' "$PUSH_TREE"; else printf '{"sha":"` + push + `","commit":{"tree":{"sha":"%s"}},"parents":[{"sha":"` + base + `"},{"sha":"%s"}]}' "$PUSH_TREE" "${PUSH_HEAD:-` + head + `}"; fi ;;
 *"/commits/` + merge + `"*) printf '{"sha":"` + merge + `","commit":{"tree":{"sha":"` + tree + `"}},"parents":[{"sha":"%s"},{"sha":"%s"}]}' "$CHECKOUT_BASE" "$PARENT" ;;
 *"run download 101"*)
   out=""; name=""; while [[ $# -gt 0 ]]; do
     case "$1" in -D) out="$2" ;; -n) name="$2" ;; esac
     shift
   done
   if [[ -n "$RECEIPT_ARTIFACTS" ]]; then cp "$RECEIPT_ARTIFACTS/$name/ci-tree.json" "$out/"; exit $?; fi
   [[ -n "$RECEIPT" ]] || exit 1
   awk '/^  required-ci:$/ {job=1; next} job && /^  [a-zA-Z0-9_-]+:$/ {exit} job && /^    needs:$/ {needs=1; next} needs && /^      - [a-zA-Z0-9_-]+$/ {print $2; next} needs {exit}' ../.github/workflows/ci.yml | jq -Rsc 'split("\n") | map(select(length > 0)) | map({key: ., value: {result: (if . == "pr-tests" or . == "pr-guards" then "skipped" else "success" end)}}) | from_entries' > "$out/coverage.json"
   case "$SCENARIO" in
     'missing job') jq 'del(.site)' "$out/coverage.json" > "$out/c.tmp" && mv "$out/c.tmp" "$out/coverage.json" ;;
     'skipped required job') jq '.site.result = "skipped"' "$out/coverage.json" > "$out/c.tmp" && mv "$out/c.tmp" "$out/coverage.json" ;;
     'failed coverage') jq '.site.result = "failure"' "$out/coverage.json" > "$out/c.tmp" && mv "$out/c.tmp" "$out/coverage.json" ;;
   esac
   jq -n --arg checkout "$RECEIPT" --argjson run "${RECEIPT_RUN:-101}" --argjson coverage "$(cat "$out/coverage.json")" --argjson attempt "$RECEIPT_ATTEMPT" '{checkout_sha:$checkout, run_id:$run, run_attempt:$attempt, pr_number:7, coverage:$coverage}' > "$out/ci-tree.json"
   if [[ "$SCENARIO" == 'missing coverage' ]]; then jq 'del(.coverage)' "$out/ci-tree.json" > "$out/c.tmp" && mv "$out/c.tmp" "$out/ci-tree.json"; fi ;;
 *) echo "unexpected gh call: $*" >&2; exit 1 ;;
esac`
			if err := os.WriteFile(filepath.Join(d, "gh"), []byte(gh), 0700); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", "ci-verify-pr-tree.sh", "glade-sh/glade", push)
			prRef := "train/example"
			if tc.name == "fast-only pull request" {
				prRef = "feature/example"
			}
			if tc.name == "release pull request" {
				prRef = "release/example"
			}
			runPulls := `[{"number":7}]`
			if tc.name == "API omits pull association" {
				runPulls = `[]`
			}
			if tc.name == "API names another pull" {
				runPulls = `[{"number":8}]`
			}
			runAttempt, receiptAttempt := 1, 1
			switch tc.name {
			case "wrong attempt":
				receiptAttempt = 2
			case "stale receipt after targeted rerun":
				runAttempt = 2
			case "current receipt after targeted rerun":
				runAttempt, receiptAttempt = 2, 2
			}
			artifactStore := ""
			if runAttempt == 2 {
				artifactStore = t.TempDir()
				uploadTreeReceipts(t, artifactStore, tc.receipt, receiptAttempt)
			}
			cmd.Env = append(os.Environ(), "RECEIPT_ARTIFACTS="+artifactStore, "PATH="+d+":"+os.Getenv("PATH"), "PUSH_TREE="+tc.pushTree, "CONCLUSION="+tc.conclusion, "RECEIPT="+tc.receipt, "RECEIPT_RUN="+map[bool]string{true: "999", false: "101"}[tc.name == "receipt for another run"], "PARENT="+tc.parent, "PR_REF="+prRef, "RUN_BRANCH="+map[bool]string{true: "train/other", false: prRef}[tc.name == "changed run branch"], "RUN_PULLS="+runPulls, "HEAD_REPO="+map[bool]string{true: "example/fork", false: "glade-sh/glade"}[tc.name == "fork head"], "CHECKOUT_BASE="+map[bool]string{true: head, false: base}[tc.name == "wrong checkout base"], "SCENARIO="+tc.name, "PUSH_HEAD="+map[bool]string{true: base, false: head}[tc.name == "wrong push parent"], "RUN_STATUS="+map[bool]string{true: "in_progress", false: "completed"}[tc.name == "incomplete run"], "RUN_ATTEMPT="+strconv.Itoa(runAttempt), "RECEIPT_ATTEMPT="+strconv.Itoa(receiptAttempt))
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.ok {
				t.Fatalf("unexpected result %v: %s", err, out)
			}
			if tc.ok && !strings.Contains(string(out), tree) {
				t.Fatalf("missing tree evidence: %s", out)
			}
			if tc.ok {
				var receipt struct {
					RunAttempt int `json:"run_attempt"`
				}
				if err := json.Unmarshal(out, &receipt); err != nil || receipt.RunAttempt != runAttempt {
					t.Fatalf("missing verified run attempt: %v: %s", err, out)
				}
			}
		})
	}
}

// Each attempt has a fresh runner, but GitHub requires unique artifact names
// within the run. Both attempts therefore upload into the same artifact store.
func uploadTreeReceipts(t *testing.T, store, checkout string, attempts int) {
	t.Helper()
	jobs := readPRLaneJobs(t)
	var write string
	var upload map[string]string
	for _, step := range jobs["tree-receipt"].Steps {
		switch {
		case step.Name == "Write tree receipt":
			write = step.Run
		case strings.HasPrefix(step.Uses, "actions/upload-artifact@"):
			upload = step.With
		}
	}
	receiptPath, ok := strings.CutPrefix(upload["path"], "${{ runner.temp }}/")
	if write == "" || upload["name"] == "" || !ok {
		t.Fatal("tree receipt writer or upload configuration missing")
	}
	coverage := make(map[string]map[string]string)
	for _, job := range prLaneNeeds(t, jobs["required-ci"]) {
		result := "success"
		if job == "pr-tests" || job == "pr-guards" {
			result = "skipped"
		}
		coverage[job] = map[string]string{"result": result}
	}
	coverageJSON, err := json.Marshal(coverage)
	if err != nil {
		t.Fatal(err)
	}

	artifactDir := filepath.Join(store, upload["name"])
	for attempt := 1; attempt <= attempts; attempt++ {
		runnerTemp := t.TempDir()
		cmd := exec.Command("bash", "-eo", "pipefail", "-c", write)
		cmd.Env = append(os.Environ(), "RUNNER_TEMP="+runnerTemp, "CHECKOUT_SHA="+checkout,
			"PR_NUMBER=7", "RUN_ID=101", "RUN_ATTEMPT="+strconv.Itoa(attempt), "COVERAGE="+string(coverageJSON))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("write tree receipt for attempt %d: %v: %s", attempt, err, out)
		}
		receipt, err := os.ReadFile(filepath.Join(runnerTemp, receiptPath))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(artifactDir, 0700); err != nil {
			if !os.IsExist(err) {
				t.Fatal(err)
			}
			if upload["overwrite"] != "true" {
				t.Fatalf("upload tree receipt for attempt %d: artifact %q already exists", attempt, upload["name"])
			}
		}
		if err := os.WriteFile(filepath.Join(artifactDir, filepath.Base(receiptPath)), receipt, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestVerifyRequiredCITreeFallbackIsOptInAndFailsClosed(t *testing.T) {
	d := t.TempDir()
	gh := `#!/usr/bin/env bash
case "$*" in
 *"/actions/workflows/ci.yml/runs"*) printf '{"workflow_runs":[]}' ;;
 *"/pulls"*) printf '[]' ;;
 *) echo "unexpected gh call: $*" >&2; exit 97 ;;
esac`
	if err := os.WriteFile(filepath.Join(d, "gh"), []byte(gh), 0700); err != nil {
		t.Fatal(err)
	}
	sha := "1111111111111111111111111111111111111111"
	for _, optIn := range []bool{false, true} {
		cmd := exec.Command("bash", "verify-required-ci.sh", "glade-sh/glade", sha)
		cmd.Env = append(os.Environ(), "PATH="+d+":"+os.Getenv("PATH"))
		if optIn {
			cmd.Env = append(cmd.Env, "REQUIRED_CI_ALLOW_TREE_ATTESTATION=1")
		}
		out, err := cmd.CombinedOutput()
		want := "no successful Required CI authority"
		if optIn {
			want = "tree attestation refused"
		}
		if err == nil || !strings.Contains(string(out), want) {
			t.Errorf("optIn=%v: err=%v out=%s", optIn, err, out)
		}
	}
}

func TestCIWorkflowWritesTreeReceiptOnPullRequests(t *testing.T) {
	_, ci := readCIWorkflow(t)
	block := ci["tree-receipt"]
	for _, marker := range []string{"name: Write tree receipt", "name: ci-tree", "github.event_name == 'pull_request'"} {
		if !strings.Contains(block, marker) {
			t.Errorf("tree-receipt missing %s", marker)
		}
	}
}
