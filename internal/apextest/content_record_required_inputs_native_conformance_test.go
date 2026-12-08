package apextest

import "testing"

func TestContentRecordRequiredInputsNativeConformance(t *testing.T) {
	runStandardObjectValidationNativeConformance(t, "content-record-required-inputs")
}
