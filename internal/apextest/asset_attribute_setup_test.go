package apextest

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

// The archived creation ran at API 62. Keep the helper, project, and org
// at that version for this anonymous control.
func TestAssetAttributeAnonymousSetupAtAPI62(t *testing.T) {
	const api = "62.0"
	const dir = "testdata/conformance/nulls_order_asset_attribute"
	body, err := os.ReadFile(dir + "/create.apex")
	if err != nil {
		t.Fatal(err)
	}
	classes := readVersionOracleClasses(t, dir+"/project/force-app/main/default/classes", "NullCore62")
	index := nativeBoundaryIndex(t, api, classes, nil)
	org := orgFromIndex(index)
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	if _, err := runAnonymousObservation(t, runner, index, string(body), api); err != nil {
		t.Fatal(err)
	}
}

func TestAssetAttributeSetupDMLObservations(t *testing.T) {
	const dir = "testdata/conformance/nulls_order_asset_attribute_attempt"
	shape, err := os.ReadFile(dir + "/scratch-def.json")
	if err != nil {
		t.Fatal(err)
	}
	rows := readReleaseGateTSV(t, dir+"/org.tsv", "api,object,field,observation")
	for _, row := range rows {
		t.Run(row[0], func(t *testing.T) {
			var want map[string]any
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
				t.Fatal(err)
			}
			const classesDir = dir + "/force-app/main/default/classes"
			const captureShape = `{"edition":"Developer","settings":{"communitiesSettings":{"enableNetworksEnabled":true}}}`
			metadata := nativeBoundaryMetadata{scratchDefinition: captureShape}
			if row[0] == "62.0" || row[0] == "67.0" {
				metadata.scratchDefinition = string(shape)
			}
			if compileErrors, ok := want["compileErrors"]; ok {
				classes := readVersionOracleClasses(t, classesDir, "NullCore62", "NullProbe62_00")
				index := nativeBoundaryIndexWithClassAPIs(t, row[0], classes, nil, nil, metadata)
				var messages []any
				for _, item := range sema.Analyze(index).Diagnostics {
					if item.Severity == diagnostic.Error {
						messages = append(messages, item.NativeMessage)
					}
				}
				if !reflect.DeepEqual(messages, compileErrors) {
					t.Fatalf("Glade compile errors = %v; native = %v", messages, compileErrors)
				}
				return
			}

			major := "62"
			if row[0] == "67.0" {
				major = "67"
			}
			message := runTier2LookupMethod(t, classesDir, row[0], "NullProbe"+major+"_00", "m00", "NullCore"+major, metadata)
			got := tier2DMLCapture(t, message)[row[2]]
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s.%s: got %v, want %v", row[1], row[2], got, want)
			}
		})
	}
}
