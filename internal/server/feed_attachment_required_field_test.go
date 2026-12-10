package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

func TestFeedAttachmentNullParentRequiredField(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_content_inputs/org.tsv"
	const source = `SObject attachment = new FeedAttachment(Type='Content');
attachment.put('FeedEntityId', null);
attachment.put('RecordId', null);
Database.SaveResult result = Database.insert(attachment, false);
List<Object> errors = new List<Object>();
for (Database.Error issue : result.getErrors()) {
    errors.add(new List<Object>{String.valueOf(issue.getStatusCode()), issue.getMessage(), issue.getFields()});
}
System.assert(false, 'FEED|' + JSON.serialize(errors));`
	versions := 0
	for _, row := range testutil.ReadCaptureTSV(t, fixture)[1:] {
		if row[0] != "grid23_missing_feed" {
			continue
		}
		versions++
		var expected struct{ FeedAttachment [][]any }
		if err := json.Unmarshal([]byte(row[3]), &expected); err != nil || len(expected.FeedAttachment) != 1 {
			t.Fatalf("invalid capture for API %s: %v", row[1], err)
		}
		for _, route := range []string{"Tooling", "SOAP"} {
			t.Run(row[1]+"/"+route, func(t *testing.T) {
				org := storage.NewOrgState()
				org.APIVersion = row[1]
				storage.EnsureStandardObject(&org, "FeedAttachment")
				h := New(&org)
				defer h.Close()
				var message string
				if route == "SOAP" {
					rec := postNativeAnonymousSOAP(t, h, row[1], source)
					if rec.Code != http.StatusOK {
						t.Fatalf("HTTP %d", rec.Code)
					}
					message = decodeSOAPResult(t, rec.Body.String(), apexSOAPNamespace)["exceptionMessage"]
				} else {
					rec := httptest.NewRecorder()
					h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+row[1]+"/tooling/executeAnonymous?anonymousBody="+url.QueryEscape(source), nil))
					var result struct{ ExceptionMessage string }
					if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil {
						t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
					}
					message = result.ExceptionMessage
				}
				_, payload, ok := strings.Cut(message, "FEED|")
				var got [][]any
				if !ok || json.Unmarshal([]byte(payload), &got) != nil || !reflect.DeepEqual(got, expected.FeedAttachment) {
					t.Fatalf("native errors %v, got %s", expected.FeedAttachment, message)
				}
			})
		}
	}
	if versions != 2 {
		t.Fatalf("got %d native API rows, want 2", versions)
	}
}

func TestContentVersionWrongDocumentTypeBeforeMissingSource(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_content_inputs/org.tsv"
	const accountID = "001000000000001AAA"
	type errorBody struct {
		Code    string   `json:"errorCode"`
		Fields  []string `json:"fields"`
		Message string   `json:"message"`
	}
	versions := 0
	for _, row := range testutil.ReadCaptureTSV(t, fixture)[1:] {
		if row[0] != "fileBadDoc" {
			continue
		}
		versions++
		t.Run(row[1], func(t *testing.T) {
			var want struct {
				Status int
				Body   []errorBody
			}
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil || len(want.Body) != 1 {
				t.Fatalf("invalid native capture: %v", err)
			}
			want.Body[0].Message = strings.ReplaceAll(want.Body[0].Message, "[id]", accountID)
			org := storage.NewOrgState()
			org.APIVersion = row[1]
			storage.EnsureStandardObject(&org, "ContentVersion")
			h := New(&org)
			defer h.Close()
			rec := httptest.NewRecorder()
			path := "/services/data/v" + row[1] + "/sobjects/ContentVersion"
			body := `{"Title":"File","ContentDocumentId":"` + accountID + `"}`
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
			var got []errorBody
			if rec.Code != want.Status || json.Unmarshal(rec.Body.Bytes(), &got) != nil || !reflect.DeepEqual(got, want.Body) {
				t.Fatalf("HTTP %d: %s, want HTTP %d and %+v", rec.Code, rec.Body, want.Status, want.Body)
			}
		})
	}
	if versions != 2 {
		t.Fatalf("got %d native API rows, want 2", versions)
	}
}
