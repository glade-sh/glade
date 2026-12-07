package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestL1OrderReturnsNativeConformance(t *testing.T) {
	root := t.TempDir()
	capture := readFixtureFile(t, "testdata/conformance/nulls_order_reduction_item_lookup/scratch-def.json")
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), capture)
	features := project.OrgShapeFeatures(root)
	runL1CommerceCases(t, "l1_order_returns", func(org *storage.OrgState) {
		storage.ApplyProjectOrgShape(org, features)
		seedL1ReductionOrders(org)
	})
}

func TestL1ReductionPermissionNativeConformance(t *testing.T) {
	runL1CommerceCases(t, "l1_reduction_permissions", seedL1ReductionOrders)
}

func seedL1ReductionOrders(org *storage.OrgState) {
	seedL1Record(org, "ReturnOrder", "2oN000000000001")
	seedL1Record(org, "Pricebook2", "01s000000000001", map[string]storage.Value{
		"Name": storage.StringValue("Standard Price Book"), "IsActive": storage.BooleanValue(true), "IsStandard": storage.BooleanValue(true),
	})
	seedL1Record(org, "Account", "001000000000101", map[string]storage.Value{
		"Name": storage.StringValue("Reduction account"),
	})
	seedL1Record(org, "Product2", "01t000000000101", map[string]storage.Value{
		"Name": storage.StringValue("Returnable product"), "IsActive": storage.BooleanValue(true),
	})
	seedL1Record(org, "PricebookEntry", "01u000000000101", map[string]storage.Value{
		"Product2Id": storage.IDValue("01t000000000101"), "Pricebook2Id": storage.IDValue("01s000000000001"),
		"UnitPrice": storage.DecimalValue("10"), "IsActive": storage.BooleanValue(true),
	})
	seedL1Record(org, "Order", "801000000000101", map[string]storage.Value{
		"AccountId": storage.IDValue("001000000000101"), "Pricebook2Id": storage.IDValue("01s000000000001"),
		"Status": storage.StringValue("Activated"),
	})
	seedL1Record(org, "OrderItem", "802000000000101", map[string]storage.Value{
		"OrderId": storage.IDValue("801000000000101"), "PricebookEntryId": storage.IDValue("01u000000000101"),
		"Product2Id": storage.IDValue("01t000000000101"), "Quantity": storage.DecimalValue("2"), "UnitPrice": storage.DecimalValue("10"),
	})
}
