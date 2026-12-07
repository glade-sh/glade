package apextest

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestCustomObjectTabInventory(t *testing.T) {
	const dir = "testdata/conformance/custom_object_tab_inventory"
	type observation struct {
		customRows     [][2]string
		sharingDetails string
	}
	want := map[string]observation{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		key := strings.Join([]string{row["api"], row["project"], row["method"]}, "/")
		var pairs [][2]string
		if err := json.Unmarshal([]byte(row["customRows"]), &pairs); err != nil {
			t.Fatal(err)
		}
		if _, exists := want[key]; exists {
			t.Fatalf("duplicate native observation %s", key)
		}
		want[key] = observation{customRows: pairs, sharingDetails: row["sharingDetails"]}
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		for _, shape := range []string{"omitted", "present", "standalone"} {
			t.Run(api+"/"+shape, func(t *testing.T) {
				root := t.TempDir()
				copyTree(t, filepath.Join(dir, "common"), root, api)
				if shape == "standalone" {
					copyTree(t, filepath.Join(dir, "present"), root, api)
					path := filepath.Join(root, "force-app/main/default/classes/SamplePanelInventory67.cls")
					writeFile(t, path, strings.ReplaceAll(readTestFile(t, path), "SamplePanelAccess", "SamplePanelControl"))
				}
				copyTree(t, filepath.Join(dir, shape), root, api)
				logs := map[string][]string{}
				run := Run(loadTestIndex(t, root), Options{
					SelectedClasses: []string{"SamplePanelInventory67"}, Parallelism: 1, NoDiskCache: true,
					debugSink: func(_, method string, lines []string) { logs[method] = lines },
				})
				if summary := run.Summary(); summary.Total != 2 || summary.Passed != 2 {
					t.Fatalf("expected both runAs probes to pass: %+v", run.Suites)
				}
				for _, method := range []string{"granted", "ungranted"} {
					lines := logs[method]
					if len(lines) < 2 || lines[0] != "PANELCOUNT|"+strconv.Itoa(len(lines)-2) {
						t.Fatalf("incomplete %s query observation: %v", method, lines)
					}
					var got [][2]string
					for _, line := range lines[1 : len(lines)-1] {
						var pair [2]string
						if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "PANELROW|")), &pair); err != nil {
							t.Fatal(err)
						}
						if pair[0] == "SamplePanel__c" || pair[1] == "Sample Panels" {
							got = append(got, pair)
						}
					}
					key := api + "/" + shape + "/" + method
					expected, ok := want[key]
					if !ok || !slices.Equal(got, expected.customRows) {
						t.Errorf("%s custom tab rows = %v, Salesforce returned %v", method, got, expected.customRows)
					}
					if detail := lines[len(lines)-1]; detail != "PANELDETAIL|"+expected.sharingDetails {
						t.Errorf("%s sharing details [list size, COUNT(), fields, filtered list size] = %s, Salesforce returned %s", method, detail, expected.sharingDetails)
					}
					delete(want, key)
				}
			})
		}
	}
	if len(want) != 0 {
		t.Fatalf("unreplayed observations: %v", want)
	}
}
