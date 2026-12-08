package sema

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestMissingMetadataDeploymentNeighbors(t *testing.T) {
	const fixture = "testdata/saved_child_query_deployment"
	type probe struct {
		api, route, shape string
	}
	want := map[probe][][3]string{}
	for _, row := range readSemaFollowupRows(t, filepath.Join(fixture, "org.tsv"), 6) {
		key := probe{row[0], row[1], row[2]}
		want[key] = append(want[key], [3]string{row[3], row[4], row[5]})
	}
	for _, shape := range []string{"Object", "Child", "QueriedChild"} {
		body, err := os.ReadFile(filepath.Join(fixture, shape+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		for version := 50; version <= 68; version++ {
			api := fmt.Sprintf("%d.0", version)
			for _, route := range []string{"Anonymous", "Class", "Test"} {
				t.Run(shape+"/"+route+"/"+api, func(t *testing.T) {
					key := probe{api, route, shape}
					if len(want[key]) == 0 {
						t.Fatal("missing native probe")
					}
					var result Result
					if route == "Anonymous" {
						result = AnalyzeAnonymous(typesys.Index{}, string(body), api)
					} else {
						name := fmt.Sprintf("Glade095%s%s%d", route, shape, version)
						source := "public class " + name + " {\npublic static void probe() {\n" + string(body) + "}\n}\n"
						if route == "Test" {
							source = "@IsTest private class " + name + " {\n@IsTest static void probe() {\n" + string(body) + "}\n}\n"
						}
						result = analyzeDeclarationProjectWithAPIVersion(t, map[string]string{name + ".cls": source}, api)
					}
					var observed [][3]string
					for _, d := range result.Diagnostics {
						if d.Severity != diagnostic.Error {
							continue
						}
						item := savedChildProblem(d)
						if route == "Anonymous" && d.NativePosition == nil && d.Range != nil {
							item.Column = d.Range.Start.Column
						}
						observed = append(observed, [3]string{strconv.Itoa(item.Line), strconv.Itoa(item.Column), item.Message})
						if route == "Anonymous" {
							// Native execute-anonymous publishes its first compile error.
							break
						}
					}
					if !slices.Equal(observed, want[key]) {
						t.Fatalf("diagnostics = %q, want %q", observed, want[key])
					}
				})
			}
		}
	}
}
