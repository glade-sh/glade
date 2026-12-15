package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// These are Glade characterization tests for one caller. The native Tooling
// ApexClass -> data query captures have separate conformance coverage.
func TestQueryLocatorRouteReplay(t *testing.T) {
	const total = 201
	handler := restLocatorTestServer(total)
	source, err := NewSourceMetadataFromProject(project.Project{})
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= total; i++ {
		source.addToolingRecord("ApexClass", sequenceID("01p", i), map[string]storage.Value{
			"Name": storage.StringValue(fmt.Sprintf("Class %04d", i)),
		})
	}
	handler.Source = source
	t.Cleanup(func() { handler.Close() })

	for _, versions := range []struct{ issue, other int }{{62, 63}, {63, 64}, {64, 62}, {65, 67}, {67, 65}} {
		issue := versions.issue
		for _, tc := range []struct{ route, object string }{
			{"query", "Account"}, {"queryAll", "Account"},
			{"tooling/query", "Account"}, {"tooling/queryAll", "Account"},
			{"tooling/query", "ApexClass"}, {"tooling/queryAll", "ApexClass"},
		} {
			t.Run(fmt.Sprintf("%d/%s/%s", issue, tc.route, tc.object), func(t *testing.T) {
				checkQueryLocatorRouteReplay(t, handler, issue, versions.other, tc.route, tc.object)
			})
		}
	}
}

func checkQueryLocatorRouteReplay(t *testing.T, handler *Server, issue, otherVersion int, route, object string) {
	t.Helper()
	base := fmt.Sprintf("/services/data/v%d.0/", issue)
	request := base + route + "?q=SELECT+Id,Name+FROM+" + object + "+ORDER+BY+Name"
	open := func() *httptest.ResponseRecorder {
		return restLocatorRequest(handler, http.MethodGet, request, "200")
	}
	tooling := strings.HasPrefix(route, "tooling/")
	if route == "tooling/queryAll" {
		assertLocatorRouteNotFound(t, open(), "The requested resource does not exist")
		return
	}
	if tooling && object == "Account" {
		assertSalesforceError(t, open(), http.StatusBadRequest, "INVALID_TYPE", "sObject type 'Account' is not supported.")
		return
	}
	// Historical modeled Tooling source rows are now served through the native version window.
	own, other := "query/", "tooling/query/"
	if tooling {
		own, other = other, own
	}
	type destination struct {
		version       int
		route         string
		trailingSlash bool
	}
	targets := []destination{{version: issue, route: own}, {version: issue, route: other}, {version: otherVersion, route: own}}
	if !tooling && (issue == 63 || issue == 64) {
		targets = append(targets, destination{version: issue, route: own, trailingSlash: true})
	}
	if issue <= 64 {
		targets = append(targets, destination{version: 65, route: other})
	} else {
		targets = append(targets, destination{version: 64, route: "query/"})
	}
	for _, dst := range targets {
		name := fmt.Sprintf("continue/v%d/%s", dst.version, strings.TrimSuffix(dst.route, "/"))
		if dst.trailingSlash {
			name += "/trailing-slash"
		}
		t.Run(name, func(t *testing.T) {
			next := restLocatorPage(t, open(), 201, 200, false)
			if path.Dir(next)+"/" != base+own {
				t.Fatalf("nextRecordsUrl has wrong route: %s", path.Dir(next))
			}
			more := fmt.Sprintf("/services/data/v%d.0/%s%s", dst.version, dst.route, path.Base(next))
			if dst.trailingSlash {
				more += "/"
				req := httptest.NewRequest(http.MethodGet, more, nil)
				// The old capture fallback also served this request. Verify that the
				// source router now admits it before checking terminal replay.
				if !isRESTSourceVersionRoute(req, splitPath(req.URL.EscapedPath())) {
					t.Error("trailing-slash continuation was not admitted by the source router")
				}
			}
			get := func() *httptest.ResponseRecorder {
				return restLocatorRequest(handler, http.MethodGet, more, "200")
			}
			page := get()
			if !tooling && issue == 65 && dst.version == 64 {
				assertLocatorRouteNotFound(t, page, "query locator not found or expired")
				return
			}
			restLocatorPage(t, page, 201, 1, true)
			last := readRESTQueryPage(t, page).Records[0]
			wantName := "Account 0201"
			if object == "ApexClass" {
				wantName = "Class 0201"
			}
			if dst.route == "query/" && !tooling {
				recordVersion := dst.version
				// These unfiltered Account pages retain the issuer in record URLs.
				if (issue == 63 && dst.version == 64) || (issue == 64 && dst.version == 62) || (issue == 67 && dst.version == 65) {
					recordVersion = issue
				}
				wantPrefix := fmt.Sprintf("/services/data/v%d.0/sobjects/%s/", recordVersion, object)
				if !strings.HasPrefix(last.Attributes.URL, wantPrefix) {
					t.Fatalf("record URL = %q, want prefix %q", last.Attributes.URL, wantPrefix)
				}
			}
			if last.Name != wantName {
				t.Fatalf("terminal record = %q, want %q", last.Name, wantName)
			}
			replay := get()
			switch {
			case dst.route == "tooling/query/":
				assertLocatorRouteNotFound(t, replay, "query locator not found or expired")
			case dst.version <= 64:
				if replay.Code != http.StatusOK || replay.Body.String() != page.Body.String() {
					t.Fatalf("terminal page changed on replay (HTTP %d)", replay.Code)
				}
			default:
				locator := strings.TrimSuffix(path.Base(next), "-200")
				assertRESTQueryLocatorError(t, replay, "QUERY_LOCATOR_EXPIRED", "The query locator("+locator+") has expired.")
			}
		})
	}
}

func assertLocatorRouteNotFound(t *testing.T, rec *httptest.ResponseRecorder, message string) {
	t.Helper()
	var errors []salesforceError
	if err := json.Unmarshal(rec.Body.Bytes(), &errors); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusNotFound || len(errors) != 1 || errors[0].ErrorCode != "NOT_FOUND" || errors[0].Message != message {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
	}
}

// The source-version router admits both the older paging openers and their
// continuations, including the trailing-slash forms Glade accepts.
func TestQueryLocatorSourceVersionRoute(t *testing.T) {
	const base = "/services/data/v63.0/"
	for _, tc := range []struct {
		method, resource, batch string
		want                    bool
	}{
		{http.MethodGet, "query/?q=SELECT+Id+FROM+Account", "200", true},
		{http.MethodGet, "query/?q=SELECT+Id+FROM+Account", "", false},
		{http.MethodGet, "queryAll?q=SELECT&batchSize=200&batchSize=201", "", true},
		{http.MethodGet, "query?q=SELECT", "200", true},
		{http.MethodGet, "query?q=SELECT", "", false},
		{http.MethodGet, "query/cursor", "", true},
		{http.MethodGet, "query/cursor/", "", true},
		{http.MethodGet, "query/cursor?option=value", "", true},
		{http.MethodGet, "query/cursor/?option=value", "", false},
		{http.MethodGet, "queryAll/cursor", "", false},
		{http.MethodHead, "queryAll/cursor/", "", true},
		{http.MethodHead, "query/cursor", "", false},
		{http.MethodGet, "tooling/query/cursor", "", false},
	} {
		t.Run(tc.method+"/"+tc.resource, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, base+tc.resource, nil)
			if tc.batch != "" {
				r.Header.Set("Sforce-Query-Options", "batchSize="+tc.batch)
			}
			if got := isRESTSourceVersionRoute(r, splitPath(r.URL.EscapedPath())); got != tc.want {
				t.Errorf("source-version admission = %t, want %t", got, tc.want)
			}
		})
	}
}
