package apextest

import "testing"

func TestSalesLineValidationNativeConformance(t *testing.T) {
	runStandardObjectValidationNativeConformance(t, "sales-line-validation")
}
