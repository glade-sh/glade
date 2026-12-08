package dml

import (
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// R5G3-22 samples Enterprise with Field Service enabled.
func TestNeighborR5G3SuggestedMaintenanceDate(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionEnterprise, "FieldService"})
			for _, object := range []string{"MaintenancePlan", "WorkOrder", "WorkOrderLineItem"} {
				storage.EnsureStandardObject(&org, object)
			}
			engine := NewEngine(&org)
			day := storage.DateValue("2027-01-04")
			plan := scopeInsert(t, &engine, "MaintenancePlan", map[string]storage.Value{
				"MaintenancePlanTitle": storage.StringValue("Maintenance plan"), "StartDate": day,
				"NextSuggestedMaintenanceDate": day, "GenerationTimeframe": storage.DecimalValue("1"),
				"GenerationTimeframeType": storage.StringValue("Months"),
			})
			parent := scopeInsert(t, &engine, "WorkOrder", map[string]storage.Value{"Subject": storage.StringValue("Parent order")})

			for _, tc := range []struct {
				record storage.Record
				label  string
			}{
				{storage.Record{Object: "WorkOrder", Fields: map[string]storage.Value{"Subject": storage.StringValue("Visit")}}, "work order"},
				{storage.Record{Object: "WorkOrderLineItem", Fields: map[string]storage.Value{"WorkOrderId": storage.IDValue(parent)}}, "work order line item"},
			} {
				t.Run(tc.record.Object, func(t *testing.T) {
					definition := org.Objects[tc.record.Object].Definition
					for _, field := range []string{"MaintenancePlanId", "SuggestedMaintenanceDate"} {
						if _, found := storage.ResolveFieldName(definition, org.Namespace, field); !found {
							t.Errorf("describe is missing %s", field)
						}
					}
					tc.record.Fields["MaintenancePlanId"] = storage.IDValue(plan)
					want := []Error{{
						StatusCode: "FIELD_INTEGRITY_EXCEPTION", Fields: []string{"SuggestedMaintenanceDate"},
						Message: "You must set both maintenance plan and the suggested maintenance date before saving a " + tc.label + ".",
					}}
					if result := engine.Insert([]storage.Record{tc.record})[0]; result.Success || !reflect.DeepEqual(result.Errors, want) {
						t.Errorf("insert with plan only: got success=%v errors=%+v, want errors=%+v", result.Success, result.Errors, want)
					}
					tc.record.Fields["SuggestedMaintenanceDate"] = day
					if result := engine.Insert([]storage.Record{tc.record})[0]; !result.Success {
						t.Errorf("insert with plan and date failed: %+v", result)
					}
				})
			}
		})
	}
}
