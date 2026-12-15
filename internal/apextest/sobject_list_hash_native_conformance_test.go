package apextest

import (
	"strconv"
	"testing"
)

// TestSObjectListHashNativeConformance replays the native list hash observations
// captured twice at API 50.0–68.0. See the fixture’s org.tsv and RUN-FACTS.txt.
func TestSObjectListHashNativeConformance(t *testing.T) {
	var apis []string
	for major := 50; major <= 68; major++ {
		apis = append(apis, strconv.Itoa(major)+".0")
	}
	runInnerTypeNativeConformance(t, "sobject_list_hash", "ListHash62Test", apis...)
}
