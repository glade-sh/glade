package apextest

import (
	"fmt"
	"testing"
)

// Compare the query count after accepted and rejected searches, including the
// uncaught limit error at the twenty-first call in a fresh transaction.
func TestSOSLValidationConformance(t *testing.T) {
	var apis []string
	for major := 50; major <= 68; major++ {
		apis = append(apis, fmt.Sprintf("%d.0", major))
	}
	soslFidelityFixture{dir: "testdata/conformance/sosl_validation", countQueries: true}.replay(t, apis)
}
