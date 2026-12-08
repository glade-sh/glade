package apextest

import "testing"

func TestRunAsMissingProfileNativeConformance(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			assertSeededIdentityRunAs(t, api, "fabricatedProfileRunAs", "I008", "System.AssertException", "Assertion Failed: PROFILE|")
		})
	}
}
