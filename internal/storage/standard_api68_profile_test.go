package storage

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestStandardAPI68ProfileSelection(t *testing.T) {
	for _, row := range []struct {
		name     string
		features []string
		want     string
		ok       bool
	}{
		{"developer", []string{project.StandardFieldEditionDeveloper}, "P0", true},
		{"currency", []string{project.StandardFieldEditionDeveloper, "MultiCurrency"}, "P1", true},
		{"quote and order settings", []string{project.StandardFieldEditionDeveloper, "Quotes", "OrdersEnabled"}, "P5", true},
		{"legacy duplicate Orders capability", []string{project.StandardFieldEditionDeveloper, "Quotes", "OrdersEnabled", "ordersenabled"}, "P5", true},
		{"Orders alone", []string{project.StandardFieldEditionDeveloper, "OrdersEnabled"}, "", false},
		{"Orders disabled with Quotes", []string{project.StandardFieldEditionDeveloper, "__glade_orders_disabled", "Quotes"}, "", false},
		{"enterprise", []string{project.StandardFieldEditionEnterprise}, "P11", true},
		{"commerce", []string{project.StandardFieldEditionDeveloper, "B2BCommerce", "Communities", "CommerceEnabled"}, "P10", true},
		{"unspecified", []string{project.UnspecifiedStandardFieldShape}, "", false},
		{"unobserved combination", []string{project.StandardFieldEditionDeveloper, "MultiCurrency", "PersonAccounts"}, "", false},
	} {
		t.Run(row.name, func(t *testing.T) {
			got, ok := StandardAPI68DescribeProfile(row.features)
			if got != row.want || ok != row.ok {
				t.Fatalf("profile=%q ok=%t, want %q %t", got, ok, row.want, row.ok)
			}
		})
	}
}

func TestUnionDescribeSavedOrdersFeature(t *testing.T) {
	// Saved PU definitions before OrdersEnabled was recorded still describe the
	// same native profile, including its Scorecard child relationships.
	saved := append(slices.Clone(standardAPI68ProfileFeatures["PU"]), "NetworksEnabled", "OrderManagementEnabled")
	for _, row := range []struct {
		features []string
		want     string
	}{
		{saved, "PU"},
		{append(slices.Clip(saved), "OrdersEnabled"), "PU"},
		{append(slices.Clip(saved), "Uncaptured"), ""},
	} {
		if got, _ := StandardDescribeCaptureProfile(row.features); got != row.want {
			t.Errorf("profile for %v = %q, want %q", row.features, got, row.want)
		}
	}
}
