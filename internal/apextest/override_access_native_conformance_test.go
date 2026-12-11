package apextest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestProtectedOverrideAccessNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "apex_access_modifier_boundary")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	matchedSaved, matchedAnonymous, matchedControl := 0, 0, 0
	for _, row := range rows {
		if row[0] == "AccessAnonymous" {
			matchedAnonymous++
			t.Run("anonymous/"+row[1], func(t *testing.T) {
				if row[2] != "anonymous" || row[3] != "false" || row[4] != "false" {
					t.Fatalf("unexpected native row: %v", row)
				}
				source, err := os.ReadFile(filepath.Join(dir, "source", "AccessAnonymous.apex"))
				if err != nil {
					t.Fatal(err)
				}
				prepared, err := PrepareAnonymousSource(string(source), typesys.Index{
					Project: typesys.ProjectInfo{SourceAPIVersion: row[1]},
				}, row[1])
				defer prepared.Close()
				var analysisError *AnonymousDeclarationAnalysisError
				if !errors.As(err, &analysisError) || analysisError.Diagnostic.Range == nil {
					t.Fatalf("expected anonymous visibility error with coordinates, got %v", err)
				}
				start := analysisError.Diagnostic.Range.Start
				got := fmt.Sprintf("%d:%d %s", start.Line, start.Column, analysisError.Diagnostic.NativeMessage)
				if got != row[5] {
					t.Fatalf("first compile error = %q, want %q", got, row[5])
				}
			})
			continue
		}
		var classNames []string
		var subtest, compiled, success string
		switch row[0] {
		case "AccessTest":
			matchedSaved++
			classNames = []string{"AccessBase", "AccessChild", "AccessTest"}
			subtest, compiled, success = "istest/"+row[1], "false", "false"
		case "AccessControl":
			matchedControl++
			classNames = []string{"AccessControl"}
			subtest, compiled, success = "istest/control/"+row[1], "true", "Failed"
		default:
			continue
		}
		t.Run(subtest, func(t *testing.T) {
			if row[2] != "istest" || row[3] != compiled || row[4] != success || row[6] != row[1] {
				t.Fatalf("unexpected native row: %v", row)
			}
			root := t.TempDir()
			api := row[1]
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			for _, name := range classNames {
				source, err := os.ReadFile(filepath.Join(dir, "source", name+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				file := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
				writeFile(t, file, string(source))
				writeFile(t, file+"-meta.xml", fmt.Sprintf("<ApexClass><apiVersion>%s</apiVersion><status>Active</status></ApexClass>", api))
			}

			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{row[0]}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one selected test: %+v", run)
			}
			got := run.Suites[0].Cases[0]
			if row[0] == "AccessControl" {
				if got.Status != testreport.StatusFail || got.Problem == nil {
					t.Fatalf("expected the control assertion to fail, got %s (%+v)", got.Status, got.Problem)
				}
				outcome := got.MethodName + "=Fail " + got.Problem.Type + ": " + got.Problem.Message
				if outcome != row[5] {
					t.Fatalf("control outcome = %q, want %q", outcome, row[5])
				}
				return
			}
			class, want, ok := strings.Cut(row[5], ": ")
			if !ok || class != "AccessChild" {
				t.Fatalf("unexpected native diagnostic: %q", row[5])
			}
			if got.Status != testreport.StatusCompileError || got.Problem == nil {
				t.Fatalf("expected a compile error, got %s (%+v)", got.Status, got.Problem)
			}
			if !strings.HasSuffix(got.Problem.Message, "\n Class "+class+" : "+want) {
				t.Fatalf("test compile error = %q, want root reason %q", got.Problem.Message, row[5])
			}
			first, _, _ := strings.Cut(got.Problem.Detail, "\n")
			if !strings.Contains(first, "AccessChild.cls:1:61: ") || !strings.HasSuffix(first, ": "+want) {
				t.Fatalf("first root compile error = %q, want %q", first, row[5])
			}
		})
	}
	if matchedSaved != 19 || matchedAnonymous != 19 || matchedControl != 16 {
		t.Fatalf("expected 19 protected override rows per route and 16 control rows, got %d istest, %d anonymous, and %d control",
			matchedSaved, matchedAnonymous, matchedControl)
	}
}
