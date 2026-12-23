package apextest_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

const childLookupAPI68Routes = "testdata/conformance/child_lookup_api68_routes"

// TestChildLookupAPI68RoutesNative replays every row of
// child_lookup_api68_routes/org.tsv. Each probe method asserts
// "<exception> | <getInaccessibleFields()>". A Pass method keeps the probe's
// assertion; a Fail method is rewritten to assert the native value after
// "Actual: ". Every method must then pass.
//
//	NATIVE lookup-map child_lookup_api68_routes/org.tsv:2 istest 68.0 (inline child WHERE, LIMIT, ORDER BY, parent Name, plain)
//	NATIVE lookup-map child_lookup_api68_routes/org.tsv:3 istest 68.0 (scalar assignment)
//	NATIVE for-loop-bind child_lookup_api68_routes/org.tsv:3 istest 68.0 (inline SOQL for loop: Variable does not exist: tmpVar1, {})
//	NATIVE lookup-map child_lookup_api68_routes/org.tsv:4 istest 68.0 (0 and 2 rows)
//	NATIVE lookup-map child_lookup_api68_routes/org.tsv:5 istest 68.0 (custom lookup to Account)
//	NATIVE lookup-map child_lookup_api68_routes/org.tsv:6 istest 68.0 (nested runAs, runAs of the current user)
//	NATIVE lookup-map child_lookup_api68_routes/org.tsv:7 istest 68.0 (with, inherited, no sharing inner class)
//	NATIVE lookup-map child_lookup_api68_routes/org.tsv:8 istest 68.0 (API 68 after-insert trigger)
//	NATIVE lookup-map child_lookup_api68_routes/org.tsv:9-12 istest 50.0 62.0 67.0 68.0 (API 68 helper, chain 60 to 68)
//	NATIVE invalid-record-bind child_lookup_api68_routes/org.tsv:7-24 istest 50.0 55.0 61.0 62.0 67.0 68.0
//	NATIVE relationship-before-bind child_lookup_api68_routes/org.tsv:17-20 istest 50.0 55.0 61.0 68.0 (Kids without __r)
func TestChildLookupAPI68RoutesNative(t *testing.T) {
	replayChildLookupProbeRows(t, childLookupAPI68Routes, 23, false)
}

const childLookupAPI68Shapes = "testdata/conformance/child_lookup_api68_shapes"

// TestChildLookupAPI68ShapesNative replays every row of
// child_lookup_api68_shapes/org.tsv the same way. That capture deployed every
// class and the trigger at the row API, so the replay does too.
//
//	NATIVE lookup-map child_lookup_api68_shapes/org.tsv:2 istest 68.0 (dynamic Database.query: plain, child ORDER BY Name,
//	child first, Name,Id, child WHERE, child LIMIT, parent Id !=, same-class helper, utility class)
//	NATIVE child-group-by child_lookup_api68_shapes/org.tsv:2 istest 68.0 (only root queries support aggregate expressions, {})
//	NATIVE child-for-update child_lookup_api68_shapes/org.tsv:2 istest 68.0 (unexpected token: 'FOR', {})
//	NATIVE for-loop-bind child_lookup_api68_shapes/org.tsv:3 istest 68.0 (two binds, list batch, child-only bind, null bind,
//	utility class, API 68 trigger: Variable does not exist: tmpVar1, {})
//	NATIVE relationship-before-bind child_lookup_api68_shapes/org.tsv:4-6 istest 50.0 61.0 68.0 (Kids without __r and a
//	record bind: with sharing inner class, utility SObject parameter, nested runAs, after-insert trigger)
func TestChildLookupAPI68ShapesNative(t *testing.T) {
	replayChildLookupProbeRows(t, childLookupAPI68Shapes, 5, true)
}

// replayChildLookupProbeRows runs each org.tsv row of dir against its probe
// class. allAtAPI moves every class and trigger to the row's API (phase
// captures); otherwise only the probe class moves.
func replayChildLookupProbeRows(t *testing.T, dir string, wantRows int, allAtAPI bool) {
	files := map[string]string{}
	for _, row := range readTSVRows(t, filepath.Join(dir, "cases.tsv")) {
		files[row.fields[0]] = strings.TrimSuffix(row.fields[2], ".cls")
	}
	rows := readTSVRows(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != wantRows {
		t.Fatalf("expected %d native rows, got %d", wantRows, len(rows))
	}
	for _, row := range rows {
		id, api, route, outcome := row.fields[0], row.fields[1], row.fields[2], row.fields[5]
		class := files[id]
		if class == "" || route != "istest" || row.fields[6] != api {
			t.Fatalf("org.tsv:%d does not match cases.tsv: %v", row.line, row.fields)
		}
		t.Run(fmt.Sprintf("NATIVE %s/org.tsv:%d istest %s %s", filepath.Base(dir), row.line, api, id), func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(dir, "project"))); err != nil {
				t.Fatal(err)
			}
			classes := filepath.Join(root, "force-app", "main", "default", "classes")
			metas := []string{filepath.Join(classes, class+".cls-meta.xml")}
			if allAtAPI {
				more, err := filepath.Glob(filepath.Join(root, "force-app", "main", "default", "*", "*-meta.xml"))
				if err != nil {
					t.Fatal(err)
				}
				metas = more
			}
			for _, meta := range metas {
				kind := "ApexClass"
				if strings.HasSuffix(meta, ".trigger-meta.xml") {
					kind = "ApexTrigger"
				} else if !strings.HasSuffix(meta, ".cls-meta.xml") {
					continue
				}
				c12WriteFile(t, meta, []byte(`<`+kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></`+kind+`>`))
			}
			path := filepath.Join(classes, class+".cls")
			source := string(c12Read(t, path))
			var methods []string
			for _, part := range strings.Split(outcome, "; ") {
				method, result, ok := strings.Cut(part, "=")
				if !ok {
					t.Fatalf("unexpected outcome %q", part)
				}
				methods = append(methods, method)
				if result == "Pass" {
					continue
				}
				_, rest, okExpected := strings.Cut(result, ": Expected: ")
				expected, actual, okActual := strings.Cut(rest, ", Actual: ")
				if !strings.HasPrefix(result, "Fail ") || !okExpected || !okActual {
					t.Fatalf("unexpected outcome %q", part)
				}
				source = rewriteProbeExpectation(t, source, method, expected, actual)
			}
			c12WriteFile(t, path, []byte(source))
			cases := runChildLookupClass(t, root, class)
			for _, method := range methods {
				c, found := cases[method]
				if !found {
					t.Fatalf("%s.%s did not run", class, method)
				}
				if c.Status != testreport.StatusPass {
					t.Errorf("%s.%s at %s: want the native value, got %s %v", class, method, api, c.Status, c.Problem)
				}
			}
			if len(cases) != len(methods) {
				t.Fatalf("ran %d methods, the row records %d", len(cases), len(methods))
			}
		})
	}
}

// rewriteProbeExpectation replaces the asserted value of one probe method.
func rewriteProbeExpectation(t *testing.T, source, method, expected, actual string) string {
	t.Helper()
	escape := func(s string) string { return strings.ReplaceAll(s, "'", `\'`) }
	start := strings.Index(source, " static void "+method+"(){")
	if start < 0 {
		t.Fatalf("method %s not found", method)
	}
	const open, close = "CLProbeUtil.check('", "',o);"
	at := strings.Index(source[start:], open)
	if at < 0 {
		t.Fatalf("no check in %s", method)
	}
	at += start + len(open)
	end := strings.Index(source[at:], close)
	if end < 0 || source[at:at+end] != escape(expected) {
		t.Fatalf("%s asserts %q, the row records %q", method, source[at:at+max(end, 0)], expected)
	}
	return source[:at] + escape(actual) + source[at+end:]
}

const childSubqueryClause = "testdata/conformance/child_subquery_clause"

// TestChildSubqueryClauseNative replays every row of
// child_subquery_clause/org.tsv the same way. Inside System.runAs, a
// user-mode Database.query whose child subquery uses GROUP BY or FOR UPDATE
// fails with the native clause error and {}, at every captured API, on every
// captured route, through both overloads, whether or not the lookup is
// readable. That capture deployed every class and the trigger at the row API.
//
//	NATIVE child-clause-error child_subquery_clause/org.tsv:2-4 istest 50.0 61.0 68.0 (direct, same-class helper,
//	utility class, with sharing inner class, nested runAs, 2 rows, after-insert trigger; lookup denied)
//	NATIVE child-clause-error child_subquery_clause/org.tsv:5-7 istest 61.0 67.0 68.0 (WITH USER_MODE and
//	AccessLevel.USER_MODE, GROUP BY Name only, readable lookup)
//	NATIVE child-clause-error child_subquery_clause/org.tsv:8-10 istest 50.0 55.0 62.0 (both overloads, lookup
//	denied and readable)
func TestChildSubqueryClauseNative(t *testing.T) {
	replayChildLookupProbeRows(t, childSubqueryClause, 9, true)
}

// TestChildLookupAPI68RouteBoundaries pins the cells next to
// child_lookup_api68_routes and child_subquery_clause. NATIVE cells cite
// their row; every other cell has no native row and keeps the merge-base
// result (455596375922; the child clause cells on 43e3fcb761), observed by
// running this test there.
//
//   - An inline SOQL for loop with no bind at 68.0: org.tsv:3 binds :pid.
//   - An inline SOQL for loop with a bind at 67.0: the rule is API 68 only.
//   - The relationship without __r and a record bind when the lookup is
//     readable: org.tsv:17-20 deny the lookup.
//   - Child GROUP BY and FOR UPDATE: the clause rows are user-mode
//     Database.query calls inside runAs at 50.0-68.0 with the root
//     `SELECT Id, (child) FROM CLParent__c WHERE Id = :pid`. Inline SOQL,
//     Database.queryWithBinds, code outside runAs, system mode, a second
//     root field, an Account parent and the relationship without __r have
//     no row. API 49.0 is pinned in TestDeniedChildLookupNativeVariants.
func TestChildLookupAPI68RouteBoundaries(t *testing.T) {
	const (
		forNoBind       = "Integer n=0;for(CLParent__c x:[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WITH USER_MODE]){n++;} o='rows '+n;"
		forBind         = "Integer n=0;for(CLParent__c x:[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]){n++;} o='rows '+n;"
		noSuffixRec     = "List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids) FROM CLParent__c WHERE Id=:rec WITH USER_MODE'); o='rows '+rows.size();"
		inlineForUpdate = "List<CLParent__c> rows=[SELECT Id,(SELECT Id,Name FROM Kids__r FOR UPDATE) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]; o='rows '+rows.size();"
		// The clause cells keep the message before " in generated SOQL" (it
		// echoes the record id) or " in FROM".
		catch          = "}catch(QueryException e){o=e.getMessage().substringBefore(' in generated SOQL').substringBefore(' in FROM')+' | '+String.valueOf(e.getInaccessibleFields());}"
		inlineGroupBy  = "try{ List<CLParent__c> rows=[SELECT Id,(SELECT Id,Name FROM Kids__r GROUP BY Id,Name) FROM CLParent__c WHERE Id=:pid WITH USER_MODE]; o='rows '+rows.size(); " + catch
		dynamicGroupBy = "try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r GROUP BY Id,Name) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); " + catch
		dynamicForUpd  = "try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r FOR UPDATE) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); " + catch
		systemGroupBy  = "try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r GROUP BY Id,Name) FROM CLParent__c WHERE Id=:pid'); o='rows '+rows.size(); " + catch
		systemForUpd   = "try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r FOR UPDATE) FROM CLParent__c WHERE Id=:pid', AccessLevel.SYSTEM_MODE); o='rows '+rows.size(); " + catch
		rootNameGroup  = "try{ List<SObject> rows=Database.query('SELECT Id,Name,(SELECT Id,Name FROM Kids__r GROUP BY Id,Name) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); " + catch
		withBindsForUp = "try{ List<SObject> rows=Database.queryWithBinds('SELECT Id,(SELECT Id,Name FROM Kids__r FOR UPDATE) FROM CLParent__c WHERE Id=:pid', new Map<String,Object>{'pid'=>pid}, AccessLevel.USER_MODE); o='rows '+rows.size(); " + catch
		accountForUpd  = "try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM AcctKids__r FOR UPDATE) FROM Account WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); " + catch
		noSuffixGroup  = "try{ List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids GROUP BY Id,Name) FROM CLParent__c WHERE Id=:pid WITH USER_MODE'); o='rows '+rows.size(); " + catch
	)
	const (
		groupByErr   = "only root queries support aggregate expressions | {}"
		forUpdateErr = "unexpected token: 'FOR' | {}"
	)
	cells := []struct {
		name, api, user, statement, want string
		outsideRunAs                     bool
	}{
		{name: "boundary inline for loop without bind", api: "68.0", user: "reader", statement: forNoBind, want: "rows 1"},
		{name: "boundary inline for loop with bind", api: "67.0", user: "reader", statement: forBind, want: "rows 1"},
		{name: "boundary record bind without __r readable lookup", api: "68.0", user: "lookupReader", statement: noSuffixRec, want: "rows 1"},
		{name: "boundary record bind without __r readable lookup", api: "50.0", user: "lookupReader", statement: noSuffixRec, want: "rows 1"},
		{name: "boundary inline child FOR UPDATE", api: "68.0", user: "reader", statement: inlineForUpdate, want: "rows 1"},
		{name: "boundary inline child GROUP BY", api: "68.0", user: "reader", statement: inlineGroupBy, want: "soql: aggregate child relationship subqueries are not supported | {}"},
		// NATIVE child-clause-error child_subquery_clause/org.tsv:7 istest 68.0 (gReadableLookup, uReadableLookup)
		{name: "NATIVE child_subquery_clause/org.tsv:7 dynamic child GROUP BY readable lookup", api: "68.0", user: "lookupReader", statement: dynamicGroupBy, want: groupByErr},
		{name: "NATIVE child_subquery_clause/org.tsv:7 dynamic child FOR UPDATE readable lookup", api: "68.0", user: "lookupReader", statement: dynamicForUpd, want: forUpdateErr},
		// NATIVE child-clause-error child_subquery_clause/org.tsv:6 istest 67.0 (gDirect, gReadableLookup, uReadableLookup)
		{name: "NATIVE child_subquery_clause/org.tsv:6 dynamic child GROUP BY", api: "67.0", user: "reader", statement: dynamicGroupBy, want: groupByErr},
		{name: "NATIVE child_subquery_clause/org.tsv:6 dynamic child FOR UPDATE readable lookup", api: "67.0", user: "lookupReader", statement: dynamicForUpd, want: forUpdateErr},
		// NATIVE child-clause-error child_subquery_clause/org.tsv:8 istest 50.0 (uReadableLookup)
		{name: "NATIVE child_subquery_clause/org.tsv:8 dynamic child FOR UPDATE readable lookup", api: "50.0", user: "lookupReader", statement: dynamicForUpd, want: forUpdateErr},
		{name: "boundary dynamic child GROUP BY outside runAs", api: "68.0", user: "reader", statement: dynamicGroupBy, outsideRunAs: true, want: "Didn't understand relationship 'Kids__r' | {}"},
		{name: "boundary dynamic child FOR UPDATE outside runAs", api: "50.0", user: "reader", statement: dynamicForUpd, outsideRunAs: true, want: "Didn't understand relationship 'Kids__r' | {}"},
		{name: "boundary dynamic child GROUP BY system mode", api: "68.0", user: "reader", statement: systemGroupBy, want: "Didn't understand relationship 'Kids__r' | {}"},
		{name: "boundary dynamic child FOR UPDATE AccessLevel.SYSTEM_MODE", api: "68.0", user: "lookupReader", statement: systemForUpd, want: "rows 1"},
		{name: "boundary dynamic child GROUP BY second root field", api: "68.0", user: "lookupReader", statement: rootNameGroup, want: "soql: aggregate child relationship subqueries are not supported | {}"},
		{name: "boundary queryWithBinds child FOR UPDATE", api: "68.0", user: "lookupReader", statement: withBindsForUp, want: "rows 1"},
		{name: "boundary dynamic child FOR UPDATE Account parent", api: "68.0", user: "lookupReader", statement: accountForUpd, want: "rows 0"},
		{name: "boundary dynamic child GROUP BY without __r", api: "61.0", user: "lookupReader", statement: noSuffixGroup, want: "soql: aggregate child relationship subqueries are not supported | {}"},
	}
	const class = "CLRouteBoundaryProbe"
	for _, c := range cells {
		t.Run(c.api+"/"+c.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(childLookupAPI68Routes, "project"))); err != nil {
				t.Fatal(err)
			}
			classes := filepath.Join(root, "force-app", "main", "default", "classes")
			body := "try{ " + c.statement + " }catch(Exception e){o=CLProbeUtil.fmt(e);}"
			if !c.outsideRunAs {
				body = "System.runAs(r){ " + body + " }"
			}
			source := "@IsTest\nprivate without sharing class " + class + " {\n @TestSetup static void setup(){CLProbeUtil.makeUsers();}\n" +
				" @IsTest static void cell(){\n  User r=CLProbeUtil." + c.user + "();CLParent__c p=CLProbeUtil.seed(r,1);Id pid=p.Id;CLParent__c rec=p;String o='NO EXCEPTION';\n" +
				"  " + body + "\n" +
				"  CLProbeUtil.check('" + strings.ReplaceAll(c.want, "'", `\'`) + "',o);\n }\n}\n"
			c12WriteFile(t, filepath.Join(classes, class+".cls"), []byte(source))
			c12WriteFile(t, filepath.Join(classes, class+".cls-meta.xml"),
				[]byte(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+c.api+`</apiVersion><status>Active</status></ApexClass>`))
			got := runChildLookupClass(t, root, class)["cell"]
			if got.Status != testreport.StatusPass {
				t.Fatalf("want %q, got %s %v", c.want, got.Status, got.Problem)
			}
		})
	}
}
