package storage

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// Declared shapes use org_object_availability/org.tsv:2-13 and
// standard_describe_profiles/P10/{,license-only/}org.tsv. Unspecified shapes
// preserve the source-only surface; they make no additional native claim.
func TestOrgObjectAvailabilityShapeCertainty(t *testing.T) {
	for _, row := range []struct {
		name     string
		features []string
		commerce bool
		quotes   bool
	}{
		{"unspecified", []string{project.UnspecifiedStandardFieldShape}, true, true},
		{"unspecified-additive", []string{project.UnspecifiedStandardFieldShape, "MultiCurrency"}, true, true},
		{"plain", nil, false, false},
		{"license-only", []string{"B2BCommerce", "Communities"}, false, false},
		{"commerce-enabled", []string{"B2BCommerce", "Communities", "CommerceEnabled"}, true, false},
		{"order-management", []string{"OrderManagement"}, true, false},
		{"quotes", []string{"Quotes"}, false, true},
	} {
		t.Run(row.name, func(t *testing.T) {
			org := NewOrgState()
			for _, object := range []string{"WebStore", "Quote", "QuoteLineItem"} {
				EnsureStandardObject(&org, object)
			}
			ApplyProjectOrgShape(&org, row.features)
			for _, object := range []string{"WebStore", "Quote", "QuoteLineItem"} {
				want := row.quotes
				if object == "WebStore" {
					want = row.commerce
				}
				if got := org.AllowsStandardObject(object); got != want {
					t.Errorf("%s availability=%t, want %t", object, got, want)
				}
				if _, got := org.Objects[object]; got != want {
					t.Errorf("%s retained=%t, want %t", object, got, want)
				}
			}
		})
	}
}

func TestOrgObjectAvailabilityShapeCertaintyTransitions(t *testing.T) {
	org := NewOrgState()
	for _, features := range [][]string{nil, {project.UnspecifiedStandardFieldShape}, nil} {
		ApplyProjectOrgShape(&org, features)
		want := len(features) != 0
		for _, object := range []string{"WebStore", "Quote", "QuoteLineItem"} {
			if _, got := org.Objects[object]; got != want {
				t.Errorf("%s retained=%t, want %t after shape %v", object, got, want, features)
			}
		}
	}
}

func TestBusinessLicenseApplicationRefreshPrunesCatalogDefinition(t *testing.T) {
	const object = "BusinessLicenseApplication"
	features := []string{"HealthCloudAddOn"}
	for _, name := range []string{"catalog", "already shaped"} {
		t.Run(name, func(t *testing.T) {
			org := NewOrgState()
			if name == "already shaped" {
				ApplyProjectOrgShape(&org, features)
			}
			EnsureStandardObject(&org, object)
			ApplyProjectOrgShape(&org, features)
			if org.AllowsStandardObject(object) {
				t.Fatalf("feature gate admits %s without PublicSectorAccess", object)
			}
			if _, exists := org.Objects[object]; exists {
				t.Fatalf("shape retained an unmodified %s definition", object)
			}
		})
	}
}

func TestBusinessLicenseApplicationCatalogSurvivesUnrelatedFeatureRefresh(t *testing.T) {
	const name = "BusinessLicenseApplication"
	org := NewOrgState()
	EnsureStandardObject(&org, name)
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "EnableSetPasswordInApi"})
	data, err := json.Marshal(org)
	if err != nil {
		t.Fatal(err)
	}
	var snapshot OrgState
	if err := json.Unmarshal(data, &snapshot); err != nil {
		t.Fatal(err)
	}
	// Guard the physical catalog inventory on unrelated feature profiles.
	if _, exists := snapshot.Objects[name]; !exists {
		t.Fatal("unrelated feature refresh discarded catalog schema")
	}
	if snapshot.AllowsStandardObject(name) {
		t.Fatal("retaining physical schema made the object available")
	}
}

func TestBusinessLicenseApplicationInstalledSchemaSurvivesSnapshot(t *testing.T) {
	const name = "BusinessLicenseApplication"
	for _, kind := range []string{"catalog only", "catalog-equivalent project declaration", "mixed-case project declaration", "legacy project field", "mixed-case legacy project field"} {
		t.Run(kind, func(t *testing.T) {
			org := NewOrgState()
			EnsureStandardObject(&org, name)
			object := org.Objects[name]
			switch kind {
			case "catalog-equivalent project declaration":
				org.Objects[name] = ProjectObjectState(object.Definition)
			case "mixed-case project declaration":
				object.Definition.APIName = "businesslicenseapplication"
				org.Objects[name] = ProjectObjectState(object.Definition)
			case "legacy project field", "mixed-case legacy project field":
				object.Definition = object.Definition.Clone()
				object.Definition.Fields["ProjectNote__c"] = Field{APIName: "ProjectNote__c", Type: FieldString}
				if kind == "mixed-case legacy project field" {
					// Older releases saved the definition under its source spelling.
					delete(org.Objects, name)
					object.Definition.APIName = "businesslicenseapplication"
				}
				org.Objects[object.Definition.APIName] = object
			}
			data, err := json.Marshal(org)
			if err != nil {
				t.Fatal(err)
			}
			var restored OrgState
			if err := json.Unmarshal(data, &restored); err != nil {
				t.Fatal(err)
			}
			ApplyProjectOrgShape(&restored, []string{"HealthCloudAddOn"})
			if want, got := kind != "catalog only", restored.AllowsStandardObject(name); got != want {
				t.Fatalf("restored object availability = %t, want %t", got, want)
			}
			if strings.HasSuffix(kind, "legacy project field") && restored.Objects[name].Definition.Fields["ProjectNote__c"].Type != FieldString {
				t.Fatal("restored project schema lost its field")
			}
			for _, spelling := range []string{name, "businesslicenseapplication"} {
				if got, ok := ResolveObjectName(restored, spelling); kind != "catalog only" && (!ok || got != name) {
					t.Fatalf("restored lookup of %s = %q, want %s", spelling, got, name)
				}
			}
			for key := range restored.Objects {
				if key != name && strings.EqualFold(key, name) {
					t.Fatalf("restored org keeps a second key %s", key)
				}
			}
		})
	}
}

func TestBusinessLicenseApplicationShapeRefreshPreservesOccupiedIDSequence(t *testing.T) {
	const name = "BusinessLicenseApplication"
	org := NewOrgState()
	EnsureStandardObject(&org, name)
	object := org.Objects[name]
	object.OccupiedIDSequence = 42
	org.Objects[name] = object

	ApplyProjectOrgShape(&org, []string{"HealthCloudAddOn"})
	if got := org.Objects[name].OccupiedIDSequence; got != 42 {
		t.Fatalf("saved occupied ID sequence = %d, want 42", got)
	}
	if org.AllowsStandardObject(name) {
		t.Fatal("saved allocation state made the object available")
	}
}

func TestBusinessLicenseApplicationMultiCurrencyHydrationOrder(t *testing.T) {
	const name = "BusinessLicenseApplication"
	features := []string{"HealthCloudAddOn", "MultiCurrency"}
	fixture := Fixture{Objects: []FixtureObject{{Name: name, Records: []FixtureRecord{{ID: "0f0000000000001"}}}}}
	for _, when := range []string{"before shape", "after shape"} {
		t.Run(when, func(t *testing.T) {
			org := NewOrgState()
			if when == "after shape" {
				ApplyProjectOrgShape(&org, features)
			}
			if err := ApplyFixture(&org, fixture); err != nil {
				t.Fatal(err)
			}
			if when == "before shape" {
				ApplyProjectOrgShape(&org, features)
			}
			if got := len(org.Objects[name].Records); got != 1 {
				t.Fatalf("hydrated application has %d records, want 1", got)
			}
			if org.AllowsStandardObject(name) {
				t.Fatal("the currency overlay or its absence made the application available")
			}
		})
	}
}

func TestBusinessLicenseApplicationAttachedRulesDoNotInstallSchema(t *testing.T) {
	const name = "BusinessLicenseApplication"
	for _, tc := range []struct {
		name   string
		attach func(*ObjectDefinition)
	}{
		{"duplicate", func(d *ObjectDefinition) { d.DuplicateRules = []DuplicateRule{{}} }},
		{"workflow", func(d *ObjectDefinition) { d.WorkflowRules = []WorkflowRule{{}} }},
		{"owner sharing", func(d *ObjectDefinition) { d.OwnerSharingRules = []OwnerSharingRule{{}} }},
		{"criteria sharing", func(d *ObjectDefinition) { d.CriteriaSharingRules = []CriteriaSharingRule{{}} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := NewOrgState()
			EnsureStandardObject(&org, name)
			object := org.Objects[name]
			tc.attach(&object.Definition)
			org.Objects[name] = object

			ApplyProjectOrgShape(&org, []string{"HealthCloudAddOn"})
			if org.AllowsStandardObject(name) {
				t.Fatal("attached rule made the application available")
			}
			carrier, exists := org.Objects[name]
			if !exists || len(carrier.Definition.DuplicateRules)+len(carrier.Definition.WorkflowRules)+
				len(carrier.Definition.OwnerSharingRules)+len(carrier.Definition.CriteriaSharingRules) != 1 {
				t.Fatal("shape refresh discarded the attached rule")
			}
		})
	}
}

func TestBusinessLicenseApplicationLazySpreadKeepsInstalledSchema(t *testing.T) {
	const name = "BusinessLicenseApplication"
	const installed = "businesslicenseapplication"
	for _, sourceBacked := range []bool{false, true} {
		label := "lazy"
		if sourceBacked {
			label = "source backed"
		}
		t.Run(label, func(t *testing.T) {
			org := NewOrgState()
			application := ProjectObjectState(ObjectDefinition{
				APIName: installed,
				Fields:  map[string]Field{"ProjectNote__c": {APIName: "ProjectNote__c", Type: FieldString}},
			})
			org.Objects[application.Definition.APIName] = application
			if sourceBacked {
				org.EnableStandardSpreadSource()
			} else {
				org.lazyStandardSpread = true
			}
			ApplyProjectOrgShape(&org, []string{"PublicSectorAccess"})
			if _, owed := LazyStandardObjectName(&org, name); owed {
				t.Error("lazy spread still owes the installed application")
			}
			for _, spelling := range []string{name, installed} {
				if got, ok := ResolveObjectName(org, spelling); !ok || got != name {
					t.Errorf("lazy lookup of %s = %q, want %s", spelling, got, name)
				}
			}
			if _, exists := org.Objects[installed]; exists {
				t.Fatal("the installed application has a second key")
			}
			if org.Objects[name].Definition.Fields["ProjectNote__c"].Type != FieldString {
				t.Fatal("lazy lookup replaced the installed application with catalog schema")
			}
		})
	}
}
