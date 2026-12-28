package server

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPlatformUsersAfterOrgChange(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	fixture := storage.NewFixture()
	fixture.Org.OrgID = storage.DefaultOrgID[:14] + "7"
	const imported storage.ID = "005000000000008"
	fixture.Objects = []storage.FixtureObject{{Name: "User", Records: []storage.FixtureRecord{{
		ID: imported, Fields: map[string]storage.Value{
			"UserType": storage.StringValue("AutomatedProcess"),
			"Name":     storage.StringValue("Automated Process"),
		},
	}}}}
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	storage.EnsureDeterministicPlatformData(&org)
	store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "users.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	s := NewWithStore(&loaded, store)
	defer s.Close()
	// rest-query-projection/org.tsv:66,73 and the corresponding later API rows.
	const query = "SELECT Name, Profile.Name FROM User WHERE UserType='AutomatedProcess' ORDER BY Name"
	for _, api := range []string{"65.0", "66.0", "67.0", "68.0"} {
		for _, route := range []string{"query", "queryAll"} {
			t.Run(route+"/"+api, func(t *testing.T) {
				rows := neighborRESTQueryRows(t, s, "/services/data/v"+api, route, query)
				if len(rows) != 2 || rows[0]["Name"] != "Automated Process" || rows[1]["Name"] != "Data.com Clean" {
					t.Fatalf("missing distinct platform users, got %d rows", len(rows))
				}
				for _, row := range rows {
					if profile, ok := row["Profile"]; !ok || profile != nil {
						t.Error("expected null profile")
					}
				}
			})
		}
	}
	t.Run("saved identity", func(t *testing.T) {
		applyResetScopes(s.Org, []string{"limits"})
		if err := s.persistOrg(*s.Org); err != nil {
			t.Fatal(err)
		}
		saved, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		if saved.Objects["User"].Records[imported].Fields["Name"].String != "Automated Process" {
			t.Fatal("missing imported identity")
		}
	})
}

func TestFixtureReplacesOnlyGeneratedPlatformUser(t *testing.T) {
	for _, mode := range []string{"merge", "replace"} {
		t.Run(mode, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureDeterministicPlatformData(&org)
			s := New(&org)
			defer s.Close()
			const imported storage.ID = "005000000000008"
			postImportedRows(t, s, mode, storage.FixtureObject{Name: "User", Records: []storage.FixtureRecord{{
				ID: imported, Fields: map[string]storage.Value{
					"UserType": storage.StringValue("AutomatedProcess"),
					"Name":     storage.StringValue("Automated Process"),
				},
			}}})
			if s.Org.Objects["User"].Records[imported].ID != imported {
				t.Fatal("missing imported platform user")
			}
			rows := neighborRESTQueryRows(t, s, "/services/data/v68.0", "query", "SELECT Name, Profile.Name FROM User WHERE UserType='AutomatedProcess' ORDER BY Name")
			if len(rows) != 2 || rows[0]["Name"] != "Automated Process" || rows[1]["Name"] != "Data.com Clean" {
				t.Fatal("fixture load changed the platform pair")
			}
		})
	}
}
