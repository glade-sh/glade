package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestChatterExtensionInsertNativeConformance(t *testing.T) {
	runTier2DMLNativeConformance(t, "nulls_order_remaining_lookup", "chatterextension-dml-restriction",
		"force-app/main/default/classes", 4, "IconId")
}

func runTier2DMLNativeConformance(t *testing.T, family, cluster, classDir string, pairs int, keys ...string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	file, err := os.Open(filepath.Join(dir, "tier2", cluster, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma, reader.LazyQuotes = '\t', true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != pairs+1 || strings.Join(rows[0], ",") != "id,api,route,channel,entry,observation_json" {
		t.Fatalf("invalid native matrix, rows=%d: %v", len(rows), err)
	}
	for _, row := range rows[1:] {
		api := row[1]
		t.Run(api+"/"+row[4], func(t *testing.T) {
			class, method, ok := strings.Cut(row[4], ".")
			if !ok || row[2] != "istest" || row[3] != "exception" {
				t.Fatalf("unexpected native route %v", row[:5])
			}
			var native []struct {
				Type    string `json:"exception_type"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal([]byte(row[5]), &native); err != nil || len(native) != 1 {
				t.Fatalf("invalid native observation: %s (%v)", row[5], err)
			}

			problem := runTier2DMLProbe(t, filepath.Join(dir, classDir), api, class, method)
			if problem == nil || problem.Type != native[0].Type {
				t.Fatalf("want %s transport, got %+v", native[0].Type, problem)
			}
			want := tier2DMLCapture(t, native[0].Message)
			got := tier2DMLCapture(t, problem.Message)
			checked := 0
			for _, key := range keys {
				expected, present := want[key]
				if !present {
					continue
				}
				checked++
				if !reflect.DeepEqual(got[key], expected) {
					t.Errorf("%s: native=%v; Glade=%v", key, expected, got[key])
				}
			}
			if checked == 0 {
				t.Fatalf("native row is missing the fields under test: %v", keys)
			}
		})
	}
}

func runTier2DMLProbe(t *testing.T, sourceDir, api, class, method string) *testreport.Problem {
	t.Helper()
	return runTier2DMLProbeWithScratchDefinition(t, sourceDir, api, class, method, "")
}

func runTier2DMLProbeWithScratchDefinition(t *testing.T, sourceDir, api, class, method, scratchDefinition string) *testreport.Problem {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	if scratchDefinition != "" {
		writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), scratchDefinition)
	}
	sources, err := filepath.Glob(filepath.Join(sourceDir, "*.cls"))
	if err != nil || len(sources) == 0 {
		t.Fatalf("could not find retained source: %v", err)
	}
	for _, path := range sources {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		classPath := filepath.Join(root, "force-app/main/default/classes", filepath.Base(path))
		writeFile(t, classPath, string(body))
		writeFile(t, classPath+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	}
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one test result: %+v", run.Summary())
	}
	return run.Suites[0].Cases[0].Problem
}

func tier2DMLCapture(t *testing.T, message string) map[string]any {
	t.Helper()
	prefix, payload, ok := strings.Cut(message, "|{")
	var observation map[string]any
	if !ok || !strings.Contains(prefix, "CAPTURE|") || json.Unmarshal([]byte("{"+payload), &observation) != nil {
		t.Fatalf("invalid capture: %s", message)
	}
	return observation
}
