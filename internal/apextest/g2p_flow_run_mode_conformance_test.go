package apextest

import (
	"encoding/csv"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The native probe varies the Apex class API against the same API 62 Flow metadata.
func TestG2pFlowRunModeNativeConformance(t *testing.T) {
	fixture := filepath.Join("testdata", "conformance", "g2p_runas_filtered_query_visibility")
	probe := filepath.Join(fixture, "flow_run_mode")
	observations, err := os.Open(filepath.Join(probe, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer observations.Close()
	reader := csv.NewReader(observations)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 || strings.Join(rows[0], ",") != "source_api,observation" {
		t.Fatal("incomplete native observations")
	}
	for _, row := range rows[1:] {
		runConformanceAPIVersion(t, row[0], func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
				t.Fatal(err)
			}
			if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(filepath.Join(probe, "force-app"))); err != nil {
				t.Fatal(err)
			}
			const name = "G2pFlowSharingReview"
			classMeta := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls-meta.xml")
			raw, err := os.ReadFile(classMeta)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, classMeta, strings.ReplaceAll(string(raw), "<apiVersion>62.0</apiVersion>", "<apiVersion>"+row[0]+"</apiVersion>"))

			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatalf("index diagnostics: %v", index.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{name}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one test: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil {
				t.Fatal("expected an assertion with the Flow route observations")
			}
			_, payload, ok := strings.Cut(problem.Message, "G2P_FLOW_ROUTES|")
			if !ok || !strings.HasSuffix(problem.Type, "AssertException") {
				t.Fatalf("Flow route probe: %s: %s", problem.Type, problem.Message)
			}
			var got, want map[string]string
			if json.Unmarshal([]byte(payload), &got) != nil || json.Unmarshal([]byte(row[1]), &want) != nil {
				t.Fatalf("invalid observation: native=%s, Glade=%s", row[1], payload)
			}
			if !maps.Equal(got, want) {
				t.Fatalf("Flow route observations: native=%v, Glade=%v", want, got)
			}
		})
	}
}
