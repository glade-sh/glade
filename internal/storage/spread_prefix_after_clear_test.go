package storage

import "testing"

func prefixPlanEagerOrg() OrgState {
	org := NewOrgState()
	org.OrgID = DefaultOrgID
	EnsureStandardObjectSpread(&org)
	EnsureUniqueKeyPrefixes(&org)
	return org
}

func prefixPlanLazyOrg() OrgState {
	org := NewOrgState()
	org.OrgID = DefaultOrgID
	org.EnableStandardSpreadSource()
	EnsureUniqueKeyPrefixes(&org)
	return org
}

// Clearing the runtime schema stamp resets the validation flag. The cold
// objects keep the prefixes the unique assignment gave them, so a lookup by one
// still names the object the complete spread holds.
func TestSpreadKeyPrefixOwnerSurvivesStampClear(t *testing.T) {
	eager := prefixPlanEagerOrg()
	lazy := prefixPlanLazyOrg()
	lazy.ClearRuntimeSchemaStamp()
	checked := 0
	for name, state := range eager.Objects {
		prefix := state.Definition.KeyPrefix
		if prefix == "" || StandardKeyPrefix(name) == prefix {
			continue
		}
		if _, held := lazy.Objects[name]; held {
			continue
		}
		if got := lazy.SpreadKeyPrefixOwner(prefix); got != name {
			t.Fatalf("prefix %q after a stamp clear: lazy owner %q, eager spread holds %q", prefix, got, name)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no cold object with a reassigned prefix")
	}
}

// Objects added after the clear re-plan the prefixes. The lazy org installs
// and then completes with the prefixes the eager org holds.
func TestSpreadPrefixesAfterStampClearAndAddedObject(t *testing.T) {
	eager := prefixPlanEagerOrg()
	lazy := prefixPlanLazyOrg()
	lazy.ClearRuntimeSchemaStamp()
	// A custom object that claims a prefix a cold object holds.
	var taken string
	for name, state := range eager.Objects {
		if p := state.Definition.KeyPrefix; p != "" && StandardKeyPrefix(name) != p && taken == "" {
			if _, held := lazy.Objects[name]; !held {
				taken = p
			}
		}
	}
	add := func(org *OrgState) {
		org.Objects["Zed__c"] = ObjectState{Definition: ObjectDefinition{APIName: "Zed__c", Label: "Zed", PluralLabel: "Zeds", KeyPrefix: taken, Fields: map[string]Field{"Id": {APIName: "Id", Type: FieldID}}}}
		org.ClearRuntimeSchemaStamp()
		EnsureUniqueKeyPrefixes(org)
	}
	add(&eager)
	add(&lazy)
	MaterializeStandardObjectSpread(&lazy)
	if len(lazy.Objects) != len(eager.Objects) {
		t.Fatalf("lazy holds %d objects, eager %d", len(lazy.Objects), len(eager.Objects))
	}
	for name, state := range eager.Objects {
		if got := lazy.Objects[name].Definition.KeyPrefix; got != state.Definition.KeyPrefix {
			t.Fatalf("%s: lazy prefix %q, eager %q", name, got, state.Definition.KeyPrefix)
		}
	}
}

func TestLegacySpreadKeyPrefixOwnerKeepsPlansSeparate(t *testing.T) {
	for _, legacyFirst := range []bool{true, false} {
		name := "empty profile first"
		if legacyFirst {
			name = "legacy profile first"
		}
		t.Run(name, func(t *testing.T) {
			legacy := legacyFeatureSpread(standardSpreadShaped, "Quotes")
			disabled := NewOrgState()
			disabled.StandardSpread = standardSpreadShaped
			disabled.Features = []string{}
			// Keep the memo seed the same so the feature profile distinguishes
			// the plans.
			seed := map[string]string{"Organization": "00D"}
			legacy.spreadPrefixSeed = seed
			disabled.spreadPrefixSeed = seed
			legacy.keyPrefixesValidated = true
			disabled.keyPrefixesValidated = true

			checkOrganization := func(org *OrgState) {
				t.Helper()
				if got := org.SpreadKeyPrefixOwner("00D"); got != "Organization" {
					t.Errorf("00D owner = %q, want Organization", got)
				}
				if _, installed := org.Objects["Organization"]; installed {
					t.Error("prefix lookup installed Organization")
				}
			}
			if legacyFirst {
				checkOrganization(&legacy)
				checkOrganization(&disabled)
			} else {
				checkOrganization(&disabled)
				checkOrganization(&legacy)
			}

			prefix := StandardKeyPrefix("Quote")
			if got := legacy.SpreadKeyPrefixOwner(prefix); got != "Quote" {
				t.Errorf("legacy quote prefix owner = %q, want Quote", got)
			}
			if _, exists := spreadKeyPrefixPlan(&disabled)["Quote"]; exists {
				t.Error("disabled org's prefix plan contains the legacy org's Quote")
			}
		})
	}
}
