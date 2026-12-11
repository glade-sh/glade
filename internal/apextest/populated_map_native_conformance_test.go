package apextest

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestPopulatedMapNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/populated_map/"
	type mapCapture struct {
		API, Route, ID, ClassName, Method, Source, SourceSHA256, Outcome string
		Expected                                                         json.RawMessage
	}
	var data struct {
		Classes map[string]string
		Rows    []mapCapture
	}
	raw, err := os.ReadFile(dir + "cases.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	native, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Rows) != 36 || len(data.Classes) != 2 {
		t.Fatal("incomplete populated-map mutation observations")
	}
	apis := []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"}
	templates := map[string]mapCapture{}
	for _, row := range data.Rows {
		if row.API == "62.0" {
			templates[row.Route+"/"+row.ID] = row
		}
	}
	for _, line := range strings.Split(strings.TrimSpace(string(native)), "\n")[1:] {
		fields := strings.SplitN(line, "\t", 6)
		if len(fields) != 6 || !slices.Contains(apis, fields[0]) {
			t.Fatalf("invalid native map row %q", line)
		}
		api := fields[0]
		if api == "62.0" || api == "67.0" {
			continue
		}
		row, ok := templates[fields[1]+"/"+fields[2]]
		if !ok {
			t.Fatalf("missing source for native map row %q", line)
		}
		row.API, row.Outcome, row.Expected, row.SourceSHA256 = api, fields[3], json.RawMessage(fields[4]), fields[5]
		if row.Route == "isTest" {
			name := "PopulatedMapProbe" + strings.TrimSuffix(api, ".0")
			data.Classes[name] = strings.ReplaceAll(data.Classes[row.ClassName], row.ClassName, name)
			row.ClassName = name
		}
		data.Rows = append(data.Rows, row)
	}
	if len(data.Rows) != 18*len(apis) {
		t.Fatalf("incomplete map API matrix: got %d rows", len(data.Rows))
	}
	seen := map[string]bool{}
	for _, row := range data.Rows {
		t.Run(row.API+"/"+row.Route+"/"+row.ID, func(t *testing.T) {
			key := row.API + "/" + row.Route + "/" + row.ID
			if seen[key] || !slices.Contains(apis, row.API) {
				t.Fatal("duplicate or uncaptured map cell")
			}
			seen[key] = true
			source := row.Source
			classes := map[string]string{}
			if row.Route == "isTest" {
				source = data.Classes[row.ClassName]
				classes[row.ClassName] = source
			} else if row.Route != "anonymous" {
				t.Fatal("uncaptured map route")
			}
			sum := sha256.Sum256([]byte(source))
			if source == "" || hex.EncodeToString(sum[:]) != row.SourceSHA256 {
				t.Fatal("captured map source changed")
			}
			var want any
			if err := json.Unmarshal(row.Expected, &want); err != nil {
				t.Fatal(err)
			}
			bound := false
			for _, line := range strings.Split(string(native), "\n") {
				fields := strings.SplitN(line, "\t", 6)
				if len(fields) != 6 || fields[0] != row.API || fields[1] != row.Route || fields[2] != row.ID || fields[3] != row.Outcome || fields[5] != row.SourceSHA256 {
					continue
				}
				var answer any
				bound = json.Unmarshal([]byte(fields[4]), &answer) == nil && reflect.DeepEqual(answer, want)
			}
			if !bound {
				t.Fatal("map observation missing from native rows")
			}
			index := nativeBoundaryIndex(t, row.API, classes, nil)
			analysis := sema.Analyze(index)
			if row.Route == "anonymous" {
				analysis = sema.AnalyzeAnonymous(index, source, row.API)
			}
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native compiled; Glade diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			marker := "MAP|" + row.ID + "|"
			var payload, failure string
			if row.Route == "isTest" {
				run := Run(index, Options{SelectedClasses: []string{row.ClassName}, SelectedMethod: row.Method, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("missing native assertion/fatal transport: %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				if _, value, found := strings.Cut(problem.Message, marker); found {
					payload = value
				} else {
					failure = problem.Type + ": " + problem.Message
				}
			} else {
				local := source
				if row.Outcome == "observation" {
					local = strings.Replace(local, "System.assert(false,", "System.debug(", 1)
				}
				program, err := vm.CompileAnonymousWithOptions(local, vm.CompileOptions{APIVersion: row.API})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				result, err := runner.execute(program)
				if err != nil {
					failure = err.Error()
				}
				for _, line := range result.Debug {
					if strings.HasPrefix(line, marker) {
						payload = strings.TrimPrefix(line, marker)
					}
				}
			}
			if row.Outcome == "fatal" {
				if failure == "" || !strings.Contains(failure, fmt.Sprint(want)) || payload != "" {
					t.Fatalf("native fatal=%s; Glade failure=%q observation=%s", row.Expected, failure, payload)
				}
			} else {
				var got any
				if row.Outcome != "observation" || failure != "" || json.Unmarshal([]byte(payload), &got) != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("native=%s; Glade observation=%s failure=%s", row.Expected, payload, failure)
				}
			}
		})
	}
}
