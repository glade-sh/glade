package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPermissionSetInventoryRESTRoutes(t *testing.T) {
	type permissionSet struct {
		Name, Label      string
		IsOwnedByProfile bool
	}
	const query = "SELECT Name, Label FROM PermissionSet WHERE IsOwnedByProfile = true"
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			data, err := os.ReadFile("../apextest/testdata/conformance/permission_set_inventory/profile-links/permissions-" + api + ".json")
			if err != nil {
				t.Fatal(err)
			}
			var native struct {
				Result struct{ Records []permissionSet }
			}
			if err := json.Unmarshal(data, &native); err != nil {
				t.Fatal(err)
			}
			earlier := make(map[string]string)
			for _, row := range native.Result.Records {
				if row.IsOwnedByProfile && row.Name != "X"+row.Label {
					earlier[row.Name] = row.Label
				}
			}
			if len(earlier) != 31 {
				t.Fatalf("earlier native REST rows = %d, want 31", len(earlier))
			}
			for _, inventory := range []string{"earlier", "later"} {
				t.Run(inventory, func(t *testing.T) {
					org := storage.NewOrgState()
					org.APIVersion = api + ".0"
					storage.EnsureDeterministicPlatformData(&org)
					if inventory == "later" {
						storage.ApplyProfilePermissionSetNameLabels(&org)
					}
					handler := New(&org)
					request := httptest.NewRequest(http.MethodGet, "/services/data/v"+org.APIVersion+"/query?q="+url.QueryEscape(query), nil)
					recorder := httptest.NewRecorder()
					handler.ServeHTTP(recorder, request)
					if recorder.Code != http.StatusOK {
						t.Fatalf("REST query status = %d", recorder.Code)
					}
					var response struct{ Records []permissionSet }
					if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
						t.Fatal(err)
					}
					if len(response.Records) != 38 {
						t.Fatalf("profile-owned sets = %d, want 38", len(response.Records))
					}
					checked := 0
					for _, row := range response.Records {
						want, fixedName := earlier[row.Name]
						if inventory == "later" {
							if row.Name != "X"+row.Label {
								t.Error("profile permission set name does not match its label")
							}
						} else if fixedName && row.Label != want {
							t.Error("profile permission set label differs from earlier native REST")
						}
						if fixedName {
							checked++
						}
					}
					if checked != len(earlier) {
						t.Fatalf("checked %d stock sets, want %d", checked, len(earlier))
					}
				})
			}
		})
	}
}
