package server

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// limitedSearch signs in a user of a custom profile whose access to Account
// and to two fields of Entry__c comes from a permission set only.
func limitedSearch(t *testing.T) (limited, admin signedInFixture) {
	t.Helper()
	limited = signedInServer(t, "RestrictedReader", "68.0", 1)
	admin = limited
	admin.actor = ""
	org := limited.s.Org
	storage.EnsureStandardObject(org, "Account")
	entry := org.Objects["Entry__c"]
	entry.Definition.Fields["Empty__c"] = storage.Field{APIName: "Empty__c", Type: storage.FieldPicklist}
	entry.Definition.Fields["Stage__c"] = storage.Field{APIName: "Stage__c", Type: storage.FieldPicklist, PicklistValues: []storage.PicklistValue{{Value: "P", Label: "Pending"}}}
	entry.Records[limited.visible].Fields["Stage__c"] = storage.StringValue("P")
	org.Objects["Entry__c"] = entry

	gen := storage.NewRuntimeIDGeneratorForOrg(org)
	put := func(object string, row storage.Record) storage.ID {
		state := org.Objects[object]
		id, err := gen.NextUnoccupied(object, state.Records)
		if err != nil {
			t.Fatal(err)
		}
		row.ID, row.Object = id, object
		state.PutRecord(id, row)
		org.Objects[object] = state
		return id
	}
	copyOf := func(object, field, value string) storage.Record {
		for _, row := range org.Objects[object].Records {
			if row.Fields[field].String == value {
				return row.Clone()
			}
		}
		t.Fatalf("no %s with %s %s", object, field, value)
		return storage.Record{}
	}
	set := copyOf("PermissionSet", "Name", "EntryAdmin")
	set.Fields["Name"] = storage.StringValue("SearchReader")
	setID := put("PermissionSet", set)
	object := copyOf("ObjectPermissions", "SobjectType", "Entry__c")
	object.Fields["ParentId"], object.Fields["SobjectType"] = storage.IDValue(setID), storage.StringValue("Account")
	object.Fields["PermissionsRead"] = storage.BooleanValue(true)
	object.Fields["PermissionsViewAllRecords"] = storage.BooleanValue(true)
	put("ObjectPermissions", object)
	for _, field := range []string{"Entry__c.Empty__c", "Entry__c.Stage__c", "Account.Industry", "Account.ParentId"} {
		grant := copyOf("FieldPermissions", "Field", "Entry__c.Visible__c")
		grant.Fields["ParentId"] = storage.IDValue(setID)
		grant.Fields["SobjectType"] = storage.StringValue(field[:strings.Index(field, ".")])
		grant.Fields["Field"] = storage.StringValue(field)
		grant.Fields["PermissionsRead"] = storage.BooleanValue(true)
		put("FieldPermissions", grant)
	}
	parent := put("Account", storage.Record{System: storage.SystemFields{OwnerID: limited.actor}, Fields: map[string]storage.Value{
		"Name": storage.StringValue("Upper"), "Industry": storage.StringValue("Banking")}})
	put("Account", storage.Record{System: storage.SystemFields{OwnerID: limited.actor}, Fields: map[string]storage.Value{
		"Name": storage.StringValue("Lower"), "Industry": storage.StringValue("ReadableNeedle"), "ParentId": storage.IDValue(parent),
		"Description": storage.StringValue("HiddenNeedle"), "Phone": storage.StringValue("5550100"), "Website": storage.StringValue("HiddenSite")}})
	for name := range org.Objects {
		if len(org.Objects[name].Records) != 0 {
			storage.RebuildObjectIndexes(org, name)
		}
	}
	if w := admin.request("POST", "sobjects/PermissionSetAssignment", fmt.Sprintf(`{"PermissionSetId":%q,"AssigneeId":%q}`, setID, limited.actor)); w.Code != 201 {
		t.Fatalf("assign: %d %s", w.Code, w.Body)
	}
	return limited, admin
}

// The name of an alias never reads a field of the record.
func TestRESTSearchAliasReadsNoField(t *testing.T) {
	limited, admin := limitedSearch(t)
	for _, tc := range []struct {
		object, find, argument string
		aliases                []string
		want                   map[string]any // by function
	}{
		{"Entry__c", "Visible", "Empty__c", []string{"Secret__c", "secret__c", "SECRET__C", "Visible__c", "visible__c", "OwnerId", "ownerid", "shown", "Missing__c"}, map[string]any{}},
		{"Entry__c", "Visible", "Stage__c", []string{"Secret__c", "secret__c", "SECRET__C", "Visible__c", "VISIBLE__C", "ownerid", "shown"}, map[string]any{"toLabel": "Pending", "FORMAT": "P", "convertCurrency": "P"}},
		{"Account", "Lower", "Parent.Industry", []string{"Description", "description", "DESCRIPTION", "Phone", "Industry", "industry", "shown"}, map[string]any{}},
	} {
		for _, function := range []string{"toLabel", "FORMAT", "convertCurrency"} {
			for _, alias := range tc.aliases {
				field := function + "(" + tc.argument + ") " + alias
				for name, f := range map[string]signedInFixture{"limited": limited, "administrator": admin} {
					_, rows, body := f.search(t, "FIND {"+tc.find+"} RETURNING "+tc.object+"(Id, "+field+" WHERE Name = '"+tc.find+"')")
					if len(rows) != 1 {
						t.Errorf("%s, %s: %s", name, field, body)
						continue
					}
					delete(rows[0], "attributes")
					delete(rows[0], "Id")
					if want := map[string]any{alias: tc.want[function]}; !reflect.DeepEqual(rows[0], want) {
						t.Errorf("%s, %s: %v, want %v", name, field, rows[0], want)
					}
				}
			}
		}
	}
	if _, rows, body := limited.search(t, "FIND {Visible} RETURNING Entry__c(Visible__c, toLabel(Stage__c) a, FORMAT(Stage__c) A, toLabel(Empty__c) visible__c WHERE Name = 'Visible')"); len(rows) != 1 ||
		rows[0]["Visible__c"] != "Sample" || rows[0]["a"] != "Pending" || rows[0]["A"] != "P" || rows[0]["visible__c"] != nil {
		t.Errorf("names in two cases: %s", body)
	}
	// A hidden field stays refused by name, also as the argument.
	for _, field := range []string{"Entry__c(Secret__c)", "Entry__c(secret__c)", "Entry__c(toLabel(Secret__c) shown)", "Account(Description)", "Account(FORMAT(Description) Name)", "Entry__c(Id ORDER BY Secret__c)", "Entry__c(Id WHERE Secret__c = 'Hidden')"} {
		if code, _, body := limited.search(t, "FIND {Visible} RETURNING "+field); code < 400 {
			t.Errorf("%s: %s", field, body)
		}
	}
}

// A user finds a record by the text of its readable fields only.
func TestRESTSearchMatchesReadableFieldsOnly(t *testing.T) {
	limited, admin := limitedSearch(t)
	for _, tc := range []struct {
		sosl     string
		readable bool
	}{
		{"FIND {Lower} RETURNING Account(Id)", true},
		{"FIND {Lower} IN NAME FIELDS RETURNING Account(Id)", true},
		{"FIND {ReadableNeedle} RETURNING Account(Id)", true},
		{"FIND {HiddenNeedle} RETURNING Account(Id)", false},
		{"FIND {HiddenNeedl*} RETURNING Account(Id)", false},
		{"FIND {HiddenNeedle OR Nothing} RETURNING Account(Id)", false},
		{"FIND {5550100} IN PHONE FIELDS RETURNING Account(Id)", false},
		{"FIND {HiddenSite} IN NAME FIELDS RETURNING Account(Id)", false},
		{"FIND {Visible} RETURNING Entry__c(Id WHERE Name = 'Visible')", true},
		{"FIND {Sample} RETURNING Entry__c(Id WHERE Name = 'Visible')", true},
		{"FIND {Hidden} RETURNING Entry__c(Id WHERE Name = 'Visible')", false},
	} {
		if _, rows, body := admin.search(t, tc.sosl); len(rows) != 1 {
			t.Errorf("administrator, %s: %s", tc.sosl, body)
		}
		if _, rows, body := limited.search(t, tc.sosl); (len(rows) == 1) != tc.readable || !strings.Contains(body, "searchRecords") {
			t.Errorf("limited, %s: %s", tc.sosl, body)
		}
	}
	// The hidden text does not take back a match of the other operand.
	if _, rows, body := limited.search(t, "FIND {Lower AND NOT HiddenNeedle} RETURNING Account(Id)"); len(rows) != 1 {
		t.Errorf("negated hidden text: %s", body)
	}
}

// Search.query in user mode had the same fallback from an alias to a field.
func TestApexSearchAliasReadsNoField(t *testing.T) {
	limited, _ := limitedSearch(t)
	for _, tc := range []struct {
		returning string
		reads     []string
	}{
		{"Entry__c(Id, toLabel(Empty__c) secret__c WHERE Name = 'Visible')", []string{"secret__c", "Secret__c", "SECRET__C"}},
		{"Entry__c(Id, FORMAT(Empty__c) SECRET__C WHERE Name = 'Visible')", []string{"secret__c", "Secret__c", "SECRET__C"}},
		{"Entry__c(Id, convertCurrency(Empty__c) Secret__c WHERE Name = 'Visible')", []string{"secret__c", "Secret__c"}},
		// Without an alias the JSON of the row showed the field.
		{"Entry__c(Id, Visible__c WHERE Name = 'Visible')", nil},
		{"Account(Id, toLabel(Parent.Industry) Description WHERE Name = 'Lower')", []string{"Description", "description"}},
		{"Account(Id, FORMAT(Parent.Industry) description WHERE Name = 'Lower')", []string{"Description", "description"}},
	} {
		sosl := "FIND {" + map[bool]string{true: "Lower", false: "Visible"}[strings.HasPrefix(tc.returning, "Account")] + "} RETURNING " + tc.returning
		source := "SObject row = Search.query('" + strings.ReplaceAll(sosl, "'", `\'`) + "', AccessLevel.USER_MODE)[0][0]; List<Object> read = new List<Object>();"
		for _, name := range tc.reads {
			source += "read.add(row.get('" + name + "'));"
		}
		program, err := vm.CompileAnonymousWithOptions(source+"System.debug(JSON.serialize(read)); System.debug(JSON.serialize(row));", vm.CompileOptions{APIVersion: "62.0"})
		if err != nil {
			t.Fatal(err)
		}
		org := *limited.s.Org
		machine := vm.New(nil)
		machine.SetOrg(&org)
		machine.SetCurrentUser(org.Objects["User"].Records[limited.actor])
		result, err := machine.Execute(program)
		if err != nil {
			t.Errorf("%s: %v", tc.returning, err)
			continue
		}
		var read []any
		if err := json.Unmarshal([]byte(result.Debug[0]), &read); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(read, make([]any, len(tc.reads))) || strings.Contains(result.Debug[1], `"Hidden"`) || strings.Contains(result.Debug[1], "HiddenNeedle") {
			t.Errorf("%s: %s %s", tc.returning, result.Debug[0], result.Debug[1])
		}
	}
}

// A sort field that the user cannot read is refused, not left out of the order
// (sosl_order_access/org.tsv orderUnreadable, 62.0 and 67.0).
func TestApexSearchRefusesAHiddenSortField(t *testing.T) {
	limited, _ := limitedSearch(t)
	for field, refused := range map[string]bool{"Secret__c": true, "Visible__c": false} {
		program, err := vm.CompileAnonymousWithOptions(`String said = 'found';
try { said += Search.query('FIND {Visible} RETURNING Entry__c(Id ORDER BY `+field+`)', AccessLevel.USER_MODE)[0].size(); }
catch (QueryException e) { said = e.getMessage(); }
System.debug(said);`, vm.CompileOptions{APIVersion: "62.0"})
		if err != nil {
			t.Fatal(err)
		}
		org := *limited.s.Org
		machine := vm.New(nil)
		machine.SetOrg(&org)
		machine.SetCurrentUser(org.Objects["User"].Records[limited.actor])
		result, err := machine.Execute(program)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.HasPrefix(result.Debug[0], "No such column '"+field+"' on entity 'Entry__c'"); got != refused || !refused && !strings.HasPrefix(result.Debug[0], "found") {
			t.Errorf("%s: %s", field, result.Debug[0])
		}
	}
}
