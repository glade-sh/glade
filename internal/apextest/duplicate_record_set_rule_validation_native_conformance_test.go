package apextest

import "testing"

func TestDuplicateRecordSetRuleValidationNativeConformance(t *testing.T) {
	runStandardObjectValidationNativeConformance(t, "duplicate-record-set-rule-validation")
}
