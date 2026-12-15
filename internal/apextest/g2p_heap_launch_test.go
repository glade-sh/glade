package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestSavedHeapLaunchNative(t *testing.T) {
	const dir = "testdata/conformance/g2p_heap_launch"
	const original = "testdata/conformance/g2p_heap_class_boundary"
	const api = "67.0"
	const whole = "H060EOne67"
	const sample = "H060ESample67"

	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != 26 {
		t.Fatalf("expected 26 native observations, got %d", len(rows))
	}
	var methods []string
	for _, r := range rows {
		if r["class"] == whole && r["launch"] == "class" {
			methods = append(methods, fmt.Sprintf("    @IsTest static void %s() { exercise(%s, %s); }", r["method"], r["payload"], r["initialize"]))
		}
	}
	versioned := func(name string) string {
		return strings.ReplaceAll(readFixtureFile(t, filepath.Join(original, name+"API.cls.in")), "API", "67")
	}
	index := flowRefsIndex(t, api, map[string]string{
		whole:        strings.ReplaceAll(versioned("H060EOne"), "METHODS", strings.Join(methods, "\n")),
		"H060COne67": versioned("H060COne"),
		sample:       readFixtureFile(t, filepath.Join(dir, sample+".cls")),
	}, nil)
	for _, submission := range []struct {
		name, method string
		count        int
	}{
		{whole, "", 18},
		{whole, "n00", 1},
		{whole, "c02", 1},
		{whole, "c06", 1},
		{whole, "n08", 1},
		{sample, "", 4},
	} {
		t.Run(strings.TrimSuffix(submission.name+"."+submission.method, "."), func(t *testing.T) {
			route := "class"
			if submission.method != "" {
				route = "method"
			}
			report := Run(index, Options{SelectedClasses: []string{submission.name}, SelectedMethod: submission.method, Parallelism: 1, NoDiskCache: true})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != submission.count {
				t.Fatalf("expected %d cases, got %+v", submission.count, report.Summary())
			}
			actual := map[string]testreport.Case{}
			for _, c := range report.Suites[0].Cases {
				actual[c.MethodName] = c
			}
			for i, r := range rows {
				if r["class"] != submission.name || r["launch"] != route || (submission.method != "" && r["method"] != submission.method) {
					continue
				}
				method := r["method"]
				t.Logf("NATIVE %s.%s %s launch internal/apextest/%s/org.tsv:%d %s %s", submission.name, method, route, dir, i+2, r["route"], r["api"])
				c, ok := actual[method]
				if !ok || r["api"] != api || r["route"] != "isTest" {
					t.Fatalf("unexpected native case at line %d", i+2)
				}
				message, stack := "", "<null>"
				if c.Problem != nil {
					message = c.Problem.Type + ": " + c.Problem.Message
					stack = strings.ReplaceAll(c.Problem.ApexStackTrace, "\n", " | ")
				}
				if !strings.EqualFold(string(c.Status), r["outcome"]) || message != r["message"] || stack != r["stack_trace"] {
					t.Errorf("%s: got %s %q %q; want %s %q %q", method, c.Status, message, stack, r["outcome"], r["message"], r["stack_trace"])
				}
				delete(actual, method)
			}
			if len(actual) != 0 {
				t.Errorf("native rows missing for %v", actual)
			}
		})
	}
}
