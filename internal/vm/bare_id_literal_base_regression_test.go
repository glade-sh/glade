package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Dynamic Apex SOQL validates a bare ISO amount that also spells a record ID
// as the number it is, exactly as at 9ac0d7e264 (rest-r8.findings): a Text or
// Picklist comparison raises the string-literal QueryException.
func TestDynamicSOQLBareIDLengthCurrencyLiteralKeepsQuotingException(t *testing.T) {
	for _, predicate := range []string{
		"Name = USD100000000000",
		"Name IN (USD100000000000)",
		"Type = USD100000000000",
	} {
		t.Run(predicate, func(t *testing.T) {
			machine := emptyReferenceSumLocatorMachine("62.0")
			program, err := CompileAnonymousWithOptions("List<Account> rows = Database.query('SELECT Id FROM Account WHERE "+predicate+"');", CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			_, err = machine.Execute(program)
			if err == nil || !strings.Contains(err.Error(), "must be of type string and should be enclosed in quotes") {
				t.Fatalf("expected the string-literal QueryException, got %v", err)
			}
		})
	}
}

// The grouped SUM locator candidate admits an ISO amount that also spells a
// record ID, as at 9ac0d7e264 (rest-r8.findings): the amount predicate is a
// number, not an ID.
func TestEmptyReferenceSumLocatorAdmitsBareIDLengthCurrencyLiteral(t *testing.T) {
	for _, api := range []string{"62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			machine := emptyReferenceSumLocatorMachine(api)
			machine.Org.Objects["CurrencyType"] = storage.ObjectState{
				Definition: storage.ObjectDefinition{APIName: "CurrencyType"},
				Records: map[storage.ID]storage.Record{
					"01L000000000001": {ID: "01L000000000001", Object: "CurrencyType", Fields: map[string]storage.Value{
						"IsoCode": storage.StringValue("USD"), "ConversionRate": storage.DecimalValue("1"),
						"IsCorporate": storage.BooleanValue(true), "IsActive": storage.BooleanValue(true),
					}},
				},
			}
			program, err := CompileAnonymousWithOptions(`
Set<Id> parents = new Set<Id>();
String text = 'SELECT AccountId,SUM(Amount) total FROM Opportunity WHERE AccountId IN :parents AND Amount > USD100000000000 GROUP BY AccountId';
Database.QueryLocator handle = Database.getQueryLocator(text);
Assert.isNotNull(handle);
`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatalf("locator rejected the amount: %v", err)
			}
		})
	}
}
