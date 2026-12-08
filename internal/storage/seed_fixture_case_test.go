package storage

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSeedFixtureFieldCaseSQLite(t *testing.T) {
	const supplied = "fixture@example.invalid"
	for _, tc := range []struct {
		name          string
		fields        map[string]Value
		explicitNulls []string
		conflict      bool
	}{
		{
			name:   "single alias",
			fields: map[string]Value{"username": StringValue(supplied)},
		},
		{
			name:   "equivalent aliases",
			fields: map[string]Value{"username": StringValue(supplied), "USERNAME": StringValue(supplied)},
		},
		{
			name:     "conflicting aliases",
			fields:   map[string]Value{"username": StringValue(supplied), "USERNAME": StringValue("different@example.invalid")},
			conflict: true,
		},
		{
			name:     "conflicting canonical and alias",
			fields:   map[string]Value{"Username": StringValue(supplied), "username": StringValue("different@example.invalid")},
			conflict: true,
		},
		{
			name:          "conflicting aliases with null overrides",
			fields:        map[string]Value{"Username": StringValue(supplied), "username": StringValue("different@example.invalid")},
			explicitNulls: []string{"Username", "username"},
			conflict:      true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := NewOrgState()
			EnsureDeterministicPlatformData(&org)
			fixture := NewFixture()
			fixture.Objects = []FixtureObject{{Name: "User", Records: []FixtureRecord{{
				ID:            DefaultUserID,
				Fields:        tc.fields,
				ExplicitNulls: tc.explicitNulls,
			}}}}
			err := ApplyFixture(&org, fixture)
			if tc.conflict {
				if err == nil || !strings.Contains(err.Error(), "conflicting") || !strings.Contains(err.Error(), "Username") {
					t.Fatalf("want conflict for User.Username, got %v", err)
				}
				if got := org.Objects["User"].Records[DefaultUserID].Fields["Username"].String; got != "system@example.invalid" {
					t.Fatalf("failed fixture replaced the user: %q", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			reloaded := saveAndReloadSeedFixture(t, org)
			record := reloaded.Objects["User"].Records[DefaultUserID]
			if got := record.Fields["Username"].String; got != supplied {
				t.Errorf("canonical Username = %q, want %q", got, supplied)
			}
			for name := range record.Fields {
				if name != "Username" && strings.EqualFold(name, "Username") {
					t.Errorf("unexpected alias key %q after reload", name)
				}
			}
		})
	}
}

func TestSeedFixtureFieldCaseDifferential(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	fixture := NewFixture()
	fixture.Objects = []FixtureObject{{Name: "User", Records: []FixtureRecord{{
		ID: DefaultUserID,
		Fields: map[string]Value{
			"username": StringValue("fixture@example.invalid"),
			"LastName": StringValue("Fixture"),
		},
	}}}}
	if err := ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	reloaded := saveAndReloadSeedFixture(t, org)
	fields := reloaded.Objects["User"].Records[DefaultUserID].Fields
	if fields["Username"].String != "fixture@example.invalid" || fields["LastName"].String != "Fixture" {
		t.Fatalf("seed lost supplied fields: %v", fields)
	}
	if _, exists := fields["username"]; exists {
		t.Fatal("stored both canonical and lowercase keys for the same field")
	}
}

func TestSeedFixtureExplicitNullOverridesFieldRegardlessOfCase(t *testing.T) {
	const contact ID = "003000000000001AAA"
	for _, field := range []string{"AccountId", "accountid"} {
		t.Run(field, func(t *testing.T) {
			org := NewOrgState()
			fixture := NewFixture()
			fixture.Objects = []FixtureObject{{Name: "Contact", Records: []FixtureRecord{{
				ID:            contact,
				Fields:        map[string]Value{"AccountId": IDValue("001000000000001AAA")},
				ExplicitNulls: []string{field},
			}}}}
			if err := ApplyFixture(&org, fixture); err != nil {
				t.Fatal(err)
			}
			record := saveAndReloadSeedFixture(t, org).Objects["Contact"].Records[contact]
			if !record.ExplicitNulls["AccountId"] {
				t.Fatal("expected a canonical explicit null for AccountId")
			}
			if _, present := record.GetField("AccountId"); present {
				t.Fatal("explicit null did not clear the literal AccountId")
			}
		})
	}
}

func TestSeedFixtureFieldRefOverridesFieldRegardlessOfCase(t *testing.T) {
	const original ID = "001000000000001AAA"
	const replacement ID = "001000000000002AAA"
	const contact ID = "003000000000001AAA"
	for _, tc := range []struct {
		name     string
		refs     map[string]string
		nulls    []string
		conflict bool
	}{
		{name: "canonical ref", refs: map[string]string{"AccountId": "replacement"}},
		{name: "lowercase ref", refs: map[string]string{"accountid": "replacement"}},
		{name: "equivalent refs", refs: map[string]string{"AccountId": "replacement", "accountid": "replacement"}},
		{name: "conflicting refs", refs: map[string]string{"AccountId": "original", "accountid": "replacement"}, conflict: true},
		{name: "lowercase null", refs: map[string]string{"AccountId": "replacement"}, nulls: []string{"accountid"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := NewOrgState()
			fixture := NewFixture()
			fixture.Objects = []FixtureObject{
				{Name: "Account", Records: []FixtureRecord{
					{ID: original, Alias: "original"},
					{ID: replacement, Alias: "replacement"},
				}},
				{Name: "Contact", Records: []FixtureRecord{{
					ID: contact, Fields: map[string]Value{"AccountId": IDValue(original)},
					FieldRefs: tc.refs, ExplicitNulls: tc.nulls,
				}}},
			}
			err := ApplyFixture(&org, fixture)
			if tc.conflict {
				if err == nil || !strings.Contains(err.Error(), "conflicting values for AccountId") {
					t.Fatalf("expected conflicting references, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			record := org.Objects["Contact"].Records[contact]
			if record.Fields["AccountId"].ID != replacement || record.HasExplicitNull("AccountId") {
				t.Fatalf("expected the canonical replacement reference: %+v", record)
			}
		})
	}
}

func TestSeedFixtureNamespacedFieldRefConflicts(t *testing.T) {
	const first ID = "001000000000001AAA"
	const second ID = "001000000000002AAA"
	const fieldName = "pkg__Parent__c"
	for _, tc := range []struct {
		name     string
		alias    string
		conflict bool
	}{
		{name: "distinct parents", alias: "second", conflict: true},
		{name: "same parent", alias: "Account.first"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := NewOrgState()
			org.Objects["Child__c"] = ObjectState{
				Definition: ObjectDefinition{
					APIName: "Child__c", KeyPrefix: "a01",
					Fields: map[string]Field{
						fieldName: {APIName: fieldName, Type: FieldReference, ReferenceTo: []string{"Account"}},
					},
				},
			}
			fixture := NewFixture()
			fixture.Org.Namespace = "pkg"
			fixture.Objects = []FixtureObject{
				{Name: "Account", Records: []FixtureRecord{
					{ID: first, Alias: "first"},
					{ID: second, Alias: "second"},
				}},
				{Name: "Child__c", Records: []FixtureRecord{{
					FieldRefs: map[string]string{"Parent__c": "first", "parent__c": tc.alias},
				}}},
			}

			err := ApplyFixture(&org, fixture)
			children := org.Objects["Child__c"].Records
			if tc.conflict {
				if err == nil {
					for _, child := range children {
						if child.Fields[fieldName].ID == second {
							t.Fatal("conflicting references imported the child with the second Account")
						}
					}
					t.Fatal("conflicting references were accepted")
				}
				if !strings.Contains(err.Error(), "conflicting values for "+fieldName) {
					t.Fatal("expected a conflict on the canonical parent field")
				}
				if len(children) != 0 {
					t.Fatal("conflicting references imported a child")
				}
				return
			}
			if err != nil || len(children) != 1 {
				t.Fatal("equivalent references should import one child")
			}
			for _, child := range children {
				if len(child.Fields) != 1 || child.Fields[fieldName].ID != first {
					t.Fatal("expected a single canonical parent reference")
				}
			}
		})
	}
}

func saveAndReloadSeedFixture(t *testing.T, org OrgState) OrgState {
	t.Helper()
	EnsureDeterministicPlatformData(&org)
	store, err := OpenSQLite(filepath.Join(t.TempDir(), "org.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	reloaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	EnsureDeterministicPlatformData(&reloaded)
	return reloaded
}
