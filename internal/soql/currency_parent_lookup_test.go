package soql

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestCurrencyPredicateReadsAmountAndISOFromSameParent(t *testing.T) {
	org := convertedCurrencyOrg(t)
	const gbpID = "001000000000001"
	const eurID = "001000000000002" // EUR 1,200 at a rate of 1.2 in convertedCurrencyOrg.
	const orderID = "a00000000000001"
	org.Objects["Account"].Records[gbpID] = storage.Record{
		ID: gbpID, Object: "Account", Fields: map[string]storage.Value{
			"AnnualRevenue": storage.DecimalValue("800"), "CurrencyIsoCode": storage.StringValue("GBP"),
		},
	}
	org.Objects["CurrencyType"].Records["01L000000000003"] = storage.Record{
		ID: "01L000000000003", Object: "CurrencyType", Fields: map[string]storage.Value{
			"IsoCode": storage.StringValue("GBP"), "ConversionRate": storage.DecimalValue("0.8"),
			"IsActive": storage.BooleanValue(true),
		},
	}
	org.Objects["Order__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: "Order__c",
			Fields: map[string]storage.Field{
				"first__Customer__c":  {APIName: "first__Customer__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
				"second__Customer__c": {APIName: "second__Customer__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
			},
		},
		Records: map[storage.ID]storage.Record{
			orderID: {ID: orderID, Object: "Order__c", Fields: map[string]storage.Value{
				"first__Customer__c": storage.IDValue(gbpID), "second__Customer__c": storage.IDValue(eurID),
			}},
		},
	}

	// Both fallback lookups target accounts worth USD 1,000. Either parent
	// matches as long as its revenue and ISO code come from the same record.
	query, err := Parse("SELECT Id FROM Order__c WHERE pkg__Customer__r.AnnualRevenue = USD1000")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 128 {
		got, err := Execute(org, query)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Records) != 1 || got.Records[0].ID != orderID {
			t.Fatalf("execution %d: want order %s, got %v", i+1, orderID, got.Records)
		}
	}
}

func TestCurrencyPredicateUsesResolvedParentFieldType(t *testing.T) {
	org := convertedCurrencyOrg(t)
	const currencyID = "001000000000002"
	const numberID = "006000000000001"
	const missingID = "a99000000000001"
	opportunity := org.Objects["Opportunity"]
	opportunity.Definition.Fields["AnnualRevenue"] = storage.Field{APIName: "AnnualRevenue", Type: storage.FieldDecimal, DisplayType: "DOUBLE"}
	opportunity.Records[numberID].Fields["AnnualRevenue"] = storage.DecimalValue("1200")
	opportunity.Records[numberID].Fields["CurrencyIsoCode"] = storage.StringValue("EUR")
	org.Objects["Opportunity"] = opportunity

	const currencyOrder = "a00000000000001"
	const numberOrder = "a00000000000002"
	order := storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: "Order__c",
			Fields: map[string]storage.Field{
				"first__Customer__c":  {APIName: "first__Customer__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
				"second__Customer__c": {APIName: "second__Customer__c", Type: storage.FieldReference, ReferenceTo: []string{"Opportunity"}},
			},
			Relations: []storage.Relationship{
				{Field: "first__Customer__c", ParentObjects: []string{"Account"}},
				{Field: "second__Customer__c", ParentObjects: []string{"Opportunity"}},
			},
		},
		Records: map[storage.ID]storage.Record{
			currencyOrder: {ID: currencyOrder, Object: "Order__c", Fields: map[string]storage.Value{
				"first__Customer__c": storage.IDValue(currencyID), "second__Customer__c": storage.IDValue(missingID),
			}},
			numberOrder: {ID: numberOrder, Object: "Order__c", Fields: map[string]storage.Value{
				"first__Customer__c": storage.IDValue(missingID), "second__Customer__c": storage.IDValue(numberID),
			}},
		},
	}

	// Both live parents store 1200 and EUR. Only the account declares Currency.
	for _, first := range []string{"Currency first", "Number first"} {
		org.Objects["Order__c"] = order
		for _, tc := range []struct {
			predicate string
			want      storage.ID
		}{
			{"= USD1000", currencyOrder},
			{"> USD1100", numberOrder},
		} {
			t.Run(first+"/"+tc.predicate, func(t *testing.T) {
				got, err := ParseAndExecute(org, "SELECT Id FROM Order__c WHERE pkg__Customer__r.AnnualRevenue "+tc.predicate)
				if err != nil {
					t.Fatal(err)
				}
				if len(got.Records) != 1 || got.Records[0].ID != tc.want {
					t.Fatalf("want only %s, got %v", tc.want, got.Records)
				}
			})
		}
		relations := order.Definition.Relations
		relations[0], relations[1] = relations[1], relations[0]
	}

	// With the currency lookup dangling, the surviving Number has no
	// conversion rate to validate and compares its raw value.
	delete(order.Records, currencyOrder)
	org.Objects["Order__c"] = order
	got, err := ParseAndExecute(org, "SELECT Id FROM Order__c WHERE pkg__Customer__r.AnnualRevenue = GBP1200")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Records) != 1 || got.Records[0].ID != numberOrder {
		t.Fatalf("want only the raw Number on %s, got %v", numberOrder, got.Records)
	}
}

func TestCurrencyPredicatePreservesLegacyFeature(t *testing.T) {
	org := storage.OrgState{Objects: map[string]storage.ObjectState{
		"Order__c": {Definition: storage.ObjectDefinition{APIName: "Order__c", Fields: map[string]storage.Field{
			"Parent__c": {APIName: "Parent__c", Type: storage.FieldReference, ReferenceTo: []string{"Invoice__c", "Account"}},
		}}, Records: make(map[storage.ID]storage.Record)},
		"Invoice__c": {Definition: storage.ObjectDefinition{APIName: "Invoice__c", Fields: map[string]storage.Field{
			"Amount__c": {APIName: "Amount__c", Type: storage.FieldDecimal, DisplayType: "CURRENCY"},
		}}, Records: make(map[storage.ID]storage.Record)},
		"Organization": {Definition: storage.ObjectDefinition{APIName: "Organization"}, Records: map[storage.ID]storage.Record{
			"legacy": {ID: "legacy", Object: "Organization", Fields: map[string]storage.Value{"IsMultiCurrencyEnabled": storage.BooleanValue(true)}},
		}},
	}}
	check := func(predicate string, rows int) {
		t.Helper()
		result, err := ParseAndExecute(org, "SELECT Id FROM Order__c WHERE Parent__r.Amount__c "+predicate)
		if err != nil || result.Rows != rows {
			t.Fatalf("%s: got %d rows, %v; want %d", predicate, result.Rows, err, rows)
		}
		flag, ok := org.Objects["Organization"].Records["legacy"].GetField("IsMultiCurrencyEnabled")
		if !ok || !flag.Boolean || !org.HasFeatureReadOnly("MultiCurrency") {
			t.Fatalf("%s: currency binding erased the legacy Organization feature", predicate)
		}
	}
	check("> '100'", 0)
	check("> USD100", 0)

	const invoiceID, orderID = "a01000000000001", "a00000000000001"
	org.Objects["CurrencyType"] = convertedCurrencyOrg(t).Objects["CurrencyType"]
	org.Objects["Invoice__c"].Records[invoiceID] = storage.Record{ID: invoiceID, Object: "Invoice__c", Fields: map[string]storage.Value{
		"Amount__c": storage.DecimalValue("1200"), "CurrencyIsoCode": storage.StringValue("EUR"),
	}}
	org.Objects["Order__c"].Records[orderID] = storage.Record{ID: orderID, Object: "Order__c", Fields: map[string]storage.Value{
		"Parent__c": storage.IDValue(invoiceID),
	}}
	check("= USD1000", 1)
	check("= USD1200", 0)
}

func TestCurrencyBindingReadsDeclaredISOFromChildsParent(t *testing.T) {
	org := convertedCurrencyOrg(t)
	account := org.Objects["Account"]
	const iso = "currencyisocode"
	account.Definition.Fields[iso] = storage.Field{APIName: iso, Type: storage.FieldString}
	delete(account.Definition.Fields, "CurrencyIsoCode")
	parent := account.Records["001000000000002"]
	parent.Fields[iso] = parent.Fields["CurrencyIsoCode"]
	delete(parent.Fields, "CurrencyIsoCode")
	org.Objects["Account"] = account

	where, err := Parse("SELECT Id FROM Opportunity WHERE Account.AnnualRevenue = USD1000")
	if err != nil {
		t.Fatal(err)
	}
	scratch := &predicateScratch{}
	field := scratch.conditionLiteralField(org, org.Objects["Opportunity"].Definition, where.Where)
	reader := field.readers["Account"]
	if reader.name != "AnnualRevenue" || reader.currency != iso || reader.class != currencyLiteral {
		t.Fatalf("bound Account fields = %+v", reader)
	}
	query, err := Parse("SELECT Id, (SELECT Id FROM Opportunities WHERE Account.AnnualRevenue = USD1000) FROM Account")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		code string
		want int
	}{{"EUR", 1}, {"USD", 0}} {
		parent.Fields[iso] = storage.StringValue(tc.code)
		got, err := Execute(org, query)
		if err != nil || len(got.Records) != 1 || got.Records[0].ID != parent.ID {
			t.Fatalf("%s: got %v, %v", tc.code, got.Records, err)
		}
		children, ok := got.Records[0].Children["Opportunities"]
		if !ok || len(children) != tc.want || (tc.want == 1 && children[0].ID != "006000000000001") {
			t.Errorf("%s: got children %v, want %d", tc.code, children, tc.want)
		}
	}
}
