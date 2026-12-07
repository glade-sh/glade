package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestL1OpportunityProductsNativeConformance(t *testing.T) {
	runL1CommerceCases(t, "l1_opportunity_products", func(org *storage.OrgState) {
		seedL1Record(org, "Pricebook2", "01s000000000001", map[string]storage.Value{
			"Name": storage.StringValue("Standard Price Book"), "IsActive": storage.BooleanValue(true), "IsStandard": storage.BooleanValue(true),
		})
	})
}
