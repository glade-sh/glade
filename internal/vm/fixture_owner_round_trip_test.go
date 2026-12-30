package vm

import (
	"bytes"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A record that a save created keeps its owner through an export and a load, so
// private sharing still hides it. A fixture without an owner stays readable.
func TestExportKeepsTheOwnerOfASavedRecord(t *testing.T) {
	const owner, other = storage.ID("005000000000101"), storage.ID("005000000000102")
	prepare := func(org *storage.OrgState) {
		for _, name := range []string{"Account", "User"} {
			storage.EnsureStandardObject(org, name)
		}
		accounts := org.Objects["Account"]
		accounts.Definition.SharingModel = "Private"
		org.Objects["Account"] = accounts
	}
	run := func(org *storage.OrgState, user storage.ID, source string) []string {
		t.Helper()
		program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "62.0"})
		if err != nil {
			t.Fatal(err)
		}
		machine := New(nil)
		machine.SetOrg(org)
		machine.SetCurrentUser(org.Objects["User"].Records[user])
		result, err := machine.Execute(program)
		if err != nil {
			t.Fatal(err)
		}
		return result.Debug
	}
	saved := storage.NewOrgState()
	prepare(&saved)
	for _, id := range []storage.ID{owner, other} {
		users := saved.Objects["User"]
		users.PutRecord(id, storage.Record{ID: id, Object: "User", Fields: map[string]storage.Value{"LastName": storage.StringValue(string(id))}})
		saved.Objects["User"] = users
	}
	run(&saved, owner, "insert new Account(Name = 'Saved');")

	fixture := storage.FixtureFromOrg(saved)
	for i := range fixture.Objects {
		if fixture.Objects[i].Name == "Account" {
			fixture.Objects[i].Records = append(fixture.Objects[i].Records, storage.FixtureRecord{ID: "001000000000909", Fields: map[string]storage.Value{"Name": storage.StringValue("No owner")}})
		}
	}
	var file bytes.Buffer
	if err := storage.WriteFixture(&file, fixture); err != nil {
		t.Fatal(err)
	}
	fixture, err := storage.ReadFixture(&file)
	if err != nil {
		t.Fatal(err)
	}
	loaded := storage.NewOrgState()
	prepare(&loaded)
	if err := storage.ApplyFixture(&loaded, fixture); err != nil {
		t.Fatal(err)
	}
	prepare(&loaded)
	for user, want := range map[storage.ID]string{owner: "No owner,Saved", other: "No owner"} {
		got := run(&loaded, user, "List<String> names = new List<String>(); for (Account a : [SELECT Name FROM Account WITH USER_MODE ORDER BY Name]) names.add(a.Name); System.debug(String.join(names, ','));")
		if len(got) != 1 || got[0] != want {
			t.Errorf("%s reads %q, want %q", user, got, want)
		}
	}
}
