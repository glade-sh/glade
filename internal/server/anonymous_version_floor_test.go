package server

import (
	"net/http"
	"strings"
	"testing"
)

// docs/RELEASE_POLICY.md, Salesforce API versions: Apex below 50.0 runs at 50.0.
// The endpoint versions below it are admitted, and their anonymous body answers
// as at 50.0, where this literal is refused.
func TestAnonymousApexBelowFloorRunsAtFloor(t *testing.T) {
	const source = `Id bad = '!!!!!!!!!!!!!!!';`
	answer := func(version string) string {
		org := testOrg()
		handler := New(&org)
		defer handler.Close()
		rec := postNativeAnonymousSOAP(t, handler, version, source)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: HTTP %d: %s", version, rec.Code, rec.Body)
		}
		namespace := apexSOAPNamespace // 49.0 answers in the partner namespace
		if !strings.Contains(rec.Body.String(), namespace) {
			namespace = partnerSOAPNamespace
		}
		result := decodeSOAPResult(t, rec.Body.String(), namespace)
		return result["compiled"] + " " + result["success"] + " " + result["exceptionMessage"]
	}
	want := answer("50.0")
	if want == "true true " {
		t.Fatalf("50.0 accepts the literal: %q", want)
	}
	for _, version := range []string{"38.0", "45.0", "49.0"} {
		if got := answer(version); got != want {
			t.Errorf("%s = %q, want the 50.0 answer %q", version, got, want)
		}
	}
}
