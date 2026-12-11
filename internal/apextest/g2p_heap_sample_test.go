package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestSavedHeapSamplesNative(t *testing.T) {
	const dir = "testdata/conformance/g2p_heap_samples"
	text, err := os.ReadFile(filepath.Join(dir, "H060HeapAPI.cls.in"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != 19*8 {
		t.Fatalf("got %d saved heap samples, want 152", len(rows))
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			class := fmt.Sprintf("H060Heap%d", major)
			source := strings.ReplaceAll(string(text), "H060HeapAPI", class)
			index := flowRefsIndex(t, api, map[string]string{class: source}, nil)
			report := Run(index, Options{SelectedClasses: []string{class}, Parallelism: 1, NoDiskCache: true})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 8 {
				t.Fatalf("expected eight saved test methods, got %+v", report.Summary())
			}
			actual := make(map[string]testreport.Case)
			for _, c := range report.Suites[0].Cases {
				actual[c.MethodName] = c
			}
			for i, row := range rows {
				if row["api"] != api {
					continue
				}
				method := row["case"]
				t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", method, dir, i+2, row["route"], api)
				c, ok := actual[method]
				want := "Assertion Failed: H060|" + row["heap_deltas"]
				if row["route"] != "isTest" || !ok || c.Status != testreport.StatusFail || c.Problem == nil ||
					c.Problem.Type != "System.AssertException" || c.Problem.Message != want {
					t.Errorf("%s: expected %q, got %s %+v", method, want, c.Status, c.Problem)
				}
				delete(actual, method)
			}
			if len(actual) != 0 {
				t.Errorf("native rows missing for %v", actual)
			}
		})
	}
}
