package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestDeferredCatalogRESTDescribeNative(t *testing.T) {
	const captures = "../apextest/testdata/conformance/standard_describe_profiles"
	names := []string{
		"AccountContactRole", "AssetAttribute", "AttributePicklistValue",
		"ContactFeed", "ContactHistory", "ContentVersionHistory",
		"ContractContactRole", "ContractFeed", "ContractHistory", "Product2Feed",
		"Product2History", "ProductEntitlementTemplate", "ProductServiceCampaignItemStatus",
		"ProductServiceCampaignStatus", "WorkAccess",
	}
	for _, profile := range []string{"P0", "P1", "P2", "P3", "P4", "P5", "P6", "P7", "P8", "P9", "P10", "P11", "PU"} {
		features := scorecardDefinitionFeatures(t, filepath.Join(captures, "profiles", profile+".json"))
		for _, api := range []string{"62", "67"} {
			t.Run(profile+"/"+api, func(t *testing.T) {
				raw, err := os.ReadFile(filepath.Join(captures, profile, "api"+api, "default", "global.json"))
				if err != nil {
					t.Fatal(err)
				}
				var native struct{ Objects []string }
				if err := json.Unmarshal(raw, &native); err != nil || len(native.Objects) == 0 {
					t.Fatalf("missing native inventory: %v", err)
				}
				org := storage.NewOrgState()
				org.EnableStandardSpreadSource()
				storage.ApplyProjectOrgShape(&org, features)
				handler := New(&org)
				before := len(org.Objects)
				base := "/services/data/v" + api + ".0/sobjects"
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, base, nil))
				var result struct {
					SObjects []struct{ Name, KeyPrefix string }
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || rec.Code != http.StatusOK {
					t.Fatalf("global describe status %d, decode error %v", rec.Code, err)
				}
				for _, name := range names {
					want := slices.Contains(native.Objects, name)
					index := slices.IndexFunc(result.SObjects, func(object struct{ Name, KeyPrefix string }) bool { return object.Name == name })
					if (index >= 0) != want {
						t.Errorf("inventory contains %s = %t, native %t", name, index >= 0, want)
					}
					if index >= 0 {
						if prefix := storage.StandardKeyPrefix(name); result.SObjects[index].KeyPrefix != prefix {
							t.Errorf("%s inventory prefix = %q, catalog %q", name, result.SObjects[index].KeyPrefix, prefix)
						}
					}
					// Keep individual describe on the installed schema until its
					// fields and child relationships can match the native captures.
					if (profile != "P0" && profile != "PU") || !want {
						continue
					}
					rec := httptest.NewRecorder()
					handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, base+"/"+name+"/describe", nil))
					if rec.Code != http.StatusNotFound {
						t.Errorf("%s describe status %d, want %d for an uninstalled object", name, rec.Code, http.StatusNotFound)
					}
				}
				if len(org.Objects) != before {
					t.Fatal("describe changed the installed schema")
				}
			})
		}
	}
}
