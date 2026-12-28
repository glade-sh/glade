package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestRESTBulkZeroWeekDateQueriesNativeConformance(t *testing.T) {
	fixture, err := os.Open("testdata/conformance/rest-bulk-zero-week/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.Close()
	reader := csv.NewReader(fixture)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 64 || strings.Join(rows[0], ",") != "case,api,query,queryAll,composite,rows" {
		t.Fatal("incomplete native rows")
	}

	org := testOrg()
	storage.EnsureStandardObject(&org, "Contact")
	contacts := org.Objects["Contact"]
	labels := []string{"G2Pebble", "G2Reed", "G2Wren", "G2Yarrow"}
	dates := []string{"", "1900-01-01", "2026-11-26", "2099-12-31"}
	ids := make([]string, 0, len(labels))
	for i, label := range labels {
		id := storage.ID(fmt.Sprintf("003%012d", i+1))
		fields := map[string]storage.Value{"Id": storage.IDValue(id), "LastName": storage.StringValue(label)}
		if dates[i] != "" {
			fields["Birthdate"] = storage.DateValue(dates[i])
		}
		contacts.PutRecord(id, storage.Record{ID: id, Object: "Contact", Fields: fields})
		ids = append(ids, "'"+string(id)+"'")
	}
	org.Objects["Contact"] = contacts
	handler := New(&org)

	query := "SELECT LastName FROM Contact WHERE Id IN (" + strings.Join(ids, ",") + ") AND Birthdate "
	filters := []string{"= LAST_N_WEEKS:0", "!= NEXT_N_WEEKS:0"}
	for _, row := range rows[1:] {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			base := "/services/data/v" + row[1]
			want := strings.Split(row[5], ",")
			if row[0] == "bulk-ordinary" {
				assertZeroWeekBulk(t, handler, base, "queryAll", "SELECT Id FROM Contact LIMIT 1", row[3], "Id", want)
				return
			}
			var subrequests []compositeSubrequestEnvelope
			for _, filter := range filters {
				soql := query + filter + " ORDER BY LastName"
				for i, operation := range []string{"query", "queryAll"} {
					path := base + "/" + operation + "?q=" + url.QueryEscape(soql)
					subrequests = append(subrequests, compositeSubrequestEnvelope{Method: http.MethodGet, URL: path, ReferenceID: fmt.Sprintf("case%d", len(subrequests))})
					t.Run(operation+"/"+filter, func(t *testing.T) {
						switch row[0] {
						case "R4G2-35":
							rec := nativeDateRequest(handler, http.MethodGet, path, "")
							assertZeroWeekREST(t, rec.Code, rec.Body.Bytes(), row[2+i], want)
						case "R4G2-36":
							assertZeroWeekBulk(t, handler, base, operation, soql, row[2+i], "LastName", want)
						default:
							t.Fatalf("unknown native case %s", row[0])
						}
					})
				}
			}
			if row[0] != "R4G2-35" {
				return
			}
			t.Run("composite", func(t *testing.T) {
				body, err := json.Marshal(compositeRequestEnvelope{CompositeRequest: subrequests})
				if err != nil {
					t.Fatal(err)
				}
				rec := nativeDateRequest(handler, http.MethodPost, base+"/composite", string(body))
				assertZeroWeekStatus(t, rec.Code, rec.Body.Bytes(), row[4])
				if rec.Code != http.StatusOK {
					return
				}
				var result struct {
					Responses []struct {
						Body   json.RawMessage `json:"body"`
						Status int             `json:"httpStatusCode"`
					} `json:"compositeResponse"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || len(result.Responses) != len(subrequests) {
					t.Fatalf("invalid composite response %s: %v", rec.Body.String(), err)
				}
				for _, sub := range result.Responses {
					assertZeroWeekREST(t, sub.Status, sub.Body, "200", want)
				}
			})
		})
	}
}

func TestRESTZeroWeekQueryPagination(t *testing.T) {
	const total = 201
	org := testOrg()
	storage.EnsureStandardObject(&org, "Contact")
	contacts := org.Objects["Contact"]
	ids := make([]string, 0, total)
	for i := 1; i <= total; i++ {
		id := storage.ID(fmt.Sprintf("003%012d", i))
		contacts.PutRecord(id, storage.Record{
			ID: id, Object: "Contact",
			Fields: map[string]storage.Value{
				"Id": storage.IDValue(id), "LastName": storage.StringValue(fmt.Sprintf("Page%03d", i)),
				"Birthdate": storage.DateValue("1900-01-01"),
			},
		})
		ids = append(ids, "'"+string(id)+"'")
	}
	org.Objects["Contact"] = contacts
	handler := New(&org)
	query := "SELECT LastName FROM Contact WHERE Id IN (" + strings.Join(ids, ",") + ") AND Birthdate = LAST_N_WEEKS:0 ORDER BY LastName"

	type page struct {
		TotalSize      int
		Done           bool
		Records        []struct{ LastName string }
		NextRecordsURL string
	}
	readPage := func(t *testing.T, rec *httptest.ResponseRecorder) page {
		t.Helper()
		if rec.Code != http.StatusOK {
			t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
		}
		var result page
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}

	for _, version := range []string{"v62.0", "v68.0"} {
		for _, route := range []string{"query", "queryAll"} {
			t.Run(version+"/"+route, func(t *testing.T) {
				base := "/services/data/" + version
				req := httptest.NewRequest(http.MethodGet, base+"/"+route+"?q="+url.QueryEscape(query), nil)
				req.Header.Set("Sforce-Query-Options", "batchSize=200")
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				first := readPage(t, rec)
				if first.TotalSize != total || first.Done || len(first.Records) != 200 || !strings.HasPrefix(first.NextRecordsURL, base+"/query/") {
					t.Fatalf("first page: totalSize=%d done=%t records=%d nextRecordsUrl=%q", first.TotalSize, first.Done, len(first.Records), first.NextRecordsURL)
				}

				unsupported := strings.Replace(first.NextRecordsURL, base, "/services/data/v69.0", 1)
				assertSalesforceError(t, nativeDateRequest(handler, http.MethodGet, unsupported, ""), http.StatusNotFound, "NOT_FOUND", nativeRESTResourceNotFoundMessage)

				otherVersion := strings.Replace(first.NextRecordsURL, base, "/services/data/v61.0", 1)
				if got := readPage(t, nativeDateRequest(handler, http.MethodGet, otherVersion, "")); got.TotalSize != total || !got.Done || len(got.Records) != 1 || got.Records[0].LastName != "Page201" {
					t.Fatalf("cross-version continuation: %+v", got)
				}

				next := readPage(t, nativeDateRequest(handler, http.MethodGet, first.NextRecordsURL, ""))
				if next.TotalSize != total || !next.Done || len(next.Records) != 1 || next.Records[0].LastName != "Page201" || next.NextRecordsURL != "" {
					t.Fatalf("last page: %+v", next)
				}
			})
		}
	}
}

func nativeDateRequest(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	handler.ServeHTTP(rec, req)
	return rec
}

func TestRESTMixedDateListNativeConformance(t *testing.T) {
	fixture, err := os.Open("testdata/conformance/rest-mixed-date-list/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.Close()
	reader := csv.NewReader(fixture)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 9 || strings.Join(rows[0], ",") != "api,case,query,status,error,observation" {
		t.Fatalf("incomplete mixed-date native rows: %v", err)
	}
	org := testOrg()
	handler := New(&org)
	for _, row := range rows[1:] {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			path := "/services/data/v" + row[0] + "/query?q=" + url.QueryEscape(row[2])
			rec := nativeDateRequest(handler, http.MethodGet, path, "")
			var native salesforceError
			if err := json.Unmarshal([]byte(row[5]), &native); err != nil {
				t.Fatal(err)
			}
			assertZeroWeekStatus(t, rec.Code, rec.Body.Bytes(), row[3]+" "+row[4])
			var got []salesforceError
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got) != 1 || got[0].Message != native.Message {
				t.Fatalf("error = %#v (%v), want message %q", got, err, native.Message)
			}
		})
	}
}

func assertZeroWeekStatus(t *testing.T, status int, body []byte, expected string) {
	t.Helper()
	statusText, errorCode, _ := strings.Cut(expected, " ")
	want, err := strconv.Atoi(statusText)
	if err != nil || status != want || errorCode != "" && !strings.Contains(string(body), `"errorCode":"`+errorCode+`"`) {
		t.Fatalf("HTTP %d, want %s: %s", status, expected, body)
	}
}

func assertZeroWeekREST(t *testing.T, status int, body []byte, expected string, want []string) {
	t.Helper()
	assertZeroWeekStatus(t, status, body, expected)
	var result struct {
		Records []struct{ LastName string }
	}
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(result.Records))
	for _, record := range result.Records {
		got = append(got, record.LastName)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("query returned %v, want %v", got, want)
	}
}

func assertZeroWeekBulk(t *testing.T, handler http.Handler, base, operation, query, expected, column string, want []string) {
	t.Helper()
	path := base + "/jobs/query"
	body := fmt.Sprintf(`{"operation":%q,"query":%q}`, operation, query)
	rec := nativeDateRequest(handler, http.MethodPost, path, body)
	assertZeroWeekStatus(t, rec.Code, rec.Body.Bytes(), expected)
	var job struct {
		ID        string
		Operation string
		State     string
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &job); err != nil || job.ID == "" || job.Operation != operation {
		t.Fatalf("invalid job %s: %v", rec.Body.String(), err)
	}
	rec = nativeDateRequest(handler, http.MethodGet, path+"/"+job.ID, "")
	assertZeroWeekStatus(t, rec.Code, rec.Body.Bytes(), expected)
	if err := json.Unmarshal(rec.Body.Bytes(), &job); err != nil || job.State != "JobComplete" {
		t.Fatalf("invalid job status %s: %v", rec.Body.String(), err)
	}
	rec = nativeDateRequest(handler, http.MethodGet, path+"/"+job.ID+"/results", "")
	assertZeroWeekStatus(t, rec.Code, rec.Body.Bytes(), expected)
	if column == "Id" && slices.Equal(want, []string{"<id>"}) {
		body := strings.Split(rec.Body.String(), "\n")
		if len(body) != 3 || body[0] != `"Id"` || body[2] != "" {
			t.Fatalf("invalid ID page %q", rec.Body.String())
		}
		id, err := strconv.Unquote(body[1])
		if err != nil || storage.ValidateID(storage.ID(id)) != nil || body[1] != strconv.Quote(id) {
			t.Fatalf("invalid quoted ID %q", body[1])
		}
		return
	}
	expectedCSV := `"` + strings.Join(append([]string{column}, want...), "\"\n\"") + "\"\n"
	if rec.Body.String() != expectedCSV {
		t.Fatalf("CSV returned %q, want %q", rec.Body.String(), expectedCSV)
	}
}
