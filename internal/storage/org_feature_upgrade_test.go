package storage

import (
	"encoding/json"
	"runtime/debug"
	"slices"
	"sync"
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

func TestLegacyInstallPreservesOrganizationOnDataReset(t *testing.T) {
	org := legacyFeatureSpread(standardSpreadShaped, "")
	row := Record{ID: ID(DefaultOrgID), Object: "organization", Fields: map[string]Value{"Name": StringValue("West Coast")}}
	org.Objects[row.Object] = ObjectState{
		Definition: ObjectDefinition{APIName: row.Object},
		Records:    map[ID]Record{row.ID: row},
	}
	if _, ok := EnsureLazyStandardObject(&org, "Opportunity"); !ok {
		t.Fatal("Opportunity was not installed")
	}
	ResetNonPlatformData(&org)
	if got := org.Objects["Organization"].Records[row.ID].Fields["Name"].String; got != "West Coast" {
		t.Errorf("saved Organization name after data reset = %q, want West Coast", got)
	}
}

func TestLegacyFixtureRecoversOrganizationCurrencyMarker(t *testing.T) {
	org := legacyFeatureSpread(standardSpreadShaped, "")
	org.Features = []string{}
	org.Objects["organization"] = ObjectState{Definition: ObjectDefinition{
		APIName:  "organization",
		Metadata: map[string]string{standardFieldsOverlayMarker: "MultiCurrency"},
	}}
	fixture := NewFixture()
	fixture.Objects = []FixtureObject{{Name: "Office__c", Records: []FixtureRecord{{ID: "a00000000000001"}}}}
	if err := ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	if got := FixtureFromOrg(org).Org.Features; !slices.Equal(got, []string{"MultiCurrency"}) {
		t.Errorf("exported features = %v, want [MultiCurrency]", got)
	}
	name, ok := EnsureLazyStandardObject(&org, "Opportunity")
	if _, present := ResolveFieldName(org.Objects[name].Definition, "", "CurrencyIsoCode"); !ok || !present {
		t.Error("import lost Opportunity.CurrencyIsoCode")
	}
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

func TestLegacySpreadFixtureRetainsCurrency(t *testing.T) {
	for _, phase := range []string{standardSpreadPlain, standardSpreadShaped} {
		t.Run(phase+"/Contact install", func(t *testing.T) {
			org := legacyFeatureSpread(phase, "MultiCurrency")
			ensureRecordTypeObject(&org)
			if _, installed := EnsureLazyStandardObject(&org, "Contact"); !installed {
				t.Fatal("Contact was not installed")
			}
			if got := FixtureFromOrg(org).Org.Features; !slices.Equal(got, []string{"MultiCurrency"}) {
				t.Errorf("exported features = %v, want [MultiCurrency]", got)
			}
		})
		t.Run(phase+"/query copy", func(t *testing.T) {
			org := legacyFeatureSpread(phase, "")
			row := Record{ID: ID(DefaultOrgID), Object: "organization", Fields: map[string]Value{
				"IsMultiCurrencyEnabled": BooleanValue(true),
			}}
			org.Objects[row.Object] = ObjectState{
				Definition: ObjectDefinition{APIName: row.Object},
				Records:    map[ID]Record{row.ID: row},
			}
			if queryOrg := org; !queryOrg.HasFeature("MultiCurrency") {
				t.Fatal("query lost MultiCurrency")
			}
			restored := NewOrgState()
			if err := ApplyFixture(&restored, FixtureFromOrg(org)); err != nil {
				t.Fatal(err)
			}
			if !restored.HasFeature("MultiCurrency") {
				t.Error("fixture lost MultiCurrency after the query")
			}
		})
	}
}

func TestPlainSpreadNameLookupPreservesStoredCurrency(t *testing.T) {
	// internal/apextest/testdata/conformance/org_feature_settings/org.tsv:8
	// API 67.0 exposes MultiCurrency on the currency_on shape.
	org := legacyFeatureSpread(standardSpreadPlain, "")
	row := Record{ID: ID(DefaultOrgID), Object: "organization", Fields: map[string]Value{
		"IsMultiCurrencyEnabled": BooleanValue(true),
	}}
	org.Objects[row.Object] = ObjectState{
		Definition: ObjectDefinition{APIName: row.Object},
		Records:    map[ID]Record{row.ID: row},
	}

	if name, ok := ResolveVisibleObjectName(org, "User"); !ok || name != "User" {
		t.Fatalf("User lookup = %q, %t", name, ok)
	}
	if !org.HasFeatureReadOnly("MultiCurrency") {
		t.Fatal("looking up User hid the owner's saved MultiCurrency flag")
	}
	key, ok := ResolveObjectName(org, "Organization")
	if _, found := org.Objects[key].Records[row.ID]; !ok || !found {
		t.Fatal("Organization lookup hid the stored row")
	}
}

func TestHasFeatureOnCopyPreservesStoredFlag(t *testing.T) {
	// internal/apextest/testdata/conformance/org_feature_settings/org.tsv:8
	org := legacyCurrencyOrg(t)
	query := org
	if !query.HasFeature("MultiCurrency") {
		t.Fatal("query lost the saved MultiCurrency capability")
	}
	record := org.Objects["Organization"].Records[ID(org.OrgID)]
	if flag, ok := record.GetField("IsMultiCurrencyEnabled"); !ok || !flag.Boolean {
		t.Fatal("query cleared the owner's saved MultiCurrency flag")
	}
	if !org.HasFeatureReadOnly("MultiCurrency") {
		t.Fatal("owner lost the currency capability after a query")
	}
}

func TestConcurrentSpreadNameLookupsPreserveObjectMap(t *testing.T) {
	for _, profile := range []string{"legacy", "stored"} {
		t.Run(profile, func(t *testing.T) {
			org := legacyFeatureSpread(standardSpreadPlain, "MultiCurrency")
			if profile == "stored" {
				org.Features = []string{"MultiCurrency"}
			}
			// All lookups share one caller map, including competing installs of User.
			caller := org.CloneObjectsShallow(0)
			names := []string{"User", "Organization", "User", "Account"}
			var ready, readers sync.WaitGroup
			ready.Add(len(names))
			for _, name := range names {
				readers.Go(func() {
					ready.Done()
					ready.Wait()
					for range 8 {
						if got, ok := ResolveObjectName(caller, name); !ok || got != name {
							t.Errorf("lookup of %s = %q, %t", name, got, ok)
						}
					}
				})
			}
			readers.Wait()
			for _, name := range []string{"Account", "Organization", "User"} {
				if object, ok := caller.Objects[name]; !ok || object.Definition.APIName != name {
					t.Errorf("caller lost the definition for %s", name)
				}
			}
			if len(caller.Objects) != 3 || !caller.HasFeatureReadOnly("MultiCurrency") {
				t.Error("concurrent installs changed the inventory or the feature profile")
			}
			if len(org.Objects) != 1 {
				t.Error("readers installed objects in the owner's map")
			}
		})
	}
}

func TestVisibleSpreadLookupKeepsDeniedObjectCold(t *testing.T) {
	// internal/apextest/testdata/conformance/org_network_setting/org.tsv:7
	org := legacyFeatureSpread(standardSpreadShaped, "Communities")
	org.StandardSpreadCapturedPlain = true
	if name, ok := ResolveVisibleObjectName(org, "Network"); ok {
		t.Fatalf("Network resolved without NetworksEnabled as %q", name)
	}
	if len(org.Objects) != 1 || org.Features != nil {
		t.Error("checking a hidden name initialized the legacy org")
	}
}

// A legacy Organization definition can keep a flag field after every row has
// dropped it. Repairing that definition must stay on the value receiving the
// profile, never leak into another copy sharing the Objects map.
func TestLegacyOrganizationDefinitionRepairStaysOnReceivingCopy(t *testing.T) {
	org := legacyCurrencyOrg(t)
	object := org.Objects["Organization"]
	for id, record := range object.Records {
		delete(record.Fields, "IsMultiCurrencyEnabled")
		object.Records[id] = record
	}
	org.Objects["Organization"] = object
	if organizationRecordsHoldFeatureFlags(&org) {
		t.Fatal("fixture still holds a flag on a row")
	}
	copyOrg := org
	copyOrg.ensureFeatureProfile()
	if _, exists := ResolveFieldName(copyOrg.Objects["Organization"].Definition, "", "IsMultiCurrencyEnabled"); exists {
		t.Fatal("receiving copy kept the legacy flag in schema")
	}
	if _, exists := ResolveFieldName(org.Objects["Organization"].Definition, "", "IsMultiCurrencyEnabled"); !exists {
		t.Fatal("definition repair leaked into the other copy")
	}
}
