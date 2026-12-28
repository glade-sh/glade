package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The objects derived from a custom object are no CustomObject of their own.
func TestToolingCustomObjectListsOnlyCustomObjects(t *testing.T) {
	org := storage.NewOrgState()
	for _, name := range []string{
		"Foo__c", "Foo__Share", "Foo__History", "Foo__Feed", "Foo__Tag", "Foo__ChangeEvent",
		"Rule__mdt", "Signal__e", "ns__Packaged__c", "ns__Packaged__Share",
	} {
		org.Objects[name] = storage.NewObjectState(storage.ObjectDefinition{APIName: name})
	}
	h := New(&org)
	t.Cleanup(func() { h.Close() })

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/tooling/query?q="+url.QueryEscape("SELECT DeveloperName FROM CustomObject"), nil))
	var page struct {
		Records []struct{ DeveloperName string }
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &page) != nil {
		t.Fatalf("HTTP %d %s", rec.Code, rec.Body)
	}
	var got []string
	for _, record := range page.Records {
		got = append(got, record.DeveloperName)
	}
	slices.Sort(got)
	if want := []string{"Foo", "Packaged", "Rule", "Signal"}; !slices.Equal(got, want) {
		t.Fatalf("DeveloperName = %v, want %v", got, want)
	}
}
