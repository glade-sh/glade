package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	objectPermissionRowsGrid   = "testdata/conformance/object_permission_rows_grid"
	objectPermissionRowsAxes   = "testdata/conformance/object_permission_rows_axes"
	objectPermissionRowsShapes = "testdata/conformance/object_permission_rows_shapes"
)

// objectPermissionRowsProject copies a synthetic probe project into a
// temporary root, sets every class and trigger to the given API and writes the
// extra files (relative to force-app/main/default).
func objectPermissionRowsProject(t *testing.T, fixture, api string, extra map[string]string) string {
	t.Helper()
	root := t.TempDir()
	copyTreePlain(t, filepath.Join(fixture, "project"), root)
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	base := filepath.Join(root, "force-app/main/default")
	for name, body := range extra {
		writeFile(t, filepath.Join(base, name), body)
	}
	for dir, suffix := range map[string]string{"classes": ".cls", "triggers": ".trigger"} {
		entries, err := os.ReadDir(filepath.Join(base, dir))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		kind := map[string]string{".cls": "ApexClass", ".trigger": "ApexTrigger"}[suffix]
		for _, entry := range entries {
			if strings.HasSuffix(entry.Name(), suffix) {
				writeFile(t, filepath.Join(base, dir, entry.Name()+"-meta.xml"), "<"+kind+"><apiVersion>"+api+"</apiVersion><status>Active</status></"+kind+">")
			}
		}
	}
	return root
}

// objectPermissionRowsObservations runs the named test methods of one probe
// class and returns the message of each method's failing final assert.
func objectPermissionRowsObservations(t *testing.T, root, class string, methods ...string) map[string]string {
	t.Helper()
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, Parallelism: 1, NoDiskCache: true})
	if len(run.Suites) != 1 {
		t.Fatalf("unexpected test selection: %+v", run.Summary())
	}
	got := map[string]string{}
	for _, c := range run.Suites[0].Cases {
		if c.Problem == nil || !strings.HasSuffix(c.Problem.Type, "AssertException") {
			t.Errorf("%s did not reach its final assert: %+v", c.MethodName, c.Problem)
			continue
		}
		got[c.MethodName] = strings.TrimPrefix(c.Problem.Message, "Assertion Failed: ")
	}
	for _, method := range methods {
		if _, ok := got[method]; !ok {
			t.Errorf("method %s produced no observation (cases: %v)", method, got)
		}
	}
	return got
}

// TestObjectPermissionRowsGridNative replays the describe flags of a custom
// object and its optional checkbox field for each permission parent.
// NATIVE describe-flags-per-parent testdata/conformance/object_permission_rows_grid/org.tsv:2-20 istest 50.0-68.0
func TestObjectPermissionRowsGridNative(t *testing.T) {
	rows := readObjectPermissionRows(t, objectPermissionRowsGrid, []string{"api", "class", "method", "test_status", "result"})
	if len(rows) != 19 {
		t.Fatalf("native rows: %d", len(rows))
	}
	for i, row := range rows {
		api, class, method, native := row[0], row[1], row[2], row[4]
		if api != fmt.Sprintf("%d.0", 50+i) || row[3] != "fail" {
			t.Fatalf("org.tsv:%d expected the final assertion at API %d.0, got %s at %s", i+2, 50+i, row[3], api)
		}
		t.Run(api, func(t *testing.T) {
			root := objectPermissionRowsProject(t, objectPermissionRowsGrid, api, nil)
			if got := objectPermissionRowsObservations(t, root, class, method)[method]; got != native {
				t.Errorf("org.tsv:%d native=%s\nGlade=%s", i+2, native, got)
			}
		})
	}
}

var objectPermissionRowsOutcome = regexp.MustCompile(`(?:^|; )(\w+)=Fail System\.AssertException: Assertion Failed: `)

// TestObjectPermissionRowsAxesNative replays the axis capture: delete flag,
// Text and Number fields, Name, dynamic describe, with and without sharing
// callers, Queueable and trigger origin, a profile-level object grant and the
// Salesforce Platform license.
// NATIVE describe-flags-axes testdata/conformance/object_permission_rows_axes/org.tsv:2 istest 50.0
// NATIVE describe-flags-axes testdata/conformance/object_permission_rows_axes/org.tsv:3 istest 62.0
// NATIVE describe-flags-axes testdata/conformance/object_permission_rows_axes/org.tsv:4 istest 67.0
// NATIVE describe-flags-axes testdata/conformance/object_permission_rows_axes/org.tsv:5 istest 68.0
func TestObjectPermissionRowsAxesNative(t *testing.T) {
	replayObjectPermissionOutcomeRows(t, objectPermissionRowsAxes, "GridAxisProbeTest", 7, true)
}

// TestObjectPermissionRowsShapesNative replays the shape capture: a Private
// object, a master-detail child and its master-detail field, a Number with
// decimals, a Text with a default, a Date, a profile that grants another
// object, a View All set, a read-only set and a nested runAs.
// NATIVE describe-flags-shapes testdata/conformance/object_permission_rows_shapes/org.tsv:2 istest 50.0
// NATIVE describe-flags-shapes testdata/conformance/object_permission_rows_shapes/org.tsv:3 istest 62.0
// NATIVE describe-flags-shapes testdata/conformance/object_permission_rows_shapes/org.tsv:4 istest 67.0
// NATIVE describe-flags-shapes testdata/conformance/object_permission_rows_shapes/org.tsv:5 istest 68.0
func TestObjectPermissionRowsShapesNative(t *testing.T) {
	replayObjectPermissionOutcomeRows(t, objectPermissionRowsShapes, "GridShapeProbeTest", 7, false)
}

// replayObjectPermissionOutcomeRows runs the probe class at each row's API and
// compares every method's payload with the row's outcome column.
func replayObjectPermissionOutcomeRows(t *testing.T, fixture, class string, methodCount int, hasTrigger bool) {
	t.Helper()
	rows := readObjectPermissionRows(t, fixture, []string{"id", "api", "route", "compiled", "success", "outcome", "class_api", "trigger_api", "residue"})
	if len(rows) != 4 {
		t.Fatalf("native rows: %d", len(rows))
	}
	for i, row := range rows {
		api, outcome := row[1], row[5]
		triggerAPI := "n/a"
		if hasTrigger {
			triggerAPI = api
		}
		if row[2] != "istest" || row[3] != "true" || row[6] != api || row[7] != triggerAPI {
			t.Fatalf("org.tsv:%d expected a compiled test at API %s with trigger API %s, got %v", i+2, api, triggerAPI, row)
		}
		marks := objectPermissionRowsOutcome.FindAllStringSubmatchIndex(outcome, -1)
		native := map[string]string{}
		for k, m := range marks {
			end := len(outcome)
			if k+1 < len(marks) {
				end = marks[k+1][0]
			}
			native[outcome[m[2]:m[3]]] = outcome[m[1]:end]
		}
		if len(native) != methodCount {
			t.Fatalf("org.tsv:%d: parsed %d methods", i+2, len(native))
		}
		t.Run(api, func(t *testing.T) {
			methods := make([]string, 0, len(native))
			for method := range native {
				methods = append(methods, method)
			}
			slices.Sort(methods)
			got := objectPermissionRowsObservations(t, objectPermissionRowsProject(t, fixture, api, nil), class, methods...)
			for _, method := range methods {
				if got[method] != native[method] {
					t.Errorf("org.tsv:%d %s native=%s\nGlade=%s", i+2, method, native[method], got[method])
				}
			}
		})
	}
}

func readObjectPermissionRows(t *testing.T, fixture string, header []string) [][]string {
	t.Helper()
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 || !slices.Equal(rows[0], header) {
		t.Fatalf("invalid native rows: %v", err)
	}
	return rows[1:]
}

const (
	objectPermissionRowsTaken = "testdata/conformance/object_permission_rows_taken"
	objectPermissionRowsWiden = "testdata/conformance/object_permission_rows_widen"
)

var objectPermissionRowsStatus = regexp.MustCompile(`(?:^|; )(\w+)=(?:Pass|Fail System\.AssertException: )`)

// replayObjectPermissionStatusRows runs an assertEquals probe class at each
// row's API. A method the org passed must pass; a method the org failed must
// fail with the same assert message.
func replayObjectPermissionStatusRows(t *testing.T, fixture, class string, methodCount int, skip ...string) {
	t.Helper()
	rows := readObjectPermissionRows(t, fixture, []string{"id", "api", "route", "compiled", "success", "outcome", "class_api", "trigger_api", "residue"})
	if len(rows) != 5 {
		t.Fatalf("native rows: %d", len(rows))
	}
	for i, row := range rows {
		api, outcome := row[1], row[5]
		if row[2] != "istest" || row[3] != "true" || row[6] != api || row[7] != "n/a" {
			t.Fatalf("org.tsv:%d expected a compiled test at API %s without a trigger, got %v", i+2, api, row)
		}
		marks := objectPermissionRowsStatus.FindAllStringSubmatchIndex(outcome, -1)
		native := map[string]string{}
		for k, m := range marks {
			end := len(outcome)
			if k+1 < len(marks) {
				end = marks[k+1][0]
			}
			native[outcome[m[2]:m[3]]] = outcome[m[1]:end]
		}
		if len(native) != methodCount {
			t.Fatalf("org.tsv:%d: parsed %d methods", i+2, len(native))
		}
		t.Run(api, func(t *testing.T) {
			root := objectPermissionRowsProject(t, fixture, api, nil)
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, Parallelism: 1, NoDiskCache: true})
			if len(run.Suites) != 1 {
				t.Fatalf("unexpected test selection: %+v", run.Summary())
			}
			got := map[string]string{}
			for _, c := range run.Suites[0].Cases {
				switch {
				case c.Problem == nil:
					got[c.MethodName] = ""
				case strings.HasSuffix(c.Problem.Type, "AssertException"):
					got[c.MethodName] = c.Problem.Message
				default:
					got[c.MethodName] = c.Problem.Type + ": " + c.Problem.Message
				}
			}
			for method, want := range native {
				if slices.Contains(skip, method) {
					continue
				}
				if have, ok := got[method]; !ok || have != want {
					t.Errorf("org.tsv:%d %s native=%q\nGlade=%q (ran=%v)", i+2, method, want, have, ok)
				}
			}
		})
	}
}

// TestObjectPermissionRowsTakenNative replays describe flags read in another
// user context than the one that took the describe (typed and dynamic), and an
// unactivated session-based permission set alone and with a read-only set.
// NATIVE describe-flags-taken testdata/conformance/object_permission_rows_taken/org.tsv:2 istest 50.0
// NATIVE describe-flags-taken testdata/conformance/object_permission_rows_taken/org.tsv:3 istest 60.0
// NATIVE describe-flags-taken testdata/conformance/object_permission_rows_taken/org.tsv:4 istest 62.0
// NATIVE describe-flags-taken testdata/conformance/object_permission_rows_taken/org.tsv:5 istest 67.0
// NATIVE describe-flags-taken testdata/conformance/object_permission_rows_taken/org.tsv:6 istest 68.0
func TestObjectPermissionRowsTakenNative(t *testing.T) {
	replayObjectPermissionStatusRows(t, objectPermissionRowsTaken, "GridContextProbeTest", 4)
}

// TestObjectPermissionRowsWidenNative replays the widening capture: held set
// pairs and triples, omitted object flags, @future and Batch origin, flow
// origin, other describe routes, explicit and inherited sharing, an AutoNumber
// Name, a set created by DML, describe context split and a session set.
// relayHelperApi only reports ApexClass.ApiVersion rows, another behavior,
// and is not compared.
// NATIVE describe-flags-widen testdata/conformance/object_permission_rows_widen/org.tsv:2 istest 50.0
// NATIVE describe-flags-widen testdata/conformance/object_permission_rows_widen/org.tsv:3 istest 60.0
// NATIVE describe-flags-widen testdata/conformance/object_permission_rows_widen/org.tsv:4 istest 62.0
// NATIVE describe-flags-widen testdata/conformance/object_permission_rows_widen/org.tsv:5 istest 67.0
// NATIVE describe-flags-widen testdata/conformance/object_permission_rows_widen/org.tsv:6 istest 68.0
func TestObjectPermissionRowsWidenNative(t *testing.T) {
	replayObjectPermissionStatusRows(t, objectPermissionRowsWiden, "GridWideningProbeTest", 11, "relayHelperApi")
}
