package vm

import (
	"strings"
	"testing"
)

func TestReviewEmailNullRetainsMainWithoutBoundary(t *testing.T) {
	for _, api := range []string{"", "52.0", "53.0", "54.0", "55.0"} {
		vm := New(nil)
		vm.currentMethod.APIVersion = api
		vm.testContext = &TestContext{}
		_, err := vm.sendEmailMessage([]Value{Null}, &Result{})
		if err == nil || !strings.Contains(err.Error(), "Draft Email not enabled.") {
			t.Errorf("API %q: expected the review base's null-argument error, got %v", api, err)
		}
	}
}
