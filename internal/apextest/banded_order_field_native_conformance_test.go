package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// F7a2 35f49d5db0 uses the nullOrder1 probe. The scratch captures at 66,
// 67 and 68 used identical metadata and separate source versions.
func TestBandedOrderFieldNativeConformance(t *testing.T) {
	const local = "testdata/conformance/plain_global_describe"
	const orderField = "Contact.V35H_Txt__c"
	const class = "LaneHProbe67Test"
	const denied = "EXC|System.QueryException|No such column 'V35H_Txt__c' on entity 'Contact'. If you are attempting to use a custom field, be sure to append the '__c' after the custom field name. Please reference your WSDL or the describe call for the appropriate names."
	raw, err := os.ReadFile(filepath.Join(local, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{}
	for _, line := range strings.Split(string(raw), "\n") {
		cells := strings.SplitN(line, "\t", 5)
		if len(cells) != 5 || cells[0] != "67.0" {
			continue
		}
		field, ok := strings.CutPrefix(cells[3], "nullOrder:")
		if !ok {
			continue
		}
		var value any
		if err := json.Unmarshal([]byte(cells[4]), &value); err != nil {
			t.Fatal(err)
		}
		want[field] = value
	}
	for _, tc := range []struct {
		api     string
		granted bool
	}{
		{api: "66.0"},
		{api: "67.0"},
		{api: "68.0"},
		{api: "67.0", granted: true},
		{api: "68.0", granted: true},
	} {
		name := tc.api
		if tc.granted {
			name += "/assigned"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			copyTreePlain(t, filepath.Join(local, "project"), root)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			if tc.granted {
				writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [LaneHFields]\n")
			}
			for _, name := range []string{"LaneHProbe", class} {
				writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls-meta.xml"),
					"<ApexClass><apiVersion>"+tc.api+"</apiVersion><status>Active</status></ApexClass>")
			}
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: "nullOrder1", NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("no result: %+v", run.Summary())
			}
			message := run.Suites[0].Cases[0].Problem.Message
			_, payload, ok := strings.Cut(message, "OBS|")
			var got map[string]any
			if !ok || json.Unmarshal([]byte(payload), &got) != nil || len(got) != 8 {
				t.Fatalf("invalid observation: %s", message)
			}
			for field, value := range got {
				expected := want[field]
				if field == orderField && tc.api != "66.0" && !tc.granted {
					expected = denied
				}
				if !reflect.DeepEqual(value, expected) {
					t.Errorf("%s: Glade %v; native %v", field, value, expected)
				}
			}
		})
	}
}
