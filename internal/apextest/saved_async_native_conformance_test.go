package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestImplicitQueueableStackDepthNativeConformance(t *testing.T) {
	checkSavedAsyncNativeRows(t, "../vm/testdata/conformance/async_mixed_dml/implicit/r3g6-26/org.tsv", "ElmJobs", "ElmImplicitTest", 19)
}

func TestImplicitAsyncCallbackFailuresNativeConformance(t *testing.T) {
	checkSavedAsyncNativeRows(t, "../vm/testdata/conformance/async_mixed_dml/implicit/r3g6-26/controls.tsv", "ElmJobs", "ElmImplicitTest", 6)
}

func TestImplicitBatchMultiChunkNativeConformance(t *testing.T) {
	checkSavedAsyncNativeRows(t, "../vm/testdata/conformance/async_mixed_dml/implicit/r3g6-29/org.tsv", "ElmJobs", "ElmImplicitTest", 19)
}

func checkSavedAsyncNativeRows(t *testing.T, table, worker, testClass string, count int) {
	t.Helper()
	dir := filepath.Dir(table)
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	classes := map[string]string{worker: read(worker + ".cls"), testClass: read(testClass + ".cls")}
	reader := csv.NewReader(strings.NewReader(read(filepath.Base(table))))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != count+1 {
		t.Fatalf("expected %d native API observations: got %d; %v", count, len(rows)-1, err)
	}
	for _, row := range rows[1:] {
		id, api, outcome := row[0], row[1], row[5]
		parts := strings.SplitN(id, "-", 3)
		if len(parts) != 3 || row[2] != "istest" || row[3] != "true" || row[4] != "Fail" || api != row[6] {
			t.Fatalf("invalid native test observation: %q", row)
		}
		t.Run(api+"/"+parts[2], func(t *testing.T) {
			index := flowRefsIndex(t, api, classes, nil)
			run := Run(index, Options{
				LimitMode: vm.LimitModeStrict, SelectedClasses: []string{testClass},
				SelectedMethod: parts[2], NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one test result for %s: %+v", id, run.Summary())
			}
			got := run.Suites[0].Cases[0]
			var want struct {
				Error string `json:"error"`
			}
			if strings.HasPrefix(outcome, "{") {
				if err := json.Unmarshal([]byte(outcome), &want); err != nil {
					t.Fatal(err)
				}
			} else if message, ok := strings.CutPrefix(outcome, "CallbackException: "); ok {
				want.Error = worker + ".CallbackException: G6|" + message
			} else {
				want.Error = "System.AssertException: Assertion Failed: G6|" + outcome
			}
			if got.Status != testreport.StatusFail || got.Problem == nil {
				t.Fatalf("native %s; Glade %s: %+v", want.Error, got.Status, got.Problem)
			}
			if actual := got.Problem.Type + ": " + got.Problem.Message; actual != want.Error {
				t.Fatalf("native %q; Glade %q", want.Error, actual)
			}
		})
	}
}

func TestBatchCalloutWithoutMarkerNativeConformance(t *testing.T) {
	checkSavedAsyncNativeRows(t, "testdata/conformance/g10/batch_callout_r3g6/org.tsv", "ReviewBatch", "ReviewTest", 19)
}
