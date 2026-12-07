package apextest

import "testing"

func TestFileInsertValidationNativeConformance(t *testing.T) {
	runStandardObjectValidationNativeConformance(t, "file-insert-validation")
}
