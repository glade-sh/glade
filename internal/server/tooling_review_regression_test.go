package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

func TestModeledToolingObjectsKeepMutationValidation(t *testing.T) {
	org := testOrg()
	s := NewWithSource(&org, testSourceMetadata(t))
	defer s.Close()
	describe := (&gatePageState{server: s}).send("GET", gateBase("67")+"tooling/sobjects/ApexClassMember/describe", nil, nil)
	fields, _ := gateObject(describe.data)["fields"].([]any)
	if describe.code != http.StatusOK || !slices.ContainsFunc(fields, func(field any) bool { return gateObject(field)["name"] == "MetadataContainerId" }) {
		t.Fatalf("ApexClassMember describe status %d, want 200 with MetadataContainerId", describe.code)
	}
	for _, tc := range []struct {
		method, path, body string
		status             int
		code, message      string
	}{
		{"POST", "ApexClassMember", `{}`, 400, "REQUIRED_FIELD_MISSING", "ApexClassMember.MetadataContainerId is required"},
		{"POST", "ApexClassMember", `{"MetadataContainerId":`, 400, "JSON_PARSER_ERROR", "unexpected EOF"},
		{"POST", "ApexClassMember", `{"MetadataContainerId":"1dc000000000001"}`, 501, "UNSUPPORTED_FEATURE", "Tooling ApexClassMember object collection"},
		{"PATCH", "MetadataContainer/1dc000000000001", `{"Name":`, 400, "JSON_PARSER_ERROR", "unexpected EOF"},
		{"DELETE", "MetadataContainer/1dc000000000001", `{"Name":`, 400, "JSON_PARSER_ERROR", "unexpected EOF"},
		{"PATCH", "ApexClass/01p000000000001", `{}`, 405, "METHOD_NOT_ALLOWED", ""},
	} {
		t.Run(tc.method+"/"+tc.path+"/"+tc.code, func(t *testing.T) {
			w := httptest.NewRecorder()
			s.ServeHTTP(w, httptest.NewRequest(tc.method, "/services/data/v67.0/tooling/sobjects/"+tc.path, strings.NewReader(tc.body)))
			assertSalesforceError(t, w, tc.status, tc.code, tc.message)
		})
	}
}

func TestToolingCreateDiscoveryAndCaseInsensitiveReadback(t *testing.T) {
	org := testOrg()
	s := &gatePageState{server: NewWithSource(&org, testSourceMetadata(t))}
	defer s.server.Close()
	base := gateBase("67") + "tooling/"
	body := []byte(`{"Name":"ReviewContainer"}`)
	created := s.send("POST", base+"sobjects/MetadataContainer", body, nil)
	id := gateObject(created.data)["id"]
	if created.code != http.StatusCreated || id == nil {
		t.Fatalf("create returned %d %s", created.code, created.raw)
	}
	duplicate := s.send("POST", base+"sobjects/MetadataContainer", body, nil)
	if duplicate.code != http.StatusBadRequest {
		t.Errorf("duplicate create returned %d %s", duplicate.code, duplicate.raw)
	}
	for _, object := range []string{"MetadataContainer", "metadatacontainer"} {
		result := s.send("GET", base+"query?q="+url.QueryEscape("SELECT Id FROM "+object), nil, nil)
		rows, _ := gateObject(result.data)["records"].([]any)
		if result.code != http.StatusOK || len(rows) != 1 || gateObject(rows[0])["Id"] != id {
			t.Errorf("query for %s returned %d %s", object, result.code, result.raw)
		}
	}
	for _, tc := range []struct {
		name       string
		createable bool
	}{
		{"ApexClass", true}, {"MetadataContainer", true}, {"ApexClassMember", false},
	} {
		describe := s.send("GET", base+"sobjects/"+tc.name+"/describe", nil, nil)
		if describe.code != http.StatusOK || gateObject(describe.data)["createable"] != tc.createable {
			t.Errorf("describe %s returned %d with createable %v", tc.name, describe.code, gateObject(describe.data)["createable"])
		}
		discovery := s.send("GET", base+"sobjects", nil, nil)
		objects, _ := gateObject(discovery.data)["sobjects"].([]any)
		var actual any
		for _, entry := range objects {
			if gateObject(entry)["name"] == tc.name {
				actual = gateObject(entry)["createable"]
				break
			}
		}
		if discovery.code != http.StatusOK || actual != tc.createable {
			t.Errorf("discovery %s returned %d with createable %v", tc.name, discovery.code, actual)
		}
	}
}
