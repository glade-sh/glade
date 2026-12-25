package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// Replays the native dynamic-bind scope rows (anonymous and @IsTest routes at
// each captured API version) against the shared runner.
func TestDynamicBindScopePathsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/dynamic_bind_scope_paths"
	readTSV := func(name string) [][]string {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		r := csv.NewReader(f)
		r.Comma = '\t'
		r.LazyQuotes = true
		rows, err := r.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows[1:]
	}
	files := map[string]string{}
	for _, name := range []string{"cases.tsv", "cases_supplementary.tsv"} {
		for _, row := range readTSV(name) {
			files[row[0]] = row[2]
		}
	}
	classDir := filepath.Join(dir, "project", "force-app", "main", "default", "classes")
	rows := readTSV("org.tsv")
	if len(rows) != 1902 {
		t.Fatalf("native rows: %d", len(rows))
	}
	entries, err := os.ReadDir(classDir)
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string]string{}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".cls") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(classDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		sources["force-app/main/default/classes/"+e.Name()] = string(src)
	}
	// Every row of one API version runs against the same source. Each row gets
	// its own org, statics and limits from the runner.
	projects := newConformanceProjectCache(t)
	runners := map[string]*conformanceRunner{}
	for _, row := range rows {
		id, api, route, outcome := row[0], row[1], row[2], row[5]
		t.Run(id+"/"+api, func(t *testing.T) {
			project := map[string]string{}
			for path, source := range sources {
				project[path] = source
				project[path+"-meta.xml"] = "<ApexClass><apiVersion>" + api + "</apiVersion></ApexClass>"
			}
			index := projects.index(t, api, project)
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}
			var got string
			if route == "anonymous" {
				src, err := os.ReadFile(filepath.Join(dir, "cases", files[id]))
				if err != nil {
					t.Fatal(err)
				}
				body := string(src)
				// The native anonymous runs shared their org and retained prior records.
				if id == "order67" || id == "order68" {
					body = "insert new Account(Name='before'); insert new Account(Name='after');\n" + body
				}
				if id == "order68" {
					body = "insert new Account(Name='before'); insert new Account(Name='after');\n" + body
				}
				if result := sema.AnalyzeAnonymous(index, body, api); result.HasErrors() {
					t.Fatal(result.Diagnostics)
				}
				program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api, ApprovedPrefixStatements: sema.ApprovedAnonymousPrefixStatements(index, body, api)})
				if err != nil {
					t.Fatal(err)
				}
				if runners[api] == nil {
					runners[api] = conformanceSchemaBase(t, index, api)
				}
				result, err := runners[api].execute(program)
				if err != nil {
					t.Fatal(err)
				}
				for _, line := range result.Debug {
					if _, v, ok := strings.Cut(line, "R|"); ok {
						got = "R|" + v
					}
				}
			} else {
				run := Run(index, Options{SelectedClasses: []string{files[id]}, SelectedMethod: "run", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("test runner: %+v", run.Summary())
				}
				c := run.Suites[0].Cases[0]
				if c.Problem == nil {
					got = "run=Pass"
				} else {
					got = "run=Fail " + c.Problem.Type + ": " + c.Problem.Message
				}
			}
			if got != outcome {
				t.Fatalf("native=%q\nGlade =%q", outcome, got)
			}
		})
	}
}
