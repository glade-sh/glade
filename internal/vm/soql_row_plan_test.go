package vm

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func rowPlanVM(t *testing.T) *VM {
	t.Helper()
	org := testDataOrg()
	reference := func(name, target string) storage.Field {
		return storage.Field{APIName: name, Type: storage.FieldReference, ReferenceTo: []string{target}}
	}
	visit := storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "Visit__c", KeyPrefix: "a01",
		Fields: map[string]storage.Field{
			"Name": {APIName: "Name", Type: storage.FieldString}, "Place__c": {APIName: "Place__c", Type: storage.FieldLocation},
			"Notes__c": {APIName: "Notes__c", Type: storage.FieldString},
			"Site__c":  reference("Site__c", "Account"), "Host__c": reference("Host__c", "Account"),
			"Place__Latitude__s":  {APIName: "Place__Latitude__s", Type: storage.FieldDecimal},
			"Place__Longitude__s": {APIName: "Place__Longitude__s", Type: storage.FieldDecimal},
		},
		Relations: []storage.Relationship{
			{Field: "Site__c", ParentObjects: []string{"Account"}, ParentRelationship: "Site__r", ChildRelationship: "Visits__r", SetNullOnDelete: true},
			{Field: "Host__c", ParentObjects: []string{"Account"}, ParentRelationship: "Host__r", ChildRelationship: "Hosted__r"},
		},
	}}
	account := org.Objects["Account"]
	for i := range 3 {
		id := storage.ID(fmt.Sprintf("00100000000000%d", i+1))
		account.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(fmt.Sprint("Site ", i))}})
		visitID := storage.ID(fmt.Sprintf("a0100000000000%d", i+1))
		fields := map[string]storage.Value{"Name": storage.StringValue(fmt.Sprint("Visit ", i)), "Host__c": storage.IDValue("001000000000001"),
			"Place__Latitude__s": storage.DecimalValue("1.5"), "Place__Longitude__s": storage.DecimalValue("2.5")}
		if i != 1 { // The rows of one query differ in what they hold.
			fields["Site__c"] = storage.IDValue(id)
		}
		visit.PutRecord(visitID, storage.Record{ID: visitID, Object: "Visit__c", Fields: fields})
	}
	org.Objects["Account"], org.Objects["Visit__c"] = account, visit
	machine := New(nil)
	machine.SetOrg(&org)
	return machine
}

// describeRow writes a row with its markers, in the order that Apex can see.
func describeRow(value Value) string {
	switch value.Kind {
	case ValueObject:
		names := make([]string, 0, len(value.Fields))
		for name := range value.Fields {
			names = append(names, name)
		}
		slices.Sort(names)
		var out strings.Builder
		fmt.Fprintf(&out, "%s/%s{", value.Type, value.Runtime)
		for _, name := range names {
			fmt.Fprintf(&out, "%s:%s ", name, describeRow(value.Fields[name]))
		}
		if value.soqlProjection != nil {
			fmt.Fprint(&out, " loaded ", value.soqlProjection.references)
		}
		return out.String() + "}"
	case ValueList:
		var out strings.Builder
		for _, item := range value.Coll.GetList() {
			out.WriteString(describeRow(item) + ",")
		}
		return value.Type + "[" + out.String() + "]"
	case ValueMap:
		var out strings.Builder
		for _, key := range slices.Sorted(func(yield func(string) bool) {
			for key := range value.Coll.GetMap() {
				if !yield(key) {
					return
				}
			}
		}) {
			out.WriteString(key + "=" + describeRow(value.Coll.GetMap()[key]) + "/" + describeRow(value.Coll.GetMapKeys()[key]) + ",")
		}
		return fmt.Sprint("map ", value.Type, value.Coll.GetMapOrder(), out.String())
	}
	return fmt.Sprint(value.Kind, value.Type, value.Runtime, value.Text, value.Int, value.Bool, value.Decimal)
}

// The rows that share the plan of their query are the rows that one plan each
// would give.
func TestRowsOfAQueryShareOnePlan(t *testing.T) {
	machine := rowPlanVM(t)
	for _, text := range []string{
		"SELECT Id, Name FROM Visit__c ORDER BY Name",
		"SELECT name, Site__c, Notes__c FROM Visit__c ORDER BY Name",
		"SELECT Visit__c.Name, Site__r.Name, site__r.Id, Host__r.Name FROM Visit__c ORDER BY Name",
		"SELECT Place__c, toLabel(Name) Label FROM Visit__c ORDER BY Name",
		"SELECT Name, (SELECT Name, Site__c FROM Visits__r ORDER BY Name) FROM Account ORDER BY Name",
	} {
		query, err := machine.parseSOQLAt(text)
		if err != nil {
			t.Fatal(text, err)
		}
		result, err := soql.Execute(*machine.Org, query)
		if err != nil {
			t.Fatal(text, err)
		}
		if len(result.Records) < 3 {
			t.Fatalf("%s: %d rows", text, len(result.Records))
		}
		var shared soqlRowPlans
		for i, record := range result.Records {
			var own soqlRowPlans
			want, got := machine.vmValueFromRecord(record), machine.vmValueFromRecord(record)
			machine.applySOQLRecordProjection(&want, record, query, machine.Org, childParentProjection{}, &own)
			machine.applySOQLRecordProjection(&got, record, query, machine.Org, childParentProjection{}, &shared)
			if want, got := describeRow(want), describeRow(got); want != got {
				t.Errorf("%s: row %d is\n%s, want\n%s", text, i, got, want)
			}
		}
		if len(shared.byObject) != 1 {
			t.Errorf("%s: %d plans", text, len(shared.byObject))
		}
	}
}

// Apex can change what a row says about its query; the other rows keep it.
func TestRowsDoNotShareTheirMarkers(t *testing.T) {
	machine := rowPlanVM(t)
	query, err := machine.parseSOQLAt("SELECT Id, Name FROM Visit__c ORDER BY Name")
	if err != nil {
		t.Fatal(err)
	}
	result, err := soql.Execute(*machine.Org, query)
	if err != nil {
		t.Fatal(err)
	}
	var plans soqlRowPlans
	rows := make([]Value, 2)
	for i := range rows {
		rows[i] = machine.vmValueFromRecord(result.Records[i])
		machine.applySOQLRecordProjection(&rows[i], result.Records[i], query, machine.Org, childParentProjection{}, &plans)
	}
	first, second := rows[0].Fields[sobjectQueriedFieldsField], rows[1].Fields[sobjectQueriedFieldsField]
	if first.Ref == second.Ref {
		t.Fatal("two rows have one marker")
	}
	machine.markQueriedSObjectField(&rows[0], "Notes__c")
	first.Coll.GetMapOrder()[0] = "changed"
	if machine.queriedSObjectFieldsIncludes(rows[1], "Notes__c") || rows[1].Fields[sobjectQueriedFieldsField].Coll.GetMapOrder()[0] == "changed" {
		t.Fatal("a change of one row shows in the next")
	}
}

// Each row made the texts of its marker for itself, and a heap reading counts a
// text once for all that share its bytes.
func TestRowsDoNotShareTheTextsOfTheirMarkers(t *testing.T) {
	machine := rowPlanVM(t)
	query, err := machine.parseSOQLAt("SELECT Id, NAME, notes__C, Site__r.Name FROM Visit__c")
	if err != nil {
		t.Fatal(err)
	}
	result, err := soql.Execute(*machine.Org, query)
	if err != nil {
		t.Fatal(err)
	}
	// texts lists the bytes of a marker's names, keys and order by content.
	texts := func(marker Value) map[string]heapStringKey {
		out := map[string]heapStringKey{}
		for key, name := range marker.Coll.GetMapKeys() {
			out["key "+key], out["name "+name.Text] = heapStringKeyOf(key), heapStringKeyOf(name.Text)
		}
		for _, key := range marker.Coll.GetMapOrder() {
			out["order "+key] = heapStringKeyOf(key)
		}
		return out
	}
	shared := func(first, second map[string]heapStringKey) (names []string) {
		for name := range first {
			if first[name] == second[name] {
				names = append(names, name)
			}
		}
		slices.Sort(names)
		return names
	}
	var plans soqlRowPlans
	rows := make([]Value, 2)
	for i := range rows {
		rows[i] = machine.vmValueFromRecord(result.Records[i])
		machine.applySOQLRecordProjection(&rows[i], result.Records[i], query, machine.Org, childParentProjection{}, &plans)
	}
	got := shared(texts(rows[0].Fields[sobjectQueriedFieldsField]), texts(rows[1].Fields[sobjectQueriedFieldsField]))
	var own [2]soqlRowPlans
	for i := range rows {
		rows[i] = machine.vmValueFromRecord(result.Records[i])
		machine.applySOQLRecordProjection(&rows[i], result.Records[i], query, machine.Org, childParentProjection{}, &own[i])
	}
	if want := shared(texts(rows[0].Fields[sobjectQueriedFieldsField]), texts(rows[1].Fields[sobjectQueriedFieldsField])); !slices.Equal(got, want) {
		t.Fatalf("two rows of a plan share %q, two rows with a plan each %q", got, want)
	}
}

// The same record can occur under different TYPEOF branches. Sharing a
// narrower projection would hide fields selected by the wider one.
func TestSharedParentsKeepDistinctSelections(t *testing.T) {
	var plans soqlRowPlans
	row := func(fields map[string]bool) Value {
		parent := Object("Account")
		parent.Fields["Id"] = String("001000000000001")
		parent.Fields[sobjectParentProjectionField] = Bool(true)
		parent.Fields[sobjectQueriedFieldsField] = queriedSObjectFieldsValue("Account", fields)
		parent.Fields["Name"] = String("original")
		child := Object("Contact")
		child.Fields["Account"] = parent
		plans.shareParents(child, "Contact", []string{"Account", "Name"})
		return child.Fields["Account"]
	}
	small := row(map[string]bool{"name": true})
	wide := row(map[string]bool{"name": true, "parentid": true})
	same := row(map[string]bool{"parentid": true, "name": true})
	wide.Fields["Name"] = String("changed")
	if small.Fields["Name"].Text != "original" || !queriedSObjectFieldsMapIncludes(wide.Fields[sobjectQueriedFieldsField], "ParentId") {
		t.Fatal("two selections became the same parent")
	}
	if same.Fields["Name"].Text != "changed" {
		t.Fatal("identical selections did not share the parent")
	}
}

// A common intermediate relationship must not replace different selections
// below it with the first one seen.
func TestSharedParentSelectionIncludesDeeperFields(t *testing.T) {
	var plans soqlRowPlans
	row := func(leaf string) Value {
		top := Object("Account")
		top.Fields["Id"] = String("001000000000002")
		top.Fields[sobjectParentProjectionField] = Bool(true)
		top.Fields[sobjectQueriedFieldsField] = queriedSObjectFieldsValue("Account", map[string]bool{leaf: true})
		parent := Object("Account")
		parent.Fields["Id"] = String("001000000000001")
		parent.Fields[sobjectParentProjectionField] = Bool(true)
		parent.Fields[sobjectQueriedFieldsField] = queriedSObjectFieldsValue("Account", map[string]bool{"parent": true})
		parent.Fields["Parent"] = top
		child := Object("Contact")
		child.Fields["Account"] = parent
		plans.shareParents(child, "Contact", []string{"Account", "Parent", leaf})
		return child.Fields["Account"].Fields["Parent"]
	}
	first := row("name")
	second := row("phone")
	if first.Ref == second.Ref || !queriedSObjectFieldsMapIncludes(second.Fields[sobjectQueriedFieldsField], "phone") {
		t.Fatal("the first grandparent hid the second selection")
	}
	if row("phone").Ref != second.Ref {
		t.Fatal("the second grandparent was not shared")
	}
}
