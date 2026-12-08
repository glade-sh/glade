package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

var neighborProfileLeadAPIs = []string{"62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"}

func TestRESTQueryAutomatedUserProfilesNative(t *testing.T) {
	// R5G3-45 observed both platform users and null Profile relationships.
	const selectUsers = "SELECT Name,Profile.Name FROM User WHERE UserType='AutomatedProcess'"
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	handler := New(&org)
	for _, api := range neighborProfileLeadAPIs {
		for _, route := range []string{"query", "queryAll"} {
			for _, tc := range []struct {
				label, filter string
				wantRows      int
			}{
				{"parent", "", 2},
				{"null-filter", " AND Profile.Name=null", 2},
				{"value-filter", " AND Profile.Name!=null", 0},
			} {
				t.Run(api+"/"+route+"/"+tc.label, func(t *testing.T) {
					dataPath := "/services/data/v" + api
					rows := neighborRESTQueryRows(t, handler, dataPath, route, selectUsers+tc.filter)
					if len(rows) != tc.wantRows {
						t.Fatalf("got %d User rows, want %d", len(rows), tc.wantRows)
					}
					names := make(map[string]bool, len(rows))
					for _, row := range rows {
						name, _ := row["Name"].(string)
						names[name] = true
						profile, present := row["Profile"]
						attributes, _ := row["attributes"].(map[string]any)
						recordURL, _ := attributes["url"].(string)
						if len(row) != 3 || !present || profile != nil || attributes["type"] != "User" || !strings.HasPrefix(recordURL, dataPath+"/sobjects/User/") || recordURL == dataPath+"/sobjects/User/" {
							t.Fatalf("wrong query projection for %q", name)
						}
					}
					if tc.wantRows != 0 && (!names["Automated Process"] || !names["Data.com Clean"]) {
						t.Fatal("query did not return both platform users")
					}
				})
			}
		}
	}
}

func neighborRESTQueryRows(t *testing.T, handler http.Handler, dataPath, route, statement string) []map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, dataPath+"/"+route+"?q="+url.QueryEscape(statement), nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var result struct {
		Done      bool
		TotalSize int
		Records   []map[string]any
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil {
		t.Fatalf("query returned status %d or an invalid body", rec.Code)
	}
	if !result.Done || result.Records == nil || result.TotalSize != len(result.Records) {
		t.Fatal("query result had an invalid envelope")
	}
	return result.Records
}

func TestRESTPlatformUserPredicateEquivalence(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	handler := New(&org)
	for _, route := range []string{"query", "queryAll"} {
		for _, predicate := range []string{"UserType = 'AutomatedProcess'", "UserType IN ('AutomatedProcess')"} {
			query := "SELECT Name, Profile.Name FROM User WHERE " + predicate
			rows := neighborRESTQueryRows(t, handler, "/services/data/v62.0", route, query)
			if len(rows) != 2 {
				t.Errorf("%s %s: got %d platform users, want 2", route, predicate, len(rows))
			}
		}
	}
}

func TestRESTPlatformUserRecordIdentity(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	handler := New(&org)
	for _, version := range []string{"v65.0", "v68.0"} {
		for _, route := range []string{"query", "queryAll"} {
			rows := neighborRESTQueryRows(t, handler, "/services/data/"+version, route, "SELECT Id,Name,ProfileId,Profile.Name FROM User WHERE UserType='AutomatedProcess'")
			if len(rows) != 2 {
				t.Fatalf("%s %s: got %d users", version, route, len(rows))
			}
			for _, row := range rows {
				profile, _ := row["ProfileId"].(string)
				if !strings.HasPrefix(profile, "00e") || storage.ValidateID(storage.ID(profile)) != nil || row["Profile"] != nil {
					t.Errorf("%s %s: wrong profile projection", version, route)
				}
				path := row["attributes"].(map[string]any)["url"].(string)
				rec := neighborHTTPRequest(handler, http.MethodGet, path, "", "")
				var linked struct{ Id, Name, ProfileId string }
				if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &linked) != nil || linked.Id != row["Id"] || linked.Name != row["Name"] || linked.ProfileId != profile {
					t.Errorf("%s %s: inconsistent linked user, status %d", version, route, rec.Code)
				}
			}
		}
	}
}
