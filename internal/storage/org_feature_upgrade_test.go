package storage

import (
	"encoding/json"
	"runtime/debug"
	"slices"
	"testing"
)

func legacyCurrencyOrg(t *testing.T) OrgState {
	t.Helper()
	org := NewOrgState()
	ApplyOrgShape(&org, []string{"MultiCurrency"})
	EnsureStandardObject(&org, "Organization")
	object := org.Objects["Organization"]
	object.Definition.Fields["IsMultiCurrencyEnabled"] = Field{APIName: "IsMultiCurrencyEnabled", Type: FieldBoolean}
	object.Records[ID(org.OrgID)] = Record{ID: ID(org.OrgID), Object: "Organization", Fields: map[string]Value{"IsMultiCurrencyEnabled": BooleanValue(true)}}
	org.Objects["Organization"] = object
	for name, object := range org.Objects {
		delete(object.Definition.Metadata, standardFieldsOverlayMarker)
		org.Objects[name] = object
	}
	raw, err := json.Marshal(org)
	if err != nil {
		t.Fatal(err)
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatal(err)
	}
	delete(envelope, "features")
	raw, err = json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	var legacy OrgState
	if err := json.Unmarshal(raw, &legacy); err != nil {
		t.Fatal(err)
	}
	return legacy
}

func TestLegacyOrgFeatureProfileUpgrade(t *testing.T) {
	check := func(t *testing.T, org OrgState) {
		t.Helper()
		if value, ok := CurrencyDefaultForField(&org, "", Field{APIName: "CurrencyIsoCode", Type: FieldPicklist}); !ok || value.String != "USD" {
			t.Fatalf("legacy currency feature lost: value=%+v enabled=%t", value, ok)
		}
		if _, exists := ResolveFieldName(org.Objects["Organization"].Definition, "", "IsMultiCurrencyEnabled"); exists {
			t.Fatal("legacy Organization flag remains in schema")
		}
		for _, record := range org.Objects["Organization"].Records {
			if _, exists := record.GetField("IsMultiCurrencyEnabled"); exists {
				t.Fatal("legacy Organization flag remains in records")
			}
		}
	}
	t.Run("json", func(t *testing.T) { check(t, legacyCurrencyOrg(t)) })
	t.Run("sqlite", func(t *testing.T) {
		store, err := OpenSQLite(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		if err := store.Save(legacyCurrencyOrg(t)); err != nil {
			t.Fatal(err)
		}
		org, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		check(t, org)
	})
	t.Run("fixture", func(t *testing.T) {
		org := NewOrgState()
		if err := ApplyFixture(&org, FixtureFromOrg(legacyCurrencyOrg(t))); err != nil {
			t.Fatal(err)
		}
		check(t, org)
	})
}

func TestLegacyFeatureProfileRestoresOnSourceSpread(t *testing.T) {
	org := NewOrgState()
	org.StandardSpread = standardSpreadPlain
	org.Objects["Account"] = ObjectState{Definition: ObjectDefinition{
		APIName:  "Account",
		Metadata: map[string]string{standardFieldsOverlayMarker: "MultiCurrency"},
	}}

	// Bound the stack used if installing the missing Organization recurses.
	previousLimit := debug.SetMaxStack(8 << 20)
	defer debug.SetMaxStack(previousLimit)

	if !org.HasFeature("MultiCurrency") {
		t.Fatal("legacy overlay feature was lost")
	}
	if org.HasFeature("Chatter") {
		t.Fatal("feature absent from the legacy org was enabled")
	}
}

func legacyFeatureSpread(phase, feature string) OrgState {
	org := NewOrgState()
	org.APIVersion = "67.0"
	org.StandardSpread = phase
	org.Objects["Account"] = ObjectState{Definition: ObjectDefinition{
		APIName:  "Account",
		Metadata: map[string]string{standardFieldsOverlayMarker: feature},
	}}
	return org
}

func TestLegacySpreadLookupsLeaveOrgUntouched(t *testing.T) {
	assertUnchanged := func(t *testing.T, org OrgState) {
		t.Helper()
		if _, installed := org.Objects["Organization"]; installed {
			t.Error("lookup installed Organization")
		}
		if org.Features != nil || len(org.Objects) != 1 {
			t.Error("lookup changed the feature profile or installed object set")
		}
	}

	t.Run("Contact definition", func(t *testing.T) {
		org := legacyFeatureSpread(standardSpreadPlain, "StateAndCountryPicklist")
		StandardSpreadObjectDefinition(&org, "Contact")
		assertUnchanged(t, org)
	})
	t.Run("shaped definition", func(t *testing.T) {
		org := legacyFeatureSpread(standardSpreadShaped, "StateAndCountryPicklist")
		definition, ok := StandardSpreadObjectDefinition(&org, "Organization")
		if _, present := ResolveFieldName(definition, "", "CountryCode"); !ok || !present {
			t.Error("Organization definition did not use the legacy overlay feature")
		}
		assertUnchanged(t, org)
	})
	t.Run("shaped owed names", func(t *testing.T) {
		org := legacyFeatureSpread(standardSpreadShaped, "StateAndCountryPicklist")
		if !slices.Contains(SpreadOwedObjectNames(&org), "Organization") {
			t.Error("Organization missing from the owed names")
		}
		assertUnchanged(t, org)
	})
	t.Run("shaped owed name", func(t *testing.T) {
		org := legacyFeatureSpread(standardSpreadShaped, "StateAndCountryPicklist")
		if got, owed := LazyStandardObjectName(&org, "Organization"); got != "Organization" || !owed {
			t.Errorf("Organization owed lookup = %q, %t", got, owed)
		}
		assertUnchanged(t, org)
	})
}

func TestLegacyFixturePreservesOrganizationFieldsOnShapedSpread(t *testing.T) {
	org := NewOrgState()
	org.APIVersion = "67.0"
	org.Features = []string{}
	org.StandardSpread = standardSpreadShaped
	org.Objects["Account"] = ObjectState{Definition: ObjectDefinition{
		APIName:  "Account",
		Metadata: map[string]string{standardFieldsOverlayMarker: "StateAndCountryPicklist"},
	}}

	if err := ApplyFixture(&org, NewFixture()); err != nil {
		t.Fatal(err)
	}
	if !org.HasFeature("StateAndCountryPicklist") {
		t.Error("legacy overlay feature was lost")
	}
	organization, exists := org.Objects["Organization"]
	if !exists {
		t.Fatal("fixture import did not load Organization")
	}
	for _, field := range []string{"CountryCode", "StateCode"} {
		if _, exists := ResolveFieldName(organization.Definition, "", field); exists {
			t.Errorf("fixture import exposed Organization.%s", field)
		}
	}
}

func TestApplyOrgShapeKeepsFrozenDefinitionPrivate(t *testing.T) {
	org := NewOrgState()
	EnsureStandardObject(&org, "User")
	clone := org.CloneRuntimeFrozenDefinition()
	ApplyOrgShape(&clone, []string{"MultiCurrency"})
	if _, exists := ResolveFieldName(clone.Objects["User"].Definition, "", "DefaultCurrencyIsoCode"); !exists {
		t.Fatal("clone did not receive currency feature")
	}
	if _, exists := ResolveFieldName(org.Objects["User"].Definition, "", "DefaultCurrencyIsoCode"); exists {
		t.Fatal("feature application mutated the frozen parent definition")
	}
}
