package apextest

import (
	"fmt"
	"testing"
)

func TestStringFormatNullListNativeConformance(t *testing.T) {
	var apis []string
	for major := 50; major <= 68; major++ {
		apis = append(apis, fmt.Sprintf("%d.0", major))
	}
	runNativeObservationProject(t, "string_format_null_list", "ScalarEdgesTest", apis, 2)
}
