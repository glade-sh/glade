package apextest

import (
	"path/filepath"
	"testing"
)

func TestStringFormatNullListLegacyNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "scalar_edge_cases")
	source := readCapturedApex(t, filepath.Join(dir, "project", "force-app", "main", "default", "classes", "ScalarEdgesTest.cls"))
	classes := map[string]string{"ScalarEdgesTest": source}
	replayTier2SavedAssertions(t, filepath.Join(dir, "string-format-null-list-legacy", "org.tsv"), classes, 22)
}
