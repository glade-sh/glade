package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestMessagingMessageTypeRESTDescribeMatchesNative(t *testing.T) {
	org := storage.NewOrgState()
	for _, object := range []string{"MessagingChannel", "MessagingEndUser"} {
		storage.EnsureStandardObject(&org, object)
	}
	handler := New(&org)
	for _, object := range []string{"MessagingChannel", "MessagingEndUser"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v67.0/sobjects/"+object+"/describe", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s REST describe returned %d", object, rec.Code)
		}
		var payload struct {
			Fields []struct {
				Name           string
				PicklistValues []struct {
					Value string
				}
			}
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		var values []string
		for _, field := range payload.Fields {
			if field.Name == "MessageType" {
				for _, entry := range field.PicklistValues {
					values = append(values, entry.Value)
				}
				break
			}
		}
		if len(values) != 25 || !slices.Equal(values[20:], []string{"Rcs", "MsCopilot", "GoogleChat", "Slack", "ExternalVoice"}) {
			t.Errorf("%s MessageType values = %v", object, values)
		}
	}
}
