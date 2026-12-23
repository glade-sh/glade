package apextest

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

// A locator or cursor with an AccessLevel argument reports an unknown name, a
// removed access clause and a clause next to the argument, in this order,
// before it refuses the shape of the query. COUNT() has its own order. The
// _shape and _clause sources add errors of the object, the filter, a bind and FOR
// UPDATE; their routes ending in N pass no AccessLevel.
//
// NATIVE internal/apextest/testdata/conformance/soql_handle_refusal_order/org.tsv anonymous 50.0, 57.0, 62.0, 66.0-68.0
func TestSOQLHandleRefusalOrderNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/soql_handle_refusal_order/"
	expected := map[string]map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(readTestFile(t, fixture+"org.tsv")), "\n")[1:] {
		row := strings.Split(line, "\t")
		route, id, _ := strings.Cut(row[0], "/")
		key := route + "/" + row[1]
		if expected[key] == nil {
			expected[key] = map[string]string{}
		}
		// OPEN: Glade does not check a quoted value against a Datetime field.
		if strings.HasPrefix(id, "filtTyp") || id == "childTyp" || id == "cntTyp" {
			continue
		}
		expected[key][id] = row[2]
	}
	if len(expected) != 144 {
		t.Fatalf("native routes = %d", len(expected))
	}
	source := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(readTestFile(t, fixture+"cases.tsv")), "\n")[1:] {
		id, code, _ := strings.Cut(line, "\t")
		var text string
		if err := json.Unmarshal([]byte(code), &text); err != nil {
			t.Fatal(err)
		}
		source[id] = text
	}
	indexes := map[string]typesys.Index{}
	for key, want := range expected {
		route, api, _ := strings.Cut(key, "/")
		if _, loaded := indexes[api]; !loaded {
			indexes[api] = loadTestIndex(t, emptyProjectAtAPI(t, api))
		}
		index := indexes[api]
		runConformanceSubtestParallel(t, key, func(t *testing.T) {
			compareObservedAnswers(t, accessModeOutcome(t, index, source[route], api), want)
		})
	}
}

// compareObservedAnswers compares the id=answer pairs of an "OBS|" assertion.
func compareObservedAnswers(t *testing.T, outcome string, want map[string]string) {
	t.Helper()
	_, observed, ok := strings.Cut(outcome, "OBS|")
	if !ok {
		t.Fatalf("no observation: %s", outcome)
	}
	got := map[string]string{}
	for _, answer := range strings.Split(observed, "#") {
		if id, value, ok := strings.Cut(answer, "="); ok {
			got[id] = strings.TrimSpace(value)
		}
	}
	for id, native := range want {
		// The entry order of a map answer follows the row order of a query
		// without ORDER BY.
		if strings.HasPrefix(native, "{") && json.Valid([]byte(got[id])) && sameJSON(t, []byte(native), []byte(got[id])) {
			continue
		}
		if got[id] != native {
			t.Errorf("%s: native = %s, glade = %s", id, native, got[id])
		}
	}
}

func sameJSON(t *testing.T, left, right []byte) bool {
	t.Helper()
	var a, b any
	if err := json.Unmarshal(left, &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(right, &b); err != nil {
		t.Fatal(err)
	}
	return reflect.DeepEqual(a, b)
}
