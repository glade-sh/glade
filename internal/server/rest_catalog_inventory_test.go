package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Each global.json is the complete clean-name standard REST inventory for the
// indicated profile and API. Materializing the Apex spread cannot change it.
func TestRESTCatalogDiscoveryBeforeAndAfterSpread(t *testing.T) {
	const profiles = "../apextest/testdata/conformance/standard_describe_profiles"
	for _, profile := range []string{"P0", "P11", "PU"} {
		t.Run(profile, func(t *testing.T) {
			org := storage.NewOrgState()
			org.EnableStandardSpreadSource()
			storage.ApplyProjectOrgShape(&org, scorecardDefinitionFeatures(t, filepath.Join(profiles, "profiles", profile+".json")))
			org.Objects["LocalProbe__c"] = storage.ProjectObjectState(storage.ObjectDefinition{APIName: "LocalProbe__c"})
			handler := New(&org)
			defer handler.Close()
			for _, phase := range []string{"cold", "warm"} {
				if phase == "warm" {
					storage.MaterializeStandardObjectSpread(&org)
				}
				for _, api := range []string{"62", "67"} {
					t.Run(phase+"/"+api, func(t *testing.T) {
						data, err := os.ReadFile(filepath.Join(profiles, profile, "api"+api, "default", "global.json"))
						if err != nil {
							t.Fatal(err)
						}
						var capture struct{ Objects []string }
						if err := json.Unmarshal(data, &capture); err != nil {
							t.Fatal(err)
						}
						path := "/services/data/v" + api + ".0/sobjects"
						res := httptest.NewRecorder()
						handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
						if res.Code != 200 {
							t.Fatalf("discovery returned %d", res.Code)
						}
						var global struct{ SObjects []struct{ Name string } }
						if err := json.Unmarshal(res.Body.Bytes(), &global); err != nil {
							t.Fatal(err)
						}
						var got []string
						local := false
						for _, obj := range global.SObjects {
							if obj.Name == "LocalProbe__c" {
								local = true
							}
							if !strings.Contains(obj.Name, "__") {
								got = append(got, obj.Name)
							}
						}
						if !local {
							t.Error("discovery omitted the installed project object")
						}
						slices.Sort(got)
						slices.Sort(capture.Objects)
						if !slices.Equal(got, capture.Objects) {
							t.Errorf("standard REST membership differs, got %d names, native %d", len(got), len(capture.Objects))
						}
						direct := []string{"Organization"}
						if profile != "P11" {
							direct = append(direct, "OutgoingEmailRelation", "AssignedResource", "WorkType", "PrivacyRTBFRequest", "WorkBadgeDefinition", "EntitlementTemplate", "ProductServiceCampaign", "RecordsetFilterCriteriaRule")
							if api == "67" {
								direct = append(direct, "OutboundEngmtContentRsrc")
							}
						}
						for _, object := range direct {
							res := httptest.NewRecorder()
							handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path+"/"+object+"/describe", nil))
							var d struct{ Name string }
							if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &d) != nil || d.Name != object {
								t.Errorf("describe %s returned %d with name %q", object, res.Code, d.Name)
							}
						}
					})
				}
			}
		})
	}
}
