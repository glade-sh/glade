package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestEnumMapAndCustomDeclarationDiagnosticsNative(t *testing.T) {
	for _, topic := range []struct {
		name      string
		caseCount int
		enum      bool
	}{
		{"g2p_enum_map_key_types", 6, true},
		{"g2p_inferred_custom_declaration", 10, false},
	} {
		dir := filepath.Join("../apextest/testdata/conformance", topic.name)
		table := filepath.Join(dir, "org.tsv")
		file, err := os.Open(table)
		if err != nil {
			t.Fatal(err)
		}
		reader := csv.NewReader(file)
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		file.Close()
		if err != nil || len(rows) != 1+19*topic.caseCount {
			t.Fatalf("%s returned %d rows, err=%v", table, len(rows), err)
		}
		for i, row := range rows[1:] {
			api, route, file := row[1], row[2], row[3]
			t.Run(topic.name+"/"+api+"/"+file, func(t *testing.T) {
				body, err := os.ReadFile(filepath.Join(dir, file))
				if err != nil {
					t.Fatal(err)
				}
				p := project.Project{Root: t.TempDir(), SourceAPIVersion: api}
				if topic.enum {
					p.ApexFiles = []string{filepath.Join(dir, "EmPalette.cls")}
				}
				if route != "anonymous" {
					p.ApexFiles = append(p.ApexFiles, filepath.Join(dir, file))
				}
				index := typesys.Build(p, schema.Schema{})
				if index.HasErrors() {
					t.Fatal(index.Diagnostics)
				}
				var result Result
				if route == "anonymous" {
					result = AnalyzeAnonymous(index, string(body), api)
				} else {
					result = Analyze(index)
				}
				compiled, err := strconv.ParseBool(row[4])
				if err != nil || row[4] != row[5] {
					t.Fatalf("unexpected native compile or execution status %q %q", row[4], row[5])
				}
				citation := fmt.Sprintf("NATIVE %s %s:%d %s %s", strings.TrimSuffix(file, filepath.Ext(file)), table, i+2, route, api)
				t.Log(citation)
				for _, d := range result.Diagnostics {
					if d.Severity != diagnostic.Error {
						continue
					}
					if compiled {
						t.Fatalf("%s: unexpected error %+v", citation, d)
					}
					location := row[7] + ":" + row[8]
					if d.NativeMessage != row[6] || d.Range == nil || fmt.Sprintf("%d:%d", d.Range.Start.Line, d.Range.Start.Column) != location {
						t.Fatalf("%s: got %+v at %+v, want %q at %s", citation, d, d.Range, row[6], location)
					}
					if !d.HasNativeTokenRange || (route == "anonymous" && d.Message != d.NativeMessage) {
						t.Fatalf("%s: execution or compilation would omit native message or location: %+v", citation, d)
					}
					return
				}
				if !compiled {
					t.Fatalf("%s: accepted, want %q at %s:%s", citation, row[6], row[7], row[8])
				}
			})
		}
	}
}
