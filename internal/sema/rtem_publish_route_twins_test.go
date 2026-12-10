package sema

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/typesys"
)

// Captured deployment results cover named and @IsTest declarations. Repeated
// analysis exercises the same compiled index after the first analysis.
func TestRTEMPublishRouteTwinsNative(t *testing.T) {
	const dir = "testdata/rtem_publish_route_twins"
	raw, err := os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	type capture struct {
		API, Route, Case, Source, Message string
		Compiled                          bool
	}
	var rows []capture
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 42 {
		t.Fatalf("expected 42 native rows, got %d", len(rows))
	}
	sources := make(map[[2]string]string)
	original := make(map[[3]string]capture)
	for _, row := range rows {
		sources[[2]string{row.Route, row.Case}] = row.Source
		original[[3]string{row.API, row.Route, row.Case}] = row
	}
	for _, row := range testutil.ReadCaptureTSV(t, filepath.Join(dir, "org.tsv"))[1:] {
		api, route, name, observation := row[0], row[1], row[2], row[4]
		compiled, err := strconv.ParseBool(row[3])
		if err != nil {
			t.Fatalf("invalid native compile status: %v", row)
		}
		key := [3]string{api, route, name}
		if saved, ok := original[key]; ok {
			if compiled != saved.Compiled || !compiled && observation != saved.Message {
				t.Fatalf("native capture disagrees with the original observation: %v", row)
			}
			delete(original, key)
			continue
		}
		source, ok := sources[[2]string{route, name}]
		if !ok {
			t.Fatalf("missing source for native row: %v", row)
		}
		rows = append(rows, capture{api, route, name, source, observation, compiled})
	}
	if len(original) != 0 {
		t.Fatalf("missing %d original observations from org.tsv", len(original))
	}
	for _, row := range rows {
		t.Run(row.API+"/"+row.Route+"/"+row.Case, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "Probe.cls")
			source := "public class Probe { public static void run() { " + row.Source + " } }"
			if row.Route == "istest" {
				source = "@IsTest private class Probe { @IsTest static void run() { " + row.Source + " } }"
			}
			writeSemaFile(t, path, source)
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: row.API, ApexFiles: []string{path}}, schema.Schema{})
			for _, pass := range []string{"fresh", "warm"} {
				result := Analyze(index)
				if got := !index.HasErrors() && !result.HasErrors(); got != row.Compiled {
					t.Errorf("%s native compiled=%v (%s); Glade compiled=%v: index=%v sema=%v", pass, row.Compiled, row.Message, got, index.Diagnostics, result.Diagnostics)
				}
				if row.API == "50.0" {
					var got []string
					for _, item := range index.Diagnostics {
						got = append(got, item.Message)
					}
					for _, item := range result.Diagnostics {
						got = append(got, item.Message)
					}
					want := strings.Split(row.Message, "; ")
					if !slices.Equal(got, want) {
						t.Errorf("%s native diagnostics %q, got %q", pass, want, got)
					}
				}
			}
		})
	}
}

// The anonymous account rows use the same scalar call as the saved source
// twins, with the publish identifier at column 10.
func TestScalarEventPublishDiagnosticLocation(t *testing.T) {
	const source = "EventBus.publish(new Account());"
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			got := AnalyzeAnonymous(typesys.Index{}, source, api).Diagnostics
			if len(got) != 1 || got[0].NativeMessage != "Argument must be a Platform Event sObject type." {
				t.Fatalf("expected the native publish diagnostic, got %v", got)
			}
			d := got[0]
			if d.Range == nil || d.Range.Start.Line != 1 || d.Range.Start.Column != 10 || !d.HasNativeTokenRange {
				t.Fatalf("expected the publish diagnostic at 1:10, got range %+v (native=%t)", d.Range, d.HasNativeTokenRange)
			}
		})
	}
}
