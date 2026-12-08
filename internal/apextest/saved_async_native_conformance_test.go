package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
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

func TestSavedAsyncGovernorNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/g2p_saved_async"
	rows, err := readTSV(filepath.Join(dir, "org.tsv"))
	if err != nil || len(rows) != 1+4*19 {
		t.Fatalf("saved async observations: %d rows, %v", len(rows), err)
	}
	type selection struct{ api, class string }
	type observation struct {
		method, message string
		line            int
	}
	var selections []selection
	groups := map[selection][]observation{}
	for i, row := range rows[1:] {
		if len(row) != 5 || row[1] != "istest" {
			t.Fatalf("invalid native row %d", i+2)
		}
		message := "System.AssertException: Assertion Failed: G6|" + row[4]
		if row[2] == "LarchSetupTest" {
			var failure struct{ Error string }
			if err := json.Unmarshal([]byte(row[4]), &failure); err != nil || failure.Error == "" {
				t.Fatalf("invalid setup observation on line %d", i+2)
			}
			message = failure.Error
		}
		key := selection{row[0], row[2]}
		if len(groups[key]) == 0 {
			selections = append(selections, key)
		}
		groups[key] = append(groups[key], observation{row[3], message, i + 2})
	}
	worker := readTestFile(t, "testdata/conformance/g10/committed_anonymous/r3g6/LarchQueue.cls")
	for _, key := range selections {
		t.Run(key.api+"/"+key.class, func(t *testing.T) {
			expected := groups[key]
			classes := map[string]string{key.class: readTestFile(t, filepath.Join(dir, key.class+".cls")), "LarchQueue": worker}
			opts := Options{SelectedClasses: []string{key.class}, LimitMode: vm.LimitModeStrict, NoDiskCache: true, Parallelism: 1}
			if len(expected) == 1 {
				opts.SelectedMethod = expected[0].method
			}
			run := Run(flowRefsIndex(t, key.api, classes, nil), opts)
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != len(expected) {
				t.Fatalf("expected %d method results: %+v", len(expected), run.Summary())
			}
			for _, want := range expected {
				t.Run(want.method, func(t *testing.T) {
					citation := fmt.Sprintf("NATIVE %s %s/org.tsv:%d istest %s", want.method, dir, want.line, key.api)
					for _, got := range run.Suites[0].Cases {
						if got.MethodName != want.method {
							continue
						}
						if got.Status != testreport.StatusFail || got.Problem == nil {
							t.Fatalf("%s: expected %q, got %s", citation, want.message, got.Status)
						}
						if actual := got.Problem.Type + ": " + got.Problem.Message; actual != want.message {
							t.Fatalf("%s: expected %q, got %q", citation, want.message, actual)
						}
						return
					}
					t.Fatal(citation + ": missing method result")
				})
			}
		})
	}
}
