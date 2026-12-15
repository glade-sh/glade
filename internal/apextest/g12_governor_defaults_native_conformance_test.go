package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestG12GovernorDefaultsNativeConformance(t *testing.T) {
	const root = "testdata/conformance"
	readTSV := func(name string) [][]string {
		t.Helper()
		file, err := os.Open(filepath.Join(root, "g12_governor_defaults", name))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		reader := csv.NewReader(file)
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows[1:]
	}

	sources := make(map[string]string)
	cases := make(map[string]bool)
	for _, row := range readTSV("cases.tsv") {
		cases[row[0]+"."+row[1]] = true
		for _, source := range strings.Split(row[2], ",") {
			name := strings.TrimSuffix(filepath.Base(source), ".cls")
			if _, loaded := sources[name]; loaded {
				continue
			}
			content, err := os.ReadFile(filepath.Join(root, source))
			if err != nil {
				t.Fatal(err)
			}
			sources[name] = string(content)
		}
	}

	rows := readTSV("org.tsv")
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			index := flowRefsIndex(t, api, sources, nil)
			heapIndex := flowRefsIndex(t, api, sources, nil)
			writeFile(t, filepath.Join(heapIndex.Project.Root, "glade.yml"), "test:\n  heapBaselineBytes: 990\n")
			check := func(t *testing.T, class, method string, mode vm.LimitMode) testreport.Case {
				t.Helper()
				caseIndex := index
				if class == "HeapLimitThrowTest" {
					caseIndex = heapIndex
				}
				report := Run(caseIndex, Options{
					SelectedClasses: []string{class}, SelectedMethod: method,
					NoDiskCache: true, Parallelism: 1, LimitMode: mode,
				})
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
					t.Fatalf("expected one test case, got %+v", report)
				}
				return report.Suites[0].Cases[0]
			}
			seen := 0
			for _, row := range rows {
				if row[0] != api {
					continue
				}
				class, method, want := row[1], row[2], row[4]
				name := class + "." + method
				if !cases[name] {
					t.Fatalf("unknown native test %s", name)
				}
				seen++
				t.Run(name, func(t *testing.T) {
					result := check(t, class, method, "")
					if result.Status != testreport.StatusFail || result.Problem == nil {
						t.Fatalf("want native result %q, got %+v", want, result)
					}
					got := result.Problem.Type + ": " + result.Problem.Message
					if row[3] == "success" && result.Problem.Type == "System.AssertException" {
						got = strings.TrimPrefix(result.Problem.Message, "Assertion Failed: ")
					}
					if got != want {
						t.Errorf("native %q, Glade %q", want, got)
					}
				})
			}
			if seen != len(cases) {
				t.Fatalf("API %s has %d native rows, want %d", api, seen, len(cases))
			}
			t.Run("Permissive", func(t *testing.T) {
				exhausted := check(t, "GovernorEdgeProbeTest", "Q101", vm.LimitModePermissive)
				if exhausted.Problem == nil || exhausted.Problem.Type != "System.AssertException" ||
					exhausted.Problem.Message != "Assertion Failed: EDGE|101|0|0|0" {
					t.Fatalf("permissive mode did not reach the assertion: %+v", exhausted.Problem)
				}
				setup := check(t, "SetupLimitFail", "first", vm.LimitModePermissive)
				if setup.Status != testreport.StatusPass {
					t.Fatalf("permissive setup did not let the test run: %+v", setup)
				}
			})
		})
	}
}

func TestApexTestRunsWithExplicitPermissiveLimits(t *testing.T) {
	const source = `@IsTest private class PermissiveGovernorTest {
		@IsTest static void queryPastLimit() {
			for (Integer i = 0; i < 101; i++) {
				List<Contact> rows = [SELECT Id FROM Contact LIMIT 1];
			}
			System.assertEquals(101, Limits.getQueries());
		}
	}`
	index := flowRefsIndex(t, "67.0", map[string]string{"PermissiveGovernorTest": source}, nil)
	report := Run(index, Options{NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModePermissive})
	if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
		t.Fatalf("expected one test case, got %+v", report.Summary())
	}
	if result := report.Suites[0].Cases[0]; result.Status != testreport.StatusPass {
		t.Fatalf("permissive limit mode blocked the 101st query: %+v", result)
	}
}

func TestApexTestRunsDefaultToStrict(t *testing.T) {
	const source = `@IsTest private class StrictGovernorDefaultTest {
		@IsTest static void queryPastLimit() {
			for (Integer i = 0; i < 101; i++) {
				List<Contact> rows = [SELECT Id FROM Contact LIMIT 1];
			}
			System.assertEquals(101, Limits.getQueries());
		}
	}`
	index := flowRefsIndex(t, "67.0", map[string]string{"StrictGovernorDefaultTest": source}, nil)
	report := Run(index, Options{NoDiskCache: true, Parallelism: 1})
	if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
		t.Fatalf("expected one test case, got %+v", report.Summary())
	}
	result := report.Suites[0].Cases[0]
	if result.Status != testreport.StatusFail || result.Problem == nil {
		t.Fatalf("default limit mode allowed the 101st query: %+v", result)
	}
	if got, want := result.Problem.Type+": "+result.Problem.Message, "System.LimitException: Too many SOQL queries: 101"; got != want {
		t.Fatalf("default limit mode reported %q, want %q", got, want)
	}
}

func TestG12GovernorNeighbor(t *testing.T) {
	const source = `@IsTest private class GovernorNeighborTest {
		@IsTest static void observe() {
			List<Contact> outerRows = [SELECT Id FROM Contact LIMIT 1];
			Test.startTest();
			System.assertEquals(0, Limits.getQueries());
			insert new Contact(LastName = 'Neighbor');
			List<Contact> innerRows = [SELECT Id FROM Contact WHERE LastName = 'Neighbor'];
			System.assertEquals(1, innerRows.size());
			Test.stopTest();
			System.assertEquals(1, Limits.getQueries());
			System.assertEquals(0, Limits.getDmlStatements());
		}
	}`
	index := flowRefsIndex(t, "68.0", map[string]string{"GovernorNeighborTest": source}, nil)
	report := Run(index, Options{NoDiskCache: true, Parallelism: 1})
	if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 || report.Suites[0].Cases[0].Status != testreport.StatusPass {
		t.Fatalf("expected one passing neighbor, got %+v", report)
	}

	org := orgFromIndex(index)
	machine := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org}).newMachine()
	program, err := vm.CompileAnonymousWithOptions(
		"for (Integer i = 0; i < 101; i++) { List<Contact> rows = [SELECT Id FROM Contact LIMIT 1]; }",
		vm.CompileOptions{APIVersion: "68.0"},
	)
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	if err != nil || result.Limits.Queries != 101 {
		t.Fatalf("anonymous permissive execution: queries=%d, err=%v", result.Limits.Queries, err)
	}
	t.Logf("test passed with restored counters, anonymous queries=%d", result.Limits.Queries)
}
