package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

func TestSavedFieldNamesNative(t *testing.T) {
	const dir = "testdata/conformance/saved_field_names"
	const caller = "OracleDescribeFields00"
	classes := map[string]string{
		"OracleDescribeFields": readTestFile(t, filepath.Join(dir, "OracleDescribeFields.cls")),
		caller: `@IsTest private class OracleDescribeFields00 {
			@IsTest static void fieldsAlternativePaymentMethod() {
				OracleDescribeFields.probe('AlternativePaymentMethod');
			}
		}`,
	}
	native := savedFieldDebugRows(t)
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			want, found := native[api][caller+".fieldsAlternativePaymentMethod"]
			if !found {
				t.Fatal("missing native field-list observation")
			}
			index := nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, nil,
				nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer"}`})
			var got []string
			run := Run(index, Options{SelectedClasses: []string{caller}, SelectedMethod: "fieldsAlternativePaymentMethod",
				Parallelism: 1, NoDiskCache: true,
				debugSink: func(_, _ string, lines []string) { got = append(got, lines...) },
			})
			if s := run.Summary(); s.Passed != 1 || s.Total != 1 {
				t.Fatalf("saved probe failed: %+v, %s", s, firstRunProblem(run))
			}
			if !slices.Equal(got, want) {
				t.Errorf("Glade %q, Salesforce %q", got, want)
			}
		})
	}
}

// lookup_shape/inventory.tsv establishes presence at each source API. The P0
// granted API 62 Campaign and default API 67 DevopsEnvironment REST describes
// supply the field types for the tokens missing from the ordinary catalog.
func TestSavedInventoryFieldDisplayTypes(t *testing.T) {
	const class = "InventoryFieldTypes"
	const probe = `@IsTest private class InventoryFieldTypes {
		@IsTest static void observe() {
			Map<String, Schema.SObjectType> objects = Schema.getGlobalDescribe();
			Map<String, Schema.SObjectField> campaign = objects.get('campaign').getDescribe().fields.getMap();
			for (String field : new List<String>{'HierarchyActualCost', 'HierarchyAmountAllOpportunities',
				'HierarchyAmountWonOpportunities', 'HierarchyBudgetedCost', 'HierarchyExpectedRevenue'}) {
				System.assertEquals('CURRENCY', campaign.get(field).getDescribe().getType().name(), field);
			}
			for (String field : new List<String>{'HierarchyNumberOfContacts', 'HierarchyNumberOfConvertedLeads',
				'HierarchyNumberOfLeads', 'HierarchyNumberOfOpportunities', 'HierarchyNumberOfResponses',
				'HierarchyNumberOfWonOpportunities'}) {
				System.assertEquals('INTEGER', campaign.get(field).getDescribe().getType().name(), field);
			}
			System.assertEquals('DOUBLE', campaign.get('HierarchyNumberSent').getDescribe().getType().name());
			Schema.SObjectType env = objects.get('DevopsEnvironment');
			if (env == null) {
				System.debug('absent');
			} else {
				Map<String, Schema.SObjectField> envFields = env.getDescribe().fields.getMap();
				System.assertEquals('STRING', envFields.get('ExternalId').getDescribe().getType().name());
				System.assertEquals('PICKLIST', envFields.get('Status').getDescribe().getType().name());
				System.debug('present');
			}
		}
	}`
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			want := []string{"absent"}
			if version >= 64 {
				want[0] = "present"
			}
			got, problem := runTier2SavedProbe(t, api, map[string]string{class: probe}, class, "observe")
			if problem != nil {
				t.Fatalf("%s: %s", problem.Type, problem.Message)
			}
			if !slices.Equal(got, want) {
				t.Errorf("field types %q, want %q", got, want)
			}
		})
	}
}
