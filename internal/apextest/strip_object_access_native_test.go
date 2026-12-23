package apextest

import (
	"slices"
	"strings"
	"testing"
)

// A Minimum Access user without grants reads the objects that no object
// permission governs. Security.stripInaccessible names a refused object exactly
// when the user can read it.
//
// Open: Salesforce lets the administrator only read the four setup objects of
// openObjects. Glade still describes them as writable, because no row yet has
// their UserRecordAccess and their refused writes.
//
// NATIVE internal/apextest/testdata/conformance/strip_object_access/org.tsv istest 50.0, 57.0, 62.0, 66.0-68.0
func TestStripInaccessibleObjectAccessNative(t *testing.T) {
	const fixture = "testdata/conformance/strip_object_access/"
	lines := strings.Split(strings.TrimSpace(readTestFile(t, fixture+"org.tsv")), "\n")[1:]
	if len(lines) != 6 {
		t.Fatalf("native runs = %d", len(lines))
	}
	for _, line := range lines {
		row := strings.Split(line, "\t")
		api, want := row[1], stripAccessAnswers(row[5])
		if len(want) != 100 {
			t.Fatalf("native answers = %d", len(want))
		}
		openObjects := []string{"admin AsyncApexJob", "admin Folder", "admin OrgWideEmailAddress", "admin StaticResource"}
		runConformanceSubtestParallel(t, api, func(t *testing.T) {
			got := []string{}
			for _, pair := range stripAccessPairs(handleClassOutcome(t, fixture, "N1Strip", api)) {
				id, access, _ := strings.Cut(pair, "=")
				if slices.Contains(openObjects, id) {
					if access == want[id] {
						t.Errorf("%s is no longer open", id)
					}
					delete(want, id)
					continue
				}
				got = append(got, pair)
			}
			compareObservedAnswers(t, "OBS|"+strings.Join(got, "#"), want)
		})
	}
}

func stripAccessPairs(message string) []string {
	pairs := []string{}
	_, message, _ = strings.Cut(message, "ADMIN ")
	admin, minimum, _ := strings.Cut(message, " MIN ")
	for user, answers := range map[string]string{"admin": admin, "minimum": minimum} {
		for _, answer := range strings.Split(answers, ";") {
			if object, access, ok := strings.Cut(answer, ":"); ok {
				pairs = append(pairs, user+" "+object+"="+access)
			}
		}
	}
	return pairs
}

func stripAccessAnswers(message string) map[string]string {
	answers := map[string]string{}
	for _, pair := range stripAccessPairs(message) {
		id, access, _ := strings.Cut(pair, "=")
		answers[id] = access
	}
	return answers
}
