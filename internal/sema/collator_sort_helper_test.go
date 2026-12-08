package sema

import (
	"os"
	"strings"
	"testing"
)

// Winter '24 (API 59.0) documents passing
// Collator to List.sort. collator_uuid_versions/org.tsv also captures the
// direct call in a saved test at API 59.0.
func TestCollatorSortInSavedTestHelperAtAPI59(t *testing.T) {
	fixture, err := os.ReadFile("../apextest/testdata/conformance/collator_uuid_versions/source/CollatorProbe.cls")
	if err != nil {
		t.Fatal(err)
	}
	source := strings.Replace(string(fixture), "probe() {", "probe() { helper(); } static void helper() {", 1)
	if source == string(fixture) {
		t.Fatal("fixture did not contain the test method")
	}
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"CollatorProbe.cls": source}, "59.0")
	if result.HasErrors() {
		t.Fatalf("API 59.0 rejected the sort in a helper: %v", result.Diagnostics)
	}
}
