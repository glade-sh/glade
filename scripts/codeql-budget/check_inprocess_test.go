package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const inprocWorkflow = `jobs:
  codeql:
    steps:
      - name: Initialize pull request CodeQL
        with:
          config: |
            query-filters:
              - exclude:
                  id: [go/first]
      - name: Initialize full-branch CodeQL
        with:
          config: |
            query-filters:
              - exclude:
                  id: [go/first, go/second]
`

const inprocBudget = `{"full_waivers":2,"pr_waivers":1,"analyze_seconds":300,"query_seconds":240}`

const inprocReport = `{"jobs":[{"name":"CodeQL","conclusion":"success","steps":[
 {"name":"Initialize full-branch CodeQL","conclusion":"success"},
 {"name":"Analyze CodeQL","conclusion":"success","startedAt":"2026-01-01T00:00:00Z","completedAt":"2026-01-01T00:04:00Z"}]}]}`

const inprocLog = "CodeQL\tUNKNOWN STEP\t2026-01-01T00:00:01Z [command]/bin/codeql database run-queries --threads=4\n" +
	"CodeQL\tUNKNOWN STEP\t2026-01-01T00:03:01Z [1/2 eval 1m] Evaluation done; writing results to one.bqrs.\n" +
	"CodeQL\tUNKNOWN STEP\t2026-01-01T00:03:31Z [2/2 eval 2m] Evaluation done; writing results to two.bqrs.\n"

func inprocFiles(t *testing.T, workflow, budget, report, log string) (string, string, string, string) {
	t.Helper()
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "wf.yml"), filepath.Join(dir, "budget.json"), filepath.Join(dir, "run.json"), filepath.Join(dir, "log.txt")}
	for i, body := range []string{workflow, budget, report, log} {
		if err := os.WriteFile(paths[i], []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return paths[0], paths[1], paths[2], paths[3]
}

func TestCheckInProcess(t *testing.T) {
	cases := []struct {
		name                            string
		workflow, budget, report, log   string
		omitTiming, reportOnly, logOnly bool
		want                            string
	}{
		{name: "waivers only", workflow: inprocWorkflow, budget: inprocBudget, report: inprocReport, log: inprocLog, omitTiming: true},
		{name: "timing ok", workflow: inprocWorkflow, budget: inprocBudget, report: inprocReport, log: inprocLog},
		{name: "report without log", workflow: inprocWorkflow, budget: inprocBudget, report: inprocReport, log: inprocLog, reportOnly: true, want: "requires both"},
		{name: "log without report", workflow: inprocWorkflow, budget: inprocBudget, report: inprocReport, log: inprocLog, logOnly: true, want: "requires both"},
		{name: "non positive budget", workflow: inprocWorkflow, budget: `{"full_waivers":0,"pr_waivers":1,"analyze_seconds":1,"query_seconds":1}`, report: inprocReport, log: inprocLog, omitTiming: true, want: "budgets must be positive"},
		{name: "invalid budget json", workflow: inprocWorkflow, budget: `{`, report: inprocReport, log: inprocLog, omitTiming: true, want: "unexpected end"},
		{name: "invalid workflow yaml", workflow: "jobs: [", budget: inprocBudget, report: inprocReport, log: inprocLog, omitTiming: true, want: "yaml"},
		{name: "wildcard exclusion", workflow: strings.Replace(inprocWorkflow, "go/second", "go/*", 1), budget: inprocBudget, report: inprocReport, log: inprocLog, omitTiming: true, want: "explicit query IDs"},
		{name: "non go exclusion", workflow: strings.Replace(inprocWorkflow, "go/second", "js/second", 1), budget: inprocBudget, report: inprocReport, log: inprocLog, omitTiming: true, want: "explicit query IDs"},
		{name: "missing config", workflow: "jobs:\n  codeql:\n    steps: []\n", budget: inprocBudget, report: inprocReport, log: inprocLog, omitTiming: true, want: "expected one Initialize full-branch CodeQL config"},
		{name: "invalid report json", workflow: inprocWorkflow, budget: inprocBudget, report: `{`, log: inprocLog, want: "unexpected end"},
		{name: "no analysis step", workflow: inprocWorkflow, budget: inprocBudget, report: strings.Replace(inprocReport, `"Analyze CodeQL","conclusion":"success"`, `"Analyze CodeQL","conclusion":"failure"`, 1), log: inprocLog, want: "expected one successful Analyze CodeQL step"},
		{name: "failed job", workflow: inprocWorkflow, budget: inprocBudget, report: strings.Replace(inprocReport, `"conclusion":"success","steps"`, `"conclusion":"failure","steps"`, 1), log: inprocLog, want: "CodeQL job did not succeed"},
		{name: "bad timestamps", workflow: inprocWorkflow, budget: inprocBudget, report: strings.ReplaceAll(inprocReport, "00:04:00Z", "00:00:00Z"), log: inprocLog, want: "invalid Analyze CodeQL timestamps"},
		{name: "query outside analyze", workflow: inprocWorkflow, budget: inprocBudget, report: strings.ReplaceAll(inprocReport, "00:04:00Z", "00:03:20Z"), log: inprocLog, want: "outside Analyze CodeQL"},
		{name: "incomplete evaluation", workflow: inprocWorkflow, budget: inprocBudget, report: inprocReport, log: strings.Split(inprocLog, "\n")[0] + "\n" + strings.Split(inprocLog, "\n")[1] + "\n", want: "incomplete query evaluation"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wf, budget, report, log := inprocFiles(t, tc.workflow, tc.budget, tc.report, tc.log)
			switch {
			case tc.omitTiming:
				report, log = "", ""
			case tc.reportOnly:
				log = ""
			case tc.logOnly:
				report = ""
			}
			err := check(wf, budget, report, log)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want containing %q", err, tc.want)
			}
		})
	}
	if err := check(filepath.Join(t.TempDir(), "missing.json"), filepath.Join(t.TempDir(), "missing.json"), "", ""); err == nil {
		t.Fatal("missing budget file must fail")
	}
}

func TestQueryIntervalErrors(t *testing.T) {
	cases := map[string]string{
		"no launch":      "x\n",
		"bad timestamp":  "[command] codeql database run-queries --x\n",
		"duplicate eval": inprocLog + "CodeQL\tUNKNOWN STEP\t2026-01-01T00:03:40Z [2/2 eval 2m] Evaluation done;\n",
	}
	for name, log := range cases {
		if _, _, err := queryInterval(log); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	start, end, err := queryInterval(inprocLog)
	if err != nil || !end.After(start) {
		t.Fatalf("valid log: %v %v %v", start, end, err)
	}
}
