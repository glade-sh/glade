package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestL1InventoryNativeConformance(t *testing.T) {
	runL1CommerceCases(t, "l1_inventory", func(org *storage.OrgState) {
		seedL1Record(org, "WorkOrder", "0WO000000000001")
		seedL1Record(org, "WarrantyTerm", "4V3000000000001")
	})
}
