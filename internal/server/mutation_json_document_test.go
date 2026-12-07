package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMutationRoutesRequireSingleJSONDocument(t *testing.T) {
	const account = "/sobjects/Account"
	const recordID = "001000000000099"
	const recordBody = `{"Name":"Written"}`
	subrequest := `{"method":"POST","url":"` + serverTestDataPath + account + `","referenceId":"acct","body":` + recordBody + `}`
	const dbRecords = "/glade/db-manager/objects/Account/records"
	const dbBody = `{"fields":{"Name":{"state":"value","value":"Written"}}}`
	source := testSourceMetadata(t)
	for _, tc := range []struct {
		name, method, path, body string
	}{
		{"sobject create", http.MethodPost, account, recordBody},
		{"sobject update", http.MethodPatch, account + "/" + recordID, recordBody},
		{"external ID upsert", http.MethodPatch, account + "/External_Id__c/EXTERNAL", recordBody},
		{"composite", http.MethodPost, "/composite", `{"compositeRequest":[` + subrequest + `]}`},
		{"batch", http.MethodPost, "/composite/batch", `{"batchRequests":[` + subrequest + `]}`},
		{"collection", http.MethodPost, "/composite/sobjects", `{"records":[{"attributes":{"type":"Account"},"Name":"Written"}]}`},
		{"tree", http.MethodPost, "/composite/tree/Account", `{"records":[{"attributes":{"type":"Account","referenceId":"acct"},"Name":"Written"}]}`},
		{"graph", http.MethodPost, "/composite/graph", `{"graphs":[{"graphId":"g","compositeRequest":[` + subrequest + `]}]}`},
		{"bulk query", http.MethodPost, "/jobs/query", `{"operation":"query","query":"SELECT Id FROM Account"}`},
		{"bulk ingest", http.MethodPost, "/jobs/ingest", `{"operation":"insert","object":"Account"}`},
		{"metadata retrieve", http.MethodPost, "/metadata/retrieveRequest", `{"packageNames":["unpackaged"]}`},
		{"metadata deploy", http.MethodPost, "/metadata/deployRequest", `{"deployOptions":{"checkOnly":true}}`},
		{"DB Manager create", http.MethodPost, dbRecords, dbBody},
		{"DB Manager update", http.MethodPatch, dbRecords + "/" + recordID, dbBody},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testOrg()
			addAccountForTest(&org, recordID, "Before")
			store := &memoryStore{}
			s := NewWithStoreAndSource(&org, store, source)
			defer s.Close()
			request := func(suffix string) *httptest.ResponseRecorder {
				rec := httptest.NewRecorder()
				req := httptest.NewRequest(tc.method, serverTestDataPath+tc.path, strings.NewReader(tc.body+suffix))
				req.Header.Set("Content-Type", "application/json")
				s.ServeHTTP(rec, req)
				return rec
			}
			jobCount := func() int { return len(s.bulkQueryJobs) + len(s.bulkIngestJobs) + len(s.metadataJobs) }

			rejected := request(" {}")
			records := org.Objects["Account"].Records
			if len(records) != 1 || records[recordID].Fields["Name"].String != "Before" || store.saves != 0 || jobCount() != 0 {
				t.Errorf("second JSON document changed state: records=%d saves=%d jobs=%d", len(records), store.saves, jobCount())
			}
			assertSalesforceError(t, rejected, http.StatusBadRequest, "JSON_PARSER_ERROR", "after JSON document")

			accepted := request(" \n\t")
			if accepted.Code < 200 || accepted.Code >= 300 || (store.saves == 0 && jobCount() == 0) {
				t.Fatalf("single JSON document: status=%d saves=%d jobs=%d", accepted.Code, store.saves, jobCount())
			}
		})
	}
}
