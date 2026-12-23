package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	typeofKeyOrderFixture = "testdata/conformance/query_projection_typeof_key_order"
	typeofOrderedProbe    = `OBS n=1 task=Id,WhatId,What what=Id,Note__c json={"What":{"Note__c":1,"Id":1},"WhatId":1,"Id":1}`
)

// Each saved test asserts the Task and What keySet sequences and the
// serialized key order in Apex, so observe=Pass is the native order. Each
// subtest cites its own row. The rows at APIs 62.0, 67.0 and 68.0 are
//
// NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:4 istest 62.0
// NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:6 istest 67.0
// NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:7 istest 68.0
func TestRestrictedTypeofKeyOrderNativeConformance(t *testing.T) {
	cases := readNativeTSV(t, typeofKeyOrderFixture+"/cases.tsv")
	rows := readNativeTSV(t, typeofKeyOrderFixture+"/org.tsv")
	if len(cases) != 9 || len(rows) != 30 {
		t.Fatal("expected nine key-order probes and thirty rows")
	}
	for _, probe := range cases {
		apis := "62.0 67.0 68.0"
		if probe["id"] == "LunarBaseOrder" {
			apis = "50.0 61.0 62.0 66.0 67.0 68.0"
		}
		if probe["apis"] != apis {
			t.Fatalf("unexpected probe: %v", probe)
		}
	}
	for _, row := range rows {
		if row["success"] != "Passed" || row["outcome"] != "observe=Pass" {
			t.Fatalf("expected a passing Apex assertion: %v", row)
		}
	}
	replayTypeofProbes(t, typeofKeyOrderFixture, cases, rows, func(t *testing.T, _ string, debug []string) {
		if len(debug) != 0 && !slices.Equal(debug, []string{typeofOrderedProbe}) {
			t.Errorf("local projection: got %v, want %s", debug, typeofOrderedProbe)
		}
	})
}

// The API 68.0 rows cover the single direct grant reader in the test method
// itself. Uncaptured shapes at that API keep the merge-base order.
func TestRestrictedTypeofKeyOrderAPI68Boundaries(t *testing.T) {
	const class = "LunarBaseOrder"
	const query = "SELECT Id, TYPEOF What WHEN OrbitCard__c THEN Note__c END FROM Task WHERE Id = :taskKey WITH USER_MODE"
	const assertion = "System.assertEquals('n=1 task=Id,WhatId,What what=Id,Note__c json={\"What\":{\"Note__c\":1,\"Id\":1},\"WhatId\":1,\"Id\":1}', value);"
	const grant = "insert as system new PermissionSetAssignment(AssigneeId = actor.Id, PermissionSetId = accessSet.Id);"
	const base = `OBS n=1 task=Id,What,WhatId what=Note__c,Id json={"WhatId":1,"What":{"Id":1,"Note__c":1},"Id":1}`
	probe := strings.Replace(readTestFile(t, typeofKeyOrderFixture+"/"+class+".apex"), assertion, "", 1)
	const field = "force-app/main/default/objects/OrbitCard__c/fields/Note__c.field-meta.xml"
	for _, tc := range []struct {
		name       string
		edits      [][2]string
		fieldEdits [][2]string
		want       string
	}{
		{name: "Email field", fieldEdits: [][2]string{{"<type>Text</type>", "<type>Email</type>"}, {"<length>", "<!--"}, {"</length>", "-->"}},
			edits: [][2]string{{"Note__c = 'blue'", "Note__c = 'reader@example.test'"}}, want: base},
		{name: "captured reader", want: typeofOrderedProbe},
		{name: "typed SOQL", edits: [][2]string{{"Database.query('" + query + "')", "[" + query + "]"}}, want: base},
		{name: "String bind", edits: [][2]string{{"Id taskKey", "String taskKey"}}, want: base},
		{name: "system mode", edits: [][2]string{{"WITH USER_MODE", "WITH SYSTEM_MODE"}}, want: base},
		{name: "helper frame", edits: [][2]string{{"System.runAs(reader) {", "System.runAs(reader) { read(taskKey); } } private static void read(Id taskKey) { {"}}, want: base},
		{name: "inherited sharing", edits: [][2]string{{"without sharing", "inherited sharing"}}, want: base},
		{name: "Standard User", edits: [][2]string{{"Minimum Access - Salesforce", "Standard User"}}, want: base},
		{name: "three direct grants", edits: [][2]string{{grant, grant +
			"for (PermissionSet extra : [SELECT Id FROM PermissionSet WHERE Name IN ('OrbitRead', 'OrbitNoEditTask') WITH SYSTEM_MODE]) {" +
			"insert as system new PermissionSetAssignment(AssigneeId = actor.Id, PermissionSetId = extra.Id); }"}}, want: base},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := probe
			for _, edit := range tc.edits {
				if !strings.Contains(source, edit[0]) {
					t.Fatalf("missing probe fragment %q", edit[0])
				}
				source = strings.Replace(source, edit[0], edit[1], 1)
			}
			root := stageTypeofProbe(t, typeofKeyOrderFixture, class, "68.0", source)
			if len(tc.fieldEdits) != 0 {
				path := filepath.Join(root, field)
				meta := readTestFile(t, path)
				for _, edit := range tc.fieldEdits {
					if !strings.Contains(meta, edit[0]) {
						t.Fatalf("missing field fragment %q", edit[0])
					}
					meta = strings.Replace(meta, edit[0], edit[1], 1)
				}
				writeFile(t, path, meta)
			}
			outcome, debug := runTypeofAccessProbe(t, root, class, "68.0")
			if outcome != "observe=Pass" || !slices.Equal(debug, []string{tc.want}) {
				t.Errorf("got %s %v, want %s", outcome, debug, tc.want)
			}
		})
	}
}
