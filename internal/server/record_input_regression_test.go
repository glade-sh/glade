package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestBulkIngestUpsertEmptyAndExplicitNull(t *testing.T) {
	org := testOrg()
	object := org.Objects["Account"]
	for id, externalID := range map[storage.ID]string{
		"001000000000001": "preserve",
		"001000000000002": "clear",
	} {
		object.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{
			"Name":           storage.StringValue(externalID),
			"Description":    storage.StringValue("Before"),
			"External_Id__c": storage.StringValue(externalID),
		}})
	}
	org.Objects["Account"] = object
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })

	rec := neighborHTTPRequest(handler, http.MethodPost, bulkIngestTestPath, "application/json",
		`{"object":"Account","operation":"upsert","externalIdFieldName":"External_Id__c"}`)
	var job struct{ ID string }
	if err := json.Unmarshal(rec.Body.Bytes(), &job); rec.Code != http.StatusOK || err != nil || job.ID == "" {
		t.Fatalf("create job: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
	}
	path := bulkIngestTestPath + "/" + job.ID
	rec = neighborHTTPRequest(handler, http.MethodPut, path+"/batches", "text/csv",
		"External_Id__c,Name,Description\npreserve,Preserve,\nclear,Clear,#N/A\n")
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload job: HTTP %d, %s", rec.Code, rec.Body)
	}
	rec = neighborHTTPRequest(handler, http.MethodPatch, path, "application/json", `{"state":"UploadComplete"}`)
	var closed struct{ State string }
	if err := json.Unmarshal(rec.Body.Bytes(), &closed); err != nil || rec.Code != http.StatusOK || closed.State != "UploadComplete" {
		t.Fatalf("close job: HTTP %d, %s", rec.Code, rec.Body)
	}
	rec = neighborHTTPRequest(handler, http.MethodGet, path, "", "")
	var completed struct {
		State                                       string
		NumberRecordsProcessed, NumberRecordsFailed int
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &completed); rec.Code != http.StatusOK || err != nil ||
		completed.State != "JobComplete" || completed.NumberRecordsProcessed != 2 || completed.NumberRecordsFailed != 0 {
		t.Fatalf("complete job: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
	}

	records := org.Objects["Account"].Records
	preserved := records["001000000000001"].Fields
	if preserved["Name"].String != "Preserve" || preserved["Description"].Kind != storage.ValueString || preserved["Description"].String != "Before" {
		t.Errorf("empty description cell changed the updated row: %#v", preserved)
	}
	cleared := records["001000000000002"]
	_, descriptionPresent := cleared.Fields["Description"]
	if cleared.Fields["Name"].String != "Clear" || descriptionPresent || !cleared.ExplicitNulls["Description"] {
		t.Error("#N/A did not clear the updated description")
	}
}

func TestRESTQueryReturnsDecimalNumbers(t *testing.T) {
	org := storage.NewOrgState()
	object := storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "RESTNumber__c", KeyPrefix: "a01",
		Fields: map[string]storage.Field{
			"Name":      {APIName: "Name", Type: storage.FieldString},
			"Amount__c": {APIName: "Amount__c", Type: storage.FieldDecimal, Precision: 8, Scale: 2},
		},
	}}
	for _, seed := range []struct {
		id     storage.ID
		amount string
	}{
		{"a01000000000001", "10.25"},
		{"a01000000000002", "20.50"},
	} {
		object.PutRecord(seed.id, storage.Record{ID: seed.id, Object: "RESTNumber__c", Fields: map[string]storage.Value{
			"Name": storage.StringValue("Sample"), "Amount__c": storage.DecimalValue(seed.amount),
		}})
	}
	org.Objects["RESTNumber__c"] = object
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })

	for api := 62; api <= 68; api++ {
		version := strconv.Itoa(api) + ".0"
		for _, tc := range []struct {
			name, query string
			want        map[string]float64
		}{
			{"number", "SELECT Amount__c FROM RESTNumber__c ORDER BY Amount__c LIMIT 1", map[string]float64{"Amount__c": 10.25}},
			{"aggregate", "SELECT SUM(Amount__c), MAX(Amount__c) highest FROM RESTNumber__c GROUP BY Name", map[string]float64{"expr0": 30.75, "highest": 20.5}},
		} {
			t.Run(version+"/"+tc.name, func(t *testing.T) {
				rec := restQueryRequest(handler, restQueryPath(version, "query", tc.query), "")
				if rec.Code != http.StatusOK {
					t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
				}
				var got struct {
					Records []map[string]any
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if len(got.Records) != 1 {
					t.Fatalf("got %d records, want 1", len(got.Records))
				}
				for field, want := range tc.want {
					if value := got.Records[0][field]; value != want {
						t.Errorf("%s = %#v (%T), want JSON number %v", field, value, value, want)
					}
				}
			})
		}
	}
}

// Bulk v1 stored decimal text verbatim until 0.5.5, so a REST query must not
// hand a non-JSON-number spelling to json.Number: the encoder fails after the
// 200 header and every row on the page is lost. Such text is refused now. No
// captured row shows a number with white space behind it; it is read as the
// number.
//
// NATIVE request_values_routes/org.tsv "bulk1 CSV insert" num_text_abc and
// num_text_group
func TestRESTQueryDecimalFromBulkV1RawText(t *testing.T) {
	org := testOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["Val__c"] = storage.Field{APIName: "Val__c", Type: storage.FieldDecimal, Precision: 18, Scale: 2}
	org.Objects["Account"] = account
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })

	jobID := createBulkV1TestJob(t, handler, "insert", "Account", "")
	batchID := uploadBulkV1TestBatch(t, handler, jobID, "Name,Val__c\nA,.5\nB,-.25\nC,7.\nD,+3\nE,not-a-number\nF,1/2\nG,.5e3\nH,10.50\nI,1 \nJ,1\t\nK,\"1\n\"\nL,+1.00E+01\n")

	want := map[string]any{"A": 0.5, "B": -0.25, "C": float64(7), "D": float64(3), "G": float64(500), "H": 10.5, "I": float64(1), "J": float64(1), "K": float64(1), "M": "not-a-number", "N": "1 ", "L": float64(10)}
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, httptest.NewRequest(http.MethodGet, bulkV1TestPath+"/job/"+jobID+"/batch/"+batchID+"/result", nil))
	for _, text := range []string{"not-a-number", "1/2"} {
		if refusal := "INVALID_FIELD:Failed to deserialize field at col 1. Due to, '" + text + "' is not valid for the type xsd:double:Val__c --"; !strings.Contains(result.Body.String(), refusal) {
			t.Errorf("batch result %q does not refuse %q", result.Body, text)
		}
	}
	if got := strings.Count(result.Body.String(), "INVALID_FIELD"); got != 2 {
		t.Errorf("%d rows refused, want 2: %s", got, result.Body)
	}
	accounts := org.Objects["Account"]
	for id, row := range map[storage.ID][2]string{"001000000000901": {"M", "not-a-number"}, "001000000000902": {"N", "1 "}} {
		accounts.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(row[0]), "Val__c": storage.DecimalValue(row[1])}})
	}
	org.Objects["Account"] = accounts
	for _, version := range []string{"62.0", "68.0"} {
		t.Run(version, func(t *testing.T) {
			rec := restQueryRequest(handler, restQueryPath(version, "query", "SELECT Name, Val__c FROM Account"), "")
			if rec.Code != http.StatusOK {
				t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
			}
			var got struct {
				Records []map[string]any
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode %q: %v", rec.Body.String(), err)
			}
			if len(got.Records) != len(want) {
				t.Fatalf("got %d records, want %d: %s", len(got.Records), len(want), rec.Body)
			}
			for _, row := range got.Records {
				name, _ := row["Name"].(string)
				if row["Val__c"] != want[name] {
					t.Errorf("%s Val__c = %#v (%T), want %#v", name, row["Val__c"], row["Val__c"], want[name])
				}
			}
		})
	}
}

func TestRESTDecimalJSONNumberRejectsSurroundingWhitespace(t *testing.T) {
	for _, text := range []string{"1 ", "1\t", "1\n", "1\r", " 1", "\t1", "-1 ", "1.5 \n"} {
		if number, ok := restDecimalJSONNumber(text); ok {
			t.Errorf("restDecimalJSONNumber(%q) = %q, want stored string kept", text, number)
		}
	}
	for text, want := range map[string]json.Number{"1": "1", "-0.25": "-0.25", "10.50": "10.50", ".5": "0.5", "1e3": "1e3"} {
		if number, ok := restDecimalJSONNumber(text); !ok || number != want {
			t.Errorf("restDecimalJSONNumber(%q) = %q, %v; want %q", text, number, ok, want)
		}
	}
}

func TestUIAPIRecordCreatePreservesDecimalDigits(t *testing.T) {
	org := testOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["Amount__c"] = storage.Field{
		APIName: "Amount__c", Type: storage.FieldDecimal, Precision: 18,
	}
	org.Objects["Account"] = account
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })

	const digits = "9007199254740993"
	rec := neighborHTTPRequest(handler, http.MethodPost, "/services/data/v65.0/ui-api/records", "application/json",
		`{"apiName":"Account","fields":{"Name":"Exact","Amount__c":`+digits+`}}`)
	var created struct {
		ID     storage.ID
		Fields struct {
			Amount struct{ Value json.Number } `json:"Amount__c"`
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); rec.Code != http.StatusCreated || err != nil || created.ID == "" {
		t.Fatalf("create record: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
	}
	if got := org.Objects["Account"].Records[created.ID].Fields["Amount__c"]; got.Kind != storage.ValueDecimal || got.Decimal != digits {
		t.Errorf("stored Amount__c = %#v, want %s", got, digits)
	}
	if got := created.Fields.Amount.Value.String(); got != digits {
		t.Errorf("response Amount__c = %q, want %q", got, digits)
	}
}

func TestUIAPIRecordCreateRejectsOverflow(t *testing.T) {
	org := testOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["Amount__c"] = storage.Field{
		APIName: "Amount__c", Type: storage.FieldDecimal, Precision: 18, Scale: 2,
	}
	org.Objects["Account"] = account
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })

	count := len(account.Records)
	rec := neighborHTTPRequest(handler, http.MethodPost, "/services/data/v65.0/ui-api/records", "application/json",
		`{"apiName":"Account","fields":{"Name":"Overflow","Amount__c":1e309}}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"errorCode":"JSON_PARSER_ERROR"`) {
		t.Errorf("overflow: HTTP %d, %s", rec.Code, rec.Body)
	}
	if got := len(org.Objects["Account"].Records); got != count {
		t.Errorf("stored %d Accounts after rejected create, want %d", got, count)
	}
}

func TestCompositeJSONContentTypeDoesNotDuplicateChildContentType(t *testing.T) {
	handler := newRESTWindowProject(t, false)
	const outerPath = "/services/data/v64.0/composite"
	childPath := "/services/data/v64.0/query?q=" + url.QueryEscape("SELECT Id FROM Account")
	direct := httptest.NewRecorder()
	directRequest := httptest.NewRequest(http.MethodGet, childPath, nil)
	directRequest.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(direct, directRequest)
	if direct.Code != http.StatusOK {
		t.Fatalf("direct GET: HTTP %d, %s", direct.Code, direct.Body)
	}
	for _, tc := range []struct{ name, contentType string }{
		{"headerless", ""},
		{"JSON", "application/json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, outerPath,
				strings.NewReader(`{"compositeRequest":[{"method":"GET","url":"`+childPath+`","referenceId":"query"}]}`))
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			var response struct{ CompositeResponse []compositeSubresponse }
			if err := json.Unmarshal(rec.Body.Bytes(), &response); rec.Code != http.StatusOK || err != nil || len(response.CompositeResponse) != 1 {
				t.Fatalf("composite POST: HTTP %d, %s (%v)", rec.Code, rec.Body, err)
			}
			if got := response.CompositeResponse[0].HTTPStatusCode; got != direct.Code {
				t.Errorf("composite GET: HTTP %d, want %d: %s", got, direct.Code, rec.Body)
			}
		})
	}
}
