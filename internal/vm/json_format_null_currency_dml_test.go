package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestJSONFormatNullCurrencyUpdate(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(`
Account blank = new Account(Name = 'Before');
insert blank;
Id accountId = blank.Id;
String formattedQuery = 'SELECT FORMAT(AnnualRevenue) FROM Account WHERE Id = :accountId';
Account row = Database.query(formattedQuery);

row.Name = 'After';
update row;
Account stored = [SELECT Name, AnnualRevenue FROM Account WHERE Id = :accountId];
System.assertEquals('After', stored.Name);
System.assertEquals(null, stored.AnnualRevenue);

Account assigned = Database.query(formattedQuery);
assigned.AnnualRevenue = 123;
update assigned;
stored = [SELECT AnnualRevenue FROM Account WHERE Id = :accountId];
System.assertEquals(123, stored.AnnualRevenue);

update new Account(Id = accountId, AnnualRevenue = null);
stored = [SELECT AnnualRevenue FROM Account WHERE Id = :accountId];
System.assertEquals(null, stored.AnnualRevenue);

Account cleared = Database.query(formattedQuery);
System.assertEquals('', cleared.get('AnnualRevenue'));
Map<String, Object> serialized = (Map<String, Object>) JSON.deserializeUntyped(JSON.serialize(cleared, true));
System.assertEquals('', serialized.get('AnnualRevenue'));

cleared.Name = 'After clearing revenue';
update cleared;
stored = [SELECT Name, AnnualRevenue FROM Account WHERE Id = :accountId];
System.assertEquals('After clearing revenue', stored.Name);
System.assertEquals(null, stored.AnnualRevenue);
`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := testDataOrg()
			org.Objects["Account"].Definition.Fields["AnnualRevenue"] = storage.Field{
				APIName: "AnnualRevenue", Type: storage.FieldDecimal, DisplayType: "CURRENCY",
			}
			machine := New(nil)
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
