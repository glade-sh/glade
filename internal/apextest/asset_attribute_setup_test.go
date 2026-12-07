package apextest

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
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
			major := strings.TrimSuffix(row[0], ".0")
			message := runTier2LookupMethod(t, dir+"/force-app/main/default/classes", row[0],
				"NullProbe"+major+"_00", "m00", "NullCore"+major, nativeBoundaryMetadata{scratchDefinition: string(shape)})
			got := tier2DMLCapture(t, message)[row[2]]
			var want map[string]any
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s.%s: got %v, want %v", row[1], row[2], got, want)
			}
		})
	}
}
