package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestToolingTestsNativeConformance(t *testing.T) {
	read := func(name string) [][]string {
		t.Helper()
		f, err := os.Open("testdata/conformance/tooling-tests/" + name)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		reader := csv.NewReader(f)
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	rows, bodyRows := read("org.tsv"), read("bodies.tsv")
	if len(rows) != 58 || strings.Join(rows[0], ",") != "id,api,route,http_status" || len(bodyRows) != 22 || strings.Join(bodyRows[0], ",") != "id,api,http_status,body" {
		t.Fatal("incomplete native Tooling tests captures")
	}
	paths := map[string]string{"tooling-tests_plain": "tooling/tests", "tooling-tests_testlevel": "tooling/tests?testLevel=RunLocalTests", "tooling-tests_showall": "tooling/tests?showAllMethods=true"}
	bodies := map[string]string{}
	bodyStatuses := map[string]string{}
	for _, row := range bodyRows[1:] {
		key := row[0] + "/" + row[1]
		if paths[row[0]] == "" || bodies[key] != "" || row[3] == "" {
			t.Fatalf("invalid body row %v", row)
		}
		bodies[key] = row[3]
		bodyStatuses[key] = row[2]
	}
	handler := newEmptyCompileResultsServer(t)
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		key := row[0] + "/" + row[1]
		if paths[row[0]] == "" || row[2] != "tooling-rest" || seen[key] {
			t.Fatalf("invalid native row %v", row)
		}
		seen[key] = true
		if captured, ok := bodyStatuses[key]; ok && captured != row[3] {
			t.Fatalf("body and status rows disagree: %s", key)
		}
		want, err := strconv.Atoi(row[3])
		if err != nil {
			t.Fatal(err)
		}
		t.Run(key, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/services/data/v"+row[1]+"/"+paths[row[0]], nil)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != want {
				t.Fatalf("status %d, native %d: %s", rec.Code, want, rec.Body.String())
			}
			if body, ok := bodies[key]; ok {
				var got, native any
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(body), &native); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, native) {
					t.Fatalf("body %s, native %s", rec.Body.String(), body)
				}
			}
		})
	}
	headerless := read("headerless.tsv")
	if len(headerless) != 4 || strings.Join(headerless[0], ",") != "id,api,http_status,body" {
		t.Fatal("incomplete headerless capture")
	}
	headerlessSeen := map[string]bool{}
	for _, row := range headerless[1:] {
		key := row[0] + "/" + row[1]
		if (key != "tooling-tests_plain/64.0" && key != "tooling-tests_testlevel/67.0" && key != "tooling-tests_showall/68.0") || headerlessSeen[key] {
			t.Fatalf("invalid headerless row %v", row)
		}
		headerlessSeen[key] = true
		t.Run("headerless/"+key, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+row[1]+"/"+paths[row[0]], nil))
			status, err := strconv.Atoi(row[2])
			if err != nil {
				t.Fatal(err)
			}
			var got, native any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(row[3]), &native); err != nil {
				t.Fatal(err)
			}
			if rec.Code != status || !reflect.DeepEqual(got, native) {
				t.Fatalf("status %d body %s; native %d %s", rec.Code, rec.Body.String(), status, row[3])
			}
		})
	}
	for key := range bodies {
		if !seen[key] {
			t.Fatalf("unmatched captured body %s", key)
		}
	}
	for id := range paths {
		for _, v := range []string{"63.0", "64.0", "67.0", "68.0"} {
			if !seen[id+"/"+v] {
				t.Fatalf("missing boundary %s/%s", id, v)
			}
		}
	}
}

func TestToolingTestsUncapturedDifferential(t *testing.T) {
	h := newEmptyCompileResultsServer(t)
	cases := []struct{ method, path, message string }{
		{"GET", "/services/data/v64.0/tooling/tests?other=true", "unsupported API version v64.0"},
		{"GET", "/services/data/v67.0/tooling/tests?testLevel=Other", "unknown tooling endpoint"},
		{"GET", "/services/data/v67.0/tooling/tests/", "unknown tooling endpoint"},
		{"POST", "/services/data/v67.0/tooling/tests", "unknown tooling endpoint"},
		{"GET", "/services/data/v69.0/tooling/tests", "The requested resource does not exist"},
	}
	for _, variant := range []string{"body", "accept", "content-type"} {
		req := httptest.NewRequest(http.MethodGet, "/services/data/v67.0/tooling/tests", nil)
		if variant == "body" {
			req = httptest.NewRequest(http.MethodGet, "/services/data/v67.0/tooling/tests", strings.NewReader("{}"))
		}
		if variant != "content-type" {
			req.Header.Set("Content-Type", "application/json")
		}
		if variant == "accept" {
			req.Header.Set("Accept", "application/xml")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var got []struct {
			Code    string `json:"errorCode"`
			Message string `json:"message"`
		}
		if rec.Code != http.StatusNotFound || json.Unmarshal(rec.Body.Bytes(), &got) != nil || len(got) != 1 || got[0].Code != "NOT_FOUND" || got[0].Message != "unknown tooling endpoint" {
			t.Errorf("%s: %d %s", variant, rec.Code, rec.Body.String())
		}
	}
	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var got []struct {
			Code    string `json:"errorCode"`
			Message string `json:"message"`
		}
		if rec.Code != 404 || json.Unmarshal(rec.Body.Bytes(), &got) != nil || len(got) != 1 || got[0].Code != "NOT_FOUND" || got[0].Message != tc.message {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
}

func TestToolingCapturedHeadersUncapturedDifferential(t *testing.T) {
	handler := newEmptyCompileResultsServer(t)
	paths := map[string]string{
		"tests":   "/services/data/v67.0/tooling/tests?testLevel=RunLocalTests",
		"symbols": "/services/data/v67.0/tooling/symbols?category=builtin&namespace=System&name=ApexPages",
	}
	cases := []struct {
		name        string
		contentType []string
		accept      []string
	}{
		{"mixed content types", []string{"application/json", "application/xml"}, nil},
		{"duplicate content types", []string{"application/json", "application/json"}, nil},
		{"empty then content type", []string{"", "application/json"}, nil},
		{"content type then empty", []string{"application/json", ""}, nil},
		{"empty accept", []string{"application/json"}, []string{""}},
		{"empty then accept", []string{"application/json"}, []string{"", "application/xml"}},
	}
	for route, path := range paths {
		for _, tc := range cases {
			t.Run(route+"/"+tc.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodGet, path, nil)
				for _, value := range tc.contentType {
					req.Header.Add("Content-Type", value)
				}
				for _, value := range tc.accept {
					req.Header.Add("Accept", value)
				}
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				var got []struct {
					Code    string `json:"errorCode"`
					Message string `json:"message"`
				}
				if rec.Code != http.StatusNotFound || json.Unmarshal(rec.Body.Bytes(), &got) != nil || len(got) != 1 || got[0].Code != "NOT_FOUND" || got[0].Message != "unknown tooling endpoint" {
					t.Fatalf("got %d %s; want base unknown tooling endpoint", rec.Code, rec.Body.String())
				}
			})
		}
	}
}

func TestToolingTestDiscoveryWithUnrelatedMetadata(t *testing.T) {
	h := newEmptyCompileResultsServer(t)
	h.Source.Project.LWCFiles = []string{"component.js"}
	req := httptest.NewRequest(http.MethodGet, "/services/data/v67.0/tooling/tests", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	var result struct{ ApexTestClasses []any }
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.ApexTestClasses == nil || len(result.ApexTestClasses) != 0 {
		t.Fatalf("empty test inventory: HTTP %d", w.Code)
	}
}
