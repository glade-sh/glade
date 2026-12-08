package apextest

import "testing"

func TestDateValueOfConditionalNullNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "date_valueof_conditional_null", "DateSelectionTest", "62.0", "67.0", "68.0")
}
