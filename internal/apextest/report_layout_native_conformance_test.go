package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestServiceReportLayoutNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/nulls_order_report_layout_one"
	const class = "LayoutProbe62"
	source, err := os.ReadFile(filepath.Join(fixture, "project/force-app/main/default/classes", class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	native := map[string]string{}
	for _, row := range readReleaseGateTSV(t, fixture+"/native-api-matrix.tsv", "api,entry,observation") {
		if row[1] != class+".probe" || native[row[0]] != "" {
			t.Fatalf("unexpected native row %s %s", row[0], row[1])
		}
		native[row[0]] = row[2]
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			if native[api] == "" {
				t.Fatal("missing native layout capture")
			}
			runVMCoreSavedTest(t, class+".cls", source, []byte(`{"edition":"Developer"}`), api, vmCoreNativeObservation{
				Status: testreport.StatusFail, Method: "probe", ExceptionType: "System.AssertException",
				Message: "Assertion Failed: CAPTURE|Layout|" + native[api],
			})
		})
	}
}

func TestServiceReportLayoutSaveResultNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/nulls_order_report_layout_one/default-layout-controls.json"
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	var controls []struct {
		API         string
		SeeAllData  bool
		Observation struct {
			Code    string
			Message string
			Fields  json.RawMessage
		}
	}
	if err := json.Unmarshal(data, &controls); err != nil {
		t.Fatal(err)
	}
	const source = `@IsTest(SeeAllData=%t) private class LayoutSaveResultProbe {
    @IsTest static void missingParent() {
        SObject line = Schema.getGlobalDescribe().get('WorkOrderLineItem').newSObject();
        Database.SaveResult result = Database.insert(line, false, AccessLevel.SYSTEM_MODE);
        System.assertEquals(false, result.isSuccess());
        Database.Error rejection = result.getErrors()[0];
        System.assert(false, 'SAVE|' + String.valueOf(rejection.getStatusCode()) + '|' +
            rejection.getMessage() + '|' + JSON.serialize(rejection.getFields()));
    }
}`
	seen := make(map[string]bool)
	for _, row := range controls {
		name := fmt.Sprintf("%s/SeeAllData=%t", row.API, row.SeeAllData)
		if (row.API != "50.0" && row.API != "62.0" && row.API != "68.0") || seen[name] {
			t.Fatalf("unexpected native control %s", name)
		}
		seen[name] = true
		t.Run(name, func(t *testing.T) {
			want := row.Observation.Code + "|" + row.Observation.Message + "|" + string(row.Observation.Fields)
			runVMCoreSavedTest(t, "LayoutSaveResultProbe.cls", []byte(fmt.Sprintf(source, row.SeeAllData)), []byte(`{"edition":"Developer"}`),
				row.API, vmCoreNeighborAssert("missingParent", "SAVE|", want))
		})
	}
	if len(seen) != 6 {
		t.Fatalf("expected six native controls, got %d", len(seen))
	}
}

func TestPlainDeveloperTestOrgRetainsStockServiceReportLayout(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/LayoutProbe.cls"), "public class LayoutProbe {}")
	org := orgFromIndex(loadTestIndex(t, root))
	initializeTestOrg(&org)

	layouts := org.Objects["ServiceReportLayout"].Records
	if len(layouts) != 1 {
		t.Fatalf("stock layout count = %d, want 1", len(layouts))
	}
	layout, installed := layouts["0SL00000000000a"]
	if !installed {
		t.Fatal("existing plain Developer stock layout ID changed")
	}
	if got, exists := layout.Fields["IsDeleted"]; !exists || got.Kind != storage.ValueBoolean || got.Boolean {
		t.Fatal("stock layout must have IsDeleted=false")
	}
}
