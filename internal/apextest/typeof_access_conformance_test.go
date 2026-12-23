package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

const (
	typeofAccessFixture  = "testdata/conformance/query_projection_typeof_access"
	typeofAccessQuery    = "SELECT Id, TYPEOF What WHEN OrbitCard__c THEN Note__c END FROM Task WHERE Id = :taskKey WITH USER_MODE"
	typeofBaseProjection = `OBS n=1 task=Id,What,WhatId what=Note__c,Id json={"WhatId":1,"What":{"Id":1,"Note__c":1},"Id":1}`
)

// The export records success or the full exception. Only the local regression
// checks below read debug output. The native success rows contain no key order.
// Each subtest cites its own row. The API 61.0 cases are
//
// NATIVE mixed-group query_projection_typeof_access/org.tsv:2 istest 61.0
// NATIVE two-grants query_projection_typeof_access/org.tsv:8 istest 61.0
// NATIVE inaccessible-What query_projection_typeof_access/org.tsv:14 istest 61.0
// NATIVE no-EditTask query_projection_typeof_access/org.tsv:20 istest 61.0
// NATIVE with-sharing query_projection_typeof_access/org.tsv:26 istest 61.0
// NATIVE public-target query_projection_typeof_access/org.tsv:32 istest 61.0
func TestRestrictedTypeofAccessNativeConformance(t *testing.T) {
	cases := readNativeTSV(t, typeofAccessFixture+"/cases.tsv")
	rows := readNativeTSV(t, typeofAccessFixture+"/org.tsv")
	if len(cases) != 6 || len(rows) != 36 {
		t.Fatal("expected six TYPEOF probes at six APIs")
	}
	for _, probe := range cases {
		if probe["apis"] != "61.0 62.0 63.0 66.0 67.0 68.0" {
			t.Fatalf("unexpected probe: %v", probe)
		}
	}
	replayTypeofProbes(t, typeofAccessFixture, cases, rows, func(t *testing.T, api string, debug []string) {
		// The assertion probes in query_projection_typeof_assertions (61.0,
		// 63.0, 66.0) and query_projection_typeof_key_order (62.0, 67.0,
		// 68.0) establish this order for each variant at every API here.
		want := typeofOrderedProbe
		if !slices.Equal(debug, []string{want}) {
			t.Errorf("local projection: got %v, want %s", debug, want)
		}
	})
}

// These saved tests assert the full lookup diagnostic or the row count,
// both keySet sequences and the nested JSON string inside observe itself.
// Each subtest cites its own row. The API 61.0 cases are
//
// NATIVE LunarReadOnlyParent query_projection_typeof_assertions/org.tsv:2 istest 61.0
// NATIVE LunarMixedGroup query_projection_typeof_assertions/org.tsv:8 istest 61.0
// NATIVE LunarTwoGrants query_projection_typeof_assertions/org.tsv:11 istest 61.0
// NATIVE LunarNoEditTask query_projection_typeof_assertions/org.tsv:14 istest 61.0
// NATIVE LunarWithSharing query_projection_typeof_assertions/org.tsv:17 istest 61.0
// NATIVE LunarPublic query_projection_typeof_assertions/org.tsv:20 istest 61.0
func TestRestrictedTypeofAssertionsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/query_projection_typeof_assertions"
	cases := readNativeTSV(t, fixture+"/cases.tsv")
	rows := readNativeTSV(t, fixture+"/org.tsv")
	if len(cases) != 6 || len(rows) != 21 {
		t.Fatal("expected six lookup denials and fifteen projection assertions")
	}
	for _, probe := range cases {
		apis := "61.0 63.0 66.0"
		if probe["id"] == "LunarReadOnlyParent" {
			apis = "61.0 62.0 63.0 66.0 67.0 68.0"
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
	replayTypeofProbes(t, fixture, cases, rows, nil)
}

// These saved tests vary what the grants contain rather than how many there
// are: a single set with a read-only parent field, an added group whose only
// member grants nothing, and a second direct set that grants only the parent
// field and object read. Each asserts the ordered projection in Apex. Each
// subtest cites its own row. The first row per case is
//
// NATIVE LunarReadOnlyOrder query_projection_typeof_grants/org.tsv:2 istest 50.0
// NATIVE LunarHollowGroup query_projection_typeof_grants/org.tsv:6 istest 61.0
// NATIVE LunarPlainSecond query_projection_typeof_grants/org.tsv:9 istest 61.0
func TestRestrictedTypeofGrantContentsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/query_projection_typeof_grants"
	cases := readNativeTSV(t, fixture+"/cases.tsv")
	rows := readNativeTSV(t, fixture+"/org.tsv")
	if len(cases) != 3 || len(rows) != 10 {
		t.Fatal("expected three grant-content probes and ten rows")
	}
	for _, probe := range cases {
		apis := "61.0 63.0 66.0"
		if probe["id"] == "LunarReadOnlyOrder" {
			apis = "50.0 61.0 63.0 66.0"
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
	replayTypeofProbes(t, fixture, cases, rows, func(t *testing.T, _ string, debug []string) {
		want := `OBS n=1 task=Id,WhatId,What what=Id,Note__c json={"What":{"Note__c":1,"Id":1},"WhatId":1,"Id":1}`
		if !slices.Equal(debug, []string{want}) {
			t.Errorf("local projection: got %v, want %s", debug, want)
		}
	})
}

func replayTypeofProbes(t *testing.T, fixture string, cases, rows []map[string]string, checkDebug func(*testing.T, string, []string)) {
	t.Helper()
	sources := map[string]string{}
	for _, probe := range cases {
		if probe["route"] != "istest" {
			t.Fatalf("unexpected probe: %v", probe)
		}
		for _, api := range strings.Fields(probe["apis"]) {
			sources[probe["id"]+"/"+api] = probe["file"]
		}
	}
	for i, row := range rows {
		class, api := row["id"], row["api"]
		key := class + "/" + api
		file := sources[key]
		if file == "" || row["route"] != "istest" || row["compiled"] != "true" || row["class_api"] != api ||
			row["trigger_api"] != "n/a" || row["residue"] != "n/a" {
			t.Fatalf("inconsistent or duplicate native row %d: %v", i+2, row)
		}
		delete(sources, key)
		citation := fmt.Sprintf("NATIVE %s %s/org.tsv:%d istest %s", class, filepath.Base(fixture), i+2, api)
		t.Run(citation, func(t *testing.T) {
			source := readTestFile(t, filepath.Join(fixture, file))
			root := stageTypeofProbe(t, fixture, class, api, source)
			outcome, debug := runTypeofAccessProbe(t, root, class, api)
			if outcome != row["outcome"] {
				t.Fatalf("native %q, Glade %q, debug %v", row["outcome"], outcome, debug)
			}
			if row["success"] == "Failed" && strings.HasPrefix(outcome, "observe=Fail System.QueryException: ") {
				return
			}
			if row["success"] != "Passed" || outcome != "observe=Pass" {
				t.Fatalf("inconsistent native outcome: %v", row)
			}

			if checkDebug != nil {
				checkDebug(t, api, debug)
			}
		})
	}
	if len(sources) != 0 {
		t.Fatalf("missing native rows for %v", sources)
	}
}

func stageTypeofAccessProbe(t *testing.T, class, api, source string) string {
	t.Helper()
	return stageTypeofProbe(t, typeofAccessFixture, class, api, source)
}

func stageTypeofProbe(t *testing.T, fixture, class, api, source string) string {
	t.Helper()
	root := t.TempDir()
	copyTreePlain(t, fixture+"/force-app", filepath.Join(root, "force-app"))
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	file := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	writeFile(t, file, source)
	writeFile(t, file+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	return root
}

func runTypeofAccessProbe(t *testing.T, root, class, api string) (string, []string) {
	t.Helper()
	index := loadTestIndex(t, root)
	var debug []string
	opts := Options{SelectedClasses: []string{class}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1,
		debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) }}
	if tests := Discover(index, opts); len(tests) != 1 || tests[0].APIVersion != api {
		t.Fatalf("expected one test at API %s, got %v", api, tests)
	}
	report := Run(index, opts)
	if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
		t.Fatalf("expected one observation: %+v", report.Summary())
	}
	result := report.Suites[0].Cases[0]
	if result.Status == testreport.StatusPass && result.Problem == nil {
		return "observe=Pass", debug
	}
	if result.Status != testreport.StatusFail || result.EntryNotRun || result.Problem == nil {
		t.Fatalf("unexpected probe result: %s %+v", result.Status, result.Problem)
	}
	return "observe=Fail " + result.Problem.Type + ": " + result.Problem.NativeResultMessage(), debug
}

// NATIVE inaccessible-What query_projection_typeof_access/org.tsv:17 istest 66.0
// Same lookup with a renamed entry, mixed case, an unrelated package and
// lookalike identifiers in a comment and in another class.
func TestRestrictedTypeofAccessRenamedEntry(t *testing.T) {
	const class = "ActivityReader"
	source := strings.NewReplacer("OrbitOmitWhat", class, "taskKey", "rowId",
		"TYPEOF What", "typeOf wHaT", "List<SObject> rows", "/* OrbitAccess Task.WhatId */ List<SObject> rows",
	).Replace(readTestFile(t, typeofAccessFixture+"/OrbitOmitWhat.apex"))
	root := stageTypeofAccessProbe(t, class, "66.0", source)
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true},{"path":"extra"}],"sourceApiVersion":"66.0"}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	writeFile(t, filepath.Join(root, "extra/classes/OrbitOmitWhat.cls"), "public class OrbitOmitWhat { public static void observe() {} }")
	outcome, _ := runTypeofAccessProbe(t, root, class, "66.0")
	for _, row := range readNativeTSV(t, typeofAccessFixture+"/org.tsv") {
		if row["id"] == "OrbitOmitWhat" && row["api"] == "66.0" {
			if outcome != row["outcome"] {
				t.Fatalf("native %q, Glade %q", row["outcome"], outcome)
			}
			return
		}
	}
	t.Fatal("missing lookup denial at API 66.0")
}

// These uncaptured lookups keep the merge-base result with WhatId unreadable.
func TestRestrictedTypeofAccessBoundaries(t *testing.T) {
	const class = "OrbitOmitWhat"
	probe := readTestFile(t, typeofAccessFixture+"/"+class+".apex")
	const classFile = "classes/" + class + ".cls"
	const grantFile = "permissionsets/OrbitNoWhat.permissionset-meta.xml"
	const objectFile = "objects/OrbitCard__c/OrbitCard__c.object-meta.xml"
	for _, tc := range []struct{ name, api, file, old, replacement string }{
		{"earlier API", "60.0", "", "", ""},
		{"intervening API 64", "64.0", "", "", ""},
		{"intervening API 65", "65.0", "", "", ""},
		{"read-only parent before 61", "60.0", grantFile, "<editable>true", "<editable>false"},
		{"read-only parent at 64", "64.0", grantFile, "<editable>true", "<editable>false"},
		{"read-only parent at 65", "65.0", grantFile, "<editable>true", "<editable>false"},
		{"typed SOQL", "66.0", classFile, "Database.query('" + typeofAccessQuery + "')", "[" + typeofAccessQuery + "]"},
		{"system mode", "66.0", classFile, "WITH USER_MODE", "WITH SYSTEM_MODE"},
		{"String bind", "66.0", classFile, "Id taskKey", "String taskKey"},
		{"helper", "66.0", classFile, "void observe() {", "void observe() { read(); } private static void read() {"},
		{"with sharing and no lookup grant", "66.0", classFile, "without sharing", "with sharing"},
		{"public target and no lookup grant", "66.0", objectFile, "<sharingModel>Private", "<sharingModel>ReadWrite"},
		{"neither lookup nor EditTask grant", "66.0", grantFile, "<enabled>true</enabled>", "<enabled>false</enabled>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := stageTypeofAccessProbe(t, class, tc.api, probe)
			if tc.file != "" {
				file := filepath.Join(root, "force-app/main/default", tc.file)
				source := readTestFile(t, file)
				if !strings.Contains(source, tc.old) {
					t.Fatalf("missing probe fragment %q", tc.old)
				}
				writeFile(t, file, strings.Replace(source, tc.old, tc.replacement, 1))
			}
			outcome, debug := runTypeofAccessProbe(t, root, class, tc.api)
			want := `OBS n=1 whatReadable=false task=Id,What,WhatId what=Note__c,Id json={"WhatId":1,"What":{"Id":1,"Note__c":1},"Id":1}`
			if outcome != "observe=Pass" || !slices.Equal(debug, []string{want}) {
				t.Errorf("want merge-base projection, got %s %v", outcome, debug)
			}
		})
	}
}

// The original order-preserving rows cover one direct grant with EditTask,
// a private target and a without-sharing entry. The grant and sharing
// variants have no observations below 61.0 or between 63.0 and 66.0.
func TestRestrictedTypeofGrantAPIBoundaries(t *testing.T) {
	for _, class := range []string{"OrbitMixedGroup", "OrbitTwoGrants", "OrbitOmitEdit", "OrbitWithSharing", "OrbitPublic"} {
		probe := readTestFile(t, typeofAccessFixture+"/"+class+".apex")
		for _, api := range []string{"60.0", "64.0", "65.0"} {
			t.Run(class+"/"+api, func(t *testing.T) {
				root := stageTypeofAccessProbe(t, class, api, probe)
				outcome, debug := runTypeofAccessProbe(t, root, class, api)
				if outcome != "observe=Pass" || !slices.Equal(debug, []string{typeofBaseProjection}) {
					t.Errorf("want merge-base projection, got %s %v", outcome, debug)
				}
			})
		}
	}
}

// The five successful variants change one grant or sharing condition at a
// time. Typed SOQL, other sharing modes and combined changes keep base order.
func TestRestrictedTypeofGrantContextBoundaries(t *testing.T) {
	const assignExtra = "insert as system new PermissionSetAssignment(AssigneeId = actor.Id, PermissionSetId = extra.Id);"
	for _, tc := range []struct{ name, class, old, replacement string }{
		{"typed SOQL with group", "OrbitMixedGroup", "Database.query('" + typeofAccessQuery + "')", "[" + typeofAccessQuery + "]"},
		{"inherited sharing", "OrbitWithSharing", "with sharing", "inherited sharing"},
		{"public with sharing", "OrbitPublic", "without sharing", "with sharing"},
		{"with sharing without EditTask", "OrbitOmitEdit", "without sharing", "with sharing"},
		{"three direct grants", "OrbitTwoGrants", assignExtra, assignExtra +
			"PermissionSet third = [SELECT Id FROM PermissionSet WHERE Name = 'OrbitNoEditTask' WITH SYSTEM_MODE];" +
			"insert as system new PermissionSetAssignment(AssigneeId = actor.Id, PermissionSetId = third.Id);"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			probe := readTestFile(t, typeofAccessFixture+"/"+tc.class+".apex")
			source := strings.Replace(probe, tc.old, tc.replacement, 1)
			if source == probe {
				t.Fatalf("missing probe fragment %q", tc.old)
			}
			root := stageTypeofAccessProbe(t, tc.class, "66.0", source)
			outcome, debug := runTypeofAccessProbe(t, root, tc.class, "66.0")
			if outcome != "observe=Pass" || !slices.Equal(debug, []string{typeofBaseProjection}) {
				t.Errorf("want merge-base projection, got %s %v", outcome, debug)
			}
		})
	}
}
