package storage

import (
	"fmt"
	"strings"
	"testing"
)

func TestCanonicalFeatureNameIsRemembered(t *testing.T) {
	features := []string{"PersonAccounts", "personaccounts", "MultiCurrency", "FlowSites", "Communities", "ProviderFreePlatformCache", "HealthCloudUser", "healthcloud", "DocGen:5", "docgen:5", "Odd:Feature:1", ":", "", "Unknown", "EinsteinVisits "}
	for range 2 {
		for _, feature := range features {
			if got, want := rememberedFeatureName(feature), canonicalFeatureName(feature); got != want {
				t.Errorf("%q = %q, want %q", feature, got, want)
			}
		}
	}
	for i := range 2 * canonicalFeatureNamesLimit {
		feature := fmt.Sprintf("Feature%d:1", i)
		if got := rememberedFeatureName(feature); got != strings.TrimSuffix(feature, ":1") {
			t.Fatalf("%q = %q", feature, got)
		}
	}
	if count := canonicalFeatureNames.count.Load(); count > canonicalFeatureNamesLimit+8 {
		t.Errorf("%d names remembered", count)
	}
	if got := rememberedFeatureName("personACCOUNTS"); got != "PersonAccounts" {
		t.Errorf("a name behind the limit = %q", got)
	}
}

func TestObjectNameFoldingFindsWhatAScanFinds(t *testing.T) {
	org := NewOrgState()
	for _, name := range []string{"pkg__Thing__c", "PKG__Thing__c", "Account", "pkg__Part__c", "pkg__K\u212a__c"} {
		org.Objects[name] = ObjectState{Definition: ObjectDefinition{APIName: name}}
	}
	scan := func(name string) (string, bool) {
		first, found := "", false
		for candidate := range org.Objects {
			if strings.EqualFold(candidate, name) && (!found || candidate < first) {
				first, found = candidate, true
			}
		}
		return first, found
	}
	check := func() {
		t.Helper()
		for _, name := range []string{"pkg__Thing__c", "pkg__thing__c", "ACCOUNT", "account ", "pkg__PART__C", "pkg__kk__c", "none", "", "pkg__New__c", "pkg__new__C"} {
			got, found := ObjectNameFolding(org, name)
			want, exists := scan(name)
			if got != want || found != exists {
				t.Errorf("%q = %q %v, want %q %v", name, got, found, want, exists)
			}
		}
	}
	check()
	org.Objects["pkg__New__c"] = ObjectState{Definition: ObjectDefinition{APIName: "pkg__New__c"}}
	check()
}
