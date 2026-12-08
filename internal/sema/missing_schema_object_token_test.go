package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/schema"
)

func TestMissingSchemaObjectTokenDeployment(t *testing.T) {
	file, err := os.Open("testdata/missing_schema_object_token/org.tsv")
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
	want := make(map[string][]string)
	for _, row := range rows[1:] {
		want[row[0]] = append(want[row[0]], strings.Join(row[1:5], "\t"))
	}
	files := map[string]string{}
	for _, name := range []string{"RtInst62Test.cls", "RtInst67Test.cls"} {
		content, err := os.ReadFile(filepath.Join("../apextest/testdata/conformance/record_type_installed/project/force-app/main/default/classes", name))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(content)
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			if len(want[api]) != len(files) {
				t.Fatal("incomplete native deployment rows")
			}
			var got []string
			for _, item := range analyzeDeclarationProjectWithAPIVersion(t, files, api).Diagnostics {
				if item.Severity != diagnostic.Error {
					continue
				}
				if !item.HasNativeTokenRange || item.Range == nil {
					t.Fatalf("missing native location for %v", item)
				}
				pos := item.Range.Start
				component := strings.TrimSuffix(filepath.Base(item.File), ".cls")
				got = append(got, fmt.Sprintf("%s\t%d\t%d\t%s", component, pos.Line, pos.Column, item.NativeMessage))
			}
			slices.Sort(got)
			slices.Sort(want[api])
			if !slices.Equal(got, want[api]) {
				t.Fatalf("got %v, want %v", got, want[api])
			}
		})
	}
	t.Run("declared object", func(t *testing.T) {
		source := "public class QueryProbe { public static Schema.DescribeSObjectResult describe() { return Schema.SObjectType.warehouse__Parcel__c; } }"
		result := analyzeQueryProbe(t, source, schema.Schema{Objects: []schema.Object{{Name: "warehouse__Parcel__c"}}})
		for _, item := range result.Diagnostics {
			if item.Severity == diagnostic.Error {
				t.Fatalf("declared object token: %v", item)
			}
		}
	})
	t.Run("project Schema class", func(t *testing.T) {
		for _, name := range []string{"Schema", "schema", "SCHEMA"} {
			t.Run(name, func(t *testing.T) {
				files := map[string]string{
					"Schema.cls": "public class Schema { public static Account SObjectType; }",
					"Probe.cls":  "public class Probe { public static Object observe() { return " + name + ".SObjectType.ShadowValue__c; } }",
				}
				for _, item := range analyzeDeclarationProjectWithAPIVersion(t, files, "67.0").Diagnostics {
					if item.Severity == diagnostic.Error {
						t.Errorf("project Schema class: %v", item)
					}
				}
			})
		}
	})
}
