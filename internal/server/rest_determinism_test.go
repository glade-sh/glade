package server

import (
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func TestRESTDescribeFieldOrderRepeats(t *testing.T) {
	// The Account field subsequence comes from the original native describe
	// retained by storage.VisitStandardFields. Local-only fields follow by name.
	want := []string{"Id", "IsDeleted", "Name", "BillingCity", "Description", "A_Local__c", "Z_Local__c"}
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			var first string
			for round := range 5 {
				org := storage.NewOrgState()
				fields := make(map[string]storage.Field, len(want))
				for i := range want {
					name := want[(i+round)%len(want)]
					fields[name] = storage.Field{APIName: name, Type: storage.FieldString}
				}
				org.Objects["Account"] = storage.ObjectState{Definition: storage.ObjectDefinition{
					APIName: "Account",
					Fields:  fields,
				}}
				res := httptest.NewRecorder()
				New(&org).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/sobjects/Account/describe", nil))
				if res.Code != http.StatusOK {
					t.Fatalf("describe status = %d", res.Code)
				}
				var payload struct {
					Fields []struct {
						Name string `json:"name"`
					} `json:"fields"`
				}
				if err := json.Unmarshal(res.Body.Bytes(), &payload); err != nil {
					t.Fatal(err)
				}
				var got []string
				for _, field := range payload.Fields {
					got = append(got, field.Name)
				}
				if !slices.Equal(got, want) {
					t.Fatalf("fields = %v, want %v", got, want)
				}
				if round == 0 {
					first = res.Body.String()
				} else if res.Body.String() != first {
					t.Fatalf("describe body changed on repeat %d", round+1)
				}
			}
		})
	}
}

func TestRESTDescribeCapturedFieldOrderNativeConformance(t *testing.T) {
	const profiles = "../apextest/testdata/conformance/standard_describe_profiles"
	type describe struct {
		Fields []struct {
			Name string `json:"name"`
		} `json:"fields"`
	}
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			byCapture := make(map[string]map[string]describe)
			for _, tc := range []struct {
				object, profile, api, access string
				required                     []string
			}{
				{"Account", "P0", "", "default", []string{"AccountNumber", "Website", "Sic", "SystemModstamp"}},
				{"Lead", "P0", "", "default", []string{"MobilePhone", "Fax", "Website"}},
				{"Lead", "P0", "", "granted", []string{"HasOptedOutOfEmail", "IsConverted"}},
				{"Profile", "P0", "", "default", []string{"PermissionsManagePackageLicenses", "PermissionsTransferAnyCase"}},
				{"PermissionSet", "P0", "", "default", []string{"PermissionsManagePackageLicenses", "PermissionsTransferAnyCase"}},
				{"Account", "P1", "", "default", []string{"CurrencyIsoCode", "DandbCompanyId"}},
				{"Account", "P3", "", "default", []string{"BillingCountryCode", "BillingGeocodeAccuracy"}},
				{"ApprovalSubmission", "P0", "", "default", []string{"LastReferencedDate", "RelatedRecordId"}},
				{"ApexTestResult", "P0", "67.0", "default", []string{"TestCategory", "TestName"}},
				{"ApprovalWorkItem", "P0", "62.0", "default", []string{"OwnerId", "SystemModstamp"}},
				{"Order", "P0", "67.0", "default", []string{"CustomerAuthorizedDate", "ShippingStreet"}},
				{"Lead", "P1", "67.0", "default", []string{"CurrencyIsoCode", "NumberOfEmployees"}},
				{"Lead", "P3", "67.0", "default", []string{"StateCode", "Website"}},
				{"Account", "P2", "67.0", "default", []string{"LastName", "Type"}},
				{"Order", "P4", "", "default", []string{"CustomerAuthorizedDate", "ShippingStreet"}},
				{"Order", "P8", "", "default", []string{"CustomerAuthorizedDate", "ShippingStreet"}},
				{"Order", "P10", "", "default", []string{"CustomerAuthorizedDate", "ShippingStreet"}},
				{"Order", "P10/license-only", "", "default", []string{"CustomerAuthorizedDate", "ShippingStreet"}},
				{"Order", "PU", "", "default", []string{"CustomerAuthorizedDate", "ShippingStreet"}},
			} {
				if tc.api != "" && tc.api != api {
					continue
				}
				name := tc.object
				if tc.profile != "P0" {
					name += "/" + tc.profile
				}
				if tc.access != "default" {
					name += "/" + tc.access
				}
				t.Run(name, func(t *testing.T) {
					path := filepath.Join(profiles, tc.profile, "api"+strings.TrimSuffix(api, ".0"), tc.access, "describes.json.gz")
					native := byCapture[path]
					if native == nil {
						f, err := os.Open(path)
						if err != nil {
							t.Fatal(err)
						}
						defer f.Close()
						reader, err := gzip.NewReader(f)
						if err != nil {
							t.Fatal(err)
						}
						defer reader.Close()
						var capture struct {
							Describes map[string]describe `json:"describes"`
						}
						if err := json.NewDecoder(reader).Decode(&capture); err != nil {
							t.Fatal(err)
						}
						native = capture.Describes
						byCapture[path] = native
					}

					org := storage.NewOrgState()
					if tc.profile != "P0" {
						definition := filepath.Join(profiles, "profiles", tc.profile+".json")
						if strings.Contains(tc.profile, "/") {
							definition = filepath.Join(profiles, tc.profile, "profile-definition.json")
						}
						data, err := os.ReadFile(definition)
						if err != nil {
							t.Fatal(err)
						}
						root := t.TempDir()
						writeServerTestFile(t, filepath.Join(root, "glade.yml"), "")
						writeServerTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), string(data))
						storage.ApplyProjectOrgShape(&org, project.StandardFieldPolicyFeatures(project.Project{Root: root}))
					}
					storage.EnsureStandardObject(&org, tc.object)
					handler := New(&org)
					t.Cleanup(func() { _ = handler.Close() })
					res := httptest.NewRecorder()
					handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/sobjects/"+tc.object+"/describe", nil))
					if res.Code != http.StatusOK {
						t.Fatalf("describe status = %d", res.Code)
					}
					var payload describe
					if err := json.Unmarshal(res.Body.Bytes(), &payload); err != nil {
						t.Fatal(err)
					}

					// Compare all captured fields exposed by this org. Visibility
					// and additional fields are covered by separate tests.
					captured := make(map[string]bool)
					for _, field := range native[tc.object].Fields {
						captured[field.Name] = true
					}
					present := make(map[string]bool)
					var got, want []string
					for _, field := range payload.Fields {
						present[field.Name] = true
						if captured[field.Name] {
							got = append(got, field.Name)
						}
					}
					for _, name := range tc.required {
						if !present[name] || !captured[name] {
							t.Fatalf("expected %s in both native capture and REST response", name)
						}
					}
					for _, field := range native[tc.object].Fields {
						if present[field.Name] {
							want = append(want, field.Name)
						}
					}
					if !slices.Equal(got, want) {
						if len(got) != len(want) {
							t.Fatalf("captured field count = %d, want %d", len(got), len(want))
						}
						for i, name := range want {
							if got[i] != name {
								t.Fatalf("captured field at index %d = %s, want %s", i, got[i], name)
							}
						}
					}
				})
			}
		})
	}
}

func TestRESTQueryTypeofBranchOrderRepeats(t *testing.T) {
	org := storage.NewOrgState()
	for _, object := range []string{"Task", "Contact", "Lead"} {
		storage.EnsureStandardObject(&org, object)
	}
	handler := New(&org)
	t.Cleanup(func() { _ = handler.Close() })
	for _, tc := range []struct {
		name, query string
		wantColumns []string
		badColumn   string
		badObject   string
	}{
		{
			name:        "columnsLeadFirst",
			query:       "SELECT Id, TYPEOF Who WHEN Lead THEN Company, Name WHEN Contact THEN LastName, Name ELSE Id END FROM Task",
			wantColumns: []string{"Id", "Who.Company", "Who.Name", "Who.LastName", "Who.Id"},
		},
		{
			name:        "columnsContactFirst",
			query:       "SELECT Id, TYPEOF Who WHEN Contact THEN LastName, Name WHEN Lead THEN Company, Name ELSE Id END FROM Task",
			wantColumns: []string{"Id", "Who.LastName", "Who.Name", "Who.Company", "Who.Id"},
		},
		{
			name:      "errorLeadFirst",
			query:     "SELECT Id, TYPEOF Who WHEN Lead THEN MissingLead__c WHEN Contact THEN MissingContact__c END FROM Task",
			badColumn: "MissingLead__c",
			badObject: "Lead",
		},
		{
			name:      "errorContactFirst",
			query:     "SELECT Id, TYPEOF Who WHEN Contact THEN MissingContact__c WHEN Lead THEN MissingLead__c END FROM Task",
			badColumn: "MissingContact__c",
			badObject: "Contact",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var first string
			for round := range 32 {
				res := httptest.NewRecorder()
				handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/services/data/v67.0/query?columns=true&q="+url.QueryEscape(tc.query), nil))
				if tc.badColumn != "" {
					assertSalesforceError(t, res, http.StatusBadRequest, "MALFORMED_QUERY", soql.MissingColumnMessage(tc.badColumn, tc.badObject))
				} else {
					if res.Code != http.StatusOK {
						t.Fatalf("query status = %d body=%s", res.Code, res.Body)
					}
					var payload struct {
						ColumnMetadata []struct {
							Name string `json:"columnName"`
						} `json:"columnMetadata"`
					}
					if err := json.Unmarshal(res.Body.Bytes(), &payload); err != nil {
						t.Fatal(err)
					}
					var got []string
					for _, column := range payload.ColumnMetadata {
						got = append(got, column.Name)
					}
					if !slices.Equal(got, tc.wantColumns) {
						t.Fatalf("columns = %v, want %v", got, tc.wantColumns)
					}
				}
				if round == 0 {
					first = res.Body.String()
				} else if res.Body.String() != first {
					t.Fatalf("query body changed on repeat %d", round+1)
				}
			}
		})
	}
}
