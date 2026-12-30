package server

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

func TestRESTSObjectPatchDateNativeConformance(t *testing.T) {
	const native = "testdata/conformance/rest_sobject_patch_dates/org.tsv"
	rows := testutil.ReadCaptureTSV(t, native)
	const observations = 19 * 9
	if len(rows) != observations+1 || strings.Join(rows[0], ",") != "api,header,date,status,errorCode,changed" {
		t.Fatalf("expected %d native observations in %s", observations, native)
	}

	now := time.Now().UTC()
	modified := now.Truncate(time.Second).Add(-2 * time.Hour)
	dates := map[string]string{
		"missing": "",
		"before":  modified.Add(-time.Hour).Format(http.TimeFormat),
		"after":   modified.Add(time.Second).Format(http.TimeFormat),
		"future":  now.Add(time.Hour).Format(http.TimeFormat),
		"invalid": "not-a-date",
	}
	const id = storage.ID("001000000000001")
	for index, row := range rows[1:] {
		version, header, date := "v"+row[0], row[1], row[2]
		t.Run(version+"/"+header+"/"+date, func(t *testing.T) {
			wantStatus, statusErr := strconv.Atoi(row[3])
			wantChanged, changedErr := strconv.ParseBool(row[5])
			if statusErr != nil || changedErr != nil {
				t.Fatalf("invalid status or changed value in %s:%d: %v", native, index+2, row)
			}
			t.Logf("NATIVE %s:%d PATCH %s", native, index+2, version)

			org := testOrg()
			addAccountForTest(&org, id, "Before patch")
			account := org.Objects["Account"]
			account.Definition.Fields["LastModifiedDate"] = storage.Field{APIName: "LastModifiedDate", Type: storage.FieldDateTime}
			record := account.Records[id]
			record.System.LastModifiedDate = modified.Format(time.RFC3339)
			account.Records[id] = record
			handler := New(&org)
			path := "/services/data/" + version + "/sobjects/Account/" + string(id)
			value, ok := dates[date]
			if !ok || (date == "missing") != (header == "") {
				t.Fatalf("unexpected native header %q and date case %q", header, date)
			}
			request := httptest.NewRequest(http.MethodPatch, path, strings.NewReader(`{"Name":"After patch"}`))
			request.Header.Set("Content-Type", "application/json")
			if header != "" {
				request.Header.Set(header, value)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != wantStatus {
				t.Errorf("status = %d, native %d: %s", response.Code, wantStatus, response.Body)
			} else if wantCode := row[4]; wantCode != "" {
				assertSalesforceError(t, response, wantStatus, wantCode, "")
			} else if response.Body.Len() != 0 {
				t.Errorf("body = %q, native empty response", response.Body.String())
			}

			stored := org.Objects["Account"].Records[id]
			wantName := "Before patch"
			if wantChanged {
				wantName = "After patch"
			}
			if got := stored.Fields["Name"]; got.Kind != storage.ValueString || got.String != wantName {
				t.Errorf("Name = %v, native %q", got, wantName)
			}
			if !wantChanged && stored.System.LastModifiedDate != record.System.LastModifiedDate {
				t.Errorf("rejected PATCH changed LastModifiedDate to %q", stored.System.LastModifiedDate)
			}

			// The native run read both fields from the record endpoint after each PATCH.
			var readback struct{ Name, LastModifiedDate string }
			getDiscoveryLink(t, handler, path+"?fields=Name,LastModifiedDate", "", &readback)
			if readback.Name != wantName || readback.LastModifiedDate == "" || readback.LastModifiedDate != restDateTime(stored.System.LastModifiedDate) {
				t.Errorf("record GET returned Name %q, LastModifiedDate %q, want %q and %q", readback.Name, readback.LastModifiedDate, wantName, restDateTime(stored.System.LastModifiedDate))
			}
		})
	}
}

func TestRESTSObjectPatchWithoutStoredLastModifiedDate(t *testing.T) {
	const id = storage.ID("001000000000001")
	org := testOrg()
	addAccountForTest(&org, id, "Before patch")
	for attempt, body := range []string{`{"Name":"After patch"}`, `{"Name":"Stale patch"}`} {
		req := httptest.NewRequest(http.MethodPatch, "/services/data/v67.0/sobjects/Account/"+string(id), strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("If-Unmodified-Since", "Fri, 31 Dec 1999 23:59:59 GMT")
		response := httptest.NewRecorder()
		New(&org).ServeHTTP(response, req)
		if name := org.Objects["Account"].Records[id].Fields["Name"]; name.Kind != storage.ValueString || name.String != "After patch" {
			t.Errorf("PATCH %d stored Name = %v, want After patch", attempt+1, name)
		}
		if attempt == 1 {
			assertSalesforceError(t, response, http.StatusPreconditionFailed, "ENTITY_FAILED_IFLASTMODIFIED_ON_UPDATE", "")
		} else if response.Code != http.StatusNoContent {
			t.Fatalf("PATCH without a stored date returned %d, want 204", response.Code)
		}
	}
}
