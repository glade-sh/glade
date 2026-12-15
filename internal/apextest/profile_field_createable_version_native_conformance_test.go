package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfileFieldCreateableVersionNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/profile-field-createable-version"
	const class = "VersionProbef7fcb3af2ec2"
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 {
		t.Fatalf("native matrix: rows=%d err=%v", len(rows), err)
	}

	seen := map[string]bool{}
	for _, row := range rows[1:] {
		api := row[1]
		if seen[api] {
			t.Fatalf("duplicate native row for API %s", api)
		}
		seen[api] = true
		t.Run(api, func(t *testing.T) {
			var want []struct {
				Debug  []string `json:"debug"`
				Method string   `json:"method"`
				Status string   `json:"status"`
			}
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil || len(want) != 1 || len(want[0].Debug) != 1 || want[0].Method != "probe" || want[0].Status != "pass" || row[2] != "istest" {
				t.Fatalf("invalid native observation: %v", err)
			}
			wantJSON, ok := strings.CutPrefix(want[0].Debug[0], "OBS&#124;")
			if !ok {
				t.Fatalf("missing native observation: %q", want[0].Debug)
			}
			check := func(t *testing.T, scratchDefinition string) {
				t.Helper()
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				if scratchDefinition != "" {
					writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), scratchDefinition)
				}
				for _, name := range []string{class, "ProfileLicenseProbe"} {
					source, err := os.ReadFile(filepath.Join(fixture, "probe", name+".cls"))
					if err != nil {
						t.Fatal(err)
					}
					path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
					writeFile(t, path, string(source))
					writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				}

				var debug []string
				run := Run(loadTestIndex(t, root), Options{
					SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1,
					debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
				})
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
					t.Fatalf("native method passed; Glade summary=%+v problem=%s", summary, firstRunProblem(run))
				}
				if len(debug) != 1 || debug[0] != "OBS|"+wantJSON {
					t.Fatalf("Glade %q\nnative %q", debug, want[0].Debug)
				}
			}
			check(t, "")
			switch api {
			case "59.0", "60.0", "61.0", "63.0", "64.0", "65.0", "66.0", "67.0":
				t.Run("PersonAccounts", func(t *testing.T) { check(t, profilePermissionRecaptureShape) })
			}
		})
	}
	for major := 50; major <= 68; major++ {
		if !seen[fmt.Sprintf("%d.0", major)] {
			t.Errorf("missing native row for API %d.0", major)
		}
	}
}
