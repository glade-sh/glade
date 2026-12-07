package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExceptionReportNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "exception_report_names")
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 15 {
		t.Fatalf("want 14 captured rows, got %d", len(rows)-1)
	}

	for _, row := range rows[1:] {
		t.Run(row[1]+"/"+row[0], func(t *testing.T) {
			class, method, ok := strings.Cut(row[4], ".")
			if !ok || row[2] != "istest" {
				t.Fatalf("invalid native entry %q", row[4])
			}
			var want []struct {
				Type    string `json:"exception_type"`
				Message string `json:"message"`
				Method  string `json:"method"`
				Status  string `json:"status"`
			}
			if err := json.Unmarshal([]byte(row[5]), &want); err != nil || len(want) != 1 || want[0].Method != method || want[0].Status != "fail" {
				t.Fatalf("invalid native result %q: %v", row[5], err)
			}
			source := filepath.Join(dir, class+".cls")
			if class == "C1SelfUpdate" {
				source = filepath.Join(dir, "..", "user_self_update", "project", "force-app", "main", "default", "classes", class+".cls")
			}
			checkExceptionReportProblem(t, row[1], source, class, method, want[0].Type, want[0].Message)
		})
	}
	t.Run("67.0/approval-without-process", func(t *testing.T) {
		// The brief retains the first-error detail. The local message prefix is
		// the same one observed on the base and remains part of this check.
		checkExceptionReportProblem(t, "67.0", filepath.Join(dir, "ApprovalWithoutProcess.cls"), "ApprovalWithoutProcess", "submit",
			"System.DmlException", "Process failed. First exception on row 0; first error: NO_APPLICABLE_PROCESS, No applicable approval process was found.: []")
	})
}

func checkExceptionReportProblem(t *testing.T, api, source, class, method, wantType, wantMessage string) {
	t.Helper()
	body, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	index := nativeBoundaryIndex(t, api, map[string]string{class: string(body)}, nil)
	run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, Parallelism: 1, NoDiskCache: true})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("missing selected test: %+v", run.Summary())
	}
	got := run.Suites[0].Cases[0]
	if got.Status != "fail" || got.Problem == nil {
		t.Fatalf("expected test failure, got %+v", got)
	}
	if got.Problem.Type != wantType || got.Problem.Message != wantMessage {
		t.Errorf("Glade %s: %s\nnative %s: %s", got.Problem.Type, got.Problem.Message, wantType, wantMessage)
	}
}
