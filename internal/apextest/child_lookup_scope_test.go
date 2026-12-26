package apextest_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Rule C1 in docs/api68/api68-query-proj-child-lookup.md. At APIs 50-61 and
// 68 the lookup entry in getInaccessibleFields() is recorded only for the
// c11sharing_child_denied shape (org.tsv:4-6): Database.query run directly in
// the saved test method, outer `Id` then the child subquery `Id, Name` through
// the exact `__r` relationship, `WHERE Id =` one null, String or Id value, no
// child WHERE, ORDER BY, GROUP BY, LIMIT or FOR clause. Data-only variants of
// that query (query_projection_child/org.tsv deleted 28, hidden 41, missing
// 54, null 67, count 80, String 145, literal 171, scalar 184) record the same
// diagnostic and keep the same query shape, so they carry the lookup entry
// (child_lookup_denied_variants/org.tsv confirms the map for these classes).
// Inline SOQL (93/105) and the relationship without __r (197/209) record the
// diagnostic at 50 and 68; the record bind (158/170) fails as an invalid bind.
// At API 68 the diagnostic lists the lookup on every captured shape
// (child_lookup_api68_routes/org.tsv:2-12, child_lookup_api68_shapes/org.tsv:2);
// the relationship without __r keeps no lookup entry (routes org.tsv:17-20).
// Child GROUP BY and child FOR UPDATE raise their own query errors with {}
// at 50 and 68 (child_subquery_clause/org.tsv:2, 8;
// child_lookup_api68_shapes/org.tsv:2). Every other shape keeps the
// merge-base result, pinned below.
func TestDeniedChildLookupNativeVariants(t *testing.T) {
	const family = "c11sharing_child_denied"
	const class = "C11Q3R67C1"
	const original = "Database.query('SELECT Id,(SELECT Id,Name FROM '+childQueryName+') FROM '+objectName+' WHERE Id=:pid WITH USER_MODE')"
	const inline = "[SELECT Id,(SELECT Id,Name FROM OwnedChildren__r) FROM DootSecQ3B1031__c WHERE Id=:pid WITH USER_MODE]"
	withChild := func(child string) string {
		return "Database.query('SELECT Id,(" + child + ") FROM '+objectName+' WHERE Id=:pid WITH USER_MODE')"
	}
	const relationship = "Didn't understand relationship 'OwnedChildren__r' in FROM part of query call"
	lookup := map[string][]string{"DootSecQ3ChildB1031__c": {"Parent__c"}}
	empty := map[string][]string{}
	// An empty message means the query returned rows (merge base, no row).
	type outcome struct {
		message      string
		inaccessible map[string][]string
	}
	native := outcome{relationship, lookup}
	base := outcome{relationship, empty}
	for _, api := range []string{"49.0", "50.0", "68.0"} {
		for _, tc := range []struct {
			name, query, bind string
			want              outcome
			at68              *outcome
		}{
			{name: "NATIVE c11sharing_child_denied/org.tsv:4-6 captured query", query: original, want: native},
			{name: "NATIVE org.tsv:28 soft deleted parent", query: original, want: native},
			{name: "NATIVE org.tsv:41 invisible parent", query: original, want: native},
			{name: "NATIVE org.tsv:54 missing parent", query: original, bind: "Id.valueOf(String.valueOf(pid).substring(0,14)+'9'+String.valueOf(pid).substring(15))", want: native},
			{name: "NATIVE org.tsv:67 null parent", query: original, bind: "null", want: native},
			{name: "NATIVE org.tsv:80 two visible children", query: original, want: native},
			{name: "NATIVE org.tsv:145 String parent", query: original, want: native},
			{name: "NATIVE org.tsv:171 literal parent Id", query: original, want: native},
			{name: "NATIVE org.tsv:184 scalar parent", query: original, want: native},
			// At 50.0 the message-only rows and the cells with no native row keep
			// merge base. At 68.0 each cell names its value: the API 68
			// diagnostic lists the denied lookup on the captured shapes
			// (child_lookup_api68_routes/org.tsv:2-12,
			// child_lookup_api68_shapes/org.tsv:2), and a cell with no row
			// keeps merge base. The child GROUP BY and FOR UPDATE cells raise
			// their own query errors at 50.0 and 68.0.
			{name: "NATIVE org.tsv:93 and 105 and routes org.tsv:2 inline", query: inline, want: base, at68: &native},
			{name: "NATIVE org.tsv:106 and shapes org.tsv:2 child ORDER BY", query: withChild("SELECT Id,Name FROM '+childQueryName+' ORDER BY Name"), want: base, at68: &native},
			{name: "NATIVE org.tsv:119 and shapes org.tsv:2 child before Id", query: "Database.query('SELECT (SELECT Id,Name FROM '+childQueryName+'),Id FROM '+objectName+' WHERE Id=:pid WITH USER_MODE')", want: base, at68: &native},
			{name: "NATIVE org.tsv:132 and shapes org.tsv:2 reversed child projection", query: withChild("SELECT Name,Id FROM '+childQueryName+'"), want: base, at68: &native},
			{name: "NATIVE org.tsv:158 and 170 record bind", query: original, want: outcome{"Invalid bind expression type of DootSecQ3B1031__c for column of type Id", empty}},
			{name: "NATIVE org.tsv:197 and 209 relationship without __r", query: withChild("SELECT Id,Name FROM OwnedChildren"),
				want: outcome{"Didn't understand relationship 'OwnedChildren' in FROM part of query call", empty}},
			{name: "boundary unknown namespace relationship", query: withChild("SELECT Id,Name FROM zzq__OwnedChildren__r"),
				want: outcome{"sObject type 'zzq__OwnedChildren__r' is not supported", empty}},
			{name: "NATIVE org.tsv:210 and shapes org.tsv:2 same class helper", query: original, want: base, at68: &native},
			{name: "NATIVE org.tsv:210 and shapes org.tsv:2 utility at same API", query: original, want: base, at68: &native},
			{name: "boundary org.tsv:210 utility at different API", query: original, want: base},
			{name: "boundary child ORDER BY lookup DESC", query: withChild("SELECT Id,Name FROM '+childQueryName+' ORDER BY Parent__c DESC"), want: base,
				at68: &outcome{"No such column 'Parent__c' on entity 'DootSecQ3ChildB1031__c'", lookup}},
			// NATIVE child-clause-error child_subquery_clause/org.tsv:2 istest 50.0 and child_lookup_api68_shapes/org.tsv:2 istest 68.0
			{name: "child GROUP BY: NATIVE child_subquery_clause/org.tsv:2 at 50.0 and shapes org.tsv:2 at 68.0", query: withChild("SELECT Id,Name FROM '+childQueryName+' GROUP BY Id,Name"),
				want: outcome{"only root queries support aggregate expressions", empty}},
			{name: "child FOR UPDATE: NATIVE child_subquery_clause/org.tsv:2 at 50.0 and shapes org.tsv:2 at 68.0", query: withChild("SELECT Id,Name FROM '+childQueryName+' FOR UPDATE"),
				want: outcome{"unexpected token: 'FOR'", empty}},
			{name: "child WHERE: NATIVE shapes org.tsv:2 at 68.0, no row at 50.0", query: withChild("SELECT Id,Name FROM '+childQueryName+' WHERE Name!=null"), want: base, at68: &native},
			{name: "child LIMIT: NATIVE shapes org.tsv:2 at 68.0, no row at 50.0", query: withChild("SELECT Id,Name FROM '+childQueryName+' LIMIT 5"), want: base, at68: &native},
			{name: "parent Id inequality: NATIVE shapes org.tsv:2 at 68.0, no row at 50.0", query: "Database.query('SELECT Id,(SELECT Id,Name FROM '+childQueryName+') FROM '+objectName+' WHERE Id!=:pid WITH USER_MODE')", want: base, at68: &native},
			// No row: child clauses next to the captured GROUP BY and FOR
			// UPDATE keep merge base at 68.0 as well.
			{name: "boundary child GROUP BY with LIMIT", query: withChild("SELECT Id,Name FROM '+childQueryName+' GROUP BY Id,Name LIMIT 5"), want: base},
			{name: "boundary child FOR UPDATE with WHERE", query: withChild("SELECT Id,Name FROM '+childQueryName+' WHERE Name!=null FOR UPDATE"), want: base},
			{name: "boundary child FOR VIEW", query: withChild("SELECT Id,Name FROM '+childQueryName+' FOR VIEW"), want: base},
			{name: "boundary child FOR REFERENCE", query: withChild("SELECT Id,Name FROM '+childQueryName+' FOR REFERENCE"), want: base},
			{name: "boundary child OFFSET", query: withChild("SELECT Id,Name FROM '+childQueryName+' LIMIT 5 OFFSET 1"), want: base},
		} {
			name, want := tc.name, tc.want
			if api == "68.0" && tc.at68 != nil {
				want = *tc.at68
			}
			if api == "49.0" {
				// A class below 50.0 runs as at 50.0 (docs/RELEASE_POLICY.md).
				switch {
				case strings.HasPrefix(tc.name, "NATIVE c11sharing_child_denied"):
					name = "captured query as at 50.0: NATIVE c11sharing_child_denied/org.tsv:5"
				case strings.HasPrefix(tc.name, "child GROUP BY:"):
					name = "child GROUP BY as at 50.0: NATIVE child_subquery_clause/org.tsv:2"
				case strings.HasPrefix(tc.name, "child FOR UPDATE:"):
					name = "child FOR UPDATE as at 50.0: NATIVE child_subquery_clause/org.tsv:2"
				default:
					continue
				}
			}
			t.Run(api+"/"+name, func(t *testing.T) {
				root := t.TempDir()
				if err := os.CopyFS(root, os.DirFS(filepath.Join("testdata/conformance", family, "project"))); err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, "packet/classes", class+".cls")
				c12WriteFile(t, path+"-meta.xml", []byte("<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>"))
				switch {
				case strings.HasSuffix(tc.name, "two visible children"):
					replaceProjectionTestSource(t, path, "verifySeed(visibleChild);verifySeed(hiddenChild);",
						"verifySeed(visibleChild);verifySeed(hiddenChild); insert as system new DootSecQ3ChildB1031__c(Name='extra',Parent__c=p.Id,OwnerId=r.Id);")
				case strings.HasSuffix(tc.name, "soft deleted parent"), strings.HasSuffix(tc.name, "invisible parent"):
					change := "delete as system p;"
					if strings.HasSuffix(tc.name, "invisible parent") {
						change = "p.OwnerId=adminId; update as system p;"
					}
					replaceProjectionTestSource(t, path, "'fixture nonempty actual child relationship');", "'fixture nonempty actual child relationship'); "+change)
					replaceProjectionTestSource(t, path, "assertEquals(1,[SELECT COUNT() FROM DootSecQ3B1031__c WHERE Id=:pid", "assertEquals(0,[SELECT COUNT() FROM DootSecQ3B1031__c WHERE Id=:pid")
				}
				prefix, query := "List<SObject> selected=", tc.query
				if tc.bind != "" {
					prefix = "Id otherParent=" + tc.bind + "; " + prefix
					query = strings.Replace(query, ":pid", ":otherParent", 1)
				}
				switch {
				case strings.HasSuffix(tc.name, "scalar parent"):
					prefix, query = "SObject scalar="+original+"; List<SObject> selected=new List<SObject>{scalar}", ""
				case strings.HasSuffix(tc.name, "literal parent Id"):
					query = strings.Replace(query, ":pid", `\''+pid+'\'`, 1)
				case strings.HasSuffix(tc.name, "String parent"):
					prefix = "String parentKey=String.valueOf(pid); " + prefix
					query = strings.Replace(query, ":pid", ":parentKey", 1)
				case strings.HasSuffix(tc.name, "record bind"):
					query = strings.Replace(query, ":pid", ":p", 1)
				}
				replaceProjectionTestSource(t, path, "List<SObject> selected="+original, prefix+query)
				for _, route := range []string{"same class helper", "utility at same API", "utility at different API"} {
					if strings.HasSuffix(tc.name, route) {
						moveProjectionToHelper(t, path, class, "positiveChildProjection", route)
					}
				}
				raw := runProjectionScopeTest(t, root, class, "positiveChildProjection", "c11.Q3.restricted.api67|Q3.positiveChildProjection")
				if os.Getenv("CHILD_LOOKUP_DISCOVER") != "" {
					t.Logf("RAW %s", raw)
				}
				var got struct {
					Status    string
					Exception struct {
						Type, Stage, Message string
						Inaccessible         map[string][]string
					}
				}
				if err := json.Unmarshal(raw, &got); err != nil {
					t.Fatal(err)
				}
				if want.message == "" {
					if got.Status != "observed" {
						t.Fatalf("expected the merge-base observed rows, got %s", raw)
					}
					return
				}
				if got.Status != "operation_exception" || got.Exception.Type != "System.QueryException" || got.Exception.Stage != "query" ||
					!strings.Contains(got.Exception.Message, want.message) ||
					got.Exception.Inaccessible == nil || !reflect.DeepEqual(got.Exception.Inaccessible, want.inaccessible) {
					t.Fatalf("expected %q with field map %v, got %s", want.message, want.inaccessible, raw)
				}
			})
		}
	}
}
