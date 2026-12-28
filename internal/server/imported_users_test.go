package server

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestImportedUsersSurviveServerFullSave(t *testing.T) {
	long := storage.ID(storage.ID18("005000000000008"))
	automated := func(id storage.ID, alias string) storage.FixtureRecord {
		return storage.FixtureRecord{ID: id, Fields: map[string]storage.Value{
			"UserType": storage.StringValue("AutomatedProcess"), "Alias": storage.StringValue(alias),
		}}
	}
	s, store := importedServer(t, storage.FixtureObject{Name: "User", Records: []storage.FixtureRecord{
		automated(long, "long"), automated("", "auto"), automated("005000000000lo1", "custom"),
	}})
	check := func(stage string, org *storage.OrgState) {
		t.Helper()
		users := org.Objects["User"].Records
		found := map[string]storage.ID{}
		for id, row := range users {
			found[row.Fields["Alias"].String] = id
		}
		if found["long"] != long || found["auto"] == "" || found["custom"] != "005000000000lo1" {
			t.Errorf("%s lost an imported automated user (%d rows left)", stage, len(users))
		}
	}
	check("open", s.Org)
	applyResetScopes(s.Org, []string{"limits"})
	check("limits reset", s.Org)
	if err := s.persistOrg(*s.Org); err != nil {
		t.Fatal(err)
	}
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	check("full save", &saved)
}

func TestReopenedInsertSkipsLongIdentity(t *testing.T) {
	long := storage.ID(storage.ID18("001100000000001"))
	s, store := importedServer(t, storage.FixtureObject{Name: "Account", Records: []storage.FixtureRecord{
		{ID: long, Fields: map[string]storage.Value{"Name": storage.StringValue("Imported")}},
	}})
	runAfterImport(t, s, `insert new Account(Name='Generated');`)
	if err := s.persistOrg(*s.Org); err != nil {
		t.Fatal(err)
	}
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	rows := saved.Objects["Account"].Records
	if len(rows) != 2 || rows[long].Fields["Name"].String != "Imported" || rows["001100000000002"].Fields["Name"].String != "Generated" {
		t.Fatal("insert did not preserve the import and use the next free identity")
	}
}
