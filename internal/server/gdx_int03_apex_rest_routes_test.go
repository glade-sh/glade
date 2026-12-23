package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestGDXInt03ApexRestUnmatchedAndMethodMismatch reproduces glade-dx scenario
// INT-03 (API 67 contract). Status codes and errorCode values are the
// Salesforce answers from that comparison; the message text has no native row
// (docs/capture-requests/gdx-int03.md), so it is not asserted.
func TestGDXInt03ApexRestUnmatchedAndMethodMismatch(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	handler.SetProjectIndex(writeApexRestProject(t, map[string]string{
		"DxRegressionRest.cls": `@RestResource(urlMapping='/dx-regression/v1/*')
global with sharing class DxRegressionRest {
  @HttpGet global static void getStatus() { respond(200, new Map<String,Object>{'status' => 'ok'}); }
  @HttpPost global static void createAccount() {
    Blob body = RestContext.request.requestBody;
    if (body == null || body.size() == 0) { respond(400, new Map<String,Object>{'error' => 'missing_body'}); return; }
    Map<String,Object> input;
    try { input = (Map<String,Object>) JSON.deserializeUntyped(body.toString()); }
    catch (Exception e) { respond(400, new Map<String,Object>{'error' => 'invalid_json'}); return; }
    String label = (String) input.get('label');
    if (String.isBlank(label)) { respond(400, new Map<String,Object>{'error' => 'invalid_label'}); return; }
    Account a = new Account(Name = 'DX Regression ' + label);
    insert as system a;
    respond(201, new Map<String,Object>{'id' => a.Id, 'name' => a.Name});
  }
  private static void respond(Integer code, Map<String,Object> body) {
    RestResponse r = RestContext.response;
    r.statusCode = code;
    r.addHeader('Content-Type', 'application/json');
    r.responseBody = Blob.valueOf(JSON.serialize(body));
  }
}`,
		"DxRegressionSpecific.cls": `@RestResource(urlMapping='/dx-regression/v1/specific')
global class DxRegressionSpecific { @HttpPost global static String postResult() { return 'exact'; } }`,
	}))

	for _, tc := range []struct {
		name, method, path, body string
		status                   int
		errorCode, want          string
	}{
		{"get-base", http.MethodGet, "/dx-regression/v1/", "", http.StatusOK, "", `"status":"ok"`},
		{"get-wildcard", http.MethodGet, "/dx-regression/v1/details", "", http.StatusOK, "", `"status":"ok"`},
		{"get-wrong-case", http.MethodGet, "/DX-regression/v1/", "", http.StatusNotFound, "NOT_FOUND", ""},
		{"get-missing-route", http.MethodGet, "/dx-regression-missing/v1/", "", http.StatusNotFound, "NOT_FOUND", ""},
		{"patch-existing", http.MethodPatch, "/dx-regression/v1/", "", http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", ""},
		{"patch-missing", http.MethodPatch, "/dx-regression-missing/v1/", "", http.StatusNotFound, "NOT_FOUND", ""},
		{"exact-get-wildcard-must-not-win", http.MethodGet, "/dx-regression/v1/specific", "", http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", ""},
		{"exact-post", http.MethodPost, "/dx-regression/v1/specific", "", http.StatusOK, "", `"exact"`},
		{"post-missing-body", http.MethodPost, "/dx-regression/v1/", "", http.StatusBadRequest, "", `"error":"missing_body"`},
		{"post-malformed-json", http.MethodPost, "/dx-regression/v1/", `{"label":`, http.StatusBadRequest, "", `"error":"invalid_json"`},
		{"post-blank-label", http.MethodPost, "/dx-regression/v1/", `{}`, http.StatusBadRequest, "", `"error":"invalid_label"`},
		{"post-valid", http.MethodPost, "/dx-regression/v1/", `{"label":"int03"}`, http.StatusCreated, "", `"name":"DX Regression int03"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/services/apexrest"+tc.path, strings.NewReader(tc.body))
			req.Header.Set("Accept", "application/json")
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("%s %s status = %d, want %d; body=%s", tc.method, tc.path, rec.Code, tc.status, rec.Body.String())
			}
			if tc.errorCode != "" {
				var errs []salesforceError
				if err := json.Unmarshal(rec.Body.Bytes(), &errs); err != nil || len(errs) != 1 || errs[0].ErrorCode != tc.errorCode || errs[0].Message == "" {
					t.Fatalf("%s %s body = %s, want [{errorCode:%s,message:...}] (%v)", tc.method, tc.path, rec.Body.String(), tc.errorCode, err)
				}
			}
			if tc.want != "" && !strings.Contains(rec.Body.String(), tc.want) {
				t.Fatalf("%s %s body = %s, want %s", tc.method, tc.path, rec.Body.String(), tc.want)
			}
		})
	}
	persisted := 0
	for _, record := range handler.Org.Objects["Account"].Records {
		if record.Fields["Name"].String == "DX Regression int03" {
			persisted++
		}
	}
	if persisted != 1 {
		t.Fatalf("persisted DX Regression int03 accounts = %d, want 1", persisted)
	}
}
