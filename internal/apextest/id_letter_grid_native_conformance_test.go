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

// The named test and dependency bytes are from probe
// anonfixture-12cd357f7d08582e29be577a. The capture_line column refers to
// ledger/native-s16-17-18-19of20.part-000001.jsonl at 8cd4ff1680aa.
// The observations retain conversion errors and controls without redacted IDs.
func TestIDLetterGridNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/id_letter_grid"
	const dependencies = "testdata/conformance/id_letter_strings/project/force-app/main/default/classes"
	const class = "VersionProbed7c4dfe42fd6"
	sources := make(map[string]string)
	for _, path := range []string{
		filepath.Join(dir, class+".cls"),
		filepath.Join(dependencies, "IdLetterProbe.cls"),
		filepath.Join(dependencies, "IdLetterProbeTest.cls"),
	} {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		sources[filepath.Base(path)] = string(source)
	}

	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 || !slices.Equal(rows[0], []string{"source_api", "capture_line", "observation"}) {
		t.Fatalf("invalid native observations: %v", err)
	}
	for i, row := range rows[1:] {
		api, captureLine, observation := row[0], row[1], row[2]
		if api != fmt.Sprintf("%d.0", 50+i) {
			t.Fatalf("unexpected native source API %q", api)
		}
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			for name, source := range sources {
				path := filepath.Join(root, "force-app/main/default/classes", name)
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}

			var debug []string
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: "probe", Parallelism: 1, NoDiskCache: true,
				debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
			})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("saved Apex test failed: %+v", run.Suites)
			}
			if len(debug) != 1 || !strings.HasPrefix(debug[0], "OBS|") {
				t.Fatalf("missing Apex observation: %q", debug)
			}

			var want, got map[string]string
			if err := json.Unmarshal([]byte(observation), &want); err != nil || len(want) == 0 {
				t.Fatalf("invalid native JSON on capture line %s: %v", captureLine, err)
			}
			if err := json.Unmarshal([]byte(strings.TrimPrefix(debug[0], "OBS|")), &got); err != nil {
				t.Fatalf("invalid Apex observation: %v", err)
			}
			for key, value := range want {
				if got[key] != value {
					t.Errorf("%s at capture line %s: native=%q; Glade=%q", key, captureLine, value, got[key])
				}
			}
		})
	}
}
