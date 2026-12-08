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
	matchedSaved, matchedAnonymous := 0, 0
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
		if row[0] != "AccessTest" {
			continue
		}
		matchedSaved++
		t.Run("istest/"+row[1], func(t *testing.T) {
			if row[2] != "istest" || row[3] != "false" || row[4] != "false" || row[6] != row[1] {
				t.Fatalf("unexpected native row: %v", row)
			}
			class, want, ok := strings.Cut(row[5], ": ")
			if !ok || class != "AccessChild" {
				t.Fatalf("unexpected native diagnostic: %q", row[5])
			}
			root := t.TempDir()
			api := row[1]
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			for _, name := range []string{"AccessBase", "AccessChild", "AccessTest"} {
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
	if matchedSaved != 5 || matchedAnonymous != 5 {
		t.Fatalf("expected five protected override rows per route, got %d istest and %d anonymous", matchedSaved, matchedAnonymous)
	}
}
