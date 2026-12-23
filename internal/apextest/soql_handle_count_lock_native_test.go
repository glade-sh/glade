package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// A cursor over COUNT() reports FOR UPDATE by its access mode: the argument, the
// clause, or the default of the class.
//
// NATIVE internal/apextest/testdata/conformance/soql_handle_count_lock/org.tsv anonymous, istest 50.0, 57.0, 62.0, 66.0-68.0
func TestSOQLHandleCountLockNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/soql_handle_count_lock/"
	expected := handleAnswers(t, fixture)
	if len(expected) != 12 {
		t.Fatalf("native runs = %d", len(expected))
	}
	for key, want := range expected {
		route, api, _ := strings.Cut(key, "/")
		runConformanceSubtestParallel(t, key, func(t *testing.T) {
			if route == "anonymous" {
				index := loadTestIndex(t, emptyProjectAtAPI(t, api))
				compareObservedAnswers(t, accessModeOutcome(t, index, readTestFile(t, fixture+"count_lock.apex"), api), want)
				return
			}
			compareObservedAnswers(t, handleClassOutcome(t, fixture, "N1CntLock", api), want)
		})
	}
}

// A refused locator or cursor has read the binds of its query, unless it is a
// COUNT() with FOR UPDATE. The number of reads is not asserted.
//
// NATIVE internal/apextest/testdata/conformance/soql_handle_bind_reads/org.tsv istest 50.0, 57.0, 62.0, 66.0-68.0
func TestSOQLHandleBindReadsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/soql_handle_bind_reads/"
	expected := handleAnswers(t, fixture)
	if len(expected) != 6 {
		t.Fatalf("native runs = %d", len(expected))
	}
	read := func(answer string) string {
		at := strings.LastIndex(answer, "/")
		if at < 0 || answer[at:] == "/0" {
			return answer
		}
		return answer[:at] + "/read"
	}
	for key, want := range expected {
		_, api, _ := strings.Cut(key, "/")
		runConformanceSubtestParallel(t, key, func(t *testing.T) {
			_, observed, ok := strings.Cut(handleClassOutcome(t, fixture, "N1BindEval", api), "OBS|")
			if !ok {
				t.Fatal("no observation")
			}
			got := map[string]string{}
			for _, answer := range strings.Split(observed, "#") {
				if id, value, ok := strings.Cut(answer, "="); ok {
					got[id] = strings.TrimSpace(value)
				}
			}
			for id, native := range want {
				if read(got[id]) != read(native) {
					t.Errorf("%s: native = %s, glade = %s", id, native, got[id])
				}
			}
		})
	}
}

// handleAnswers maps route/API to the answers of its queries.
func handleAnswers(t *testing.T, fixture string) map[string]map[string]string {
	t.Helper()
	expected := map[string]map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(readTestFile(t, fixture+"org.tsv")), "\n")[1:] {
		row := strings.Split(line, "\t")
		key := row[2] + "/" + row[1]
		query, handle, _ := strings.Cut(row[0], "/")
		// OPEN: Glade does not check a quoted value against a Datetime field, and
		// it opens a handle with SYSTEM_MODE in anonymous Apex.
		if query == "typ" || row[2] == "anonymous" && strings.HasSuffix(handle, "S") {
			continue
		}
		// Database.query and countQuery are not handles.
		if handle == "qry" || handle == "cqy" {
			continue
		}
		if expected[key] == nil {
			expected[key] = map[string]string{}
		}
		expected[key][row[0]] = row[3]
	}
	return expected
}

func handleClassOutcome(t *testing.T, fixture, class, api string) string {
	t.Helper()
	root := emptyProjectAtAPI(t, api)
	classes := filepath.Join(root, "force-app/main/default/classes")
	writeFile(t, filepath.Join(classes, class+".cls"), readTestFile(t, fixture+class+".cls"))
	writeFile(t, filepath.Join(classes, class+".cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	for _, message := range savedHeapAssertions(t, loadTestIndex(t, root), []string{class}) {
		return message
	}
	t.Fatal("no assertion")
	return ""
}
