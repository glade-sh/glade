package apextest

import (
	"encoding/csv"
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const soqlOrderTextTiesFixture = "testdata/conformance/soql_order_text_ties"

var soqlOrderTextTiesAPIVersion = regexp.MustCompile(`<apiVersion>[^<]*</apiVersion>`)

func readSoqlOrderTextTiesRows(t *testing.T, dir string, count int) [][]string {
	t.Helper()
	f, err := os.Open(filepath.Join(soqlOrderTextTiesFixture, dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	header := []string{"id", "api", "route", "compiled", "success", "outcome", "class_api", "trigger_api", "residue"}
	if len(rows) != count || !reflect.DeepEqual(rows[0], header) {
		t.Fatalf("%s/org.tsv: got %d rows and header %q", dir, len(rows), rows[0])
	}
	return rows
}

// writeSoqlOrderTextTiesProject copies dir/force-app with every class and
// trigger at api, except the classes named in keep, which stay at the API in
// their own metadata (the relay).
func writeSoqlOrderTextTiesProject(t *testing.T, dir, api string, keep ...string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"orgName":"Probe","edition":"Developer"}`)
	source := filepath.Join(soqlOrderTextTiesFixture, dir)
	err := filepath.WalkDir(filepath.Join(source, "force-app"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		body := readFixtureFile(t, path)
		name := entry.Name()
		kept := false
		for _, class := range keep {
			kept = kept || name == class+".cls-meta.xml"
		}
		if (strings.HasSuffix(name, ".cls-meta.xml") || strings.HasSuffix(name, ".trigger-meta.xml")) && !kept {
			body = soqlOrderTextTiesAPIVersion.ReplaceAllString(body, "<apiVersion>"+api+"</apiVersion>")
		}
		writeFile(t, filepath.Join(root, rel), body)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func runSoqlOrderTextTiesClass(t *testing.T, root, class string) map[string]string {
	t.Helper()
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
	got := map[string]string{}
	for _, suite := range run.Suites {
		for _, tc := range suite.Cases {
			if tc.Problem == nil {
				got[tc.MethodName] = "Pass"
				continue
			}
			got[tc.MethodName] = "Fail " + tc.Problem.Type + ": " + tc.Problem.Message
		}
	}
	return got
}

func runSoqlOrderTextTiesAnonymous(t *testing.T, root, api, file string) []string {
	t.Helper()
	source := readFixtureFile(t, filepath.Join(soqlOrderTextTiesFixture, file))
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	result, err := runner.newMachine().Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	var observed []string
	for _, line := range result.Debug {
		if strings.HasPrefix(line, "OBS ") {
			observed = append(observed, line)
		}
	}
	return observed
}

func compareSoqlOrderTextTiesMethods(t *testing.T, got map[string]string, outcome string) {
	t.Helper()
	want := map[string]string{}
	for _, part := range strings.Split(outcome, "; ") {
		method, result, ok := strings.Cut(part, "=")
		if !ok || (result != "Pass" && !strings.HasPrefix(result, "Fail ")) {
			t.Fatalf("outcome part %q", part)
		}
		want[method] = result
	}
	if len(got) != len(want) {
		t.Fatalf("methods: got %d, want %d (%v)", len(got), len(want), got)
	}
	methods := make([]string, 0, len(want))
	for method := range want {
		methods = append(methods, method)
	}
	sort.Strings(methods)
	for _, method := range methods {
		// org.tsv joins outcomes with "; ", which drops a message's trailing space.
		if strings.TrimRight(got[method], " ") != want[method] {
			t.Errorf("%s:\n got  %s\n want %s", method, got[method], want[method])
		}
	}
}

// Seven Account names, two to three per case-insensitive value, come back in
// the server sort's tie order: A a b B service SERVICE Service ascending and
// Service service SERVICE B b A a descending, at every API from 50 to 68, in
// tests and anonymous Apex, typed and dynamic, inserted one by one or in one
// list. A single tie group keeps Id order in both directions, and LIMIT 3
// over seven rows takes the bounded heap's order.
//
// NATIVE soql-order-text-ties soql_order_text_ties/single/org.tsv:2 istest 50.0
// NATIVE soql-order-text-ties soql_order_text_ties/single/org.tsv:3 istest 60.0
// NATIVE soql-order-text-ties soql_order_text_ties/single/org.tsv:4 istest 67.0
// NATIVE soql-order-text-ties soql_order_text_ties/single/org.tsv:5 istest 68.0
// Lines 6 and 7 carry tainted:unchecked-dml: the probe inserts and rolls back
// to a savepoint before it prints, so the observed order still holds.
//
// NATIVE soql-order-text-ties soql_order_text_ties/single/org.tsv:6 anonymous 50.0
// NATIVE soql-order-text-ties soql_order_text_ties/single/org.tsv:7 anonymous 68.0
func TestSoqlOrderTextTiesSingleNative(t *testing.T) {
	rows := readSoqlOrderTextTiesRows(t, "single", 7)
	for i, row := range rows[1:] {
		line := i + 2
		api, route, outcome := row[1], row[2], row[5]
		t.Run(fmt.Sprintf("line%d/%s/%s", line, route, api), func(t *testing.T) {
			root := writeSoqlOrderTextTiesProject(t, "single", api)
			switch route {
			case "istest":
				compareSoqlOrderTextTiesMethods(t, runSoqlOrderTextTiesClass(t, root, "CaseTieProbeTest"), outcome)
			case "anonymous":
				observed := runSoqlOrderTextTiesAnonymous(t, root, api, "single/case_tie_anon.apex")
				if want := html.UnescapeString(outcome); len(observed) != 1 || observed[0] != want {
					t.Errorf("got %q, native %q", observed, want)
				}
			default:
				t.Fatalf("unknown route %q", route)
			}
		})
	}
}

// The axis matrix: 8, 12, 41 and 60 rows (each pivot path of the quicksort),
// LIMIT with and without OFFSET, BillingCity and a custom text field, nulls
// with the default and explicit NULLS clauses, no WHERE clause, a with
// sharing and a without sharing class, runAs, a Contact trigger, and a class
// saved at API 50. Every observation agrees with the server sort.
//
// Line 4 (API 67) reports the field-access DmlException for customField that
// Glade already models for a custom field insert without field permission at
// that API. Line 5 (API 68) has no test results: the run's fetch failed. API
// 68 is covered by soql_order_text_ties/single and the anonymous rows below.
//
// NATIVE soql-order-text-ties-matrix soql_order_text_ties/matrix/org.tsv:2 istest 50.0
// NATIVE soql-order-text-ties-matrix soql_order_text_ties/matrix/org.tsv:3 istest 60.0
// NATIVE soql-order-text-ties-matrix soql_order_text_ties/matrix/org.tsv:4 istest 67.0
// Lines 6 and 7 carry tainted:unchecked-dml: the probe inserts and rolls back
// to a savepoint before it prints, so the observed order still holds.
//
// NATIVE soql-order-text-ties-matrix soql_order_text_ties/matrix/org.tsv:6 anonymous 50.0
// NATIVE soql-order-text-ties-matrix soql_order_text_ties/matrix/org.tsv:7 anonymous 68.0
func TestSoqlOrderTextTiesMatrixNative(t *testing.T) {
	rows := readSoqlOrderTextTiesRows(t, "matrix", 7)
	for i, row := range rows[1:] {
		line := i + 2
		api, route, compiled, outcome := row[1], row[2], row[3], row[5]
		if line == 5 {
			if compiled != "unknown" || !strings.Contains(outcome, "fetch failed") {
				t.Fatalf("org.tsv:5 changed: %q", row)
			}
			continue
		}
		t.Run(fmt.Sprintf("line%d/%s/%s", line, route, api), func(t *testing.T) {
			root := writeSoqlOrderTextTiesProject(t, "matrix", api, "CaseTieRelay50")
			switch route {
			case "istest":
				compareSoqlOrderTextTiesMethods(t, runSoqlOrderTextTiesClass(t, root, "CaseTieMatrixTest"), outcome)
			case "anonymous":
				observed := runSoqlOrderTextTiesAnonymous(t, root, api, "matrix/case_tie_anon12.apex")
				if want := html.UnescapeString(outcome); len(observed) != 1 || observed[0] != want {
					t.Errorf("got %q, native %q", observed, want)
				}
			default:
				t.Fatalf("unknown route %q", route)
			}
		})
	}
}

// Rows that arrive in key order still go through the bounded heap when
// LIMIT keeps fewer than half of them (seven equal names, LIMIT 3: m#2 m#3
// m#1), and OFFSET without LIMIT breaks ties by Id in the key's direction.
//
// NATIVE soql-order-text-ties-edge soql_order_text_ties/edge/org.tsv:2 istest 50.0
// NATIVE soql-order-text-ties-edge soql_order_text_ties/edge/org.tsv:3 istest 68.0
func TestSoqlOrderTextTiesEdgeNative(t *testing.T) {
	rows := readSoqlOrderTextTiesRows(t, "edge", 3)
	for i, row := range rows[1:] {
		line := i + 2
		api, route, outcome := row[1], row[2], row[5]
		t.Run(fmt.Sprintf("line%d/%s/%s", line, route, api), func(t *testing.T) {
			if route != "istest" {
				t.Fatalf("unknown route %q", route)
			}
			root := writeSoqlOrderTextTiesProject(t, "edge", api)
			compareSoqlOrderTextTiesMethods(t, runSoqlOrderTextTiesClass(t, root, "CaseTieEdgeTest"), outcome)
		})
	}
}

// readSoqlOrderTextTiesCases maps each case id in dir/cases.tsv to its file.
func readSoqlOrderTextTiesCases(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	for i, line := range strings.Split(strings.TrimSpace(readFixtureFile(t, filepath.Join(soqlOrderTextTiesFixture, dir, "cases.tsv"))), "\n") {
		cells := strings.Split(line, "\t")
		if len(cells) != 4 {
			t.Fatalf("%s/cases.tsv:%d: %q", dir, i+1, line)
		}
		if i > 0 {
			files[cells[0]] = cells[2]
		}
	}
	return files
}

// Phone (Contact.Phone) and URL (Account.Website) fields: Salesforce sorts
// them case-sensitively, every uppercase value before every lowercase one.
// The tie sort leaves them out and Glade keeps the merge-base stable order,
// so these two methods still fail, with the merge-base order as Actual.
const (
	soqlOrderTextTiesCaseSensitive = "Actual: asc=Q#12|Q#4|R#6|S#8|Ss#2|Ss#10|q#7|r#1|r#9|s#11|s#3|sS#5 desc=sS#5|s#11|s#3|r#1|r#9|q#7|Ss#10|Ss#2|S#8|R#6|Q#4|Q#12"
	soqlOrderTextTiesStable        = "Actual: asc=Q#4|q#7|Q#12|r#1|R#6|r#9|s#3|S#8|s#11|Ss#2|sS#5|Ss#10 desc=Ss#2|sS#5|Ss#10|s#3|S#8|s#11|r#1|R#6|r#9|Q#4|q#7|Q#12"
)

// The reviewer's widening probes, one row per axis class. Salesforce agrees
// with the tie sort for Email, TextArea (BillingStreet), Contact.LastName,
// Email set to null versus never set, 100 and 250 rows, LIMIT at and around
// 2L, LIMIT 10 over 60 rows, nulls under LIMIT, OFFSET 0, bound LIMIT, a
// reversed Id IN list, a parent Account.Id IN list, WITH USER_MODE,
// AccessLevel.USER_MODE, queryWithBinds, WITH SECURITY_ENFORCED, @future,
// Queueable, a Batch QueryLocator, runAs of en_US and en_GB Standard Users,
// accented and punctuated values, and APIs 51 to 68. The capture ran every
// class as a per-version copy, so relayChain runs each relay class at the
// row's API, not at 50 and 60. Lines 20 to 22 carry tainted:unchecked-dml:
// the probe rolls back to a savepoint before it prints, so the observed order
// still holds.
//
// Line 2 is the exception: phoneField and urlField fail natively because
// Salesforce sorts those types case-sensitively. Glade keeps merge-base
// behavior there (see soqlOrderTextTiesStable); the case-sensitive sort is a
// separate behavior.
//
// NATIVE soql-order-text-ties-phone-url soql_order_text_ties/widening/org.tsv:2 istest 68.0
// NATIVE soql-order-text-ties-field-types soql_order_text_ties/widening/org.tsv:2 istest 68.0
// NATIVE soql-order-text-ties-counts soql_order_text_ties/widening/org.tsv:3 istest 68.0
// NATIVE soql-order-text-ties-limits soql_order_text_ties/widening/org.tsv:4 istest 62.0
// NATIVE soql-order-text-ties-limits soql_order_text_ties/widening/org.tsv:5 istest 68.0
// NATIVE soql-order-text-ties-where soql_order_text_ties/widening/org.tsv:6 istest 68.0
// NATIVE soql-order-text-ties-modes soql_order_text_ties/widening/org.tsv:7 istest 60.0
// NATIVE soql-order-text-ties-modes soql_order_text_ties/widening/org.tsv:8 istest 68.0
// NATIVE soql-order-text-ties-origin soql_order_text_ties/widening/org.tsv:9 istest 62.0
// NATIVE soql-order-text-ties-origin soql_order_text_ties/widening/org.tsv:10 istest 68.0
// NATIVE soql-order-text-ties-runas-locale soql_order_text_ties/widening/org.tsv:11 istest 68.0
// NATIVE soql-order-text-ties-values soql_order_text_ties/widening/org.tsv:12 istest 68.0
// NATIVE soql-order-text-ties-apis soql_order_text_ties/widening/org.tsv:13 istest 51.0
// NATIVE soql-order-text-ties-apis soql_order_text_ties/widening/org.tsv:14 istest 55.0
// NATIVE soql-order-text-ties-apis soql_order_text_ties/widening/org.tsv:15 istest 59.0
// NATIVE soql-order-text-ties-apis soql_order_text_ties/widening/org.tsv:16 istest 62.0
// NATIVE soql-order-text-ties-apis soql_order_text_ties/widening/org.tsv:17 istest 65.0
// NATIVE soql-order-text-ties-apis soql_order_text_ties/widening/org.tsv:18 istest 66.0
// NATIVE soql-order-text-ties-apis soql_order_text_ties/widening/org.tsv:19 istest 68.0
// NATIVE soql-order-text-ties-anon-windows soql_order_text_ties/widening/org.tsv:20 anonymous 55.0
// NATIVE soql-order-text-ties-anon-windows soql_order_text_ties/widening/org.tsv:21 anonymous 62.0
// NATIVE soql-order-text-ties-anon-windows soql_order_text_ties/widening/org.tsv:22 anonymous 68.0
// NATIVE soql-order-text-ties-enforced soql_order_text_ties/widening/org.tsv:23 istest 60.0
func TestSoqlOrderTextTiesWideningNative(t *testing.T) {
	rows := readSoqlOrderTextTiesRows(t, "widening", 23)
	files := readSoqlOrderTextTiesCases(t, "widening")
	for i, row := range rows[1:] {
		line := i + 2
		id, api, route, outcome := row[0], row[1], row[2], row[5]
		t.Run(fmt.Sprintf("line%d/%s/%s/%s", line, id, route, api), func(t *testing.T) {
			file := files[id]
			if file == "" {
				t.Fatalf("no case %q in cases.tsv", id)
			}
			root := writeSoqlOrderTextTiesProject(t, "widening", api)
			switch route {
			case "istest":
				if id == "tie_fieldtypes" {
					if strings.Count(outcome, soqlOrderTextTiesCaseSensitive) != 2 {
						t.Fatalf("org.tsv:%d no longer shows the case-sensitive phone and url order", line)
					}
					outcome = strings.ReplaceAll(outcome, soqlOrderTextTiesCaseSensitive, soqlOrderTextTiesStable)
				}
				compareSoqlOrderTextTiesMethods(t, runSoqlOrderTextTiesClass(t, root, file), outcome)
			case "anonymous":
				observed := runSoqlOrderTextTiesAnonymous(t, root, api, filepath.Join("widening", file))
				if want := html.UnescapeString(outcome); len(observed) != 1 || observed[0] != want {
					t.Errorf("got %q, native %q", observed, want)
				}
			default:
				t.Fatalf("unknown route %q", route)
			}
		})
	}
}
