package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestRoad547NativeConformance(t *testing.T) {
	const dir = "testdata/conformance/road_547"
	raw, err := os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]string
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(cases) != 13 || len(rows) != 1+19*2*len(cases) {
		t.Fatalf("incomplete native evidence: %d cases, %d rows, read error %v", len(cases), len(rows), err)
	}
	seen := map[string]bool{}
	for i, row := range rows[1:] {
		row := row
		if len(row) != 5 || cases[row[2]] == "" {
			t.Fatalf("invalid row: %v", row)
		}
		key := strings.Join(row[:3], "/")
		if seen[key] {
			t.Fatalf("duplicate row: %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			t.Logf("NATIVE %s/org.tsv:%d %s", dir, i+2, key)
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+row[0]+`"}`)
			base := filepath.Join(root, "force-app", "main", "default")
			for _, name := range []string{"objects/RoadProbe__c/RoadProbe__c.object-meta.xml", "objects/RoadConfig__mdt/RoadConfig__mdt.object-meta.xml", "customMetadata/RoadConfig.Sample.md-meta.xml"} {
				b, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(base, name), string(b))
			}
			class := "@IsTest private class Road547Test { @IsTest static void probe() { " + cases[row[2]] + " } }"
			writeFile(t, filepath.Join(base, "classes/Road547Test.cls"), class)
			writeFile(t, filepath.Join(base, "classes/Road547Test.cls-meta.xml"), "<ApexClass><apiVersion>"+row[0]+"</apiVersion><status>Active</status></ApexClass>")
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}
			if row[1] == "anonymous" {
				analysis := sema.AnalyzeAnonymous(index, cases[row[2]], row[0])
				if row[3] == "compile_error" {
					if !analysis.HasErrors() {
						t.Fatal("native compilation rejected the source")
					}
					for _, d := range analysis.Diagnostics {
						if d.Message == row[4] || d.NativeMessage == row[4] {
							return
						}
					}
					t.Fatalf("native=%s diagnostics=%v", row[4], analysis.Diagnostics)
				}
				if analysis.HasErrors() {
					t.Fatalf("native compiled; diagnostics=%v", analysis.Diagnostics)
				}
				program, err := vm.CompileAnonymousWithOptions(cases[row[2]], vm.CompileOptions{APIVersion: row[0]})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				org.APIVersion = row[0]
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				result, err := runner.execute(program)
				if err != nil {
					t.Fatal(err)
				}
				found := false
				for _, line := range result.Debug {
					if strings.Contains(line, "ROAD547|"+row[4]) {
						found = true
					}
				}
				if !found {
					t.Fatalf("native=%q debug=%v", row[4], result.Debug)
				}
				return
			}
			if row[1] != "istest" {
				t.Fatal("unknown route")
			}
			// Each captured test class deployed successfully, including those whose DML failed at runtime.
			if analysis := sema.Analyze(index); analysis.HasErrors() {
				t.Fatalf("native test class compiled; diagnostics=%v", analysis.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{"Road547Test"}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("test runner: %+v", run.Summary())
			}
			observed := run.Suites[0].Cases[0]
			problem := observed.Problem
			if row[3] == "passed" {
				if observed.Status != testreport.StatusPass || problem != nil {
					t.Fatalf("native passed: %+v", observed)
				}
				return
			}
			wantType, wantMessage, ok := strings.Cut(row[4], ": ")
			if !ok || observed.Status != testreport.StatusFail || problem == nil || strings.TrimPrefix(problem.Type, "System.") != strings.TrimPrefix(wantType, "System.") || problem.Message != wantMessage {
				t.Fatalf("native=%q, Glade=%+v", row[4], problem)
			}
		})
	}
	for _, api := range nativeAPIs50Through68() {
		for name := range cases {
			for _, route := range []string{"anonymous", "istest"} {
				key := api + "/" + route + "/" + name
				if !seen[key] {
					t.Errorf("missing native observation %s", key)
				}
			}
		}
	}
}

// TestRoad547NeighborBaseline pins the pre-fix anonymous behavior of shapes
// outside the captured empty-constructor insert.
func TestRoad547NeighborBaseline(t *testing.T) {
	cases := []string{
		`insert new Account();`,
		`void probe() { insert new BatchApexErrorEvent(); } probe();`,
		`insert new BatchApexErrorEvent(Message='x');`,
		`BatchApexErrorEvent e = new BatchApexErrorEvent(); insert e;`,
		`delete new BatchApexErrorEvent();`,
		`insert new List<BatchApexErrorEvent>();`,
		`insert new BatchApexErrorEvent();`,
		`while (false) { insert new BatchApexErrorEvent(); }`,
	}
	const fixture = "testdata/conformance/road_547/org.tsv"
	nativeCases := map[string]string{
		"insert new BatchApexErrorEvent();":                   "insert",
		"while (false) { insert new BatchApexErrorEvent(); }": "nested_while",
	}
	native := map[[2]string]map[string]string{}
	for _, row := range readNativeTSV(t, fixture) {
		if row["route"] == "anonymous" {
			native[[2]string{row["api"], row["case"]}] = row
		}
	}
	for _, api := range []string{"61.0", "62.0", "67.0", "68.0"} {
		for _, source := range cases {
			result := sema.AnalyzeAnonymous(typesys.Index{}, source, api)
			if name, observed := nativeCases[source]; observed {
				row, ok := native[[2]string{api, name}]
				if !ok {
					t.Fatalf("missing %s %s at %s", fixture, name, api)
				}
				if row["outcome"] == "compile_error" {
					if len(result.Diagnostics) != 1 || result.Diagnostics[0].NativeMessage != row["observation"] {
						t.Errorf("%s %s at %s: native %q; Glade %v", fixture, name, api, row["observation"], result.Diagnostics)
					}
					continue
				}
			}
			if len(result.Diagnostics) != 0 {
				t.Errorf("main accepted %s at %s; diagnostics=%v", source, api, result.Diagnostics)
			}
		}
	}
}
