package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestRESTQueryAlternativeFeatureFieldVersionGuard(t *testing.T) {
	const object = "MutingPermissionSet"
	const field = "PermissionsAccessEinsteinAutofill"
	query := url.QueryEscape("SELECT " + field + " FROM " + object)
	for _, feature := range []string{"HealthCloud", "PublicSectorAccess"} {
		org := storage.NewOrgState()
		org.Features = []string{feature}
		storage.EnsureStandardObject(&org, object)
		handler := New(&org)
		for _, api := range []string{"60.0", "62.0"} {
			for _, route := range []string{"query", "queryAll"} {
				t.Run(feature+"/"+api+"/"+route, func(t *testing.T) {
					request := httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/"+route+"?q="+query, nil)
					response := httptest.NewRecorder()
					handler.ServeHTTP(response, request)
					if response.Code != http.StatusBadRequest {
						t.Fatalf("status = %d, want 400 INVALID_FIELD", response.Code)
					}
					var errors []salesforceError
					if err := json.Unmarshal(response.Body.Bytes(), &errors); err != nil {
						t.Fatal(err)
					}
					if len(errors) != 1 || errors[0].ErrorCode != "INVALID_FIELD" {
						t.Errorf("query errors = %v, want INVALID_FIELD", errors)
					}
				})
			}
		}
	}
}

func TestRESTVersionedFieldReferences(t *testing.T) {
	org := storage.NewOrgState()
	org.Features = []string{"HealthCloud"}
	const object = "MutingPermissionSet"
	const field = "PermissionsAccessEinsteinAutofill"
	storage.EnsureStandardObject(&org, object)
	handler := New(&org)
	for _, query := range []string{"SELECT " + object + "." + field + " FROM " + object, "SELECT Id FROM " + object + " WHERE " + field + " = true"} {
		rec := neighborHTTPRequest(handler, http.MethodGet, "/services/data/v62.0/query?q="+url.QueryEscape(query), "", "")
		var failures []salesforceError
		if rec.Code != http.StatusBadRequest || json.Unmarshal(rec.Body.Bytes(), &failures) != nil || len(failures) != 1 || failures[0].ErrorCode != "INVALID_FIELD" {
			t.Errorf("%s: status %d, want INVALID_FIELD", query, rec.Code)
		}
	}
}
