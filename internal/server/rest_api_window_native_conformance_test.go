package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// TestRESTAPIWindowNativeConformance replays every retained native REST row.
func TestRESTAPIWindowNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/rest-api-window/"
	f, err := os.Open(fixture + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	r.LazyQuotes = true
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 90 || strings.Join(rows[0], ",") != "id,api,route,observation" {
		t.Fatalf("invalid oracle rows: %d", len(rows)-1)
	}
	q, err := os.ReadFile(fixture + "query.soql")
	if err != nil {
		t.Fatal(err)
	}
	query := strings.TrimSpace(string(q))
	describeHandler := newRESTWindowProject(t, true)
	queryHandler := newRESTWindowProject(t, false)
	const id storage.ID = "001LOCALACCOUNT01"
	account := queryHandler.Org.Objects["Account"]
	account.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Sample Account for Entitlements")}})
	queryHandler.Org.Objects["Account"] = account
	toolingHandler := newEmptyCompileResultsServer(t)
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		row := row
		if len(row) != 4 || seen[row[0]+"/"+row[1]] {
			t.Fatalf("invalid duplicate row: %v", row)
		}
		seen[row[0]+"/"+row[1]] = true
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			var native any
			if err := json.Unmarshal([]byte(strings.ReplaceAll(row[3], `\"`, `"`)), &native); err != nil {
				t.Fatal(err)
			}
			var path string
			h := queryHandler
			switch row[2] {
			case "rest-describe":
				h = describeHandler
				path = "sobjects/" + strings.TrimPrefix(row[0], "schema-") + "/describe"
			case "rest-query", "rest-query-headerless":
				selected := query
				if strings.HasPrefix(row[0], "gate-rest-root-id") {
					selected = strings.Replace(query, "SELECT Name,", "SELECT Id,", 1)
				}
				if row[0] == "gate-rest-extra-from" {
					selected = strings.Replace(selected, "FROM Account LIMIT", "FROM Account, Account.Owner ignored LIMIT", 1)
				}
				path = "query?q=" + url.QueryEscape(selected)
			case "tooling-rest":
				path = map[string]string{"tooling-tests_plain": "tooling/tests", "tooling-tests_testlevel": "tooling/tests?testLevel=RunLocalTests", "tooling-tests_showall": "tooling/tests?showAllMethods=true"}[row[0]]
				h = toolingHandler
			default:
				t.Fatalf("unknown route %q", row[2])
			}
			if path == "" {
				t.Fatalf("missing route for %q", row[0])
			}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/services/data/v"+row[1]+"/"+path, nil)
			if row[2] != "rest-query-headerless" {
				req.Header.Set("Content-Type", "application/json")
			}
			h.ServeHTTP(rec, req)
			if row[0] == "gate-rest-extra-from" || row[0] == "gate-rest-root-id-headerless" {
				want := http.StatusOK
				if row[1] == "57.0" {
					want = http.StatusBadRequest
				}
				if rec.Code != want {
					t.Fatalf("status %d, want %d: %s", rec.Code, want, rec.Body.String())
				}
			}
			var body any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("status %d invalid JSON: %v", rec.Code, err)
			}
			var got any
			switch row[2] {
			case "rest-describe":
				expected := native.(map[string]any)
				fields := map[string]any{}
				for name := range expected["fields"].(map[string]any) {
					fields[name] = false
				}
				if obj, ok := body.(map[string]any); ok {
					if fs, ok := obj["fields"].([]any); ok {
						for _, raw := range fs {
							if field, ok := raw.(map[string]any); ok {
								if name, ok := field["name"].(string); ok {
									if _, want := fields[name]; want {
										fields[name] = true
									}
								}
							}
						}
					}
				}
				got = map[string]any{"http_status": float64(rec.Code), "fields": fields}
			case "rest-query", "rest-query-headerless":
				if rec.Code != http.StatusOK {
					got = map[string]any{"rest_error": body}
				} else {
					obj, ok := body.(map[string]any)
					if !ok {
						t.Fatalf("unexpected response: %#v", body)
					}
					records, ok := obj["records"].([]any)
					if !ok {
						t.Fatalf("missing records: %#v", body)
					}
					for _, raw := range records {
						if record, ok := raw.(map[string]any); ok {
							if _, ok := record["Id"]; ok {
								record["Id"] = "<id>"
							}
							if attrs, ok := record["attributes"].(map[string]any); ok {
								if path, ok := attrs["url"].(string); ok {
									if i := strings.LastIndex(path, "/"); i >= 0 {
										attrs["url"] = path[:i+1] + "<id>"
									}
								}
							}
						}
					}
					got = records
				}
			case "tooling-rest":
				got = map[string]any{"http_status": float64(rec.Code)}
			}
			if !reflect.DeepEqual(got, native) {
				t.Errorf("got %#v, native %#v", got, native)
			}
		})
	}
	for _, key := range []string{"gate-rest-depth/57.0", "gate-rest-depth/58.0", "schema-KnowledgeArticleVersion/58.0", "schema-KnowledgeArticleVersion/59.0", "tooling-tests_plain/64.0"} {
		if !seen[key] {
			t.Fatalf("missing boundary %s", key)
		}
	}
}

// newRESTWindowProject initializes the server from the same project and index
// inputs as the CLI. Describe and query captures use distinct scratch shapes.
func newRESTWindowProject(t *testing.T, knowledge bool) *Server {
	t.Helper()
	root := t.TempDir()
	writeServerTestFile(t, root+"/sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	shape := `{"edition":"Developer"}`
	if knowledge {
		shape = `{"edition":"Developer","features":["Knowledge"],"settings":{"knowledgeSettings":{"enableKnowledge":true}}}`
	}
	writeServerTestFile(t, root+"/config/project-scratch-def.json", shape)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	idx := typesys.Build(p, sch)
	org := apextest.OrgFromIndex(idx)
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	h := NewWithSource(&org, source)
	h.SetProjectIndex(idx)
	t.Cleanup(func() { h.Close() })
	return h
}

// Uncaptured routes and request shapes retain the pinned origin/main result.
func TestRESTAPIWindowUncapturedDifferential(t *testing.T) {
	h := newEmptyCompileResultsServer(t)
	for _, tc := range []struct{ path, message string }{
		{"/services/data/v50.0/sobjects/Account/describe", "unsupported API version v50.0"},
		{"/services/data/v61.0/query?q=SELECT+Id+FROM+Account", "unsupported API version v61.0"},
		{"/services/data/v64.0/sobjects/Account/describe", "unsupported API version v64.0"},
		{"/services/data/v69.0/query?q=SELECT+Id+FROM+Account", "The requested resource does not exist"},
		{"/services/data/v64.0/limits/recordCount", "unsupported API version v64.0"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rec, req)
		var got []struct {
			ErrorCode string `json:"errorCode"`
			Message   string `json:"message"`
		}
		if rec.Code != http.StatusNotFound || json.Unmarshal(rec.Body.Bytes(), &got) != nil || len(got) != 1 || got[0].ErrorCode != "NOT_FOUND" || got[0].Message != tc.message {
			t.Errorf("%s: status %d, body %s; expected origin/main 404 %q", tc.path, rec.Code, rec.Body.String(), tc.message)
		}
	}
}

// Unobserved query structures and request envelopes retain the pinned
// origin/main responses.
func TestRESTAPIWindowUncapturedQueryShapes(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/rest-api-window/query.soql")
	if err != nil {
		t.Fatal(err)
	}
	query := strings.TrimSpace(string(data))
	h := newRESTWindowProject(t, false)
	const accountID storage.ID = "001LOCALACCOUNT01"
	account := h.Org.Objects["Account"]
	account.PutRecord(accountID, storage.Record{ID: accountID, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Example")}})
	h.Org.Objects["Account"] = account
	path := "/services/data/v64.0/query?q=" + url.QueryEscape(query)
	cases := []struct {
		name, path, body, contentType, accept string
		extraContentType                      bool
	}{
		{name: "three child levels", path: "/services/data/v64.0/query?q=" + url.QueryEscape("SELECT Name,(SELECT LastName,(SELECT Name,(SELECT Description FROM WorkOrders) FROM Assets) FROM Contacts) FROM Account LIMIT 1"), contentType: "application/json"},
		{name: "valid unobserved root field", path: "/services/data/v64.0/query?q=" + url.QueryEscape(strings.Replace(query, "SELECT Name,", "SELECT Industry,", 1)), contentType: "application/json"},
		{name: "valid unobserved child field", path: "/services/data/v64.0/query?q=" + url.QueryEscape(strings.Replace(query, "LastName", "FirstName", 1)), contentType: "application/json"},
		{name: "uncaptured all Id version", path: "/services/data/v64.0/query?q=" + url.QueryEscape("SELECT Id,(SELECT Id,(SELECT Id,(SELECT Id,(SELECT Id FROM WorkOrderLineItems) FROM WorkOrders) FROM Assets) FROM Contacts) FROM Account LIMIT 1"), contentType: "application/json"},
		{name: "unknown nested field", path: "/services/data/v64.0/query?q=" + url.QueryEscape(strings.Replace(query, "LastName", "DefinitelyMissing__c", 1)), contentType: "application/json"},
		{name: "unknown child relationship", path: "/services/data/v64.0/query?q=" + url.QueryEscape(strings.Replace(query, "FROM Assets", "FROM MissingChildren__r", 1)), contentType: "application/json"},
		{name: "uncaptured absent content type", path: path},
		{name: "different selection order", path: "/services/data/v64.0/query?q=" + url.QueryEscape(strings.Replace(strings.Replace(query, "SELECT Name,", "SELECT ", 1), " FROM Account LIMIT 1", ", Name FROM Account LIMIT 1", 1)), contentType: "application/json"},
		{name: "escaped path", path: "/services/data/v64.0/%71uery?q=" + url.QueryEscape(query), contentType: "application/json"},
		{name: "trailing path", path: "/services/data/v64.0/query/?q=" + url.QueryEscape(query), contentType: "application/json"},
		{name: "body", path: path, body: "x", contentType: "application/json"},
		{name: "accept", path: path, contentType: "application/json", accept: "application/json"},
		{name: "content type", path: path, contentType: "text/plain"},
		{name: "duplicate content type", path: path, contentType: "application/json", extraContentType: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body *strings.Reader
			if tc.body != "" {
				body = strings.NewReader(tc.body)
			}
			var req *http.Request
			if body == nil {
				req = httptest.NewRequest(http.MethodGet, tc.path, nil)
			} else {
				req = httptest.NewRequest(http.MethodGet, tc.path, body)
			}
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			if tc.accept != "" {
				req.Header.Set("Accept", tc.accept)
			}
			if tc.extraContentType {
				req.Header.Add("Content-Type", "text/plain")
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			var errors []struct {
				ErrorCode string `json:"errorCode"`
				Message   string `json:"message"`
			}
			if rec.Code != http.StatusNotFound || json.Unmarshal(rec.Body.Bytes(), &errors) != nil || len(errors) != 1 || errors[0].ErrorCode != "NOT_FOUND" || errors[0].Message != "unsupported API version v64.0" {
				t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
			}
		})
	}

}

func TestRESTAPIWindowUncapturedDescribeEnvelope(t *testing.T) {
	h := newRESTWindowProject(t, true)
	cases := []struct {
		name, path, body, accept, contentType string
		extraContentType                      bool
	}{
		{name: "escaped path", path: "/services/data/v64.0/sobjects/%4bnowledgeArticle/describe", contentType: "application/json"},
		{name: "trailing path", path: "/services/data/v64.0/sobjects/KnowledgeArticle/describe/", contentType: "application/json"},
		{name: "body", path: "/services/data/v64.0/sobjects/KnowledgeArticle/describe", body: "x", contentType: "application/json"},
		{name: "accept", path: "/services/data/v64.0/sobjects/KnowledgeArticle/describe", accept: "application/json", contentType: "application/json"},
		{name: "content type", path: "/services/data/v64.0/sobjects/KnowledgeArticle/describe", contentType: "text/plain"},
		{name: "duplicate content type", path: "/services/data/v64.0/sobjects/KnowledgeArticle/describe", contentType: "application/json", extraContentType: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var req *http.Request
			if tc.body == "" {
				req = httptest.NewRequest(http.MethodGet, tc.path, nil)
			} else {
				req = httptest.NewRequest(http.MethodGet, tc.path, strings.NewReader(tc.body))
			}
			req.Header.Set("Content-Type", tc.contentType)
			if tc.accept != "" {
				req.Header.Set("Accept", tc.accept)
			}
			if tc.extraContentType {
				req.Header.Add("Content-Type", "text/plain")
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			var errors []struct {
				ErrorCode string `json:"errorCode"`
				Message   string `json:"message"`
			}
			if rec.Code != http.StatusNotFound || json.Unmarshal(rec.Body.Bytes(), &errors) != nil || len(errors) != 1 || errors[0].ErrorCode != "NOT_FOUND" || errors[0].Message != "unsupported API version v64.0" {
				t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
			}
		})
	}
}

// TestRESTAPIWindowControlsNativeConformance replays every full response from
// the follow-up scratch-org capture, including both seeded data shapes.
func TestRESTAPIWindowControlsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/rest-api-window/"
	raw, err := os.ReadFile(fixture + "controls.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		ID     string          `json:"id"`
		Seed   string          `json:"seed"`
		API    string          `json:"api"`
		Status int             `json:"http_status"`
		Body   json.RawMessage `json:"body"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil || len(rows) != 12 {
		t.Fatalf("invalid control rows: %d, %v", len(rows), err)
	}
	queries := map[string]string{}
	for id, file := range map[string]string{"original": "query.soql", "all-id": "query-all-id.soql"} {
		b, err := os.ReadFile(fixture + file)
		if err != nil {
			t.Fatal(err)
		}
		queries[id] = strings.TrimSpace(string(b))
	}
	handlers := map[string]*Server{}
	for _, seed := range []string{"sample-only", "with-contact"} {
		h := newRESTWindowProject(t, false)
		const accountID storage.ID = "001LOCALACCOUNT01"
		accounts := h.Org.Objects["Account"]
		accounts.PutRecord(accountID, storage.Record{ID: accountID, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Sample Account for Entitlements")}})
		h.Org.Objects["Account"] = accounts
		if seed == "with-contact" {
			const contactID storage.ID = "003LOCALCONTACT1"
			contacts := h.Org.Objects["Contact"]
			contacts.PutRecord(contactID, storage.Record{ID: contactID, Object: "Contact", Fields: map[string]storage.Value{"LastName": storage.StringValue("OracleChild"), "AccountId": storage.IDValue(accountID)}})
			h.Org.Objects["Contact"] = contacts
		}
		handlers[seed] = h
	}
	seen := map[string]bool{}
	for _, row := range rows {
		row := row
		key := row.ID + "/" + row.Seed + "/" + row.API
		if seen[key] || queries[row.ID] == "" || handlers[row.Seed] == nil || (row.API != "57.0" && row.API != "58.0" && row.API != "68.0") {
			t.Fatalf("invalid control row %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/services/data/v"+row.API+"/query?q="+url.QueryEscape(queries[row.ID]), nil)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handlers[row.Seed].ServeHTTP(rec, req)
			var actual, expected any
			if err := json.Unmarshal(rec.Body.Bytes(), &actual); err != nil {
				t.Fatalf("invalid response JSON (status %d): %v", rec.Code, err)
			}
			if err := json.Unmarshal(row.Body, &expected); err != nil {
				t.Fatal(err)
			}
			normalizeRESTControlIDs(actual)
			if rec.Code != row.Status || !reflect.DeepEqual(actual, expected) {
				t.Errorf("status %d body %#v, native status %d body %#v", rec.Code, actual, row.Status, expected)
			}
		})
	}
}

func normalizeRESTControlIDs(value any) {
	switch v := value.(type) {
	case []any:
		for _, child := range v {
			normalizeRESTControlIDs(child)
		}
	case map[string]any:
		for key, child := range v {
			if key == "Id" {
				if _, ok := child.(string); ok {
					v[key] = "<id>"
					continue
				}
			}
			if key == "url" {
				if url, ok := child.(string); ok {
					if i := strings.LastIndex(url, "/"); i >= 0 {
						v[key] = url[:i+1] + "<id>"
						continue
					}
				}
			}
			normalizeRESTControlIDs(child)
		}
	}
}

// TestRESTAPIWindowHeaderlessNativeConformance replays the projected native
// observations captured without a Content-Type request header.
func TestRESTAPIWindowHeaderlessNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/rest-api-window/"
	raw, err := os.ReadFile(fixture + "headerless.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		ID          string          `json:"id"`
		API         string          `json:"api"`
		Observation json.RawMessage `json:"observation"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil || len(rows) != 8 {
		t.Fatalf("invalid headerless capture: %d %v", len(rows), err)
	}
	rawQuery, err := os.ReadFile(fixture + "query.soql")
	if err != nil {
		t.Fatal(err)
	}
	queryHandler := newRESTWindowProject(t, false)
	const id storage.ID = "001LOCALACCOUNT01"
	accounts := queryHandler.Org.Objects["Account"]
	accounts.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Sample Account for Entitlements")}})
	queryHandler.Org.Objects["Account"] = accounts
	describeHandler := newRESTWindowProject(t, true)
	seen := map[string]bool{}
	for _, row := range rows {
		row := row
		key := row.ID + "/" + row.API
		if seen[key] || (row.API != "57.0" && row.API != "58.0" && row.API != "59.0") {
			t.Fatalf("invalid headerless row %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			var expected any
			if err := json.Unmarshal(row.Observation, &expected); err != nil {
				t.Fatal(err)
			}
			h := describeHandler
			path := "sobjects/" + strings.TrimPrefix(row.ID, "schema-") + "/describe"
			if row.ID == "gate-rest-depth" {
				h = queryHandler
				path = "query?q=" + url.QueryEscape(strings.TrimSpace(string(rawQuery)))
			} else if !strings.HasPrefix(row.ID, "schema-") {
				t.Fatalf("unknown row %s", row.ID)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+row.API+"/"+path, nil))
			var body any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("status %d invalid JSON: %v", rec.Code, err)
			}
			var actual any
			if row.ID == "gate-rest-depth" {
				if rec.Code != http.StatusOK {
					actual = map[string]any{"rest_error": body}
				} else {
					object, ok := body.(map[string]any)
					if !ok {
						t.Fatalf("unexpected body %#v", body)
					}
					records, ok := object["records"].([]any)
					if !ok {
						t.Fatalf("missing records %#v", body)
					}
					for _, raw := range records {
						if rec, ok := raw.(map[string]any); ok {
							delete(rec, "attributes")
						}
					}
					actual = records
				}
			} else {
				expectedFields := expected.(map[string]any)["fields"].(map[string]any)
				fields := map[string]any{}
				for name := range expectedFields {
					fields[name] = false
				}
				if obj, ok := body.(map[string]any); ok {
					if fs, ok := obj["fields"].([]any); ok {
						for _, raw := range fs {
							if field, ok := raw.(map[string]any); ok {
								if name, ok := field["name"].(string); ok {
									if _, wanted := fields[name]; wanted {
										fields[name] = true
									}
								}
							}
						}
					}
				}
				actual = map[string]any{"http_status": float64(rec.Code), "fields": fields}
			}
			if !reflect.DeepEqual(actual, expected) {
				t.Errorf("got %#v, native %#v", actual, expected)
			}
		})
	}
}

func TestRESTQueryBatchAdmissionBeforeDeepValidation(t *testing.T) {
	query, err := os.ReadFile("testdata/conformance/rest-api-window/query.soql")
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range []string{"v63.0", "v64.0"} {
		t.Run(version, func(t *testing.T) {
			target := fmt.Sprintf("/services/data/%s/query?q=%s", version, url.QueryEscape(strings.TrimSpace(string(query))))
			req := httptest.NewRequest(http.MethodGet, target, nil)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Sforce-Query-Options", "batchSize=200")
			// Batch admission does not require an org snapshot.
			if !(&Server{}).capturedRESTWindowRequest(req, splitPath(req.URL.EscapedPath()), version) {
				t.Fatal("batch opener did not bypass deep-query validation")
			}
		})
	}
}

// TestRESTAPIWindowDeepControlsNativeConformance replays both additional
// relationship trees and each populated depth of the original relationship.
func TestRESTAPIWindowDeepControlsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/rest-api-window/"
	raw, err := os.ReadFile(fixture + "deep-controls.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		ID     string          `json:"id"`
		Seed   string          `json:"seed"`
		API    string          `json:"api"`
		Status int             `json:"http_status"`
		Body   json.RawMessage `json:"body"`
		Query  string          `json:"query"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil || len(rows) != 18 {
		t.Fatalf("invalid deep controls: %d %v", len(rows), err)
	}
	handlers := map[string]*Server{}
	for _, seed := range []string{"sample-only", "through-Asset", "through-WorkOrder", "through-WorkOrderLineItem"} {
		h := newRESTWindowProject(t, false)
		const accountID storage.ID = "001LOCALACCOUNT01"
		const contactID storage.ID = "003LOCALCONTACT1"
		const assetID storage.ID = "02iLOCALASSET001"
		const orderID storage.ID = "0WOLOCALORDER001"
		const itemID storage.ID = "0WLLOCALITEM0001"
		accounts := h.Org.Objects["Account"]
		accounts.PutRecord(accountID, storage.Record{ID: accountID, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Sample Account for Entitlements")}})
		h.Org.Objects["Account"] = accounts
		if seed != "sample-only" {
			contacts := h.Org.Objects["Contact"]
			contacts.PutRecord(contactID, storage.Record{ID: contactID, Object: "Contact", Fields: map[string]storage.Value{"LastName": storage.StringValue("OracleChild"), "AccountId": storage.IDValue(accountID)}})
			h.Org.Objects["Contact"] = contacts
			assets := h.Org.Objects["Asset"]
			assets.PutRecord(assetID, storage.Record{ID: assetID, Object: "Asset", Fields: map[string]storage.Value{"ContactId": storage.IDValue(contactID), "AssetLevel": storage.IntegerValue(1)}})
			h.Org.Objects["Asset"] = assets
		}
		if seed == "through-WorkOrder" || seed == "through-WorkOrderLineItem" {
			orders := h.Org.Objects["WorkOrder"]
			orders.PutRecord(orderID, storage.Record{ID: orderID, Object: "WorkOrder", Fields: map[string]storage.Value{"AssetId": storage.IDValue(assetID), "Description": storage.NullValue()}})
			h.Org.Objects["WorkOrder"] = orders
		}
		if seed == "through-WorkOrderLineItem" {
			items := h.Org.Objects["WorkOrderLineItem"]
			items.PutRecord(itemID, storage.Record{ID: itemID, Object: "WorkOrderLineItem", Fields: map[string]storage.Value{"WorkOrderId": storage.IDValue(orderID), "LineItemNumber": storage.StringValue("00000001")}})
			h.Org.Objects["WorkOrderLineItem"] = items
		}
		handlers[seed] = h
	}
	seen := map[string]bool{}
	for _, row := range rows {
		row := row
		key := row.ID + "/" + row.Seed + "/" + row.API
		if seen[key] || handlers[row.Seed] == nil || row.Query == "" || (row.API != "57.0" && row.API != "58.0" && row.API != "68.0") {
			t.Fatalf("invalid deep-control row %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/services/data/v"+row.API+"/query?q="+url.QueryEscape(row.Query), nil)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handlers[row.Seed].ServeHTTP(rec, req)
			var actual, expected any
			if err := json.Unmarshal(rec.Body.Bytes(), &actual); err != nil {
				t.Fatalf("status %d invalid JSON: %v", rec.Code, err)
			}
			if err := json.Unmarshal(row.Body, &expected); err != nil {
				t.Fatal(err)
			}
			normalizeRESTControlIDs(actual)
			if rec.Code != row.Status || !reflect.DeepEqual(actual, expected) {
				t.Errorf("status %d body %#v, native status %d body %#v", rec.Code, actual, row.Status, expected)
			}
		})
	}
}

// TestRESTAPIWindowHeaderlessQueryControlsNativeConformance replays full
// response controls for the other observed headerless four-level trees.
func TestRESTAPIWindowHeaderlessQueryControlsNativeConformance(t *testing.T) {
	raw, err := os.ReadFile("testdata/conformance/rest-api-window/headerless-query-extra.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		ID     string          `json:"id"`
		API    string          `json:"api"`
		Status int             `json:"status"`
		Body   json.RawMessage `json:"body"`
		Query  string          `json:"query"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil || len(rows) != 6 {
		t.Fatalf("invalid headerless query controls: %d %v", len(rows), err)
	}
	h := newRESTWindowProject(t, false)
	const id storage.ID = "001LOCALACCOUNT01"
	accounts := h.Org.Objects["Account"]
	accounts.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Sample Account for Entitlements")}})
	h.Org.Objects["Account"] = accounts
	seen := map[string]bool{}
	for _, row := range rows {
		row := row
		key := row.ID + "/" + row.API
		if seen[key] || row.Query == "" || (row.ID != "all-id" && row.ID != "case-workorder" && row.ID != "case-email") || (row.API != "57.0" && row.API != "58.0") {
			t.Fatalf("invalid row %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/services/data/v"+row.API+"/query?q="+url.QueryEscape(row.Query), nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			var actual, expected any
			if err := json.Unmarshal(rec.Body.Bytes(), &actual); err != nil {
				t.Fatalf("status %d invalid JSON: %v", rec.Code, err)
			}
			if err := json.Unmarshal(row.Body, &expected); err != nil {
				t.Fatal(err)
			}
			normalizeRESTControlIDs(actual)
			if rec.Code != row.Status || !reflect.DeepEqual(actual, expected) {
				t.Errorf("status %d body %#v, native status %d body %#v", rec.Code, actual, row.Status, expected)
			}
		})
	}
}

// An unserved request must not install lazy spread objects while checking references.
func TestRESTAPIWindowRejectedQueryDoesNotMutateSpread(t *testing.T) {
	org := storage.NewOrgState()
	org.EnableStandardSpreadSource()
	handler := New(&org)
	defer handler.Close()
	objectName := ""
	for _, name := range []string{"Asset", "Campaign", "Product2", "Contract", "Lead", "Opportunity", "Order", "WorkOrder", "ServiceTerritory"} {
		if _, exists := org.Objects[name]; exists {
			continue
		}
		if _, ok := storage.StandardObjectDefinition(name); ok {
			objectName = name
			break
		}
	}
	if objectName == "" {
		t.Fatal("no lazy standard object available for mutation check")
	}
	before := org.Clone()
	query := "SELECT MissingField,(SELECT Id,(SELECT Id,(SELECT Id,(SELECT Id FROM MissingFour) FROM MissingThree) FROM MissingTwo) FROM MissingOne) FROM " + objectName + " LIMIT 1"
	req := httptest.NewRequest(http.MethodGet, "/services/data/v57.0/query?q="+url.QueryEscape(query), nil)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, want previous 404", rec.Code)
	}
	if !reflect.DeepEqual(before.Objects, org.Objects) {
		t.Fatal("rejected query mutated the org object inventory")
	}
}

func TestRESTAPIWindowRejectedQueryPreservesLegacyFeatures(t *testing.T) {
	for _, query := range []string{
		"SELECT Id FROM Account",
		"SELECT NextReviewDate FROM Knowledge__kav LIMIT 1",
	} {
		t.Run(query, func(t *testing.T) {
			org := storage.NewOrgState()
			handler := New(&org)
			defer handler.Close()
			org.Features = nil

			req := httptest.NewRequest(http.MethodGet, "/services/data/v50.0/query?q="+url.QueryEscape(query), nil)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("status %d, want 404", rec.Code)
			}
			if org.Features != nil {
				t.Fatal("rejected query initialized the legacy feature profile")
			}
		})
	}
}

func TestRESTAPIWindowKnowledgeQueryPreservesLegacyOrganization(t *testing.T) {
	handler := newRESTWindowProject(t, true)
	org := handler.Org
	org.EnableStandardSpreadSource()
	delete(org.Objects, "Knowledge__kav")
	storage.EnsureStandardObject(org, "Organization")
	id := storage.ID(org.OrgID)
	object := org.Objects["Organization"]
	const flag = "IsMultiCurrencyEnabled"
	object.PutRecord(id, storage.Record{ID: id, Object: "Organization", Fields: map[string]storage.Value{flag: storage.BooleanValue(true)}})
	org.Objects["Organization"] = object
	org.Features = nil

	const query = "SELECT NextReviewDate FROM Knowledge__kav LIMIT 1"
	req := httptest.NewRequest(http.MethodGet, "/services/data/v50.0/query?q="+url.QueryEscape(query), nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if value, ok := org.Objects["Organization"].Records[id].GetField(flag); !ok || !value.Boolean {
		t.Errorf("query removed Organization.%s", flag)
	}
	assertSalesforceError(t, rec, http.StatusBadRequest, "INVALID_FIELD", "NextReviewDate")
}

func TestRESTAPIWindowInvalidFromRelationshipDoesNotInstallLookupTarget(t *testing.T) {
	const target = "AIFeatureExtractor"
	org := storage.NewOrgState()
	org.EnableStandardSpreadSource()
	if _, ok := storage.LazyStandardObjectName(&org, target); !ok {
		t.Fatalf("expected %s to be available for lazy installation", target)
	}
	account := org.Objects["Account"]
	account.Definition = account.Definition.Clone()
	account.Definition.Fields["Extractor__c"] = storage.Field{
		APIName: "Extractor__c", Type: storage.FieldReference,
		RelationshipName: "Extractor__r", ReferenceTo: []string{target},
	}
	org.Objects["Account"] = account
	handler := New(&org)
	defer handler.Close()
	before := slices.Sorted(maps.Keys(org.Objects))

	// The native error rows cover one unresolved path with named fields.
	// Both uncaptured shapes below preserve main's API 57 version response.
	const twoPaths = "SELECT Id,(SELECT Id,(SELECT Id,(SELECT Id,(SELECT Id FROM WorkOrderLineItems) FROM WorkOrders) FROM Assets) FROM Contacts) FROM Account, Account.Extractor__r extractor, Account.DefinitelyMissing__r missing LIMIT 1"
	const lazyPath = "SELECT Name,(SELECT LastName,(SELECT AssetLevel,(SELECT Description,(SELECT LineItemNumber FROM WorkOrderLineItems) FROM WorkOrders) FROM Assets) FROM Contacts) FROM Account, Account.Extractor__r extractor LIMIT 1"
	for _, tc := range []struct{ name, query string }{
		{"two paths", twoPaths},
		{"single resolvable lazy path", lazyPath},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/services/data/v57.0/query?q="+url.QueryEscape(tc.query), nil)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			const mainBody = "[{\"errorCode\":\"NOT_FOUND\",\"message\":\"unsupported API version v57.0\"}]\n"
			if rec.Code != http.StatusNotFound || rec.Body.String() != mainBody {
				t.Fatalf("response differs from main: %d %s", rec.Code, rec.Body.String())
			}
			if _, installed := org.Objects[target]; installed {
				t.Fatalf("rejected query installed lookup target %s", target)
			}
			if after := slices.Sorted(maps.Keys(org.Objects)); !slices.Equal(before, after) {
				t.Fatal("rejected query changed the org object inventory")
			}
		})
	}
}

// TestRESTAPIWindowInvalidFromRelationshipNativeConformance checks that
// relationship validation precedes the versioned nested query depth check.
func TestRESTAPIWindowInvalidFromRelationshipNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/rest-api-window/invalid-from-relationship/"
	f, err := os.Open(fixture + "org.tsv")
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
	if len(rows) != 20 {
		t.Fatalf("expected 19 captured versions, got %d", len(rows)-1)
	}
	q, err := os.ReadFile(fixture + "query.soql")
	if err != nil {
		t.Fatal(err)
	}
	handler := newRESTWindowProject(t, false)
	for _, row := range rows[1:] {
		t.Run(row[1], func(t *testing.T) {
			status, body, ok := strings.Cut(row[5], ";body=")
			if !ok || status != "http=400" {
				t.Fatalf("invalid native outcome: %s", row[5])
			}
			var want any
			if err := json.Unmarshal([]byte(body), &want); err != nil {
				t.Fatal(err)
			}
			path := "/services/data/v" + row[1] + "/query?q=" + url.QueryEscape(strings.TrimSpace(string(q)))
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			var got any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("status %d invalid JSON: %v", rec.Code, err)
			}
			if rec.Code != http.StatusBadRequest || !reflect.DeepEqual(got, want) {
				t.Errorf("got %d %s, want 400 %s", rec.Code, rec.Body.String(), body)
			}
		})
	}
}
