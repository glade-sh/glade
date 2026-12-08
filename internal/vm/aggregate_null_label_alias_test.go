package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestAggregatePopulatedFieldsKeepsUserAliases(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
	}{
		{
			name: "count alias",
			source: `
List<AggregateResult> rows = [SELECT COUNT(Id) __glade_aggregate_null_aliases FROM Account];
System.assertEquals(1, rows[0].getPopulatedFieldsAsMap().get('__glade_aggregate_null_aliases'));
`,
		},
		{
			name: "count alias with null translated projection",
			source: `
List<AggregateResult> rows = (List<AggregateResult>) Database.query(
    'SELECT COUNT(Id) __glade_aggregate_null_aliases, toLabel(Industry) translated FROM Account GROUP BY Industry');
Map<String,Object> populated = rows[0].getPopulatedFieldsAsMap();
System.assertEquals(1, populated.get('__glade_aggregate_null_aliases'));
System.assertEquals(false, populated.containsKey('translated'));
System.assertEquals(null, rows[0].get('translated'));
`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions("insert new Account(Name = 'Empty industry');\n"+tc.source, CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			org := testDataOrg()
			account := org.Objects["Account"]
			account.Definition.Fields["Industry"] = storage.Field{APIName: "Industry", Type: storage.FieldPicklist}
			org.Objects["Account"] = account
			machine := New(nil)
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
