package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestUserRelationshipKeepsRootFieldVersionChecks(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	users := org.Objects["User"]
	users.Definition.Fields["HasUserVerifiedEmail"] = storage.Field{APIName: "HasUserVerifiedEmail", Type: storage.FieldBoolean}
	org.Objects["User"] = users
	org.Objects["DecisionTable"] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "DecisionTable",
		Fields: map[string]storage.Field{
			"Id":          {APIName: "Id", Type: storage.FieldID},
			"IsVersioned": {APIName: "IsVersioned", Type: storage.FieldBoolean},
			"CreatedById": {APIName: "CreatedById", Type: storage.FieldReference, ReferenceTo: []string{"User"}},
		},
		Relations: []storage.Relationship{{Field: "CreatedById", ParentObjects: []string{"User"}, ParentRelationship: "CreatedBy"}},
	}}
	s := &gatePageState{server: New(&org)}
	defer s.server.Close()
	for _, tc := range []struct {
		version, fields string
		status          int
	}{
		{"65", "IsVersioned", 400},
		{"65", "CreatedBy.HasUserVerifiedEmail", 200},
		{"65", "IsVersioned, CreatedBy.HasUserVerifiedEmail", 400},
		{"67", "IsVersioned, CreatedBy.HasUserVerifiedEmail", 200},
	} {
		t.Run(tc.version+"/"+tc.fields, func(t *testing.T) {
			response := s.send("GET", gateBase(tc.version)+"query?q="+url.QueryEscape("SELECT "+tc.fields+" FROM DecisionTable"), nil, nil)
			if response.code != tc.status || tc.status == http.StatusBadRequest && (!containsGateCode(response.data, "INVALID_FIELD") || !strings.Contains(string(response.raw), "IsVersioned")) {
				t.Fatalf("query returned %d, want %d: %s", response.code, tc.status, response.raw)
			}
		})
	}
	account := gate113Server(t, "core")
	const query = "SELECT CreatedBy.HasUserVerifiedEmail FROM Account"
	hidden := restQueryRequest(account, restQueryPath("62.0", "query", query), "")
	assertSalesforceError(t, hidden, http.StatusBadRequest, "INVALID_FIELD", "HasUserVerifiedEmail")
	visible := restQueryRequest(account, restQueryPath("63.0", "query", query), "")
	if visible.Code != http.StatusOK {
		t.Fatalf("v63 relationship query returned %d: %s", visible.Code, visible.Body)
	}
}

func containsGateCode(data any, code string) bool {
	errors, _ := data.([]any)
	for _, row := range errors {
		if gateObject(row)["errorCode"] == code {
			return true
		}
	}
	return false
}

func TestStandardUserNameDoesNotHideAutomatedProcess(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	addUser(&org, "005000000000123", "fixture-user@example.test", "fixture-user@example.test", "Automated Process")
	s := &gatePageState{server: New(&org)}
	defer s.server.Close()
	for _, api := range []string{"65", "66", "67", "68"} {
		for _, userType := range []string{"Standard", "AutomatedProcess"} {
			t.Run(api+"/"+userType, func(t *testing.T) {
				q := "SELECT Id FROM User WHERE Name = 'Automated Process' AND UserType = '" + userType + "'"
				result := s.send("GET", gateBase(api)+"query?q="+url.QueryEscape(q), nil, nil)
				if result.code != http.StatusOK || gateObject(result.data)["totalSize"] != float64(1) {
					t.Fatalf("query returned %d %s", result.code, result.raw)
				}
			})
		}
	}
	const byName = "SELECT Id, UserType FROM User WHERE Name = 'Automated Process'"
	result := restQueryRequest(s.server, restQueryPath("62.0", "query", byName), "")
	var rows struct {
		Records []struct{ Id, UserType string }
	}
	if result.Code != http.StatusOK || json.Unmarshal(result.Body.Bytes(), &rows) != nil || len(rows.Records) != 2 {
		t.Fatalf("v62 name query returned %d: %s", result.Code, result.Body)
	}
	ids := map[string]string{}
	for _, record := range rows.Records {
		ids[record.UserType] = record.Id
	}
	if !storage.IDsEqual(storage.ID(ids["Standard"]), "005000000000123") || ids["AutomatedProcess"] == "" || storage.IDsEqual(storage.ID(ids["Standard"]), storage.ID(ids["AutomatedProcess"])) {
		t.Fatalf("v62 query returned the wrong identities for the two user types")
	}
}

func TestUserRecentHistoryClearedWhenIdentitiesReplaced(t *testing.T) {
	for _, tc := range []struct {
		name, path, body string
		remaining        int
	}{
		{"data reset", "glade/reset?scope=data", "", 1},
		{"user reset", "glade/reset?scope=users", "", 0},
		{"fixture replace", "glade/fixture?mode=replace", `{"version":"glade.storage.v1","objects":[]}`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testOrg()
			storage.EnsureDeterministicPlatformData(&org)
			s := &gatePageState{server: New(&org)}
			defer s.server.Close()
			base := gateBase("67")
			collection := base + "sobjects/User"
			read := s.send("GET", collection+"/"+string(defaultLocalUserID)+"?fields=Name", nil, nil)
			if read.code != http.StatusOK {
				t.Fatalf("record read returned %d %s", read.code, read.raw)
			}
			count := func() int {
				t.Helper()
				result := s.send("GET", collection, nil, nil)
				rows, ok := gateObject(result.data)["recentItems"].([]any)
				if result.code != http.StatusOK || !ok {
					t.Fatalf("recent users returned %d %s", result.code, result.raw)
				}
				return len(rows)
			}
			if got := count(); got != 1 {
				t.Fatalf("recent users before reset = %d, want 1", got)
			}
			var body []byte
			if tc.body != "" {
				body = []byte(tc.body)
			}
			if response := s.send("POST", base+tc.path, body, nil); response.code != http.StatusOK {
				t.Fatalf("reset returned %d %s", response.code, response.raw)
			}
			if got := count(); got != tc.remaining {
				t.Errorf("recent users after reset = %d, want %d", got, tc.remaining)
			}
		})
	}
}
