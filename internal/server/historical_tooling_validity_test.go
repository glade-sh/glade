package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHistoricalToolingValidityObjectCase(t *testing.T) {
	org := testOrg()
	handler := NewWithSource(&org, testSourceMetadata(t))
	defer handler.Close()
	for _, tc := range []struct {
		object string
		status int
	}{
		{"ApexClass", http.StatusOK},
		{"ApexClasses", http.StatusNotFound},
	} {
		t.Run(tc.object, func(t *testing.T) {
			q := "SELECT Name, IsValid FROM " + tc.object + " WHERE Name = 'LocalOne'"
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v50.0/tooling/query?q="+url.QueryEscape(q), nil))
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.status, rec.Body)
			}
			if tc.status == http.StatusOK && (!strings.Contains(rec.Body.String(), `"Name":"LocalOne"`) || !strings.Contains(rec.Body.String(), `"IsValid":true`)) {
				t.Fatalf("unexpected result %s", rec.Body)
			}
		})
	}
}
