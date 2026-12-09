package sema

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestSavedCustomObjectDescribeDiagnostics(t *testing.T) {
	const dir = "testdata/schema_describe_custom_object"
	root := t.TempDir()
	var files []string
	for _, row := range readQualifiedReceiverTSV(t, dir+"/cases.tsv", 2)[1:] {
		body, err := os.ReadFile(filepath.Join(dir, row[1]))
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(root, row[0]+".cls")
		writeSemaFile(t, file, string(body))
		files = append(files, file)
	}
	rows := readQualifiedReceiverTSV(t, dir+"/org.tsv", 6)[1:]
	for v := 50; v <= 68; v++ {
		api := fmt.Sprintf("%d.0", v)
		t.Run(api, func(t *testing.T) {
			proj := project.Project{Root: root, SourceAPIVersion: api, ApexFiles: files}
			org := schema.Schema{Objects: []schema.Object{{Name: "OrchardGate__c"}}}
			result := Analyze(typesys.Build(proj, org))
			want := map[string][]string{}
			reported := map[string]bool{}
			for _, row := range rows {
				if row[0] == api {
					reported[row[1]+".cls"] = true
					if row[2] == "Failed" {
						want[row[1]+".cls"] = append(want[row[1]+".cls"], row[3]+":"+row[4]+" "+row[5])
					}
				}
			}
			if len(reported) != len(files) {
				t.Fatalf("deployment covers %d components, want %d", len(reported), len(files))
			}
			for _, file := range files {
				if !reported[filepath.Base(file)] {
					t.Fatalf("no deployment result for %s", filepath.Base(file))
				}
			}
			got := map[string][]string{}
			for _, d := range result.Diagnostics {
				if d.Severity != diagnostic.Error {
					continue
				}
				if d.Range == nil || !d.HasNativeTokenRange {
					t.Fatalf("missing native location: %+v", d)
				}
				file := filepath.Base(d.File)
				got[file] = append(got[file], fmt.Sprintf("%d:%d %s", d.Range.Start.Line, d.Range.Start.Column, d.NativeMessage))
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("component diagnostics: got %v, want %v", got, want)
			}
		})
	}
}

func TestSynthesizedDescribeReadsKeepWriteDiagnostics(t *testing.T) {
	const source = "public class Probe { void run() { Schema.SObjectType.First__c += 1; Schema.SObjectType.Second__c++; } }"
	if result := analyzeScopeProject(t, source); hasDiagnosticCode(result.Diagnostics, "GLADESEMA013") {
		t.Fatalf("synthesized read reported a missing variable: %v", result.Diagnostics)
	}
}
