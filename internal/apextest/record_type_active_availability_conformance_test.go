package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRecordTypeActiveAvailabilityNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/record_type_field_presence"
	const probeID = "anonfixture-f3cce661a7451f581991cfed"
	const class = "VersionProbe9960dac2c84b"
	const method = "probe"

	dir := filepath.Join(fixture, "tier2")
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	versions := map[string]bool{"50.0": false, "58.0": false, "62.0": false, "68.0": false}
	if len(rows) != len(versions) {
		t.Fatalf("native row count = %d, want %d", len(rows), len(versions))
	}
	for _, row := range rows {
		api := row["api"]
		if seen, ok := versions[api]; !ok || seen {
			t.Fatalf("unexpected or repeated native API %q", api)
		}
		versions[api] = true
		if row["id"] != probeID || row["route"] != "istest" || row["channel"] != "debug" || row["entry"] != class+"."+method {
			t.Fatalf("unexpected native probe row: %v", row)
		}
		t.Run(api, func(t *testing.T) {
			var want []struct {
				Debug         []string `json:"debug"`
				ExceptionType *string  `json:"exception_type"`
				Message       *string  `json:"message"`
				Method        string   `json:"method"`
				Status        string   `json:"status"`
			}
			if err := json.Unmarshal([]byte(row["observation_json"]), &want); err != nil {
				t.Fatal(err)
			}
			if len(want) != 1 || want[0].Method != method || want[0].Status != "pass" ||
				want[0].ExceptionType != nil || want[0].Message != nil || len(want[0].Debug) != 1 {
				t.Fatalf("unexpected native outcome: %+v", want)
			}

			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), readTestFile(t, filepath.Join(dir, "project-scratch-def.json")))

			source := filepath.Join(fixture, "project/force-app/main/default")
			target := filepath.Join(root, "force-app/main/default")
			copyTree(t, filepath.Join(source, "objects"), filepath.Join(target, "objects"), api)
			for _, name := range []string{"RtPresenceProbe", "RtPresenceProbeTest", class} {
				from := filepath.Join(source, "classes", name+".cls")
				if name == class {
					from = filepath.Join(dir, name+".cls")
				}
				to := filepath.Join(target, "classes", name+".cls")
				writeFile(t, to, readTestFile(t, from))
				writeFile(t, to+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}

			var debug []string
			report := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1,
				debugSink: func(_, _ string, lines []string) {
					debug = append(debug, lines...)
				},
			})
			if summary := report.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("saved probe failed: %+v", report.Suites)
			}
			if len(debug) != 1 {
				t.Fatalf("saved probe emitted %d debug lines, want 1: %q", len(debug), debug)
			}

			var gotPayload, wantPayload any
			for _, observation := range []struct {
				line, prefix string
				dest         *any
			}{
				{debug[0], "OBS|", &gotPayload},
				{want[0].Debug[0], "OBS&#124;", &wantPayload},
			} {
				payload, ok := strings.CutPrefix(observation.line, observation.prefix)
				if !ok {
					t.Fatalf("missing observation prefix in %q", observation.line)
				}
				if err := json.Unmarshal([]byte(payload), observation.dest); err != nil {
					t.Fatalf("invalid observation %q: %v", payload, err)
				}
			}
			if !reflect.DeepEqual(gotPayload, wantPayload) {
				t.Errorf("Glade=%s; native=%s", debug[0], want[0].Debug[0])
			}
		})
	}
}
