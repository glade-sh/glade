package apextest_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
)

const otherTypeofOwner = "User other=new User(Alias='dsoth',LastName='DootSoqlQ7Other',Email='capture@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' WITH SYSTEM_MODE].Id,Username='DootSoqlQ7Other.'+System.now().getTime()+'@example.invalid');insert as system other;"

// Rule T1 in docs/api68/api68-query-proj-typeof-system.md. Each native case cites
// the first row of its block in query_projection_typeof/org.tsv; the block
// covers APIs 50–68 (default access 50–66). On the merge base these rows
// keep WhatId first, so every native case fails there.
func TestSystemTypeofNativeProjectionOrder(t *testing.T) {
	const query = "Database.query('SELECT Id,TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:tid WITH SYSTEM_MODE')"
	for _, tc := range []struct {
		name, api, method, old, replacement, field string
		native                                     bool
	}{
		{"NATIVE org.tsv:40 Database.query at 50", "50.0", "valid", "", "", "Phone", true},
		{"NATIVE org.tsv:58 Database.query at 68", "68.0", "valid", "", "", "Phone", true},
		{"NATIVE org.tsv:266 utility at same API", "68.0", "valid", "", "", "Phone", true},
		{"NATIVE org.tsv:266 utility at different API", "68.0", "valid", "", "", "Phone", true},
		{"NATIVE org.tsv:266 same class helper", "68.0", "valid", "", "", "Phone", true},
		{"NATIVE org.tsv:154 root alias", "68.0", "valid", "FROM Task WHERE Id=:tid WITH SYSTEM_MODE'))", "FROM Task tsk WHERE tsk.Id=:tid WITH SYSTEM_MODE'))", "Phone", true},
		{"NATIVE org.tsv:116 scalar task", "68.0", "valid", "o.put('rows',compact(" + query + "));", "Task scalar=" + query + "; o.put('rows',compact(new List<SObject>{scalar}));", "Phone", true},
		{"NATIVE org.tsv:97 literal task Id", "68.0", "valid", "WHERE Id=:tid WITH SYSTEM_MODE'))", "WHERE Id=\\''+tid+'\\' WITH SYSTEM_MODE'))", "Phone", true},
		{"NATIVE org.tsv:135 bind map overload", "68.0", "valid", query, "Database.queryWithBinds('SELECT Id,TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:tid',new Map<String,Object>{'tid'=>tid},AccessLevel.SYSTEM_MODE)", "Phone", true},
		{"NATIVE org.tsv:59 String task", "68.0", "valid", "Id tid=t.Id;", "String tid=String.valueOf(t.Id);", "Phone", true},
		{"NATIVE org.tsv:190 ELSE Id", "68.0", "valid", "THEN Phone END", "THEN Phone ELSE Id END", "Phone", true},
		{"NATIVE org.tsv:209 Fax", "68.0", "valid", "Phone", "Fax", "Fax", true},
		{"NATIVE org.tsv:228 LastModifiedDate", "68.0", "formatFunction", "FORMAT(CreatedDate)", "FORMAT(LastModifiedDate)", "Phone", true},
		{"NATIVE org.tsv:173 default mode at 50", "50.0", "valid", "WHERE Id=:tid WITH SYSTEM_MODE'))", "WHERE Id=:tid'))", "Phone", true},
		{"NATIVE org.tsv:189 default mode at 66", "66.0", "valid", "WHERE Id=:tid WITH SYSTEM_MODE'))", "WHERE Id=:tid'))", "Phone", true},
		// Saved at 49.0, the class runs at 50.0 (docs/RELEASE_POLICY.md).
		{"org.tsv:40 at 49", "49.0", "valid", "", "", "Phone", true},
		// Boundaries: no native row shows these shapes, so merge-base order stays.
		{"default mode at 67", "67.0", "valid", "WHERE Id=:tid WITH SYSTEM_MODE'))", "WHERE Id=:tid'))", "Phone", false},
		{"default mode at 68", "68.0", "valid", "WHERE Id=:tid WITH SYSTEM_MODE'))", "WHERE Id=:tid'))", "Phone", false},
		{"inline SOQL", "68.0", "valid", query, "[SELECT Id,TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:tid WITH SYSTEM_MODE]", "Phone", false},
		{"task bind list", "68.0", "valid", "WHERE Id=:tid WITH SYSTEM_MODE'))", "WHERE Id IN (:tid, null) WITH SYSTEM_MODE'))", "Phone", false},
		{"nested convertTimezone inline", "68.0", "valid", query, "[SELECT Id,FORMAT(convertTimezone(CreatedDate)),TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:tid WITH SYSTEM_MODE]", "Phone", false},
		{"Account owned by another user", "68.0", "valid", "Account a=new Account(Name='Q7',Phone='555');", otherTypeofOwner + "Account a=new Account(Name='Q7',Phone='555',OwnerId=other.Id);", "Phone", false},
		{"non-PHONE Account field", "68.0", "valid", "THEN Phone END", "THEN Name END", "Name", false},
		// org.tsv:135 records only the row count of the direct AccessLevel
		// overload; its populated map was not captured.
		{"direct AccessLevel overload", "68.0", "valid", "WHERE Id=:tid WITH SYSTEM_MODE'))", "WHERE Id=:tid',AccessLevel.SYSTEM_MODE))", "Phone", false},
		{"direct AccessLevel overload at 50", "50.0", "valid", "WHERE Id=:tid WITH SYSTEM_MODE'))", "WHERE Id=:tid',AccessLevel.SYSTEM_MODE))", "Phone", false},
		{"Task record bind default mode", "66.0", "valid", query, "Database.query('SELECT Id,TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:t')", "Phone", false},
		{"Task record bind direct AccessLevel", "68.0", "valid", query, "Database.query('SELECT Id,TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:t',AccessLevel.SYSTEM_MODE)", "Phone", false},
		{"Task record bind non-PHONE", "68.0", "valid", query, "Database.query('SELECT Id,TYPEOF What WHEN Account THEN Name END FROM Task WHERE Id=:t WITH SYSTEM_MODE')", "Name", false},
		// Every native row is an isolated test; org.tsv:228 has one FORMAT column.
		{"SeeAllData test", "68.0", "valid", "@IsTest(SeeAllData=false)", "@IsTest(SeeAllData=true)", "Phone", false},
		{"two FORMAT columns", "68.0", "formatFunction", "FORMAT(CreatedDate)", "FORMAT(CreatedDate),FORMAT(LastModifiedDate)", "Phone", false},
		{"Task owned by another user", "68.0", "valid", "Task t=new Task(Subject='Q7',WhatId=a.Id);", otherTypeofOwner + "Task t=new Task(Subject='Q7',WhatId=a.Id,OwnerId=other.Id);", "Phone", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := systemTypeofCapture(t, tc.api, tc.method, tc.old, tc.replacement, tc.name)
			assertTypeofOrder(t, raw, tc.field, tc.native)
		})
	}
	t.Run("Task record bind inline", func(t *testing.T) {
		const class = "DootSoqlQ7TestB1031"
		const inline = "[SELECT Id,TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:t WITH SYSTEM_MODE]"
		// A single record cannot bind to Id in inline SOQL (Nb34).
		// The dynamic Task query reports the same bind error at execution.
		root := systemTypeofProject(t, "68.0", "valid", query, inline, "")
		report := apextest.Run(c12LoadIndex(t, root), apextest.Options{
			SelectedClasses: []string{class}, SelectedMethod: "valid", NoDiskCache: true, Parallelism: 1,
		})
		if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
			t.Fatalf("expected one saved Apex test, got %v", report)
		}
		result := report.Suites[0].Cases[0]
		const want = "GLADESEMA_QUERY_BIND: Invalid bind expression type of Task for column of type Id"
		if result.Status != "compile_error" || result.Problem == nil || !strings.HasSuffix(result.Problem.Message, want) {
			t.Fatalf("expected %q at compile time, got %s %+v", want, result.Status, result.Problem)
		}
	})
}

func systemTypeofCapture(t *testing.T, api, method, old, replacement, name string) []byte {
	t.Helper()
	root := systemTypeofProject(t, api, method, old, replacement, name)
	return runProjectionScopeTest(t, root, "DootSoqlQ7TestB1031", method, "Q7."+method)
}

func systemTypeofProject(t *testing.T, api, method, old, replacement, name string) string {
	t.Helper()
	const class = "DootSoqlQ7TestB1031"
	const project = "testdata/conformance/soql_identity_c14/project"
	root := t.TempDir()
	path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	c12WriteFile(t, filepath.Join(root, "sfdx-project.json"), []byte(`{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`))
	c12WriteFile(t, path, c12Read(t, filepath.Join(project, "force-app/main/default/classes", class+".cls")))
	c12WriteFile(t, path+"-meta.xml", []byte("<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>"))
	if old != "" {
		replaceProjectionTestSource(t, path, old, replacement)
	}
	for _, route := range []string{"utility at same API", "utility at different API", "same class helper"} {
		if strings.HasSuffix(name, route) {
			moveProjectionToHelper(t, path, class, method, route)
		}
	}
	return root
}

// The capture transports the exception inside a deliberate assertion failure.
// Compare its type and full message at every captured class API (50–68).
// NATIVE reject-record-bind query_projection_typeof/org.tsv:78 istest 50.0
// NATIVE reject-record-bind query_projection_typeof/org.tsv:96 istest 68.0
// NATIVE reject-convertTimezone query_projection_typeof/org.tsv:247 istest 50.0
// NATIVE reject-convertTimezone query_projection_typeof/org.tsv:265 istest 68.0
func TestSystemTypeofQueryRejections(t *testing.T) {
	const path = "testdata/conformance/query_projection_typeof/org.tsv"
	rows := apextest.ReadNativeRouteTSV(t, path)
	for _, tc := range []struct {
		id, behavior, method, old, replacement string
	}{
		{"QP_typeof_record", "reject-record-bind", "valid", "WHERE Id=:tid WITH SYSTEM_MODE'))", "WHERE Id=:t WITH SYSTEM_MODE'))"},
		{"QP_typeof_timezone", "reject-convertTimezone", "formatFunction", "FORMAT(CreatedDate)", "FORMAT(convertTimezone(CreatedDate))"},
	} {
		seen := make(map[string]bool)
		for i, row := range rows {
			if row["id"] != tc.id {
				continue
			}
			api := row["api"]
			if seen[api] || row["class_api"] != api || row["route"] != "istest" || row["compiled"] != "true" {
				t.Fatalf("unexpected capture at %s:%d", path, i+2)
			}
			seen[api] = true
			// Route twin of the 68.0 record-bind row. The bind-map overload
			// has its own saved-class rows: NATIVE reject-record-bind-map
			// query_projection_typeof_probes/org.tsv:4 istest 68.0.
			if tc.id == "QP_typeof_record" && api == "68.0" {
				t.Run("reject-record-bind-map/"+api, func(t *testing.T) {
					const old = "Database.query('SELECT Id,TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:tid WITH SYSTEM_MODE')"
					const replacement = "Database.queryWithBinds('SELECT Id,TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id=:t',new Map<String,Object>{'t'=>t},AccessLevel.SYSTEM_MODE)"
					raw := systemTypeofCapture(t, api, tc.method, old, replacement, "")
					assertTypeofRejection(t, raw, row["outcome"])
				})
			}
			if api == "50.0" {
				t.Run(tc.behavior+"/saved at 49.0 runs at 50.0", func(t *testing.T) {
					raw := systemTypeofCapture(t, "49.0", tc.method, tc.old, tc.replacement, "")
					assertTypeofRejection(t, raw, row["outcome"])
				})
			}
			t.Run(tc.behavior+"/"+api, func(t *testing.T) {
				t.Logf("NATIVE %s query_projection_typeof/org.tsv:%d istest %s", tc.behavior, i+2, api)
				raw := systemTypeofCapture(t, api, tc.method, tc.old, tc.replacement, "")
				assertTypeofRejection(t, raw, row["outcome"])
			})
		}
		if len(seen) != 19 {
			t.Fatalf("%s has %d API versions, want 19", tc.id, len(seen))
		}
	}
}

func assertTypeofRejection(t *testing.T, raw []byte, outcome string) {
	t.Helper()
	var capture struct {
		Exception struct{ Stage, Type, Message string }
	}
	if err := json.Unmarshal(raw, &capture); err != nil {
		t.Fatal(err)
	}
	e := capture.Exception
	got := "run=Fail System.AssertException: Assertion Failed: OBS= [q EX=" + e.Type + ":" + e.Message + "]"
	if e.Stage != "query" || got != outcome {
		t.Fatalf("want %s, got %s", outcome, raw)
	}
}
