package apextest

import (
	"fmt"
	"testing"
)

func TestSavedLeadScalarInsertNative(t *testing.T) {
	rows, err := readTSV("testdata/conformance/saved_lookup_inputs/lead-defaults.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 20 {
		t.Fatalf("found %d rows, want header and 19 source versions", len(rows))
	}
	const source = `@IsTest private class LeadDefaults {
		@IsTest static void scalar() {
			Map<String,Object> observed = new Map<String,Object>();
			Schema.SObjectType token = Schema.getGlobalDescribe().get('lead');
			SObject seed = token.newSObject(null, true);
			for (String name : new List<String>{'DoNotCall','HasOptedOutOfEmail','HasOptedOutOfFax'}) {
				Schema.DescribeFieldResult d = token.getDescribe().fields.getMap().get(name).getDescribe();
				observed.put(name, new List<Object>{String.valueOf(seed.get(name)), d.isCreateable(), d.isUpdateable(), d.isDefaultedOnCreate()});
			}
			for (String mode : new List<String>{'default','user','system'}) {
				SObject row = token.newSObject(null, true);
				row.put('LastName', mode);
				row.put('Company', 'Lead control');
				Database.SaveResult res;
				if (mode == 'user') res = Database.insert(row, false, AccessLevel.USER_MODE);
				else if (mode == 'system') res = Database.insert(row, false, AccessLevel.SYSTEM_MODE);
				else res = Database.insert(row, false);
				observed.put(mode, new Map<String,Object>{'ok' => res.isSuccess()});
			}
			System.debug('OBS|' + JSON.serialize(observed));
		}
	}`
	for i, row := range rows[1:] {
		api := fmt.Sprintf("%d.0", 50+i)
		if row[0] != api || row[1] != "defaultsLead" {
			t.Fatalf("missing scalar Lead observation at API %s", api)
		}
		t.Run(api, func(t *testing.T) {
			lines, problem := runTier2SavedProbe(t, api, map[string]string{"LeadDefaults": source}, "LeadDefaults", "scalar")
			if problem != nil || len(lines) != 1 {
				t.Fatalf("scalar insert observation: %v, %v", lines, problem)
			}
			compareTier2DebugJSON(t, lines[0], "OBS|"+row[2])
		})
	}
}
