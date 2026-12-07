package vm_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Expected Database.Error statuses, fields, messages and order come from the
// round-five G2 anonymous and G3 @IsTest native captures.
func TestProductReturnNeighborProbes(t *testing.T) {
	const assertError = `
    List<String> actual = new List<String>();
    for (Database.Error failure : saved.getErrors()) {
        actual.add(failure.getStatusCode() + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
    }
    System.assertEquals(false, saved.isSuccess(), String.join(expected, ' / '));
    System.assertEquals(expected, actual);
`
	const inventory = `
Product2 product = new Product2(Name='Inventory product');
insert product;
Schema.Location branch = new Schema.Location(Name='Branch', LocationType='Site');
insert branch;
ProductReturnProbe.checkErrors(Database.insert(new ProductItem(Product2Id=product.Id, LocationId=branch.Id, QuantityOnHand=1), false),
    new List<String>{'INVALID_FIELD|LocationId|Product Item Location must be an inventory location.'});
`
	const campaign = `
ProductServiceCampaign campaign = new ProductServiceCampaign(
    ProductServiceCampaignName='Campaign', StartDate=Date.today(), Type='Service', Status='New');
insert campaign;
ProductReturnProbe.checkErrors(Database.insert(new ProductServiceCampaignItem(ProductServiceCampaignId=campaign.Id,
    AssetId=null, SerializedProductId=null, Product2Id=null), false),
    new List<String>{'FIELD_INTEGRITY_EXCEPTION|AssetId|Select an Asset, Serialized Product, or Product.: Asset ID'});
`
	const serialized = `
Product2 serialized = new Product2(Name='Serialized', IsSerialized=true);
Product2 ordinary = new Product2(Name='Ordinary', IsSerialized=false);
insert new List<Product2>{serialized, ordinary};
Schema.Location depot = new Schema.Location(Name='Depot', LocationType='Warehouse', IsInventoryLocation=true);
insert depot;
ProductItem stock = new ProductItem(Product2Id=serialized.Id, LocationId=depot.Id, QuantityOnHand=0);
insert stock;
ProductReturnProbe.checkErrors(Database.insert(new SerializedProduct(Product2Id=ordinary.Id, ProductItemId=stock.Id,
    SerialNumber='two-conflicts'), false), new List<String>{
    'FIELD_INTEGRITY_EXCEPTION|Product2Id|That product isn’t associated with that product item.%s',
    'FIELD_INTEGRITY_EXCEPTION|Product2Id|That product isn\'t serialized.%s'
});
`
	const consumed = `
WorkOrder first = new WorkOrder(Subject='First');
WorkOrder second = new WorkOrder(Subject='Second');
insert new List<WorkOrder>{first, second};
WorkOrderLineItem item = new WorkOrderLineItem(WorkOrderId=first.Id);
insert item;
ProductReturnProbe.checkErrors(Database.insert(new ProductConsumed(WorkOrderId=second.Id, WorkOrderLineItemId=item.Id,
    QuantityConsumed=1), false), new List<String>{
    'FIELD_INTEGRITY_EXCEPTION|Product2Id|One of Product Item and Price Book Entry must be selected.: Product ID',
    'FIELD_INTEGRITY_EXCEPTION|WorkOrderLineItemId|Work Order Line Item\'s Work Order must match this Work Order.: Work Order Line Item ID'
});
`
	const warranty = `
WarrantyTerm warranty = new WarrantyTerm(WarrantyTermName='Warranty', WarrantyDuration=1);
for (Schema.SObjectField field : new List<Schema.SObjectField>{
    WarrantyTerm.WarrantyType, WarrantyTerm.WarrantyUnitOfTime, WarrantyTerm.EffectiveStartDate
}) {
    for (Schema.PicklistEntry choice : field.getDescribe().getPicklistValues()) {
        if (choice.isActive()) {
            warranty.put(field.getDescribe().getName(), choice.getValue());
            break;
        }
    }
}
insert warranty;
ProductReturnProbe.checkErrors(Database.insert(new ProductWarrantyTerm(WarrantyTermId=warranty.Id,
    CoveredProductId=null, CoveredProductFamily=null), false), new List<String>{
    'UNKNOWN_EXCEPTION|CoveredProductId|Select either Covered Product or Covered Product Family.',
    'UNKNOWN_EXCEPTION|CoveredProductFamily|Select either Covered Product or Covered Product Family.'
});
`
	const customerProduct = `
Account customer = new Account(Name='Customer');
Product2 product = new Product2(Name='Product', IsActive=true);
insert customer;
insert product;
`
	const reduction = `
Pricebook2 book = new Pricebook2(Name='Prices', IsActive=true);
insert book;
insert new PricebookEntry(Pricebook2Id=[SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id,
    Product2Id=product.Id, IsActive=true, UnitPrice=10);
PricebookEntry price = new PricebookEntry(Pricebook2Id=book.Id, Product2Id=product.Id, IsActive=true, UnitPrice=10);
insert price;
Order original = new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Status='Draft', Pricebook2Id=book.Id);
insert original;
OrderItem originalLine = new OrderItem(OrderId=original.Id, PricebookEntryId=price.Id, Quantity=2, UnitPrice=10);
insert originalLine;
original.Status='Activated';
update original;
Order reduction = new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Status='Draft', Pricebook2Id=book.Id,
    IsReductionOrder=true, OriginalOrderId=original.Id);
insert reduction;
ProductReturnProbe.checkErrors(Database.insert(new OrderItem(OrderId=reduction.Id, OriginalOrderItemId=originalLine.Id,
    PricebookEntryId=price.Id, Quantity=0, UnitPrice=10), false),
    new List<String>{'FIELD_INTEGRITY_EXCEPTION|Quantity|Quantity must be less than zero: Quantity'});
insert new OrderItem(OrderId=reduction.Id, OriginalOrderItemId=originalLine.Id,
    PricebookEntryId=price.Id, Quantity=-1, UnitPrice=10);
`
	const returnInsert = `
ReturnOrder returned = new ReturnOrder(AccountId=customer.Id);
insert returned;
ProductReturnProbe.checkErrors(Database.insert(new ReturnOrderLineItem(ReturnOrderId=returned.Id,
    Product2Id=product.Id, QuantityReturned=-1), false),
    new List<String>{'FIELD_INTEGRITY_EXCEPTION|QuantityReturned|Enter a number greater than zero.%s'});
`
	const returnUpdate = `
ReturnOrderLineItem line = new ReturnOrderLineItem(ReturnOrderId=returned.Id, Product2Id=product.Id, QuantityReturned=1);
insert line;
for (Decimal quantity : new List<Decimal>{0, -1}) {
    ProductReturnProbe.checkErrors(Database.update(new ReturnOrderLineItem(Id=line.Id, QuantityReturned=quantity), false),
        new List<String>{'FIELD_INTEGRITY_EXCEPTION|QuantityReturned|Enter a number greater than zero.'});
}
ProductReturnProbe.checkErrors(Database.update(new ReturnOrderLineItem(Id=line.Id, QuantityReturned=null), false),
    new List<String>{'REQUIRED_FIELD_MISSING|QuantityReturned|Required fields are missing: [QuantityReturned]'});
`
	cases := []struct {
		name    string
		body    string
		objects []string
		isTest  bool
	}{
		{"R5G2-18/inventory", inventory, []string{"Product2", "Location", "ProductItem"}, false},
		{"R5G2-18/campaign", campaign, []string{"ProductServiceCampaign", "ProductServiceCampaignItem"}, false},
		{"R5G2-19", fmt.Sprintf(serialized, ": Product ID", ": Product ID"),
			[]string{"Product2", "Location", "ProductItem", "SerializedProduct"}, false},
		{"R5G2-20/consumed", consumed, []string{"WorkOrder", "WorkOrderLineItem", "ProductConsumed"}, false},
		{"R5G2-20/warranty", warranty, []string{"WarrantyTerm", "ProductWarrantyTerm"}, false},
		{"R5G2-23/reduction", customerProduct + reduction, []string{"Account", "Product2", "Pricebook2", "PricebookEntry", "Order", "OrderItem"}, false},
		{"R5G2-23/return", customerProduct + fmt.Sprintf(returnInsert, ": Quantity Returned"),
			[]string{"Account", "Product2", "ReturnOrder", "ReturnOrderLineItem"}, false},
		{"R5G3-19", customerProduct + fmt.Sprintf(returnInsert, "") + returnUpdate,
			[]string{"Account", "Product2", "ReturnOrder", "ReturnOrderLineItem"}, true},
		{"R5G3-21", fmt.Sprintf(serialized, "", ""),
			[]string{"Product2", "Location", "ProductItem", "SerializedProduct"}, true},
	}
	for _, tc := range cases {
		for major := 50; major <= 68; major++ {
			if tc.isTest && major != 62 && major != 67 {
				continue
			}
			if (tc.name == "R5G2-18/campaign" && major == 50) ||
				(strings.HasPrefix(tc.name, "R5G2-18/") && (major == 62 || major == 67)) {
				continue
			}
			api := fmt.Sprintf("%d.0", major)
			t.Run(tc.name+"/"+api, func(t *testing.T) {
				var features []string
				if tc.name == "R5G2-23/reduction" {
					features = []string{"ReductionOrders"}
				}
				runProductReturnProbe(t, api, tc.body, assertError, tc.objects, tc.isTest, features)
			})
		}
	}
}

func TestProductServiceCampaignItemAnonymousType(t *testing.T) {
	const source = "Database.insert(new ProductServiceCampaignItem(), false);"
	for _, api := range []string{"50.0", "51.0"} {
		t.Run(api, func(t *testing.T) {
			result := sema.AnalyzeAnonymous(typesys.Index{}, source, api)
			if api == "51.0" {
				if len(result.Diagnostics) != 0 {
					t.Fatalf("unexpected diagnostics: %v", result.Diagnostics)
				}
				return
			}
			const want = "Invalid type: ProductServiceCampaignItem"
			for _, diagnostic := range result.Diagnostics {
				if diagnostic.NativeMessage == want {
					return
				}
			}
			t.Fatalf("diagnostics = %v, want %s", result.Diagnostics, want)
		})
	}
}

func runProductReturnProbe(t *testing.T, api, source, assertion string, objects []string, isTest bool, features []string) {
	t.Helper()
	options := vm.CompileOptions{APIVersion: api}
	program, err := vm.CompileAnonymousWithOptions(source, options)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.APIVersion = api
	if len(features) != 0 {
		storage.ApplyProjectOrgShape(&org, features)
	}
	for _, object := range objects {
		storage.EnsureStandardObject(&org, object)
		if object == "Pricebook2" {
			storage.EnsureDeterministicPlatformData(&org)
		}
	}
	machine := vm.New(nil)
	machine.SetOrg(&org)
	check, err := vm.CompileAnonymousWithOptions(assertion, options)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterMethod(vm.Method{Name: "ProductReturnProbe.checkErrors", ClassName: "ProductReturnProbe",
		IsStatic: true, Access: "public", ReturnType: "void", APIVersion: api, Program: check,
		Params: []vm.Param{{Name: "saved", Type: "Database.SaveResult"}, {Name: "expected", Type: "List<String>"}}}); err != nil {
		t.Fatal(err)
	}
	if isTest {
		machine.EnableTestContext()
		method := vm.Method{Name: "ProductReturnProbe.observe", ClassName: "ProductReturnProbe",
			IsStatic: true, Access: "public", Modifiers: []string{"isTest"}, APIVersion: api, Program: program}
		if err := machine.RegisterMethod(method); err != nil {
			t.Fatal(err)
		}
		invoke, err := vm.CompileAnonymousWithOptions("ProductReturnProbe.observe();", options)
		if err != nil {
			t.Fatal(err)
		}
		_, err = machine.ExecuteTestInClass(invoke, "ProductReturnProbe")
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	machine.SetToolingExecuteAnonymous(true)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
