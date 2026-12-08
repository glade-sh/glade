package apextest

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestNamedStandardLookupFieldInventories(t *testing.T) {
	const dir = "testdata/conformance/g3fix_058_field_names/discovery"
	objects := strings.Fields("Account AssignedResource CollaborationGroup CommSubscriptionConsent ContactPointConsent ListEmail MessagingChannel MessagingEndUser MessagingSession PartyConsent WorkDemographic WorkOrderLineItem WorkforceCapacity WorkforceCapacityUnit")
	native := make(map[string]map[string][]string)
	for _, row := range tier2NativeRows(t, dir+"/org.tsv") {
		if !slices.Contains(objects, row[0]) {
			continue
		}
		var fields []string
		if err := json.Unmarshal([]byte(row[2]), &fields); err != nil {
			t.Fatal(err)
		}
		slices.Sort(fields)
		for _, api := range strings.Split(row[1], ",") {
			if native[api] == nil {
				native[api] = make(map[string][]string)
			}
			native[api][row[0]] = fields
		}
	}
	// The saved Apex helper emits the count and sorted chunks of at most twenty.
	const class = "StandardFieldInventory"
	source := `@IsTest private class StandardFieldInventory {
       static void fields(String objectName) {
         Schema.SObjectType token = Schema.getGlobalDescribe().get(objectName);
         if (token == null) {
           System.debug('FIELD-NAMES|' + JSON.serialize('absent'));
           return;
         }
         List<String> names = new List<String>();
         for (Schema.SObjectField f : token.getDescribe().fields.getMap().values()) {
           names.add(f.getDescribe().getName());
         }
         names.sort();
         System.debug('FIELD-NAMES|' + JSON.serialize(names.size()));
         for (Integer i=0; i<names.size(); i+=20) {
           List<String> chunk = new List<String>();
           for (Integer j=i; j<names.size() && j<i+20; j++) chunk.add(names[j]);
           System.debug('FIELD-NAMES|' + JSON.serialize(chunk));
         }
       }
       @IsTest static void inventory() {
         for (String name : new List<String>{'` + strings.Join(objects, "','") + `','AbsentFieldListControl__c'}) fields(name);
       }
    }`
	for v := 50; v <= 68; v++ {
		api := fmt.Sprintf("%d.0", v)
		t.Run(api, func(t *testing.T) {
			var want []string
			for _, obj := range objects {
				fields, ok := native[api][obj]
				if !ok {
					t.Fatalf("missing native inventory for %s", obj)
				}
				if fields == nil {
					want = append(want, `FIELD-NAMES|"absent"`)
					continue
				}
				want = append(want, "FIELD-NAMES|"+strconv.Itoa(len(fields)))
				for chunk := range slices.Chunk(fields, 20) {
					encoded, err := json.Marshal(chunk)
					if err != nil {
						t.Fatal(err)
					}
					want = append(want, "FIELD-NAMES|"+string(encoded))
				}
			}
			want = append(want, `FIELD-NAMES|"absent"`)
			got, problem := runTier2SavedProbe(t, api, map[string]string{class: source}, class, "inventory")
			if problem != nil {
				t.Fatal(problem)
			}
			if len(got) != len(want) {
				t.Fatalf("got %d debug records, native %d", len(got), len(want))
			}
			for i, line := range want {
				if got[i] != line {
					t.Errorf("record %d: got %s, native %s", i, got[i], line)
				}
			}
		})
	}
}
