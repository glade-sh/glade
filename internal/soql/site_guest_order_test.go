package soql_test

import (
	"testing"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// A Site adds principals without displacing the existing setup rows.
func TestSiteGuestSetupOrder(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	first := func(query string) storage.ID {
		t.Helper()
		result, err := soql.ParseAndExecute(org, query+" LIMIT 1")
		if err != nil || len(result.Records) != 1 {
			t.Fatalf("%s: got %d records, err %v", query, len(result.Records), err)
		}
		return result.Records[0].ID
	}
	queries := []string{
		"SELECT Id FROM User",
		"SELECT Id FROM User WHERE Id != '" + string(storage.DefaultUserID) + "'",
		"SELECT Id FROM Profile",
		"SELECT Id FROM UserRole",
	}
	before := make(map[string]storage.ID)
	for _, query := range queries {
		before[query] = first(query)
	}
	check := func(stage string) {
		t.Helper()
		for _, query := range queries {
			if first(query) != before[query] {
				t.Errorf("%s changed the first row of %s", stage, query)
			}
		}
	}
	storage.ApplyOrgShape(&org, []string{"Communities"})
	check("Communities")
	storage.ApplyOrgShape(&org, []string{"Sites"})
	storage.SeedInitialProjectVisualforceSite(&org, "Shop", "Shop", "shop", true)
	check("active Site")
	storage.SeedInitialProjectVisualforceSite(&org, "Store", "Store", "store", false)
	check("second Site")

	// Explicit type and profile filters keep their existing Id order even
	// when they include other users alongside the guest.
	ordered := first("SELECT Id FROM User ORDER BY Id")
	for _, filter := range []string{
		"UserType IN ('Guest', 'Standard', 'AutomatedProcess')",
		"IsActive = true AND ProfileId != null",
		"Profile.Name != null",
	} {
		if first("SELECT Id FROM User WHERE "+filter) != ordered {
			t.Errorf("changed order for %s", filter)
		}
	}
}
