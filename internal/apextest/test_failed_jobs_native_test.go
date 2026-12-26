package apextest

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestFailedJobsNativeConformance reports what the jobs of a test have left:
// records, static variables, submitted jobs, events and the rows of the jobs
// themselves, while they run, afterwards, and when one fails and the test
// catches the exception of Test.stopTest.
//
// NATIVE jobs of a test testdata/conformance/test-failed-jobs/org.tsv isTest 50.0, 62.0, 67.0, 68.0
func TestFailedJobsNativeConformance(t *testing.T) {
	aborted := regexp.MustCompile(`job 707\w+ aborted`)
	nativeJobRows{set: "test-failed-jobs", versions: 4, ends: "FjbMix", same: func(outcome string) string {
		return aborted.ReplaceAllString(sortEvents(outcome), "job 707REDACTED aborted")
	}}.check(t)
}

// sortEvents orders neighboring deliveries: Salesforce delivers events of
// different types in either order.
func sortEvents(outcome string) string {
	outcome, failed := strings.CutPrefix(outcome, "Fail ")
	if !failed {
		return outcome
	}
	seen, rest, _ := strings.Cut(outcome, " | ")
	steps := strings.Split(seen, "/")
	event := func(step string) bool {
		return strings.HasPrefix(step, "event ") || strings.HasPrefix(step, "now ") || strings.HasPrefix(step, "fault ")
	}
	for i := 0; i < len(steps); i++ {
		end := i
		for end < len(steps) && event(steps[end]) {
			end++
		}
		if end > i {
			slices.Sort(steps[i:end])
			i = end
		}
	}
	return "Fail " + strings.Join(steps, "/") + " | " + rest
}
