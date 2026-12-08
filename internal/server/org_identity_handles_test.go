package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"
)

func changeFixtureOrgIdentity(t *testing.T, s *Server) {
	t.Helper()
	before := s.Org.OrgID
	rec := neighborHTTPRequest(s, http.MethodPost, serverTestDataPath+"/glade/fixture?mode=merge", "application/json",
		`{"version":"glade.storage.v1","org":{"orgId":"replacement-fixture-org"}}`)
	if rec.Code != http.StatusOK || s.Org.OrgID == before {
		t.Fatalf("fixture did not change org identity (HTTP %d)", rec.Code)
	}
}

func TestQueryLocatorsInvalidatedByOrgIdentityChange(t *testing.T) {
	for _, tc := range []struct{ route, object string }{{"query", "Account"}, {"tooling/query", "ApexClass"}} {
		t.Run(tc.route, func(t *testing.T) {
			const toolingBatch = 200
			s := modeledApexClassLocatorTestServer(t, toolingBatch+1)
			addAccountForTest(s.Org, "001000000000001", "First")
			addAccountForTest(s.Org, "001000000000002", "Second")
			total, firstCount := 2, 1
			batchHeader, batchQuery := "", "&batchSize=1"
			if tc.route == "tooling/query" {
				total, firstCount = toolingBatch+1, toolingBatch
				batchHeader, batchQuery = "200", ""
			}
			open := func() string {
				t.Helper()
				query := "/services/data/v67.0/" + tc.route + "?q=SELECT+Id+FROM+" + tc.object + "+ORDER+BY+Id" + batchQuery
				return restLocatorPage(t, restLocatorRequest(s, http.MethodGet, query, batchHeader), total, firstCount, false)
			}
			old := open()
			changeFixtureOrgIdentity(t, s)
			if len(s.queryLocators) != 0 || len(s.queryOrder.active) != 0 {
				t.Fatal("previous org's query locator was retained")
			}
			fresh := open()
			stale := restLocatorRequest(s, http.MethodGet, old, "")
			if tc.route == "query" {
				id := strings.TrimSuffix(path.Base(old), "-1")
				assertRESTQueryLocatorError(t, stale, "QUERY_LOCATOR_EXPIRED", "The query locator("+id+") has expired.")
			} else {
				assertLocatorRouteNotFound(t, stale, "query locator not found or expired")
			}
			restLocatorPage(t, restLocatorRequest(s, http.MethodGet, fresh, ""), total, 1, true)
		})
	}
}

func TestBulkV1JobInvalidatedByOrgIdentityChange(t *testing.T) {
	org := testOrg()
	s := New(&org)
	job := createBulkV1TestJob(t, s, "insert", "Account", "")
	reader, writer := io.Pipe()
	defer reader.Close()
	req := httptest.NewRequest(http.MethodPost, bulkV1TestPath+"/job/"+job+"/batch", reader)
	upload := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.ServeHTTP(upload, req)
	}()
	defer func() {
		writer.Close()
		<-done
	}()
	// The header has been read, but the upload is still being staged.
	if _, err := io.WriteString(writer, "Name\n"); err != nil {
		t.Fatal(err)
	}
	changeFixtureOrgIdentity(t, s)
	if _, present := s.bulkV1Jobs[job]; present {
		t.Fatal("previous org's open Bulk v1 job was retained")
	}
	fresh := createBulkV1TestJob(t, s, "insert", "Account", "")
	if _, err := io.WriteString(writer, "Old upload\n"); err != nil {
		t.Fatal(err)
	}
	writer.Close()
	<-done
	assertSalesforceError(t, upload, http.StatusNotFound, "NOT_FOUND", "Bulk API v1 job not found")
	if len(org.Objects["Account"].Records) != 0 {
		t.Fatal("in-flight upload wrote into the replacement org")
	}
	uploadBulkV1TestBatch(t, s, fresh, "Name\nNew upload\n")
	if got := len(org.Objects["Account"].Records); got != 1 {
		t.Fatalf("accounts after new upload = %d, want 1", got)
	}
}
