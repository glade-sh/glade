package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestExecAggregateResultShapeContract(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
insert new Account(Name = 'A', AnnualRevenue = 10, Rating = 'Hot');
insert new Account(Name = 'B', AnnualRevenue = 20, Rating = 'Hot');
insert new Account(Name = 'C', AnnualRevenue = 30, Rating = 'Warm');

Integer inlineCountAll = [SELECT COUNT() FROM Account];
System.assertEquals(3, inlineCountAll);

// Bare expressions must preserve aggregate shape too; assignment targets
// take executeSOQLForType and can hide an inline scalarization regression.
System.assert([SELECT COUNT(Id) FROM Account] instanceof List<AggregateResult>, 'bare inline COUNT(Id) must retain AggregateResult list shape');
System.assert([SELECT AVG(AnnualRevenue) FROM Account] instanceof List<AggregateResult>, 'bare inline AVG must retain AggregateResult list shape');
System.assert([SELECT MAX(AnnualRevenue) FROM Account] instanceof List<AggregateResult>, 'bare inline MAX must retain AggregateResult list shape');

Object rawCountRows = [SELECT COUNT(Id) FROM Account];
System.assert(rawCountRows instanceof List<AggregateResult>);
List<AggregateResult> countFieldRows = (List<AggregateResult>)rawCountRows;
System.assertEquals(1, countFieldRows.size());
System.assertEquals(3, countFieldRows.get(0).get('expr0'));

Object rawAverageRows = [SELECT AVG(AnnualRevenue) FROM Account];
System.assert(rawAverageRows instanceof List<AggregateResult>);
List<AggregateResult> averageRows = (List<AggregateResult>)rawAverageRows;
System.assertEquals(1, averageRows.size());
System.assertEquals(20.0, averageRows.get(0).get('expr0'));
Object rawMaximumRows = [SELECT MAX(AnnualRevenue) FROM Account];
System.assert(rawMaximumRows instanceof List<AggregateResult>);
List<AggregateResult> maximumRows = (List<AggregateResult>)rawMaximumRows;
System.assertEquals(1, maximumRows.size());
System.assertEquals(30.0, maximumRows.get(0).get('expr0'));

List<AggregateResult> groupedRows = [SELECT Rating, COUNT(Id) groupCount FROM Account GROUP BY Rating ORDER BY Rating];
System.assertEquals(2, groupedRows.size());
System.assertEquals('Hot', groupedRows.get(0).get('Rating'));
System.assertEquals(2, groupedRows.get(0).get('groupCount'));
System.assertEquals('Warm', groupedRows.get(1).get('Rating'));
System.assertEquals(1, groupedRows.get(1).get('groupCount'));

List<SObject> dynamicCountRows = Database.query('SELECT COUNT(Id) dynamicCount FROM Account');
System.assertEquals(1, dynamicCountRows.size());
System.assertEquals(3, dynamicCountRows.get(0).get('dynamicCount'));
// A33 R023: Database.query rejects scalar COUNT(); COUNT(Id) still returns rows.
Boolean countRouteRejected=false;
try { Database.query('SELECT COUNT() FROM Account'); }
catch(QueryException e) { countRouteRejected='use countQuery() for [select count()...] queries'.equals(e.getMessage()); }
System.assert(countRouteRejected);
`, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}

	machine := New(nil)
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["AnnualRevenue"] = storage.Field{APIName: "AnnualRevenue", Type: storage.FieldDecimal}
	account.Definition.Fields["Rating"] = storage.Field{APIName: "Rating", Type: storage.FieldString}
	org.Objects["Account"] = account
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecAggregateResultAliasDoesNotCollideWithNullLabelMetadata(t *testing.T) {
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["Industry"] = storage.Field{APIName: "Industry", Type: storage.FieldPicklist}
	org.Objects["Account"] = account
	for _, tc := range []struct {
		name  string
		query string
		check string
	}{
		{name: "count", query: "SELECT COUNT(Id) __glade_aggregate_null_label_fields FROM Account"},
		{
			name:  "count_with_null_label",
			query: "SELECT toLabel(Industry) statusLabel, COUNT(Id) __glade_aggregate_null_label_fields FROM Account GROUP BY Industry",
			check: "System.assertEquals(null, row.get('statusLabel')); System.assertEquals(false, fields.containsKey('statusLabel'));",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program, err := CompileAnonymous(`
insert new Account(Name = 'No industry');
AggregateResult row = [` + tc.query + `];
Map<String,Object> fields = row.getPopulatedFieldsAsMap();
System.assertEquals(1, fields.get('__glade_aggregate_null_label_fields'), 'populated alias lookup');
` + tc.check)
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			fixture := org.Clone()
			machine.SetOrg(&fixture)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
