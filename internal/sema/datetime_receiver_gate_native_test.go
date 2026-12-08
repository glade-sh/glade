package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestDatetimeReceiverGateNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_datetime_receiver"
	table := filepath.Join(fixture, "org.tsv")
	file, err := os.Open(table)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 8
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	for i, row := range rows[1:] {
		id, api, route := row[0], row[1], row[2]
		key := id + "/" + api + "/" + route
		if seen[key] {
			t.Fatalf("duplicate row %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			t.Logf("NATIVE %s %s:%d %s %s", id, table, i+2, route, api)
			path := filepath.Join(fixture, row[3])
			var result Result
			switch route {
			case "anonymous":
				body, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				result = AnalyzeAnonymous(typesys.Index{}, string(body), api)
			case "named", "istest":
				index := typesys.Build(project.Project{Root: fixture, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
				if index.HasErrors() {
					t.Fatalf("index diagnostics: %+v", index.Diagnostics)
				}
				result = Analyze(index)
			default:
				t.Fatalf("invalid route %q", route)
			}
			var failures []diagnostic.Diagnostic
			for _, d := range result.Diagnostics {
				if d.Severity == diagnostic.Error {
					failures = append(failures, d)
				}
			}
			switch row[4] {
			case "true":
				if len(failures) != 0 || row[5] != "" || row[6] != "" || row[7] != "" {
					t.Fatalf("invalid acceptance or unexpected diagnostics: row=%v got=%+v", row, failures)
				}
			case "false":
				if len(failures) != 1 || !failures[0].HasNativeTokenRange || failures[0].Range == nil {
					t.Fatalf("expected one diagnostic with a native token range: row=%v got=%+v", row, failures)
				}
				d := failures[0]
				at := d.Range.Start
				if width := d.Range.End.Offset - at.Offset; width != len("addDays") {
					t.Fatalf("native addDays token range has width %d", width)
				}
				if d.NativeMessage != row[5] || strconv.Itoa(at.Line) != row[6] || strconv.Itoa(at.Column) != row[7] {
					t.Fatalf("want %s at %s:%s, got %q at %d:%d", row[5], row[6], row[7], d.NativeMessage, at.Line, at.Column)
				}
			default:
				t.Fatalf("invalid compiled value %q", row[4])
			}
		})
	}
	for api := 50; api <= 68; api++ {
		for _, id := range []string{"first_datetime", "first_object", "standalone_object"} {
			for _, route := range []string{"anonymous", "named", "istest"} {
				key := fmt.Sprintf("%s/%d.0/%s", id, api, route)
				if !seen[key] {
					t.Fatalf("missing native observation %s", key)
				}
			}
		}
	}
}
