package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunAsMissingUserNativeConformance(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			assertSeededIdentityRunAs(t, api, "fabricatedUserRunAs", "I007", "", "")
		})
	}
}

func assertSeededIdentityRunAs(t *testing.T, api, method, rowID, wantType, assertionPrefix string) {
	t.Helper()
	const fixture = "testdata/conformance/seeded_identity"
	const class = "SeededIdentityProbeTest"
	read := func(name string) string {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	index := flowRefsIndex(t, api, map[string]string{
		"SeededIdentityProbe": read("sources/SeededIdentityProbe.cls"),
		class:                 read("sources/" + class + ".cls"),
	}, nil)
	native := read("native/api" + strings.TrimSuffix(api, ".0") + "/istest/org.tsv")
	var want string
	for _, row := range strings.Split(native, "\n") {
		if payload, found := strings.CutPrefix(row, rowID+"\tistest\t"); found {
			if want != "" || json.Unmarshal([]byte(payload), &want) != nil {
				t.Fatalf("invalid native observation: %s", row)
			}
		}
	}
	if want == "" {
		t.Fatalf("missing native observation %s", rowID)
	}
	run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
		t.Fatalf("expected one failing test for %s: %+v", method, run.Summary())
	}
	problem := run.Suites[0].Cases[0].Problem
	if problem.Type != wantType || problem.Message != assertionPrefix+want {
		t.Fatalf("native (%q) %q; Glade (%q) %q", wantType, assertionPrefix+want, problem.Type, problem.Message)
	}
}
