package apextest

import (
	"path/filepath"
	"testing"
)

func TestSelectorTypedListCopyNativeConformance(t *testing.T) {
	replayVMCoreNativeTests(t, "selector_typed_list_copy", 12, "")
}

func TestTypedNullListCopyConstructorRoutes(t *testing.T) {
	const dir = "testdata/conformance/selector_typed_list_copy/constructor"
	body := readSavedApexFixture(t, filepath.Join(dir, "copy.apex"))
	classes := map[string]string{
		"TypedCopyBoundaryTest": "@IsTest private class TypedCopyBoundaryTest { @IsTest static void observe() {\n" + body + "} }",
	}
	runSavedApexNativeMatrix(t, dir, "TypedCopyBoundary", 6, body, classes)
}
