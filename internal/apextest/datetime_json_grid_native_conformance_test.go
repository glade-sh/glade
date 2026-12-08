package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDatetimeJSONGridNativeConformance(t *testing.T) {
	const conformance = "testdata/conformance"
	dir := filepath.Join(conformance, "datetime_json_grid")
	probes := map[string]string{
		"boolean":  "VersionProbe846c8d8fd0d6",
		"datetime": "VersionProbe7dfb6bf34174",
		"years":    "VersionProbee8ee176e892c",
	}
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+19*len(probes) || !slices.Equal(rows[0], []string{"source_api", "probe", "observation"}) {
		t.Fatal("incomplete native matrix")
	}
	for i, row := range rows[1:] {
		api, probe, native := row[0], row[1], row[2]
		wantProbe := []string{"boolean", "datetime", "years"}[i%len(probes)]
		if api != fmt.Sprintf("%d.0", 50+i/len(probes)) || probe != wantProbe {
			t.Fatalf("unexpected native cell %s/%s", api, probe)
		}
		t.Run(api+"/"+probe, func(t *testing.T) {
			// The matrix uses the same helper classes and metadata checked
			// into the original numeric SObject conformance projects.
			project := filepath.Join(conformance, "json_sobject_number_"+probe, "project")
			root := copyNativeBehaviorProject(t, project, api)
			class := probes[probe]
			source, err := os.ReadFile(filepath.Join(dir, class+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			var debug []string
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1,
				debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
			})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("saved Apex test failed: %+v", run.Suites)
			}
			if len(debug) != 1 {
				t.Fatalf("expected one observation, got %q", debug)
			}
			payload, ok := strings.CutPrefix(debug[0], "OBS|")
			var got, want any
			if !ok || json.Unmarshal([]byte(payload), &got) != nil || json.Unmarshal([]byte(native), &want) != nil {
				t.Fatalf("invalid observation: native=%q; Glade=%q", native, debug[0])
			}
			compareObservedMap(t, got, want)
		})
	}
}
