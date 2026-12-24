package apextest

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var capturedUUID = regexp.MustCompile(`\b[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}\b`)

// compareCapturedLines runs the classes of a fixture at every captured API and
// compares each line that a test method reports with the line of its org.tsv
// row. force-app holds the deployed components, the classes included; count is
// the number of rows. open names the start of lines that Glade does not answer
// like Salesforce yet.
func compareCapturedLines(t *testing.T, name string, count int, open ...string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", name)
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	if len(rows) != count {
		t.Fatalf("incomplete capture: %d rows, want %d", len(rows), count)
	}
	native, apis := map[string]map[string][]string{}, []string{}
	for _, row := range rows {
		if native[row[1]] == nil {
			native[row[1]] = map[string][]string{}
			apis = append(apis, row[1])
		}
		_, lines, ok := strings.Cut(row[5], `\n`)
		if !ok || row[6] != row[1] {
			t.Fatalf("%s %s: not an answer: %q", row[0], row[1], row[5])
		}
		native[row[1]][row[0]] = strings.Split(lines, `\n`)
	}
	runConformanceAPIVersions(t, apis, func(t *testing.T, api string) {
		root := t.TempDir()
		if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(filepath.Join(dir, "force-app"))); err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
		classes, err := filepath.Glob(filepath.Join(root, "force-app", "main", "default", "classes", "*.cls"))
		if err != nil || len(classes) == 0 {
			t.Fatalf("no classes: %v", err)
		}
		for _, class := range classes {
			writeFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		}
		got := map[string][]string{}
		for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1}).Suites {
			for _, c := range suite.Cases {
				if c.Problem == nil {
					t.Fatalf("%s: no answers", c.MethodName)
				}
				_, lines, ok := strings.Cut(c.Problem.Message, "\n")
				if !ok {
					t.Fatalf("%s: %s: %s", c.MethodName, c.Problem.Type, c.Problem.Message)
				}
				got[c.MethodName] = strings.Split(capturedUUID.ReplaceAllString(lines, "UUID"), "\n")
			}
		}
		for method, want := range native[api] {
			have := got[method]
			if len(have) != len(want) {
				t.Errorf("%s: %d lines, want %d: %q", method, len(have), len(want), have)
				continue
			}
			for i := range want {
				equal := strings.TrimRight(have[i], " ") == strings.TrimRight(want[i], " ")
				if i == len(want)-1 && len(want[i]) > 100 && strings.HasPrefix(have[i], want[i]) {
					equal = true // The org cuts a long assertion message.
				}
				if slices.ContainsFunc(open, func(start string) bool { return strings.HasPrefix(want[i], start) }) {
					if equal {
						t.Errorf("%s %s: %q is listed as open and answers like Salesforce", method, api, want[i])
					}
					continue
				}
				if !equal {
					t.Errorf("NATIVE %s/org.tsv %s istest %s\nSalesforce %q\nGlade      %q", name, method, api, want[i], have[i])
				}
			}
		}
	})
}

// The rows of a child query hold the lookup to their parent, the polymorphic
// ones included: WhatId for the Tasks and Events of an Account, ParentId for
// its Notes and WhoId for the Tasks of a Contact. Inline and Database.query,
// the default and the user mode, and LIMIT change nothing. A record that is
// queried directly holds only the selected fields.
func TestChildRowActivityLookupNativeConformance(t *testing.T) {
	compareCapturedLines(t, "child_row_activity_lookup", 24)
}

// JSON.serialize and JSONGenerator refuse the exceptions of the platform, new or
// caught, on their own and inside a value, at every API. Below 63.0 two of them
// are written as {}.
func TestJSONBuiltinExceptionNativeConformance(t *testing.T) {
	compareCapturedLines(t, "json_builtin_exception", 62,
		// Type.newInstance creates it in Glade without the arguments it needs.
		"InvalidParameterValueException: ")
}

// The VisualforceException of getContent in a test, caught, is refused by JSON
// like one that a class constructs.
func TestJSONPageContentExceptionNativeConformance(t *testing.T) {
	compareCapturedLines(t, "json_page_content_exception", 6)
}

// [SELECT ...]?.Field is null without a row and the field of a single row;
// several rows throw the QueryException of an assignment, as without the ?.
func TestInlineQuerySafeFieldNativeConformance(t *testing.T) {
	compareCapturedLines(t, "inline_query_safe_field", 18)
}

// WITH SECURITY_ENFORCED refuses the polymorphic lookups of the rows in a child
// query, wherever it names them, and in the ORDER BY, GROUP BY and aggregates of
// a root query. An owner, and the lookups of RecordAction and SetupEntityAccess,
// answer in every place.
func TestSecurityEnforcedChildPolymorphicNativeConformance(t *testing.T) {
	compareCapturedLines(t, "security_enforced_child_polymorphic", 32,
		// A Standard User sees the task of another user on an account in
		// Salesforce, not in Glade, with and without the clause.
		"sel_owner ", "order_owner ", "group_owner ",
		// Two faults in one query: Salesforce names the unknown relationship first.
		"two_errors ")
}

// From 67.0 EventBus.publish fails for a user whose profile and permission sets
// do not grant the event: a custom profile, Contract Manager, Marketing User and
// Solution Manager like the Standard User. Below 67.0 it publishes.
func TestPlatformEventProfileAccessNativeConformance(t *testing.T) {
	compareCapturedLines(t, "platform_event_profile_access", 56)
}
