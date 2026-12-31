package soql

import (
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func hiddenParentOrg() storage.OrgState {
	org := storage.NewOrgState()
	vault := storage.ObjectDefinition{APIName: "Vault__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
		"Id": {APIName: "Id", Type: storage.FieldID}, "Name": {APIName: "Name", Type: storage.FieldString},
		"Secret__c": {APIName: "Secret__c", Type: storage.FieldString}, "Amount__c": {APIName: "Amount__c", Type: storage.FieldDecimal},
		"Up__c": {APIName: "Up__c", Type: storage.FieldReference, ReferenceTo: []string{"Vault__c"}, RelationshipName: "Up__r"},
	}}
	kid := storage.ObjectDefinition{APIName: "Kid__c", KeyPrefix: "a02", Fields: map[string]storage.Field{
		"Id": {APIName: "Id", Type: storage.FieldID}, "Name": {APIName: "Name", Type: storage.FieldString},
		"Vault__c": {APIName: "Vault__c", Type: storage.FieldReference, ReferenceTo: []string{"Vault__c"}, RelationshipName: "Vault__r"},
	}}
	record := func(object string, id storage.ID, fields map[string]storage.Value) storage.Record {
		return storage.Record{ID: id, Object: object, Fields: fields}
	}
	text, link := storage.StringValue, func(id storage.ID) storage.Value { return storage.IDValue(id) }
	org.Objects["Vault__c"] = storage.ObjectState{Definition: vault, Records: map[storage.ID]storage.Record{
		"a01000000000001": record("Vault__c", "a01000000000001", map[string]storage.Value{"Name": text("top"), "Secret__c": text("top secret"), "Amount__c": storage.DecimalValue("5")}),
		"a01000000000002": record("Vault__c", "a01000000000002", map[string]storage.Value{"Name": text("closed"), "Secret__c": text("classified"), "Amount__c": storage.DecimalValue("7"), "Up__c": link("a01000000000001")}),
		"a01000000000003": record("Vault__c", "a01000000000003", map[string]storage.Value{"Name": text("open"), "Secret__c": text("plain"), "Amount__c": storage.DecimalValue("1"), "Up__c": link("a01000000000002")}),
	}}
	org.Objects["Kid__c"] = storage.ObjectState{Definition: kid, Records: map[storage.ID]storage.Record{
		"a02000000000001": record("Kid__c", "a02000000000001", map[string]storage.Value{"Name": text("one"), "Vault__c": link("a01000000000002")}),
		"a02000000000002": record("Kid__c", "a02000000000002", map[string]storage.Value{"Name": text("two"), "Vault__c": link("a01000000000003")}),
	}}
	return org
}

func TestHiddenParentShowsItsNameOnly(t *testing.T) {
	org := hiddenParentOrg()
	null, text, id := storage.NullValue(), storage.StringValue, func(id storage.ID) storage.Value { return storage.IDValue(id) }
	const closed, open = "a01000000000002", "a01000000000003"
	for _, tc := range []struct {
		query string
		want  []map[string]storage.Value
	}{
		{"SELECT Vault__c, Vault__r.Secret__c FROM Kid__c ORDER BY Name", []map[string]storage.Value{
			{"Vault__c": id(closed), "Vault__r": null},
			{"Vault__c": id(open), "Vault__r.Id": id(open), "Vault__r.Secret__c": text("plain")}}},
		{"SELECT Vault__r.Id FROM Kid__c ORDER BY Name", []map[string]storage.Value{
			{"Vault__r": null}, {"Vault__r.Id": id(open)}}},
		{"SELECT Vault__r.Name FROM Kid__c ORDER BY Name", []map[string]storage.Value{
			{"Vault__r.Id": id(closed), "Vault__r.Name": text("closed")},
			{"Vault__r.Id": id(open), "Vault__r.Name": text("open")}}},
		// The order of the fields does not matter.
		{"SELECT Vault__r.Secret__c, Vault__r.Up__r.Name, vault__r.name FROM Kid__c WHERE Name = 'one'", []map[string]storage.Value{
			{"Vault__r.Id": id(closed), "Vault__r.Secret__c": null, "Vault__r.Up__r": null, "vault__r.Id": id(closed), "vault__r.name": text("closed")}}},
		// A hidden grandparent keeps the visible parent.
		{"SELECT Vault__r.Up__r.Secret__c FROM Kid__c WHERE Name = 'two'", []map[string]storage.Value{
			{"Vault__r.Id": id(open), "Vault__r.Up__r": null}}},
		{"SELECT Vault__r.Up__r.Name FROM Kid__c WHERE Name = 'two'", []map[string]storage.Value{
			{"Vault__r.Id": id(open), "Vault__r.Up__r.Id": id(closed), "Vault__r.Up__r.Name": text("closed")}}},
		// Beyond a hidden parent nothing shows, not even a name of a visible record.
		{"SELECT Vault__r.Up__r.Name FROM Kid__c WHERE Name = 'one'", []map[string]storage.Value{{"Vault__r": null}}},
		{"SELECT convertCurrency(Vault__r.Amount__c) f FROM Kid__c WHERE Name = 'one'", []map[string]storage.Value{{"f": null}}},
		// A filter and a sort see what the projection shows.
		{"SELECT Name FROM Kid__c WHERE Vault__r.Name = 'closed'", []map[string]storage.Value{{"Name": text("one")}}},
		{"SELECT Name FROM Kid__c WHERE Vault__r.Secret__c = 'classified'", []map[string]storage.Value{}},
		{"SELECT Name FROM Kid__c WHERE Vault__r.Secret__c = null", []map[string]storage.Value{{"Name": text("one")}}},
		{"SELECT Name FROM Kid__c WHERE Vault__r.Up__r.Name = 'top'", []map[string]storage.Value{}},
		{"SELECT Name FROM Kid__c ORDER BY Vault__r.Amount__c DESC NULLS LAST", []map[string]storage.Value{{"Name": text("two")}, {"Name": text("one")}}},
		{"SELECT Name FROM Vault__c WHERE Id IN (SELECT Vault__c FROM Kid__c WHERE Vault__r.Secret__c = 'classified')", []map[string]storage.Value{}},
	} {
		query, err := Parse(tc.query)
		if err != nil {
			t.Fatal(err)
		}
		result, err := ExecuteWithCacheAndContext(org, query, nil, ExecutionContext{ParentVisible: func(object string, row storage.Record) bool {
			return object != "Vault__c" || row.ID != closed
		}})
		if err != nil {
			t.Fatalf("%s: %v", tc.query, err)
		}
		got := make([]map[string]storage.Value, len(result.Records))
		for i, row := range result.Records {
			got[i] = row.Fields
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s:\n got %v\nwant %v", tc.query, got, tc.want)
		}
	}
}

func TestHiddenParentInAggregates(t *testing.T) {
	org := hiddenParentOrg()
	query, err := Parse("SELECT Vault__r.Name n, Vault__r.Secret__c s, MAX(Vault__r.Amount__c) m, COUNT(Id) c FROM Kid__c GROUP BY Vault__r.Name, Vault__r.Secret__c")
	if err != nil {
		t.Fatal(err)
	}
	result, err := ExecuteWithCacheAndContext(org, query, nil, ExecutionContext{ParentVisible: func(object string, row storage.Record) bool {
		return row.Fields["Name"].String != "closed"
	}})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string][2]storage.ValueKind{}
	for _, row := range result.Records {
		seen[row.Fields["n"].String] = [2]storage.ValueKind{row.Fields["s"].Kind, row.Fields["m"].Kind}
	}
	if want := map[string][2]storage.ValueKind{
		"closed": {storage.ValueNull, storage.ValueDecimal}, "open": {storage.ValueString, storage.ValueDecimal},
	}; !reflect.DeepEqual(seen, want) {
		t.Errorf("got %v, want %v", seen, want)
	}
}

func TestReadsParents(t *testing.T) {
	org := hiddenParentOrg()
	for text, want := range map[string]bool{
		"SELECT Name, Vault__c FROM Kid__c":                                                                  false,
		"SELECT Kid__c.Name FROM Kid__c":                                                                     false,
		"SELECT Name FROM Kid__c WHERE Vault__r.Name = 'x'":                                                  true,
		"SELECT Name FROM Kid__c ORDER BY Vault__r.Name":                                                     true,
		"SELECT Name FROM Vault__c WHERE Id IN (SELECT Vault__c FROM Kid__c WHERE Vault__r.Secret__c = 'x')": true,
		"SELECT Vault__r.Name FROM Kid__c":                                                                   true,
		"SELECT FORMAT(Vault__r.Amount__c) f FROM Kid__c":                                                    true,
		"SELECT MAX(Vault__r.Amount__c) f FROM Kid__c":                                                       true,
		"SELECT COUNT(Id) c FROM Kid__c GROUP BY Vault__r.Up__r.Name":                                        true,
		"SELECT Kid__c.Vault__r.Secret__c, Kid__c.Vault__r.Name FROM Kid__c":                                 true,
	} {
		query, err := Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		if got := query.ReadsParents(&org, query.Object, func(object string) bool { return object == "Vault__c" }); got != want {
			t.Errorf("%s: %t", text, got)
		}
		if query.ReadsParents(&org, query.Object, func(string) bool { return false }) {
			t.Errorf("%s: read a parent without a match", text)
		}
	}
}

// An aggregate function reads the stored values (hidden_parent_access/org.tsv
// q3_totals), a group sees a hidden field as null. The rows that a query is
// charged stay those of the stored values.
func TestHiddenParentInTotalsKeepsTheCharge(t *testing.T) {
	org := hiddenParentOrg()
	for _, tc := range []struct {
		query  string
		value  storage.Value
		charge int
	}{
		{"SELECT COUNT(Vault__r.Id) v FROM Kid__c", storage.IntegerValue(2), -1},
		{"SELECT MAX(Vault__r.Amount__c) v FROM Kid__c", storage.DecimalValue("7"), 2},
		{"SELECT SUM(Vault__r.Amount__c) v FROM Kid__c", storage.DecimalValue("8.0"), 2},
		{"SELECT COUNT(Id) v FROM Kid__c GROUP BY Vault__r.Up__r.Name", storage.IntegerValue(1), 2},
		// Both groups become one.
		{"SELECT COUNT(Id) v FROM Kid__c WHERE Vault__c != null GROUP BY Vault__r.Up__r.Secret__c HAVING COUNT(Id) > 1", storage.IntegerValue(2), 0},
	} {
		query, err := Parse(tc.query)
		if err != nil {
			t.Fatal(err)
		}
		hidden := map[storage.ID]bool{"a01000000000002": true}
		if tc.charge == 0 {
			hidden["a01000000000001"] = true
		}
		result, err := ExecuteWithCacheAndContext(org, query, nil, ExecutionContext{ParentVisible: func(object string, row storage.Record) bool { return !hidden[row.ID] }})
		if err != nil {
			t.Fatalf("%s: %v", tc.query, err)
		}
		if len(result.Records) == 0 || !reflect.DeepEqual(result.Records[0].Fields["v"], tc.value) {
			t.Errorf("%s: %v, want %v", tc.query, result.Records, tc.value)
		}
		// Without a count of its own the query is charged its result rows.
		if tc.charge >= 0 && (result.AggregateInputRows == nil || *result.AggregateInputRows != tc.charge) || tc.charge < 0 && result.AggregateInputRows != nil {
			t.Errorf("%s: charged %v, want %d", tc.query, result.AggregateInputRows, tc.charge)
		}
	}
}

func TestSelectsUserRecordAccess(t *testing.T) {
	for text, want := range map[string]bool{
		"SELECT Name FROM Kid__c":                                               false,
		"SELECT UserRecordAccess.HasReadAccess FROM Kid__c":                     true,
		"SELECT UserRecordAccess . HasReadAccess FROM Kid__c":                   true,
		"SELECT Vault__r.UserRecordAccess.HasReadAccess FROM Kid__c":            true,
		"SELECT (SELECT UserRecordAccess.HasReadAccess FROM Kids__r) FROM V__c": true,
	} {
		query, err := Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		if got := query.SelectsUserRecordAccess(); got != want {
			t.Errorf("%s: %t", text, got)
		}
	}
}
