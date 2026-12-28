package vm

import (
	"fmt"
	"strings"
	"testing"
)

// A query can supply a record directly. Keeping the list loses that choice.
// NATIVE child_list_cast_to_record/org.tsv ChcDirectT.direct, ChcT.otherLists
// NATIVE collection_views_more/org.tsv:1202-1225 StoreQueryAdd (inline SOQL).
func TestQueryRecordExpression(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer SetBoundTier(bound)()
			testQueryRecordExpression(t)
		})
	}
}

func testQueryRecordExpression(t *testing.T) {
	for rows, message := range []string{
		"List has no rows for assignment to SObject",
		"",
		"List has more than 1 row for assignment to SObject",
	} {
		t.Run(fmt.Sprint(rows), func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(fmt.Sprintf(`
insert new List<Account>{new Account(Name='a'), new Account(Name='b')};
String q = 'SELECT Id FROM Account LIMIT %d';
List<Account> added = new List<Account>();
try {
    added.add(Database.query(q));
    System.assertEquals(1, %d);
    System.assertNotEquals(null, added[0].Id);
} catch (QueryException e) {
    System.assertEquals('%s', e.getMessage());
    System.assertNotEquals(1, %d);
    System.assertEquals(0, added.size());
}
List<Account> rows = Database.query(q);
System.assertEquals(%d, rows.size());
Object held = rows;
try {
    Account a = (Account) held;
    System.assert(false);
} catch (TypeException e) {
    System.assertEquals('Invalid conversion from runtime type List<Account> to Account', e.getMessage());
}
`, rows, rows, message, rows, rows), CompileOptions{APIVersion: "68.0"})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			org := testDataOrg()
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			list := List(make([]Value, rows)...)
			for i := range list.Coll.GetList() {
				list.Coll.GetList()[i] = Object("Contact")
			}
			list.Type = "List<Contact>"
			if _, err := machine.coerceAssignable("Contact", list); err == nil || !strings.Contains(err.Error(), "Invalid conversion from runtime type List<Contact> to Contact") {
				t.Fatalf("ordinary list conversion: %v", err)
			}
		})
	}
}

func TestExplicitCollectionCastNeedsARecordExpression(t *testing.T) {
	for _, element := range []string{"String", "Integer", "Object", "Decimal"} {
		for _, target := range []string{"Contact", "Opportunity"} {
			t.Run(element+"/"+target, func(t *testing.T) {
				m := New(nil)
				org := testDataOrg()
				m.SetOrg(&org)
				program, err := CompileAnonymousWithOptions(`
Object items = new List<`+element+`>();
try {
    `+target+` row = (`+target+`) items;
    System.assert(false);
} catch (TypeException e) {
    System.assert(e.getMessage().endsWith(' to `+target+`'));
}
`, CompileOptions{APIVersion: "64.0"})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := m.Execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
