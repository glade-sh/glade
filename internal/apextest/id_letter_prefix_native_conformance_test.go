package apextest

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestIDLetterPrefixNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/id-letter-prefix"
	const class = "VersionProbed7c4dfe42fd6"
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "id,api,route,entry,observation")
	if len(rows) != 5 {
		t.Fatalf("native matrix: got %d rows, want 5", len(rows))
	}

	// The oracle masks the Account-shaped synthetic inputs and outputs in
	// this probe. Keep the acceptance decisions and checksum controls intact.
	accountID := regexp.MustCompile(`\b001[A-Za-z0-9]{12}(?:[A-Za-z0-9]{3})?\b`)
	for _, row := range rows {
		api := row[1]
		t.Run(api, func(t *testing.T) {
			var expected []struct {
				Debug  []string `json:"debug"`
				Method string   `json:"method"`
				Status string   `json:"status"`
			}
			err := json.Unmarshal([]byte(row[4]), &expected)
			if err != nil || len(expected) != 1 || len(expected[0].Debug) != 1 ||
				expected[0].Method != "probe" || expected[0].Status != "pass" ||
				row[2] != "istest" || row[3] != class+".probe" {
				t.Fatalf("invalid native observation: %v", err)
			}
			nativeJSON, ok := strings.CutPrefix(expected[0].Debug[0], "OBS&#124;")
			if !ok {
				t.Fatal("missing native debug observation")
			}
			var want map[string]string
			if err := json.Unmarshal([]byte(nativeJSON), &want); err != nil {
				t.Fatal(err)
			}

			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			for _, name := range []string{class, "IdLetterProbe", "IdLetterProbeTest"} {
				source, err := os.ReadFile(filepath.Join(fixture, name+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, string(source))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			var debug []string
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: "probe",
				NoDiskCache: true, Parallelism: 1,
				debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
			})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 || len(debug) != 1 {
				t.Fatalf("saved test summary=%+v debug lines=%d problem=%s", summary, len(debug), firstRunProblem(run))
			}
			gladeJSON, ok := strings.CutPrefix(debug[0], "OBS|")
			if !ok {
				t.Fatal("missing Glade debug observation")
			}
			var got map[string]string
			if err := json.Unmarshal([]byte(accountID.ReplaceAllString(gladeJSON, "<id>")), &got); err != nil {
				t.Fatal(err)
			}
			for _, key := range slices.Sorted(maps.Keys(want)) {
				if value, exists := got[key]; !exists || value != want[key] {
					t.Errorf("%s: Glade %q, native %q", key, value, want[key])
				}
			}
			if len(got) != len(want) {
				t.Errorf("Glade has %d observation fields; native has %d", len(got), len(want))
			}
		})
	}
}
