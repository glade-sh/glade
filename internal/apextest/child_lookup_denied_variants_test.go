package apextest_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/testreport"
)

const childLookupVariants = "testdata/conformance/child_lookup_denied_variants"

// stageChildLookupProject copies the child_lookup_denied_variants project and
// sets the apiVersion of one class.
func stageChildLookupProject(t *testing.T, class, api string) (root, classes string) {
	t.Helper()
	root = t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(childLookupVariants, "project"))); err != nil {
		t.Fatal(err)
	}
	classes = filepath.Join(root, "force-app", "main", "default", "classes")
	c12WriteFile(t, filepath.Join(classes, class+".cls-meta.xml"),
		[]byte(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`))
	return root, classes
}

func runChildLookupClass(t *testing.T, root, class string) map[string]testreport.Case {
	t.Helper()
	index := c12LoadIndex(t, root)
	c12VerifyContext(t, index, class, "", project68API(t, root, class))
	report := apextest.Run(index, apextest.Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
	if len(report.Suites) != 1 {
		t.Fatalf("expected one suite for %s, got %d", class, len(report.Suites))
	}
	cases := map[string]testreport.Case{}
	for _, c := range report.Suites[0].Cases {
		cases[c.MethodName] = c
	}
	return cases
}

func project68API(t *testing.T, root, class string) string {
	t.Helper()
	meta := string(c12Read(t, filepath.Join(root, "force-app", "main", "default", "classes", class+".cls-meta.xml")))
	match := regexp.MustCompile(`<apiVersion>([0-9.]+)</apiVersion>`).FindStringSubmatch(meta)
	if match == nil {
		t.Fatalf("no apiVersion for %s", class)
	}
	return match[1]
}

// TestDeniedChildLookupVariantsNative replays every row of
// child_lookup_denied_variants/org.tsv. Each probe method asserts the
// "Didn't understand relationship" message and the denied lookup in
// QueryException.getInaccessibleFields(); Pass in the row means Salesforce
// returned that map. The rows cover row state (0/1/2 visible children,
// soft-deleted, invisible and missing parent), the predicate value (Id, null
// and String binds, a quoted Id literal and literal null), the consumer
// (scalar SObject, typed list, SOQL for loop, lower-case query text), APIs 51
// to 60, the sharing keyword of the test class, and a standard parent.
//
//	NATIVE lookup-map child_lookup_denied_variants/org.tsv:2-5 istest 50.0 55.0 61.0 68.0 (row state)
//	NATIVE lookup-map child_lookup_denied_variants/org.tsv:6-9 istest 50.0 55.0 61.0 68.0 (predicate value)
//	NATIVE lookup-map child_lookup_denied_variants/org.tsv:10-13 istest 50.0 55.0 61.0 68.0 (consumer)
//	NATIVE lookup-map child_lookup_denied_variants/org.tsv:14-23 istest 51.0-60.0 (interior APIs)
//	NATIVE lookup-map child_lookup_denied_variants/org.tsv:24-32 istest 50.0 61.0 68.0 (with, inherited, no sharing keyword)
//	NATIVE lookup-map child_lookup_denied_variants/org.tsv:33-35 istest 50.0 61.0 68.0 (Account parent)
func TestDeniedChildLookupVariantsNative(t *testing.T) {
	files := map[string]string{}
	for _, row := range readTSVRows(t, filepath.Join(childLookupVariants, "cases.tsv")) {
		files[row.fields[0]] = strings.TrimSuffix(row.fields[2], ".cls")
	}
	rows := readTSVRows(t, filepath.Join(childLookupVariants, "org.tsv"))
	if len(rows) != 34 {
		t.Fatalf("expected 34 native rows, got %d", len(rows))
	}
	for _, row := range rows {
		id, api, route, success, outcome := row.fields[0], row.fields[1], row.fields[2], row.fields[4], row.fields[5]
		class := files[id]
		if class == "" || route != "istest" || success != "Passed" || row.fields[6] != api {
			t.Fatalf("org.tsv:%d does not match cases.tsv: %v", row.line, row.fields)
		}
		t.Run(fmt.Sprintf("NATIVE lookup-map %s/org.tsv:%d istest %s %s", filepath.Base(childLookupVariants), row.line, api, id), func(t *testing.T) {
			root, _ := stageChildLookupProject(t, class, api)
			cases := runChildLookupClass(t, root, class)
			var methods []string
			for _, part := range strings.Split(outcome, "; ") {
				method, result, ok := strings.Cut(part, "=")
				if !ok || result != "Pass" {
					t.Fatalf("unexpected outcome %q", part)
				}
				methods = append(methods, method)
				c, found := cases[method]
				if !found {
					t.Fatalf("%s.%s did not run", class, method)
				}
				if c.Status != testreport.StatusPass {
					t.Errorf("%s.%s at %s: native Pass, got %s %v", class, method, api, c.Status, c.Problem)
				}
			}
			if len(cases) != len(methods) {
				t.Fatalf("ran %d methods, the row records %d", len(cases), len(methods))
			}
		})
	}
}

type tsvRow struct {
	line   int
	fields []string
}

func readTSVRows(t *testing.T, path string) []tsvRow {
	t.Helper()
	var rows []tsvRow
	for i, line := range strings.Split(strings.TrimRight(string(c12Read(t, path)), "\n"), "\n") {
		if i == 0 {
			continue
		}
		rows = append(rows, tsvRow{line: i + 1, fields: strings.Split(line, "\t")})
	}
	return rows
}

// TestDeniedChildLookupRouteBoundaries runs generated saved tests against the
// child_lookup_denied_variants schema (CLParent__c, CLChild__c.Parent__c
// unreadable to the reader). Each cell records "<message> | <field map>".
//
// Native (message from query_projection_child; field map: at API 68 the
// inline denial lists the lookup, child_lookup_api68_routes/org.tsv:2; the
// other cells carry no lookup entry, the merge-base result at API 50):
//
//	NATIVE relationship-inline query_projection_child/org.tsv:93 istest 50.0
//	NATIVE relationship-inline query_projection_child/org.tsv:105 istest 68.0
//	NATIVE lookup-map child_lookup_api68_routes/org.tsv:2 istest 68.0
//	NATIVE relationship-no-suffix query_projection_child/org.tsv:197 istest 50.0
//	NATIVE relationship-no-suffix query_projection_child/org.tsv:209 istest 68.0
//	NATIVE invalid-record-bind query_projection_child/org.tsv:158 istest 50.0
//	NATIVE invalid-record-bind query_projection_child/org.tsv:170 istest 68.0
//
// Boundaries with no native row keep the merge-base result: API 67, API 62
// for the record bind, code outside System.runAs, and a record bind in a
// query without a child subquery.
func TestDeniedChildLookupRouteBoundaries(t *testing.T) {
	const (
		inline     = "List<CLParent__c> rows=[SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:pid WITH USER_MODE];"
		noSuffix   = "List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids) FROM CLParent__c WHERE Id=:pid WITH USER_MODE');"
		record     = "List<SObject> rows=Database.query('SELECT Id,(SELECT Id,Name FROM Kids__r) FROM CLParent__c WHERE Id=:p WITH USER_MODE');"
		recordFlat = "List<SObject> rows=Database.query('SELECT Id FROM CLParent__c WHERE Id=:p WITH USER_MODE');"
		relKids    = "Didn't understand relationship 'Kids__r' | {}"
		relNoSfx   = "Didn't understand relationship 'Kids' | {}"
		badBind    = "Invalid bind expression type of CLParent__c for column of type Id | {}"
		rows       = "rows | null"
		kidsMap    = "Didn't understand relationship 'Kids__r' | {CLChild__c={Parent__c}}"
		noSfxMap   = "Didn't understand relationship 'Kids' | {CLChild__c={Parent__c}}"
	)
	type cell struct {
		name, api, statement, want string
		runAs                      bool
	}
	cells := []cell{
		{"NATIVE org.tsv:93 inline", "50.0", inline, relKids, true},
		{"NATIVE org.tsv:105 inline (map: child_lookup_api68_routes/org.tsv:2)", "68.0", inline, kidsMap, true},
		{"NATIVE org.tsv:197 relationship without __r", "50.0", noSuffix, relNoSfx, true},
		{"NATIVE org.tsv:209 relationship without __r", "68.0", noSuffix, relNoSfx, true},
		{"NATIVE org.tsv:158 record bind", "50.0", record, badBind, true},
		{"NATIVE org.tsv:170 record bind", "68.0", record, badBind, true},
		// Merge-base pins.
		{"boundary inline", "67.0", inline, "", true},
		{"boundary relationship without __r", "67.0", noSuffix, "", true},
		{"boundary record bind", "67.0", record, "", true},
		{"boundary record bind", "62.0", record, "", true},
		{"boundary inline outside runAs", "68.0", inline, "", false},
		{"boundary relationship without __r outside runAs", "68.0", noSuffix, "", false},
		{"boundary record bind outside runAs", "50.0", record, "", false},
		{"boundary record bind outside runAs", "68.0", record, "", false},
		{"boundary record bind without child subquery", "50.0", recordFlat, "", true},
		{"boundary record bind without child subquery", "68.0", recordFlat, "", true},
	}
	// Merge-base results (455596375922), observed by running this test there.
	base := map[string]string{
		"67.0/boundary inline":                                 kidsMap,
		"67.0/boundary relationship without __r":               noSfxMap,
		"67.0/boundary record bind":                            kidsMap,
		"62.0/boundary record bind":                            kidsMap,
		"68.0/boundary inline outside runAs":                   rows,
		"68.0/boundary relationship without __r outside runAs": rows,
		"50.0/boundary record bind outside runAs":              relKids,
		"68.0/boundary record bind outside runAs":              relKids,
		"50.0/boundary record bind without child subquery":     rows,
		"68.0/boundary record bind without child subquery":     rows,
	}
	const class = "CLBoundaryProbe"
	byAPI := map[string][]int{}
	var apis []string
	for i, c := range cells {
		if c.want == "" {
			cells[i].want = base[c.api+"/"+c.name]
			if cells[i].want == "" {
				t.Fatalf("no merge-base value for %s/%s", c.api, c.name)
			}
		}
		if _, ok := byAPI[c.api]; !ok {
			apis = append(apis, c.api)
		}
		byAPI[c.api] = append(byAPI[c.api], i)
	}
	slices.Sort(apis)
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			root, classes := stageChildLookupProject(t, "CLPredicateProbe", api)
			source := string(c12Read(t, filepath.Join(classes, "CLPredicateProbe.cls")))
			head := source[:strings.Index(source, " @IsTest static void idBindControl")]
			head = strings.Replace(head, "class CLPredicateProbe", "class "+class, 1)
			var body strings.Builder
			body.WriteString(head)
			for _, i := range byAPI[api] {
				c := cells[i]
				open, close := "System.runAs(r){", "}"
				if !c.runAs {
					open, close = "{", "}"
				}
				fmt.Fprintf(&body, " @IsTest static void cell%d(){\n  User r=reader();CLParent__c p=seed(r,1);Id pid=p.Id;\n  String obs='rows';Map<String,Set<String>> got=null;\n  %s try{ %s }catch(QueryException e){obs=e.getMessage().substringBefore(' in FROM');got=e.getInaccessibleFields();} %s\n  System.assertEquals('%s',obs+' | '+String.valueOf(got));\n }\n", i, open, c.statement, close, strings.ReplaceAll(c.want, "'", `\'`))
			}
			body.WriteString("}\n")
			c12WriteFile(t, filepath.Join(classes, class+".cls"), []byte(body.String()))
			c12WriteFile(t, filepath.Join(classes, class+".cls-meta.xml"),
				[]byte(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`))
			results := runChildLookupClass(t, root, class)
			for _, i := range byAPI[api] {
				c := cells[i]
				t.Run(c.name, func(t *testing.T) {
					got, ok := results[fmt.Sprintf("cell%d", i)]
					if !ok {
						t.Fatal("cell did not run")
					}
					if got.Status != testreport.StatusPass {
						t.Fatalf("want %q, got %s %v", c.want, got.Status, got.Problem)
					}
				})
			}
		})
	}
}
