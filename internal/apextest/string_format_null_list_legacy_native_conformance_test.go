package apextest

import (
	"path/filepath"
	"testing"
)

func TestStringFormatNullListLegacyNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "scalar_edge_cases")
	source := readCapturedApex(t, filepath.Join(dir, "project", "force-app", "main", "default", "classes", "ScalarEdgesTest.cls"))
	classes := map[string]string{"ScalarEdgesTest": source}
	seen := replayTier2SavedAssertions(t, filepath.Join(dir, "string-format-null-list-legacy", "org.tsv"), classes, 38)
	for _, api := range nativeAPIs50Through68() {
		for _, method := range []string{"null_format", "format_controls"} {
			key := api + "/ScalarEdgesTest." + method
			if !seen[key] {
				t.Errorf("missing native row %s", key)
			}
		}
	}
}
