package apextest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/vm"
)

// Replays the captured Case after-save routes.
func TestProcessBuilderReviewAfterCaseAnonymousNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/process_builder_review_aftercase"
	rows, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
		t.Fatal(err)
	}
	indexForAPI := processBuilderCaseIndex(t, root, "FernCaseCases", "")
	loaded, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	errorID := regexp.MustCompile(`Error ID: [0-9]+`)
	seen := 0
	for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			t.Fatalf("malformed row %q", line)
		}
		api, route, name, want := fields[0], fields[1], fields[2], fields[3]
		if route != "anonymous" {
			continue
		}
		seen++
		t.Run(api+"/"+name, func(t *testing.T) {
			index, class := indexForAPI(t, api)
			org := orgFromIndex(index)
			if err := applyConfiguredTestPermissions(&org, loaded); err != nil {
				t.Fatal(err)
			}
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			triggers, triggerErrors := compileProjectTriggers(index)
			if len(triggerErrors) > 0 {
				t.Fatal(triggerErrors)
			}
			for _, trigger := range triggers {
				if err := runner.base.RegisterTrigger(trigger); err != nil {
					t.Fatal(err)
				}
			}
			program, err := vm.CompileAnonymousWithOptions("System.debug('FERNROW' + "+class+"."+name+"());", vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := runner.execute(program)
			if err != nil {
				t.Fatal(err)
			}
			got := ""
			for _, debug := range result.Debug {
				if observed, found := strings.CutPrefix(debug, "FERNROW"); found {
					got = observed
				}
			}
			if got = errorID.ReplaceAllString(got, "Error ID: X"); got != want {
				t.Errorf("\n got  %s\n want %s", got, want)
			}
		})
	}
	if seen == 0 {
		t.Fatal("no anonymous rows")
	}
}

// Named tests replay the same source and rows through the project test runner.
func TestProcessBuilderReviewAfterCaseNamedNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/process_builder_review_aftercase"
	rows, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
		t.Fatal(err)
	}
	indexForAPI := processBuilderCaseIndex(t, root, "FernCaseCases", "Test")
	count := 0
	for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			t.Fatalf("bad row %q", line)
		}
		api, route, name, want := fields[0], fields[1], fields[2], fields[3]
		if route != "istest" {
			continue
		}
		count++
		t.Run(api+"/"+name, func(t *testing.T) {
			index, class := indexForAPI(t, api)
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: name, NoDiskCache: true, Parallelism: 1})
			n := 0
			const marker = "Expected: SENTINEL, Actual: "
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					n++
					if c.Problem == nil || !strings.Contains(c.Problem.Message, marker) {
						t.Errorf("missing sentinel: %+v", c.Problem)
						continue
					}
					got := strings.TrimSpace(strings.SplitN(c.Problem.Message, marker, 2)[1])
					if got != want {
						t.Errorf("got %s; want %s", got, want)
					}
				}
			}
			if n != 1 {
				t.Fatalf("ran %d cases", n)
			}

		})
	}
	if count != 76 {
		t.Fatalf("got %d rows", count)
	}
}

// Chunk 04 observes the same field-access failure at API 67.0 and 68.0
// when the Case permission set is present but has not been assigned.
func TestProcessBuilderReviewAfterCaseWithoutFieldGrant(t *testing.T) {
	const fixture = "testdata/conformance/process_builder_review_aftercase/project"
	const message = "Operation failed due to fields being inaccessible on Sobject Case, check errors on Exception or Result!"
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyTree(t, fixture, root, api)
			if err := os.Remove(filepath.Join(root, "glade.yml")); err != nil {
				t.Fatal(err)
			}
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{"FernCaseCases67Test"}, SelectedMethod: "nullemail", NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatal("expected one named Case observation")
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || problem.Type != "System.DmlException" || problem.ResultMessage() != message {
				t.Fatalf("expected native Case field-access error, got %+v", problem)
			}
		})
	}
}
