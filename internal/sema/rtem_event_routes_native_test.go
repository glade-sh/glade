package sema

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

type rtemEventRoute struct {
	API, Route, Case, Source, Message string
	Compiled                          bool
}

func TestRTEMEventRoutesNative(t *testing.T) {
	data, err := os.ReadFile("testdata/rtem_event_routes/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []rtemEventRoute
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	sources := make(map[string]string)
	existing := make(map[string]bool)
	for _, row := range rows {
		sources[row.Route+"/"+row.Case] = row.Source
		existing[row.API+"/"+row.Route+"/"+row.Case] = true
	}
	file, err := os.Open("testdata/rtem_event_routes/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	captured, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(captured) == 0 || !slices.Equal(captured[0], []string{"api", "route", "case", "compiled", "observation"}) {
		t.Fatal("invalid native RTEM capture header")
	}
	for _, record := range captured[1:] {
		api, route, id := record[0], record[1], record[2]
		if existing[api+"/"+route+"/"+id] {
			continue
		}
		source, ok := sources[route+"/"+id]
		compiled, err := strconv.ParseBool(record[3])
		if !ok || err != nil {
			t.Fatalf("invalid native RTEM row: %v", record)
		}
		rows = append(rows, rtemEventRoute{
			API: api, Route: route, Case: id, Source: source, Message: record[4], Compiled: compiled,
		})
	}
	for _, row := range rows {
		t.Run(row.API+"/"+row.Route+"/"+row.Case, func(t *testing.T) {
			root := t.TempDir()
			var files []string
			if row.Route == "named" {
				path := filepath.Join(root, "Probe.cls")
				writeSemaFile(t, path, "public class Probe { public static void run() { "+row.Source+" } }")
				files = append(files, path)
			}
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: row.API, ApexFiles: files}, schema.Schema{})
			result := Analyze(index)
			if row.Route == "anonymous" {
				result = AnalyzeAnonymous(index, row.Source, row.API)
			}
			oldFileEvent := row.API >= "50.0" && row.API <= "56.0" &&
				(slices.Contains([]string{"file_action", "file_date", "file_store_action", "publish_file"}, row.Case))
			if row.Route == "named" && (oldFileEvent || row.Case == "publish_report") {
				want := strings.Split(row.Message, "; ")
				var got []string
				for _, d := range result.Diagnostics {
					got = append(got, d.Message)
				}
				if !oldFileEvent {
					slices.Sort(want)
					slices.Sort(got)
				}
				if !slices.Equal(got, want) {
					t.Errorf("native diagnostics %q, got %q", want, got)
				}
			}
			fileAction57 := row.API == "57.0" && (row.Case == "file_action" || row.Case == "file_store_action")
			if row.Route == "anonymous" && (fileAction57 || row.Case == "publish_report" || row.Case == "publish_file") {
				if len(result.Diagnostics) != 1 || result.Diagnostics[0].Range == nil {
					t.Fatalf("expected one located error, got %v", result.Diagnostics)
				}
				d := result.Diagnostics[0]
				message := d.Message
				if d.NativeMessage != "" {
					message = d.NativeMessage
				}
				got := fmt.Sprintf("Compilation failed at Line %d column %d with the error:  %s", d.Range.Start.Line, d.Range.Start.Column, message)
				if got != row.Message {
					t.Errorf("native %q, got %q", row.Message, got)
				}
			}
			if got := !index.HasErrors() && !result.HasErrors(); got != row.Compiled {
				t.Fatalf("native compiled=%v (%s); Glade compiled=%v: index=%v sema=%v", row.Compiled, row.Message, got, index.Diagnostics, result.Diagnostics)
			}
		})
	}
}
