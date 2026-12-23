package storage

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// The enhanced Commerce captures distinguish omitted, enabled and disabled
// Orders settings. The combined fields replay also distinguishes Quotes-only
// from Orders-and-Quotes at API 62 and 67.
func TestOrderSettingOwnership(t *testing.T) {
	for _, source := range []string{"project", "org", "fixture"} {
		t.Run(source, func(t *testing.T) {
			org := NewOrgState()
			if source == "org" {
				ApplyOrgShape(&org, []string{"ordersenabled"})
			}
			ApplyProjectOrgShape(&org, []string{"OrdersEnabled"})
			if source == "fixture" {
				if err := ApplyFixture(&org, Fixture{Org: FixtureOrg{Features: []string{"ordersenabled"}}}); err != nil {
					t.Fatal(err)
				}
			}
			for _, projectFeatures := range [][]string{{"OrdersEnabled"}, {"__glade_orders_disabled"}, nil} {
				ApplyProjectOrgShape(&org, projectFeatures)
				want := !slices.Contains(projectFeatures, "__glade_orders_disabled") && (source != "project" || len(projectFeatures) != 0)
				if got := org.HasFeatureReadOnly("OrdersEnabled"); got != want {
					t.Errorf("%v: OrdersEnabled=%t, want %t (%v)", projectFeatures, got, want, org.Features)
				}
				exported := FixtureFromOrg(org)
				wantExport := source != "project"
				if got := slices.Contains(exported.Org.Features, "OrdersEnabled"); got != wantExport ||
					slices.Contains(exported.Org.Features, "__glade_orders_disabled") {
					t.Errorf("%v: export %v, independent OrdersEnabled=%t", projectFeatures, exported.Org.Features, wantExport)
				}
			}
		})
	}
}

func TestProjectShapeReplacesOrderSetting(t *testing.T) {
	org := NewOrgState()
	targets := map[string]string{"Order": "QuoteId", "OrderItem": "QuoteLineItemId"}
	for object := range targets {
		EnsureStandardObject(&org, object)
		EnsureChangeEventObject(&org, ChangeEventAPIName(object))
	}
	// standard_field_policy_combinations/org.tsv, API 62 and 67 named
	// quotes-only and quotes-and-orders rows.
	for _, features := range [][]string{
		{"Quotes"}, {"Quotes", "OrdersEnabled"}, {"Quotes", "__glade_orders_disabled"},
		{"Quotes", "OrdersEnabled"}, {"OrdersEnabled", "__glade_quotes_disabled", project.UnspecifiedStandardFieldShape},
		{"Quotes", "OrdersEnabled"}, {"Quotes"},
	} {
		ApplyProjectOrgShape(&org, append([]string{project.StandardFieldEditionDeveloper}, features...))
		for object, field := range targets {
			want := slices.Contains(features, "OrdersEnabled") && slices.Contains(features, "Quotes")
			for _, name := range []string{object, ChangeEventAPIName(object)} {
				_, present := ResolveFieldName(org.Objects[name].Definition, "", field)
				if present != want {
					t.Errorf("%v: %s.%s present=%t, want %t", features, name, field, present, want)
				}
			}
		}
	}
}
