package sema_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestCase377TriggerTokenNative(t *testing.T) {
	checkCase377TriggerTokens(t, "testdata/case377_trigger_token/org.tsv")
}

func checkCase377TriggerTokens(t *testing.T, path string) {
	t.Helper()
	objects := map[string]string{
		"field_service_token": "FieldServiceMobileExtension",
		"account_boundary":    "Account",
		"unknown_object":      "Case377Missing",
	}
	seen := map[string]bool{}
	rows := testutil.ReadCaptureTSV(t, path)
	if len(rows) != 1+19*len(objects) || strings.Join(rows[0], ",") != "source_api,route,case_id,outcome,observation" {
		t.Fatalf("%s: invalid trigger capture", path)
	}
	for _, row := range rows[1:] {
		api, caseID, status, observation := row[0], row[2], row[3], row[4]
		object, ok := objects[caseID]
		key := api + "/" + caseID
		if !ok || row[1] != "trigger" || seen[key] {
			t.Fatalf("%s: unexpected row %v", path, row)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			if caseID != "unknown_object" && (status != "PASS" || !strings.HasSuffix(observation, " returned "+object)) {
				t.Fatalf("%s: unexpected positive control %v", path, row)
			}
			root := t.TempDir()
			triggerPath := filepath.Join(root, "Case377Probe.trigger")
			trigger := fmt.Sprintf(`trigger Case377Probe on Account (before insert) {
				Schema.SObjectType token = %s.SObjectType;
				System.assertEquals('%s', token.getDescribe().getName());
			}`, object, object)
			if err := os.WriteFile(triggerPath, []byte(trigger), 0600); err != nil {
				t.Fatal(err)
			}
			p := project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{triggerPath}}
			if caseID == "unknown_object" {
				if status != "COMPILE_ERROR" || observation != "Variable does not exist: "+object {
					t.Fatalf("unexpected negative control in %s: %v", path, row)
				}
				result := sema.Analyze(typesys.Build(p, schema.Schema{}))
				for _, d := range result.Diagnostics {
					if d.NativeMessage == observation && d.Severity == diagnostic.Error {
						return
					}
				}
				t.Fatalf("want native error %q, got %v", observation, result.Diagnostics)
			}
			classPath := filepath.Join(root, "Case377Test.cls")
			const class = `@IsTest private class Case377Test {
				@IsTest static void probe() { insert new Account(Name='Case377'); }
			}`
			if err := os.WriteFile(classPath, []byte(class), 0600); err != nil {
				t.Fatal(err)
			}
			p.ApexFiles = append(p.ApexFiles, classPath)
			index := typesys.Build(p, schema.Schema{})
			if result := sema.Analyze(index); result.HasErrors() {
				t.Fatalf("native row %v, diagnostics %v", row, result.Diagnostics)
			}
			run := apextest.Run(index, apextest.Options{SelectedClasses: []string{"Case377Test"}, NoDiskCache: true, CodeCoverage: true})
			if run.Summary().Passed != 1 || run.Coverage == nil || len(run.Coverage.Components) != 1 || run.Coverage.Components[0].Name != "Case377Probe" || run.Coverage.Components[0].TotalCovered == 0 {
				t.Fatalf("native row %v, Glade %v", row, run)
			}
		})
	}
	for version := 50; version <= 68; version++ {
		for caseID := range objects {
			key := fmt.Sprintf("%d.0/%s", version, caseID)
			if !seen[key] {
				t.Errorf("missing %s in %s", key, path)
			}
		}
	}
}
