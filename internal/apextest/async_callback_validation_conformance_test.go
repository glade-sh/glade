package apextest

import (
	"fmt"
	"testing"
)

func TestAsyncCallbackValidationNativeConformance(t *testing.T) {
	var apis []string
	for major := 50; major <= 68; major++ {
		apis = append(apis, fmt.Sprintf("%d.0", major))
	}
	runNativeObservationProject(t, "async_callback_validation", "AsyncValidationTest", apis, 8)
}
