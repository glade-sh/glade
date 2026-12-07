package server

import (
	"testing"

	"github.com/glade-sh/glade/internal/lwcbrowser"
	"github.com/glade-sh/glade/internal/storage"
)

// Local contract: without native UI API rows, retain the origin/main picklist
// entries on all three wire routes. RecordType had Knowledge__kav; ListView did not.
func TestKnowledgePicklistWireRoutesKeepBaseline(t *testing.T) {
	for _, tc := range []struct {
		object   string
		features []string
		want     bool
	}{{"ListView", []string{"Knowledge", "KnowledgeEnabled"}, false}, {"RecordType", nil, true}} {
		t.Run(tc.object, func(t *testing.T) {
			org := storage.NewOrgState()
			d := storage.ObjectDefinition{APIName: tc.object}
			storage.EnsureStandardObjectFieldsForFeatures(&d, tc.features)
			org.Objects[tc.object] = storage.ObjectState{Definition: d}
			check := func(route string, raw any) {
				t.Helper()
				values, ok := raw.([]map[string]any)
				if !ok {
					t.Fatalf("%s unexpected values %T", route, raw)
				}
				found := false
				for _, v := range values {
					if v["value"] == "Knowledge__kav" {
						found = true
						if v["label"] != "Knowledge__kav" {
							t.Errorf("%s label=%v", route, v["label"])
						}
					}
				}
				if found != tc.want {
					t.Errorf("%s present=%t, baseline=%t", route, found, tc.want)
				}
			}
			tooling := toolingDescribePayload(d)
			for _, field := range tooling["fields"].([]map[string]any) {
				if field["name"] == "SobjectType" {
					check("tooling-describe", field["picklistValues"])
				}
			}
			info, err := getObjectInfoWireData(&org, tc.object)
			if err != nil {
				t.Fatal(err)
			}
			fields := info["fields"].(map[string]any)
			f := fields["SobjectType"].(map[string]any)
			check("object-info", f["picklistValues"])
			single, err := getPicklistValuesWireData(&org, lwcbrowser.WireGetPicklistValuesRequest{ObjectAPIName: tc.object, FieldAPIName: "SobjectType"})
			if err != nil {
				t.Fatal(err)
			}
			check("picklist-values", single["values"])
			group, err := getPicklistValuesByRecordTypeWireData(&org, lwcbrowser.WireGetPicklistValuesByRecordTypeRequest{ObjectAPIName: tc.object})
			if err != nil {
				t.Fatal(err)
			}
			grouped := group["picklistFieldValues"].(map[string]any)
			g, ok := grouped["SobjectType"].(map[string]any)
			if tc.object == "ListView" {
				// origin/main omits this field when its baseline list is empty.
				if ok {
					t.Fatal("empty baseline unexpectedly included record-type values")
				}
				return
			}
			if !ok {
				t.Fatal("missing record-type values")
			}
			check("record-type-values", g["values"])
		})
	}
}

// A local, unconfigured definition is also a valid base input. Uncaptured
// routes must not reconstruct its entry or overwrite its facets.
func TestKnowledgePicklistWirePreservesExistingEntry(t *testing.T) {
	org := storage.NewOrgState()
	d := storage.ObjectDefinition{APIName: "RecordType"}
	storage.EnsureStandardObjectFieldsForFeatures(&d, nil)
	f := d.Fields["SobjectType"]
	f.PicklistValues = []storage.PicklistValue{{Value: "Knowledge__kav", Label: "Existing label", Active: true, Default: true}}
	d.Fields["SobjectType"] = f
	org.Objects["RecordType"] = storage.ObjectState{Definition: d}
	result, err := getPicklistValuesWireData(&org, lwcbrowser.WireGetPicklistValuesRequest{ObjectAPIName: "RecordType", FieldAPIName: "SobjectType"})
	if err != nil {
		t.Fatal(err)
	}
	values := result["values"].([]map[string]any)
	if len(values) != 1 || values[0]["label"] != "Existing label" || values[0]["defaultValue"] != true {
		t.Errorf("wire entries changed from base: %#v", values)
	}
	payload := toolingDescribePayload(d)
	for _, entry := range payload["fields"].([]map[string]any) {
		if entry["name"] != "SobjectType" {
			continue
		}
		values := entry["picklistValues"].([]map[string]any)
		if len(values) != 1 || values[0]["label"] != "Existing label" || values[0]["defaultValue"] != true {
			t.Fatalf("tooling entries changed from base: %#v", values)
		}
		return
	}
	t.Fatal("missing tooling field")
}
