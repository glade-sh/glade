package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func newReportLayoutServer(t *testing.T) *Server {
	t.Helper()
	org := storage.NewOrgState()
	storage.ApplyOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
	srv := New(&org)
	t.Cleanup(func() { _ = srv.Close() })
	return srv
}

// The fresh Developer query is open in the native ledger until its ID can be used as a lookup.
func TestServiceReportLayoutQueryOpenNativeBoundary(t *testing.T) {
	srv := newReportLayoutServer(t)
	for _, want := range nativeReportLayoutObservations(t) {
		t.Run(want.name, func(t *testing.T) {
			if want.LayoutQueryStatus != "OK" || want.LayoutCount != 1 {
				t.Fatalf("native query returned %s with %d layouts", want.LayoutQueryStatus, want.LayoutCount)
			}
			status := http.StatusBadRequest
			if major := capturedRESTMajor(want.API); major < 60 || major == 61 {
				status = http.StatusNotFound
			}
			assertServiceReportLayoutQuery(t, srv, want.API, status)
		})
	}
}

func TestServiceReportLayoutExplicitEmptyFixture(t *testing.T) {
	srv := newReportLayoutServer(t)
	assertServiceReportLayoutQuery(t, srv, "68.0", http.StatusBadRequest)

	fixture := storage.Fixture{Objects: []storage.FixtureObject{{Name: "ServiceReportLayout", Records: []storage.FixtureRecord{}}}}
	if err := storage.ApplyFixture(srv.Org, fixture); err != nil {
		t.Fatal(err)
	}
	storage.EnsureDeterministicPlatformData(srv.Org)
	assertServiceReportLayoutQuery(t, srv, "50.0", http.StatusNotFound)
	assertServiceReportLayoutQuery(t, srv, "68.0", http.StatusOK)

	const id storage.ID = "0SL00000000000b"
	fixture.Objects[0].Records = []storage.FixtureRecord{{ID: id}}
	if err := storage.ApplyFixture(srv.Org, fixture); err != nil {
		t.Fatal(err)
	}
	assertServiceReportLayoutQuery(t, srv, "68.0", http.StatusOK, id)
}

func TestServiceReportLayoutQueryAfterObjectInfo(t *testing.T) {
	srv := newReportLayoutServer(t)
	before := serviceReportLayoutQuery(srv, "67.0")
	res := fieldServiceRouteRequest(srv, http.MethodPost, "/lightning/wire/getObjectInfo", "application/json", `{"objectApiName":"ServiceReportLayout"}`)
	if _, installed := srv.Org.Objects["ServiceReportLayout"]; res.Code != http.StatusOK || !installed {
		t.Fatalf("getObjectInfo returned HTTP %d, installed schema %t", res.Code, installed)
	}
	after := readRESTQueryPage(t, serviceReportLayoutQuery(srv, "67.0"))
	if before.Code != http.StatusBadRequest || !after.Done || after.TotalSize != 0 || len(after.Records) != 0 {
		t.Fatalf("fresh query returned HTTP %d, schema-only query returned %+v", before.Code, after)
	}
}

func serviceReportLayoutQuery(srv *Server, api string) *httptest.ResponseRecorder {
	path := restQueryPath(api, "query", "SELECT Id FROM ServiceReportLayout LIMIT 3")
	res := httptest.NewRecorder()
	srv.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
	return res
}

func assertServiceReportLayoutQuery(t *testing.T, srv *Server, api string, status int, ids ...storage.ID) {
	t.Helper()
	res := serviceReportLayoutQuery(srv, api)
	if res.Code != status {
		t.Fatalf("API %s query returned HTTP %d, want %d", api, res.Code, status)
	}
	if status == http.StatusOK {
		page := readRESTQueryPage(t, res)
		if !page.Done || page.TotalSize != len(ids) || len(page.Records) != len(ids) {
			t.Fatalf("API %s query finished %t with total %d and %d rows, want %d", api, page.Done, page.TotalSize, len(page.Records), len(ids))
		}
		for i, row := range page.Records {
			id := storage.ID(row.ID)
			if id != ids[i] || storage.ValidateID(id) != nil {
				t.Fatalf("API %s returned layout %q, want %q", api, id, ids[i])
			}
		}
	}
}

func TestServiceReportLayoutQueryKeepsBaseSObjectRoutes(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		srv := newReportLayoutServer(t)
		assertServiceReportLayoutQuery(t, srv, api, http.StatusBadRequest)
		for _, probe := range []struct {
			method, suffix, body string
			status               int
		}{
			{http.MethodPost, "", "{}", http.StatusBadRequest},
			{http.MethodDelete, "/0SL00000000000a", "", http.StatusNotFound},
			{http.MethodGet, "/describe", "", http.StatusNotFound},
		} {
			res := fieldServiceRouteRequest(srv, probe.method, "/services/data/v"+api+"/sobjects/ServiceReportLayout"+probe.suffix, "", probe.body)
			if res.Code != probe.status {
				t.Errorf("API %s %s %s = %d, want %d", api, probe.method, probe.suffix, res.Code, probe.status)
			}
		}
		assertServiceReportLayoutQuery(t, srv, api, http.StatusBadRequest)
	}
}
