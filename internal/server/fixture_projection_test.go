package server

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPartialAutomatedUsersKeepImportedIDs(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	s := New(&org)
	defer s.Close()
	fixture := storage.NewFixture()
	users := storage.FixtureObject{Name: "User"}
	for _, id := range []storage.ID{"005000000000031", "005000000000032"} {
		users.Records = append(users.Records, storage.FixtureRecord{ID: id, Fields: map[string]storage.Value{"UserType": storage.StringValue("AutomatedProcess")}})
	}
	fixture.Objects = []storage.FixtureObject{users}
	body, err := json.Marshal(fixture)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", serverTestDataPath+"/glade/fixture?mode=merge", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("merge HTTP %d", rec.Code)
	}
	for _, route := range []string{"query", "queryAll"} {
		rows := neighborRESTQueryRows(t, s, "/services/data/v67.0", route, "SELECT Id FROM User WHERE UserType='AutomatedProcess'")
		if len(rows) != len(users.Records) {
			t.Errorf("%s returned %d users, want the two imports", route, len(rows))
		}
		for _, user := range users.Records {
			found := false
			for _, row := range rows {
				id, _ := row["Id"].(string)
				found = found || storage.IDsEqual(storage.ID(id), user.ID)
			}
			if !found {
				t.Errorf("%s lost an imported user", route)
			}
		}
	}
}

func TestResetDropsFixtureMetadata(t *testing.T) {
	for _, scope := range []string{"all", "data"} {
		org := testOrg()
		org.Objects["Config__mdt"] = storage.NewObjectState(storage.ObjectDefinition{APIName: "Config__mdt", KeyPrefix: "m01", Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}}})
		fixture := storage.NewFixture()
		for _, name := range []string{"StaticResource", "Folder", "Report", "Dashboard", "ApexClass", "ApexTrigger", "ApexPage", "ApexComponent", "NamedCredential", "Config__mdt"} {
			fixture.Objects = append(fixture.Objects, storage.FixtureObject{Name: name, Records: []storage.FixtureRecord{{Alias: name, Fields: map[string]storage.Value{"Name": storage.StringValue("FixtureOnly")}}}})
		}
		if err := storage.ApplyFixture(&org, fixture); err != nil {
			t.Fatal(err)
		}
		for _, object := range fixture.Objects {
			if len(org.Objects[object.Name].Records) == 0 {
				t.Fatalf("fixture missing %s", object.Name)
			}
		}
		applyResetScopes(&org, []string{scope})
		for _, object := range fixture.Objects {
			for _, row := range org.Objects[object.Name].Records {
				if row.Fields["Name"].String == "FixtureOnly" {
					t.Errorf("%s reset kept fixture %s", scope, object.Name)
				}
			}
		}
	}
}

func TestPartialAutomatedUsersSurviveReseeding(t *testing.T) {
	for _, known := range []string{"", "Automated Process", "Data.com Clean"} {
		rows := []storage.FixtureRecord{importedPlatformRow("005000000000031", known), importedPlatformRow("005000000000032", "")}
		if known == "" {
			delete(rows[0].Fields, "Name")
		}
		delete(rows[1].Fields, "Name")
		s, store := importedServer(t, storage.FixtureObject{Name: "User", Records: rows})
		storage.EnsureDeterministicPlatformData(s.Org)
		if err := s.persistOrg(*s.Org); err != nil {
			t.Fatal(err)
		}
		loaded, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		reopened := New(&loaded)
		got := neighborRESTQueryRows(t, reopened, "/services/data/v67.0", "query", "SELECT Id FROM User WHERE UserType='AutomatedProcess'")
		reopened.Close()
		if len(got) != 2 {
			t.Errorf("after reseeding with %q, got %d automated users", known, len(got))
		}
	}
}
