package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// case_standard_field_fls captures BusinessHoursId on both routes. Reuse
// the VM so each read can encounter the other frame's cached describe.
func TestCaseFieldMapAcrossSavedAndAnonymousFrames(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, first := range []string{"saved", "anonymous"} {
			t.Run(api+"/"+first, func(t *testing.T) {
				org := storage.NewOrgState()
				storage.EnsureStandardObject(&org, "Case")
				storage.EnsureDeterministicPlatformData(&org)
				machine := New(nil)
				machine.SetOrg(&org)
				if err := machine.RegisterClass(Class{Name: "FrameProbe", APIVersion: api}); err != nil {
					t.Fatal(err)
				}
				probe, err := CompileAnonymousWithOptions("System.debug(Case.SObjectType.getDescribe().fields.getMap().containsKey('BusinessHoursId'));", CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				routes := []string{"FrameProbe", ""}
				if first == "anonymous" {
					routes = []string{"", "FrameProbe"}
				}
				for _, class := range routes {
					result, err := machine.ExecuteInClass(probe, class)
					want := "false"
					if class != "" {
						want = "true"
					}
					if err != nil || len(result.Debug) != 1 || result.Debug[0] != want {
						t.Errorf("class %q got %v (%v), want %s", class, result.Debug, err, want)
					}
				}
			})
		}
	}
}

// admin_optional_field_api_matrix and default_object_permissions capture
// the administrator access boundary on ordinary optional custom fields.
func TestOptionalPicklistDescribeAcrossSourceAPIs(t *testing.T) {
	for _, versions := range [][]string{{"61.0", "62.0"}, {"62.0", "61.0"}} {
		t.Run(versions[0], func(t *testing.T) {
			org := storage.NewOrgState()
			org.Objects["PolicyProbe__c"] = storage.ProjectObjectState(storage.ObjectDefinition{APIName: "PolicyProbe__c", Fields: map[string]storage.Field{
				"Choice__c": {APIName: "Choice__c", Type: storage.FieldPicklist, DisplayType: "PICKLIST"},
			}})
			storage.EnsureDeterministicPlatformData(&org)
			machine := New(nil)
			machine.SetOrg(&org)
			for _, api := range versions {
				machine.currentMethod = Method{APIVersion: api, SourceContextBound: true}
				desc, err := machine.describeFieldValue("PolicyProbe__c", "Choice__c")
				if err != nil {
					t.Fatal(err)
				}
				got := desc.Fields["accessible"]
				if got.Kind != ValueBool || got.Bool != (api == "61.0") {
					t.Errorf("API %s accessible = %v", api, got)
				}
			}
		})
	}
}
