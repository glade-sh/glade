package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCase339FixtureRequestSizeBound(t *testing.T) {
	org := testOrg()
	s := New(&org)
	for path, limit := range map[string]int{
		"/glade/fixture": maxFixtureRequestBodyBytes,
		"/glade/reset":   maxLocalRequestBodyBytes,
	} {
		body := `{"padding":"` + strings.Repeat("a", limit+1) + `"}`
		for _, unknownLength := range []bool{false, true} {
			req := httptest.NewRequest(http.MethodPost, serverTestDataPath+path, strings.NewReader(body))
			if unknownLength {
				req.ContentLength = -1
			}
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)
			if rec.Code != http.StatusRequestEntityTooLarge || !strings.Contains(rec.Body.String(), "request body too large") {
				t.Errorf("%s unknown length %t: got %d %s, want 413", path, unknownLength, rec.Code, rec.Body)
			}
		}
	}
}
