package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"testing"
)

func TestRESTQueryAllLocatorMethodsNativeConformance(t *testing.T) {
	handler := restLocatorTestServer(620)
	firstPath := "/services/data/v64.0/queryAll" + restLocatorPagingQuery
	firstURL := restLocatorPage(t, restLocatorRequest(handler, http.MethodGet, firstPath, "200"), 620, 200, false)
	for request := 62; request <= 68; request++ {
		locatorPath := fmt.Sprintf("/services/data/v%d.0/queryAll/%s", request, path.Base(firstURL))
		for _, method := range []string{http.MethodHead, http.MethodOptions} {
			t.Run(fmt.Sprintf("%d/%s", request, method), func(t *testing.T) {
				rec := restLocatorRequest(handler, method, locatorPath, "")
				if rec.Code != http.StatusOK || rec.Body.Len() != 0 || rec.Header().Get("Allow") != "" {
					t.Fatalf("status = %d, Allow = %q, body = %s", rec.Code, rec.Header().Get("Allow"), rec.Body)
				}
			})
		}
		for _, method := range []string{http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodPost} {
			t.Run(fmt.Sprintf("%d/%s", request, method), func(t *testing.T) {
				rec := restLocatorRequest(handler, method, locatorPath, "")
				var body []salesforceError
				want := fmt.Sprintf("HTTP Method '%s' not allowed. Allowed are HEAD,GET", method)
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "HEAD,GET" ||
					len(body) != 1 || body[0].ErrorCode != "METHOD_NOT_ALLOWED" || body[0].Message != want {
					t.Fatalf("status = %d, Allow = %q, body = %s", rec.Code, rec.Header().Get("Allow"), rec.Body)
				}
			})
		}
	}
}
