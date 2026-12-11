package server

import (
	"encoding/json"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The native org_feature_settings and org_feature_surfaces rows distinguish
// the currency capability from synthetic fields on Organization.
func TestLegacyOrganizationDescribeAndFixtureExport(t *testing.T) {
	const flag = "IsMultiCurrencyEnabled"
	const company = "Saved company"
	for _, tc := range []struct {
		name, key string
		record    bool
	}{
		{"uninstalled", "", false},
		{"canonical record", "Organization", true},
		{"lowercase sparse", "organization", false},
		{"lowercase record", "organization", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			org.OrgID = storage.DefaultOrgID
			org.APIVersion = "67.0"
			org.StandardSpread = "shaped"
			id := storage.ID(org.OrgID)
			if tc.key != "" {
				if tc.key == "Organization" {
					storage.EnsureStandardObject(&org, tc.key)
				}
				object := org.Objects[tc.key]
				object.Definition = object.Definition.Clone()
				object.Definition.APIName = tc.key
				if object.Definition.Fields == nil {
					object.Definition.Fields = make(map[string]storage.Field)
				}
				object.Definition.Fields[flag] = storage.Field{APIName: flag, Type: storage.FieldBoolean}
				if tc.record {
					object.SetRecords(map[storage.ID]storage.Record{id: {
						ID: id, Object: tc.key, Fields: map[string]storage.Value{
							"Name": storage.StringValue(company), flag: storage.BooleanValue(true),
						},
					}})
				}
				org.Objects[tc.key] = object
			}
			org.Features = nil
			handler := New(&org)
			defer handler.Close()
			get := func(path string) *httptest.ResponseRecorder {
				t.Helper()
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v67.0/"+path, nil))
				if rec.Code != http.StatusOK {
					t.Fatalf("%s returned %d", path, rec.Code)
				}
				return rec
			}

			// An unrelated SOAP describe can be the first access to a legacy org.
			user := partnerSOAPPost(handler, partnerSOAPEnvelope("<urn:describeSObjects><urn:sObjectType>User</urn:sObjectType></urn:describeSObjects>"))
			if user.Code != http.StatusOK {
				t.Fatalf("SOAP User describe returned %d", user.Code)
			}
			fixture, err := storage.ReadFixture(get("glade/fixture").Body)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(fixture.Objects, func(o storage.FixtureObject) bool { return o.Name == "Organization" }) {
				t.Error("fixture lost the preloaded Organization")
			}
			if tc.record {
				restored := storage.NewOrgState()
				if err := storage.ApplyFixture(&restored, fixture); err != nil {
					t.Fatal(err)
				}
				if !restored.HasFeature("MultiCurrency") {
					t.Error("fixture lost MultiCurrency")
				}
				if name, _ := restored.Objects["Organization"].Records[id].GetField("Name"); name.String != company {
					t.Error("fixture lost the saved Organization name")
				}
			}
			if tc.record && !org.HasFeature("MultiCurrency") {
				t.Error("the live feature profile lost MultiCurrency after SOAP describe")
			}
			get("sobjects/Organization/describe")
			query := "SELECT QualifiedApiName FROM EntityDefinition WHERE QualifiedApiName = 'Organization'"
			var rows struct {
				Total int `json:"totalSize"`
			}
			if err := json.Unmarshal(get("query?q="+url.QueryEscape(query)).Body.Bytes(), &rows); err != nil || rows.Total < 1 {
				t.Fatalf("Organization schema query returned %d rows, error %v", rows.Total, err)
			}

			response := partnerSOAPPost(handler, partnerSOAPEnvelope("<urn:describeSObjects><urn:sObjectType>User</urn:sObjectType><urn:sObjectType>Organization</urn:sObjectType></urn:describeSObjects>"))
			var body struct {
				Results []partnerDescribeSObjectResult `xml:"Body>describeSObjectsResponse>result"`
			}
			if response.Code != http.StatusOK || xml.Unmarshal(response.Body.Bytes(), &body) != nil || len(body.Results) != 2 {
				t.Fatalf("SOAP describe returned %d with %d results", response.Code, len(body.Results))
			}
			var names []string
			for _, field := range body.Results[1].Fields {
				names = append(names, field.Name)
			}
			if !slices.Contains(names, "Name") || slices.Contains(names, flag) {
				t.Error("expected Name and a hidden currency flag in SOAP describe")
			}
			key, found := storage.ResolveVisibleObjectName(org, "Organization")
			if _, exposed := storage.ResolveFieldName(org.Objects[key].Definition, "", flag); !found || exposed {
				t.Error("expected Organization with a hidden currency flag in visible lookup")
			}
		})
	}
}

func TestColdExternalIDLookupInstallsAlongsideRecordCount(t *testing.T) {
	org := storage.NewOrgState()
	org.StandardSpread = "plain"
	s := New(&org)
	defer s.Close()

	// Pause recordCount inside its response write, while it still holds RLock.
	count := newBlockingResponseWriter()
	countDone := make(chan struct{})
	go func() {
		defer close(countDone)
		s.ServeHTTP(count, httptest.NewRequest(http.MethodGet, "/services/data/v67.0/limits/recordCount", nil))
	}()
	<-count.wroteHeader

	rec := httptest.NewRecorder()
	lookupDone := make(chan struct{})
	go func() {
		defer close(lookupDone)
		s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v67.0/sobjects/User/Name/saved", nil))
	}()
	// A queued writer excludes new readers as it waits for recordCount.
waitForWriter:
	for s.mu.TryRLock() {
		s.mu.RUnlock()
		select {
		case <-lookupDone:
			t.Error("cold lookup completed while recordCount held the read lock")
			break waitForWriter
		default:
			runtime.Gosched()
		}
	}
	close(count.release)
	<-countDone
	<-lookupDone
	if count.code != http.StatusOK {
		t.Fatalf("record count returned %d", count.code)
	}
	assertSalesforceError(t, rec, http.StatusBadRequest, "INVALID_FIELD", "is not an external id")
	if _, ok := org.Objects["User"].Definition.Fields["Name"]; !ok {
		t.Fatal("cold lookup did not install the User definition in the server's map")
	}
}
