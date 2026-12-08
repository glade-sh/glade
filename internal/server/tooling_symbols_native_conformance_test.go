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

func TestToolingSymbolsNativeConformance(t *testing.T) {
	read := func(name string) [][]string {
		t.Helper()
		f, err := os.Open("testdata/conformance/tooling-symbols/" + name)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		r := csv.NewReader(f)
		r.Comma = '\t'
		rows, err := r.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	rows, bodyRows := read("org.tsv"), read("bodies.tsv")
	if len(rows) != 20 || strings.Join(rows[0], ",") != "id,api,route,http_status" || len(bodyRows) != 5 || strings.Join(bodyRows[0], ",") != "id,api,http_status,body" {
		t.Fatal("incomplete native symbol captures")
	}
	bodies := map[string]string{}
	for _, row := range bodyRows[1:] {
		if row[0] != "tooling-symbols_builtin" || bodies[row[1]] != "" || (row[1] != "50.0" && row[1] != "66.0" && row[1] != "67.0" && row[1] != "68.0") || row[3] == "" {
			t.Fatalf("invalid body row %v", row)
		}
		if ((row[1] == "50.0" || row[1] == "66.0") && row[2] != "404") || ((row[1] == "67.0" || row[1] == "68.0") && row[2] != "200") {
			t.Fatalf("invalid body status %v", row)
		}
		bodies[row[1]] = row[3]
	}
	handler := newEmptyCompileResultsServer(t)
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		if row[0] != "tooling-symbols_builtin" || row[2] != "tooling-rest" || seen[row[1]] {
			t.Fatalf("invalid row %v", row)
		}
		seen[row[1]] = true
		want, err := strconv.Atoi(row[3])
		if err != nil {
			t.Fatal(err)
		}
		t.Run(row[1], func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/services/data/v"+row[1]+"/tooling/symbols?category=builtin&namespace=System&name=ApexPages", nil)
			rec := httptest.NewRecorder()
			req.Header.Set("Content-Type", "application/json")
			handler.ServeHTTP(rec, req)
			if rec.Code != want {
				t.Fatalf("status %d, native %d: %s", rec.Code, want, rec.Body.String())
			}
			if body, ok := bodies[row[1]]; ok {
				var got, native any
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(body), &native); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, native) {
					t.Fatalf("response does not match captured body")
				}
			}
		})
	}
	headerless := read("headerless.tsv")
	if len(headerless) != 2 || strings.Join(headerless[0], ",") != "id,api,http_status,body" || headerless[1][0] != "tooling-symbols_builtin" || headerless[1][1] != "67.0" || headerless[1][2] != "200" {
		t.Fatal("invalid headerless symbol capture")
	}
	t.Run("headerless/67.0", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v67.0/tooling/symbols?category=builtin&namespace=System&name=ApexPages", nil))
		var got, native any
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(headerless[1][3]), &native); err != nil {
			t.Fatal(err)
		}
		if rec.Code != http.StatusOK || !reflect.DeepEqual(got, native) {
			t.Fatalf("status %d: headerless symbol response differs", rec.Code)
		}
	})
	if !seen["66.0"] || !seen["67.0"] {
		t.Fatal("missing boundary")
	}
}

func TestToolingSymbolsUncapturedDifferential(t *testing.T) {
	handler := newEmptyCompileResultsServer(t)
	cases := []struct{ method, path, message string }{
		{"GET", "/services/data/v67.0/tooling/symbols/?category=builtin&namespace=System&name=ApexPages", "unknown tooling endpoint"},
		{"POST", "/services/data/v67.0/tooling/symbols?category=builtin&namespace=System&name=ApexPages", "unknown tooling endpoint"},
		{"GET", "/services/data/v69.0/tooling/symbols?category=builtin&namespace=System&name=ApexPages", "The requested resource does not exist"},
	}
	t.Run("unrecognized built-in", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/services/data/v67.0/tooling/symbols?category=builtin&namespace=System&name=Other", nil)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		var got any
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil || !reflect.DeepEqual(got, map[string]any{"typeStubs": []any{}}) {
			t.Fatalf("unknown builtin: HTTP %d, %s", rec.Code, rec.Body)
		}
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/services/data/v67.0/tooling/symbols?category=builtin&namespace=System&name=ApexPages", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "unknown tooling endpoint") {
		t.Fatalf("GET with body: %d %s", rec.Code, rec.Body.String())
	}
	for _, header := range []string{"application/xml", "application/json"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/services/data/v67.0/tooling/symbols?category=builtin&namespace=System&name=ApexPages", nil)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", header)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "unknown tooling endpoint") {
			t.Fatalf("uncaptured Accept: %d %s", rec.Code, rec.Body.String())
		}
	}
	recNoHeader := httptest.NewRecorder()
	handler.ServeHTTP(recNoHeader, httptest.NewRequest(http.MethodGet, "/services/data/v68.0/tooling/symbols?category=builtin&namespace=System&name=ApexPages", nil))
	if recNoHeader.Code != http.StatusNotFound || !strings.Contains(recNoHeader.Body.String(), "unknown tooling endpoint") {
		t.Fatalf("uncaptured headerless version: %d %s", recNoHeader.Code, recNoHeader.Body.String())
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Content-Type", "application/json")
		handler.ServeHTTP(rec, req)
		var got []struct {
			Code    string `json:"errorCode"`
			Message string `json:"message"`
		}
		if rec.Code != http.StatusNotFound || json.Unmarshal(rec.Body.Bytes(), &got) != nil || len(got) != 1 || got[0].Code != "NOT_FOUND" || got[0].Message != tc.message {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
}

func TestBuiltinSymbolNamedOptions(t *testing.T) {
	h := newEmptyCompileResultsServer(t)
	const route = "/services/data/v67.0/tooling/symbols?"
	for _, options := range []string{"name=ApexPages&category=builtin&namespace=System", "category=builtin&namespace=System&name=ApexPages"} {
		if strings.HasPrefix(options, "category") {
			h.Source.Project.LWCFiles = []string{"component.js"}
		}
		req := httptest.NewRequest(http.MethodGet, route+options, nil)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !json.Valid(rec.Body.Bytes()) {
			t.Errorf("%s: status %d", options, rec.Code)
		}
	}
}
