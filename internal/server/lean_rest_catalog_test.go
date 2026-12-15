package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// P11's API 67 direct capture returns Organization. Its global capture
// includes Organization and omits AssetAttribute, even if a request touches it.
func TestLeanEnterpriseRESTCatalog(t *testing.T) {
	org := storage.NewOrgState()
	org.Features = []string{project.StandardFieldEditionEnterprise}
	h := New(&org)
	defer h.Close()
	const base = "/services/data/v67.0"
	req := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, base+path, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		res := httptest.NewRecorder()
		h.ServeHTTP(res, r)
		return res
	}
	direct := req(http.MethodGet, "/sobjects/Organization/describe", "")
	var object struct{ Name string }
	if direct.Code != 200 || json.Unmarshal(direct.Body.Bytes(), &object) != nil || object.Name != "Organization" {
		t.Errorf("cold Organization describe returned %d with name %q", direct.Code, object.Name)
	}
	for _, phase := range []string{"cold", "after-rejected-create"} {
		if phase == "after-rejected-create" {
			rejected := req(http.MethodPost, "/ui-api/records", `{"apiName":"AssetAttribute","fields":{"InvalidField__c":"probe"}}`)
			if rejected.Code < 400 || rejected.Code >= 500 {
				t.Fatalf("invalid create returned %d", rejected.Code)
			}
		}
		res := req(http.MethodGet, "/sobjects", "")
		var inventory struct{ SObjects []struct{ Name string } }
		if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &inventory) != nil {
			t.Fatalf("%s global returned %d", phase, res.Code)
		}
		found := map[string]bool{}
		for _, s := range inventory.SObjects {
			found[s.Name] = true
		}
		if !found["Organization"] || found["AssetAttribute"] {
			t.Errorf("%s Organization %v, AssetAttribute %v", phase, found["Organization"], found["AssetAttribute"])
		}
	}
}
