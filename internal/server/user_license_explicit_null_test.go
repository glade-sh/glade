package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A fixture that nulls the Salesforce license seat count keeps the null
// through a reseed; REST record reads must not report the seeded default.
func TestRESTUserLicenseKeepsExplicitNullUsedLicensesAfterReseed(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	fixture, err := storage.ReadFixture(strings.NewReader(`{"objects":[{"name":"UserLicense","records":[{"id":"` +
		storage.DefaultSalesforceLicenseID + `","fields":{"Name":{"kind":"string","string":"Salesforce"}},"explicitNulls":["usedlicenses"]}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	storage.EnsureDeterministicPlatformData(&org)
	server := newLightningTestServer(t, &org, SourceMetadata{})
	base := "/services/data/v68.0/sobjects/UserLicense/" + storage.DefaultSalesforceLicenseID
	for _, path := range []string{base, base + "?fields=UsedLicenses"} {
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"UsedLicenses":null`) {
			t.Errorf("GET %s = %d %s, want UsedLicenses null", path, rec.Code, rec.Body.String())
		}
	}
}
