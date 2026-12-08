package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// The SeeAllData capture reached describe and up to two queries. The record
// counts belong to the scratch org. Replay each reached query and compare
// field membership and the exact query exception at the saved class's API.
func TestExistingLookupObservationsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/nulls_order_existing_org_retry"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), readFixtureFile(t, filepath.Join(fixture, "scratch-def.json")))
	const classDir = "force-app/main/default/classes"
	metadata := readFixtureFile(t, filepath.Join(fixture, classDir, "NullExisting62.cls-meta.xml"))
	byAPI := map[string][][]string{}
	for _, row := range readObservationTable(t, filepath.Join(fixture, "org.tsv")) {
		byAPI[row[0]] = append(byAPI[row[0]], row)
	}
	if len(byAPI) != 19 {
		t.Fatalf("got %d API versions, want 19", len(byAPI))
	}
	const check = `
    private static void check(String obj, String field, Boolean present, Boolean reachedParents, String expectedError) {
        String label = obj + '.' + field;
        Schema.SObjectType objectType = Schema.getGlobalDescribe().get(obj);
        Boolean visible = objectType != null && objectType.getDescribe().fields.getMap().containsKey(field);
        System.assertEquals(present, visible, label);
        if (!visible) return;
        String actualError;
        try {
            Database.query('SELECT Id FROM '+obj+' WHERE '+field+' = null LIMIT 1');
            if (reachedParents) {
                Database.query('SELECT Id,'+field+' FROM '+obj+' WHERE '+field+' != null LIMIT 100');
            }
        } catch (Exception e) {
            actualError = e.getTypeName()+': '+e.getMessage().left(160);
        }
        System.assertEquals(expectedError, actualError, label);
    }
`
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		rows := byAPI[api]
		if len(rows) != 186 {
			t.Fatalf("%s has %d cases, want 186", api, len(rows))
		}
		class := fmt.Sprintf("LookupObservations%d", major)
		var body strings.Builder
		fmt.Fprintf(&body, "@IsTest(SeeAllData=true) private class %s {%s", class, check)
		// Keep each transaction below the SOQL limit even when both queries run.
		for group := 0; group < len(rows); group += 20 {
			fmt.Fprintf(&body, "@IsTest static void lookup%d() {\n", group)
			for _, row := range rows[group:min(group+20, len(rows))] {
				var observation map[string]string
				if err := json.Unmarshal([]byte(row[3]), &observation); err != nil {
					t.Fatal(err)
				}
				reason := observation["skip"]
				expectedError := "null"
				switch reason {
				case "field absent from describe", "no existing null child", "fewer than two existing distinct parents":
				default:
					message, ok := strings.CutPrefix(reason, "EXC ")
					if !ok {
						t.Fatalf("unexpected %s %s.%s observation %v", api, row[1], row[2], observation)
					}
					expectedError = conformanceApexString(message)
				}
				fmt.Fprintf(&body, "check(%s,%s,%t,%t,%s);\n", conformanceApexString(row[1]), conformanceApexString(row[2]), reason != "field absent from describe", reason == "fewer than two existing distinct parents", expectedError)
			}
			body.WriteString("}\n")
		}
		body.WriteString("}")
		path := filepath.Join(root, classDir, class+".cls")
		writeFile(t, path, body.String())
		writeFile(t, path+"-meta.xml", strings.ReplaceAll(metadata, "62.0", api))
	}
	run := Run(loadTestIndex(t, root), Options{Parallelism: 1, NoDiskCache: true})
	if s := run.Summary(); s.Total != 190 || s.Passed != 190 {
		for _, suite := range run.Suites {
			for _, tc := range suite.Cases {
				if tc.Problem != nil {
					t.Errorf("%s.%s: %s", tc.ClassName, tc.MethodName, tc.Problem.Message)
				}
			}
		}
		t.Fatalf("lookup probe summary: %+v", s)
	}
}
