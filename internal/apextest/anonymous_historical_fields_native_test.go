package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Historical AuthProvider captures use the saved class's API when anonymous
// Apex invokes it. Keep both invalid classes in the same current-API project
// to check that an invocation reports the failure of the class it references.
func TestAnonymousSavedClassHistoricalFieldDiagnosticNative(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"),
		`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	cases := []struct{ class, fixture, operation string }{
		{"SavedDirect", "auth_flow_default_direct_fields", "FlowDefaultAccountId-read"},
		{"SavedQuery", "auth_flow_default_static_fields", "FlowDefaultAccountId-inline"},
	}
	wants := make(map[string]string)
	for _, tc := range cases {
		dir := filepath.Join("testdata", "conformance", tc.fixture, "historical")
		body, err := os.ReadFile(filepath.Join(dir, tc.operation+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, "force-app/main/default/classes", tc.class+".cls")
		writeFile(t, path, "public class "+tc.class+" { public static void observe() {\n"+string(body)+"\n} }")
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>61.0</apiVersion><status>Active</status></ApexClass>")
		for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "shape,api,route,operation,diagnostic") {
			if row[0] == "developer" && row[1] == "61.0" && row[2] == "saved class" && row[3] == tc.operation {
				wants[tc.class] = row[4]
			}
		}
		if wants[tc.class] == "" {
			t.Fatalf("missing native saved-class observation for %s", tc.operation)
		}
	}

	// R3G4-3 records the primary sentence of the compile failure. The named
	// probe on the adjacent API records the entire Salesforce query diagnostic.
	// Check both observations, including the caret and its one-based column.
	detailed := readReleaseGateTSV(t, "testdata/conformance/auth_flow_default_static_fields/org.tsv", "api,route,field,result,observation")
	var messages []string
	for _, row := range detailed {
		if row[0] == "62.0" && row[1] == "named" && row[2] == "FlowDefaultAccountId" && row[3] == "rejected" {
			if err := json.Unmarshal([]byte(row[4]), &messages); err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(messages) != 1 || !strings.Contains(messages[0], "\n"+wants["SavedQuery"]+" ") {
		t.Fatalf("full query diagnostic does not include the captured historical sentence: %q", messages)
	}
	wants["SavedQuery"] = messages[0]

	releaseRuntimeCachesAfterTest(t)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	index, artifacts := typesys.BuildWithArtifacts(p, schema.Schema{})
	machine := vm.New(nil)
	if err := CheckAnonymousProjectCompilation(machine, index, &artifacts, "System.assertEquals(1, 1);", nil); err != nil {
		t.Fatalf("unrelated anonymous statement: %v", err)
	}
	for _, tc := range cases {
		t.Run(tc.class, func(t *testing.T) {
			err := CheckAnonymousProjectCompilation(machine, index, &artifacts, tc.class+".observe();", nil)
			if err == nil || err.Error() != wants[tc.class] {
				t.Fatalf("native diagnostic %q, got %v", wants[tc.class], err)
			}
		})
	}
}
