package apextest

import "testing"

// Replay the AssignedResource.ServiceCrewId rows from each saved org.tsv.
func TestAssignedResourceCrewLookupInsert(t *testing.T) {
	for _, tc := range []struct{ family, key, want string }{
		{"service", "skip", "row 0; first error: INVALID_FIELD, This Service Resource is inactive"},
		{"rule", "skip", "row 0; first error: REQUIRED_FIELD_MISSING, Required fields are missing: [ServiceAppointmentId]"},
		{"staff", "ASC", "NLH"},
	} {
		t.Run(tc.family, func(t *testing.T) {
			runFieldServiceLookupTest(t, "66.0", "Map<String,Object> row = NullCore67.probeField('AssignedResource','ServiceCrewId');"+
				"System.assert(String.valueOf(row.get('"+tc.key+"')).contains('"+tc.want+"'), row);",
				"testdata/conformance/nulls_order_"+tc.family+"_lookup/project/force-app/main/default/classes/NullCore67.cls")
		})
	}
}

func TestServiceResourceDefaultTypeWithCrew(t *testing.T) {
	// The saved staff_retry probe inserts newSObject(null,true) rows with null and populated crew IDs.
	runFieldServiceLookupTest(t, "66.0", `
		Map<String,Object> row = NullCore67.probeField('ServiceResource','ServiceCrewId');
		System.assert(String.valueOf(row.get('skip')).contains('row 1; first error: FIELD_INTEGRITY_EXCEPTION, Invalid Resource Type'));
	`, "testdata/conformance/nulls_order_staff_retry_lookup/force-app/main/default/classes/NullCore67.cls")
}

func TestServiceResourcePayGroupRelationshipOrder(t *testing.T) {
	// The saved field-map token returned null in nulls_order_staff_retry_lookup/org.tsv.
	for _, api := range []string{"66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			runFieldServiceLookupTest(t, api, `
				Schema.SObjectField field = Schema.getGlobalDescribe().get('ServiceResource')
					.getDescribe().fields.getMap().get('PayGroupId');
				System.assertEquals(null, field.getDescribe().getRelationshipOrder());
			`)
		})
	}
}

func runFieldServiceLookupTest(t *testing.T, api, body string, dependencies ...string) {
	t.Helper()
	scratch := readTestFile(t, "testdata/conformance/nulls_order_timesheet_retry_lookup/scratch-def.json")
	source := "@IsTest private class LookupTest { @IsTest static void run() {" + body + "} }"
	runVMCoreSavedTest(t, "LookupTest.cls", []byte(source), []byte(scratch), api, vmCoreNativeObservation{Method: "run", Status: "pass"}, dependencies...)
}
