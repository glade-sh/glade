package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// TestObjectPermissionsGridNativeConformance reuses the source-bound named
// test fixtures for ObjectPermissions.PermissionsViewAllFields.
// OPV5 capture lines refer to ledger/native-s16-17-18-19of20.part-000001.jsonl
// at C1 8cd4ff1680aa. OP_R lines refer to ledger/native-s12-13-14-15of20.jsonl
// at C0 d16571936ed2. OPV3 references the probe and source API in the
// verified round-three native ledger.
func TestObjectPermissionsGridNativeConformance(t *testing.T) {
	const conformance = "testdata/conformance"
	type probe struct {
		method, fixture, class, helper string
	}
	probes := []probe{
		{"OPV5", "case289_followups", "Case289ObservationTest", "ViewAllFieldsObservation"},
		{"OP_R", "pending_notification_permissions", "PendingRowsObservationTest", "PermissionOmissionObservation"},
		{"OPV3", "case289_followups", "Case289ObservationTest", "ViewAllFieldsObservation"},
	}
	file, err := os.Open(filepath.Join(conformance, "object_permissions_grid", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 1+19*len(probes) || !slices.Equal(rows[0], []string{"source_api", "method", "capture_ref", "observation"}) {
		t.Fatalf("invalid native observations: %v", err)
	}
	for i, row := range rows[1:] {
		api, method, captureRef, native := row[0], row[1], row[2], row[3]
		probe := probes[i%len(probes)]
		if api != fmt.Sprintf("%d.0", 50+i/len(probes)) || method != probe.method {
			t.Fatalf("unexpected native cell %s/%s", api, method)
		}
		t.Run(api+"/"+method, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			const classes = "force-app/main/default/classes"
			for _, name := range []string{probe.class, probe.helper} {
				source, err := os.ReadFile(filepath.Join(conformance, probe.fixture, "project", classes, name+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, classes, name+".cls")
				writeFile(t, path, string(source))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{probe.class}, SelectedMethod: method, Parallelism: 1, NoDiskCache: true,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected test selection: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
				t.Fatalf("saved Apex test did not reach the observation: %+v", problem)
			}
			_, payload, found := strings.Cut(problem.Message, "OBS|"+method+"|")
			var got, want any
			if !found || json.Unmarshal([]byte(payload), &got) != nil || json.Unmarshal([]byte(native), &want) != nil {
				t.Fatalf("invalid observation at capture %s: native=%q; Glade=%q", captureRef, native, problem.Message)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("capture %s: native=%s; Glade=%s", captureRef, native, payload)
			}
		})
	}
}
