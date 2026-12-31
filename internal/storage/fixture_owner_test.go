package storage

import "testing"

// The owner that a fixture names is the owner of the record, however the
// fixture gives it, and an export names the present one.
func TestFixtureSetsTheOwnerOfARecord(t *testing.T) {
	const first, second = ID("005000000000101"), ID("005000000000102")
	org := NewOrgState()
	EnsureStandardObject(&org, "User")
	EnsureStandardObject(&org, "Account")
	fixture := Fixture{Version: FixtureVersion, Objects: []FixtureObject{
		{Name: "User", Records: []FixtureRecord{{ID: first, Alias: "first", Fields: map[string]Value{"LastName": StringValue("First")}}}},
		{Name: "Account", Records: []FixtureRecord{
			{ID: "001000000000101", Fields: map[string]Value{"Name": StringValue("id"), "OwnerId": IDValue(first)}},
			{ID: "001000000000102", Fields: map[string]Value{"Name": StringValue("text"), "ownerid": StringValue(string(first))}},
			{ID: "001000000000103", Fields: map[string]Value{"Name": StringValue("alias")}, FieldRefs: map[string]string{"OwnerId": "first"}},
			{ID: "001000000000104", Fields: map[string]Value{"Name": StringValue("none")}},
			{ID: "001000000000105", Fields: map[string]Value{"Name": StringValue("no ID"), "OwnerId": StringValue("nobody")}},
		}},
	}}
	if err := ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	accounts := org.Objects["Account"].Records
	for id, want := range map[ID]ID{"001000000000101": first, "001000000000102": first, "001000000000103": first, "001000000000104": "", "001000000000105": ""} {
		if got := accounts[id].System.OwnerID; got != want {
			t.Errorf("%s: owner %q, want %q", id, got, want)
		}
	}
	// A save sets the owner of a record without the field.
	created := accounts["001000000000104"].Clone()
	created.ID, created.System.OwnerID = "001000000000106", second
	accounts[created.ID] = created
	changed := accounts["001000000000101"]
	changed.System.OwnerID = second
	accounts["001000000000101"] = changed
	loaded := NewOrgState()
	if err := ApplyFixture(&loaded, FixtureFromOrg(org)); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[ID]ID{"001000000000101": second, "001000000000102": first, "001000000000103": first, "001000000000104": "", "001000000000106": second} {
		if got := loaded.Objects["Account"].Records[id].System.OwnerID; got != want {
			t.Errorf("after an export, %s: owner %q, want %q", id, got, want)
		}
	}
	if changed.Fields["OwnerId"].ID != first {
		t.Error("the export changed the stored record")
	}
}
