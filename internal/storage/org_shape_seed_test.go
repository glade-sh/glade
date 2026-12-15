package storage

import (
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestApplyOrgShapeSeedsSchemaOnlyUser(t *testing.T) {
	for _, feature := range []string{"Sites", "Communities"} {
		t.Run(feature, func(t *testing.T) {
			org := NewOrgState()
			// Semantic analysis builds definitions without allocating record maps.
			org.Objects["User"] = ObjectState{Definition: ObjectDefinition{APIName: "User"}}
			ApplyOrgShape(&org, []string{feature})
			guest, ok := org.Objects["User"].Records[ID("005000000000G01")]
			if !ok || guest.Fields["UserType"].String != "Guest" {
				t.Fatalf("guest user = %#v, exists = %v", guest, ok)
			}
			guest.Fields["Alias"] = StringValue("custom")
			org.Objects["User"].Records[guest.ID] = guest
			ApplyOrgShape(&org, []string{feature})
			if got := org.Objects["User"].Records[guest.ID].Fields["Alias"].String; got != "custom" {
				t.Fatalf("repeated enrichment replaced existing alias: %q", got)
			}
		})
	}
}

// Organization can already be seeded before a project supplies its edition.
func TestOrganizationSeedEditionTransitions(t *testing.T) {
	base := NewOrgState()
	EnsureDeterministicPlatformData(&base)
	org := base.CloneRuntime()
	edition := func(o *OrgState) string {
		return o.Objects["Organization"].Records[ID(DefaultOrgID)].Fields["OrganizationType"].String
	}
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionEnterprise})
	if edition(&org) != "Enterprise Edition" || edition(&base) != "Developer Edition" {
		t.Fatalf("enterprise %q, base %q", edition(&org), edition(&base))
	}
	if err := ApplyFixture(&base, Fixture{Org: FixtureOrg{Features: []string{project.StandardFieldEditionEnterprise}}}); err != nil {
		t.Fatal(err)
	}
	if got := edition(&base); got != "Enterprise Edition" {
		t.Fatalf("fixture edition = %q", got)
	}
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
	if edition(&org) != "Developer Edition" {
		t.Fatalf("restored edition = %q", edition(&org))
	}
	state := org.Objects["Organization"]
	record := state.Records[ID(DefaultOrgID)].Clone()
	record.Fields["OrganizationType"] = StringValue("Configured Edition")
	state.PutRecord(record.ID, record)
	org.Objects["Organization"] = state
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionEnterprise})
	if edition(&org) != "Configured Edition" {
		t.Fatalf("configured edition = %q", edition(&org))
	}
}

func TestSQLiteLoadsEnterpriseOrganizationSeed(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	org.Features = []string{project.StandardFieldEditionEnterprise}
	store, err := OpenSQLite(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for _, shape := range []string{"stored profile", "legacy overlay", "legacy currency flag", "fixture"} {
		org := org.Clone()
		want := "Enterprise Edition"
		switch shape {
		case "legacy overlay", "legacy currency flag":
			object := org.Objects["Organization"]
			EnsureStandardObjectFieldsForFeatures(&object.Definition, org.Features)
			if shape == "legacy currency flag" {
				object.Definition.Fields["IsMultiCurrencyEnabled"] = Field{APIName: "IsMultiCurrencyEnabled", Type: FieldBoolean}
				row := object.Records[ID(DefaultOrgID)].Clone()
				row.Fields["IsMultiCurrencyEnabled"] = BooleanValue(true)
				object.PutRecord(row.ID, row)
			}
			org.Objects["Organization"] = object
			org.Features = nil
		case "fixture":
			// A fixture imported before the first seed and an old database
			// without default provenance can hold the same stored fields.
			seed := org.Objects["Organization"].Records[ID(DefaultOrgID)]
			rows := []FixtureRecord{{ID: seed.ID, Fields: seed.Fields}}
			org = NewOrgState()
			ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionEnterprise})
			if err := ApplyFixture(&org, Fixture{Objects: []FixtureObject{{Name: "Organization", Records: rows}}}); err != nil {
				t.Fatal(err)
			}
			want = "Developer Edition"
			EnsureDeterministicPlatformData(&org)
			if got := org.Objects["Organization"].Records[seed.ID].Fields["OrganizationType"].String; got != want {
				t.Errorf("reseeded fixture: got %q, want %q", got, want)
			}
		}
		for _, load := range []func() (OrgState, error){store.Load, store.LoadForSave} {
			if err := store.Save(org); err != nil {
				t.Fatal(err)
			}
			loaded, err := load()
			if err != nil {
				t.Fatal(err)
			}
			if got := loaded.Objects["Organization"].Records[ID(DefaultOrgID)].Fields["OrganizationType"].String; got != want {
				t.Errorf("%s: loaded edition %q, want %q", shape, got, want)
			}
			updated := loaded.Clone()
			object := updated.Objects["Organization"]
			seed := object.Records[ID(DefaultOrgID)].Clone()
			seed.Fields["Name"] = StringValue("Updated")
			object.PutRecord(seed.ID, seed)
			updated.Objects["Organization"] = object
			if err := store.SaveDelta(loaded, updated); err != nil {
				t.Fatalf("%s: update loaded seed: %v", shape, err)
			}
			if shape == "legacy currency flag" {
				saved, err := store.Load()
				if err != nil || !saved.HasFeature("MultiCurrency") || organizationDefinitionHoldsFeatureFlags(&saved) || saved.Objects["Organization"].Records[seed.ID].Fields["Name"].String != "Updated" {
					t.Fatalf("renamed Organization did not retain its loaded name and currency profile: %v", err)
				}
			}
		}
	}
}
