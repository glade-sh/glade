package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUnrelatedRESTMissingResourceAllocations(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/describe", nil)
	parts := splitPath(req.URL.Path)
	if allocs := testing.AllocsPerRun(50, func() {
		if capturedRESTMissingResource(req, parts) {
			t.Fatal("classified a describe route as missing")
		}
	}); allocs != 0 {
		t.Errorf("missing-resource check allocated %.0f times per request", allocs)
	}
}
