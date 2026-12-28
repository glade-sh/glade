package server

import (
	"encoding/json"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func (f signedInFixture) search(t *testing.T, sosl string) (int, []map[string]any, string) {
	t.Helper()
	w := f.request("GET", "search?q="+url.QueryEscape(sosl), "")
	var found struct{ SearchRecords []map[string]any }
	if w.Code == 200 {
		if err := json.Unmarshal(w.Body.Bytes(), &found); err != nil {
			t.Fatal(err)
		}
	}
	return w.Code, found.SearchRecords, w.Body.String()
}

// Each case runs as an administrator and as a user whose permissions are checked.
func eachSearchUser(t *testing.T, run func(*testing.T, signedInFixture)) {
	for _, name := range []string{"administrator", "signed in"} {
		t.Run(name, func(t *testing.T) {
			f := signedInServer(t, "Standard User", "68.0", 2)
			if name == "administrator" {
				f.actor = ""
			}
			run(t, f)
		})
	}
}

func TestRESTSearchLeavesOutDeletedRecords(t *testing.T) {
	eachSearchUser(t, func(t *testing.T, f signedInFixture) {
		const find = "FIND {Visible} RETURNING Entry__c(Id,Name WHERE Name = 'Visible')"
		if _, rows, body := f.search(t, find); len(rows) != 2 {
			t.Fatalf("before the delete: %s", body)
		}
		if w := f.request("DELETE", "sobjects/Entry__c/"+string(f.visible), ""); w.Code != 204 {
			t.Fatalf("delete: %d %s", w.Code, w.Body)
		}
		_, rows, body := f.search(t, find)
		if len(rows) != 1 || rows[0]["Id"] == string(f.visible) {
			t.Errorf("after the delete: %s", body)
		}
	})
}

func TestRESTSearchReturnsFilledSystemFields(t *testing.T) {
	eachSearchUser(t, func(t *testing.T, f signedInFixture) {
		object := f.s.Org.Objects["Entry__c"]
		row := object.Records[f.visible]
		owner := row.System.OwnerID
		row.System = storage.SystemFields{OwnerID: owner, CreatedByID: owner, LastModifiedByID: owner,
			CreatedDate: "2026-01-02T03:04:05.000+0000", LastModifiedDate: "2026-02-03T04:05:06.000+0000", SystemModstamp: "2026-03-04T05:06:07.000+0000"}
		object.Records[f.visible] = row
		want := map[string]any{"Name": "Visible", "OwnerId": string(owner), "CreatedById": string(owner), "LastModifiedById": string(owner), "IsDeleted": false,
			"CreatedDate": row.System.CreatedDate, "LastModifiedDate": row.System.LastModifiedDate, "SystemModstamp": row.System.SystemModstamp}
		_, rows, body := f.search(t, "FIND {Visible} RETURNING Entry__c(Id,Name,OwnerId,CreatedById,LastModifiedById,IsDeleted,CreatedDate,LastModifiedDate,SystemModstamp WHERE Id = '"+string(f.visible)+"')")
		if len(rows) != 1 {
			t.Fatal(body)
		}
		for name, value := range want {
			if rows[0][name] != value {
				t.Errorf("%s = %v, want %v", name, rows[0][name], value)
			}
		}
	})
}

func TestRESTSearchReturnsParentFields(t *testing.T) {
	eachSearchUser(t, func(t *testing.T, f signedInFixture) {
		users := f.s.Org.Objects["User"]
		owner := f.s.Org.Objects["Entry__c"].Records[f.visible].System.OwnerID
		users.Records[owner].Fields["Username"] = storage.StringValue("owner@example.test")
		_, rows, body := f.search(t, "FIND {Visible} RETURNING Entry__c(Id,Owner.Username WHERE Id = '"+string(f.visible)+"')")
		if len(rows) != 1 {
			t.Fatal(body)
		}
		if parent, ok := rows[0]["Owner"].(map[string]any); !ok || parent["Username"] != "owner@example.test" {
			t.Error(body)
		}
	})
}

func TestRESTSearchRefusesWhatApexRefuses(t *testing.T) {
	eachSearchUser(t, func(t *testing.T, f signedInFixture) {
		for _, tc := range []struct{ sosl, message string }{
			{"FIND {Visible} RETURNING Entry__c(Id LIMIT -1)", "Limit must be a non-negative value"},
			{"FIND {Nothing} RETURNING Entry__c(Id LIMIT -1)", "Limit must be a non-negative value"},
			{"FIND {Visible} RETURNING Entry__c(Id LIMIT 2001)", "Maximum entity limit is 2000"},
			{"FIND {Visible} RETURNING Entry__c(Id) LIMIT 2001", "maximum limit of search results is 2000"},
			{"FIND {Visible} RETURNING Entry__c(Id OFFSET -1)", "SOSL offset should be between 0 and 2000"},
			{"FIND {Visible} RETURNING Entry__c(Id,Id)", "duplicate field selected: Id"},
			{"FIND {V} RETURNING Entry__c(Id)", "search term must be longer than one character"},
		} {
			code, _, body := f.search(t, tc.sosl)
			if code != 400 || !strings.Contains(body, `"message":"`+tc.message) || !strings.Contains(body, "MALFORMED_QUERY") {
				t.Errorf("%s: %d %.200s", tc.sosl, code, body)
			}
		}
		// An administrator gets the general answer for a search that does not parse.
		if code, _, body := f.search(t, "FIND {Visible} RETURNING Entry__c(Id) LIMIT -1"); code < 400 {
			t.Errorf("negative limit of the search: %d %.200s", code, body)
		}
	})
}

// apexSearchValues gives the named values of the only row that Search.query
// finds. At 62.0 an anonymous body searches in system mode.
func apexSearchValues(t *testing.T, org storage.OrgState, sosl string, names []string) (map[string]any, error) {
	t.Helper()
	source := "SObject row = Search.query('" + strings.ReplaceAll(sosl, "'", `\'`) + "')[0][0]; Map<String, Object> found = new Map<String, Object>();"
	for _, name := range names {
		source += "found.put('" + name + "', row.get('" + name + "'));"
	}
	program, err := vm.CompileAnonymousWithOptions(source+"System.debug(JSON.serialize(found));", vm.CompileOptions{APIVersion: "62.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := vm.New(nil)
	machine.SetOrg(&org)
	result, err := machine.Execute(program)
	if err != nil {
		return nil, err
	}
	var values map[string]any
	if err := json.Unmarshal([]byte(result.Debug[0]), &values); err != nil {
		t.Fatal(err)
	}
	return values, nil
}

// One search has the same answer over REST and in Apex, for each function that
// RETURNING takes.
func TestRESTSearchFunctionsMatchApex(t *testing.T) {
	eachSearchUser(t, func(t *testing.T, f signedInFixture) {
		object := f.s.Org.Objects["Entry__c"]
		for name, field := range map[string]storage.Field{
			"Stage__c":  {Type: storage.FieldPicklist, PicklistValues: []storage.PicklistValue{{Value: "P", Label: "Pending"}}},
			"Amount__c": {Type: storage.FieldDecimal, DisplayType: "CURRENCY"},
			"Day__c":    {Type: storage.FieldDate},
			"Empty__c":  {Type: storage.FieldPicklist},
		} {
			field.APIName = name
			object.Definition.Fields[name] = field
		}
		row := object.Records[f.visible]
		row.System.CreatedDate = "2026-01-02T03:04:05.000+0000"
		row.Fields["Stage__c"] = storage.StringValue("P")
		row.Fields["Amount__c"] = storage.DecimalValue("1234.5")
		row.Fields["Day__c"] = storage.DateValue("2026-03-04")
		object.Records[f.visible] = row
		f.s.Org.Objects["Entry__c"] = object
		grantEntryFields(t, f, "Stage__c", "Amount__c", "Day__c", "Empty__c")
		for _, tc := range []struct {
			fields string
			want   map[string]any
		}{
			{"toLabel(Stage__c)", map[string]any{"Stage__c": "Pending"}},
			{"toLabel(stage__c)", map[string]any{"Stage__c": "Pending"}},
			{"toLabel(Stage__c) shown", map[string]any{"shown": "Pending"}},
			{"Stage__c, toLabel(Stage__c) shown", map[string]any{"Stage__c": "P", "shown": "Pending"}},
			{"Name, toLabel(Empty__c) shown", map[string]any{"Name": "Visible", "shown": nil}},
			{"convertCurrency(Amount__c) shown", map[string]any{"shown": 1234.5}},
			{"Amount__c, convertCurrency(Amount__c) shown", map[string]any{"Amount__c": 1234.5, "shown": 1234.5}},
			{"FORMAT(Amount__c) shown", map[string]any{"shown": "1234.5"}},
			{"format(Day__c) shown", map[string]any{"shown": "2026-03-04"}},
			{"FORMAT(Empty__c) shown, convertCurrency(Empty__c) other", map[string]any{"shown": nil, "other": nil}},
			{"FORMAT(CreatedDate) shown", map[string]any{"shown": "2026-01-02T03:04:05.000+0000"}},
			{"toLabel(Stage__c) a, FORMAT(Amount__c) b, convertCurrency(Amount__c) c", map[string]any{"a": "Pending", "b": "1234.5", "c": 1234.5}},
		} {
			sosl := "FIND {Visible} RETURNING Entry__c(Id, " + tc.fields + " WHERE Id = '" + string(f.visible) + "')"
			_, rows, body := f.search(t, sosl)
			if len(rows) != 1 {
				t.Errorf("%s: %s", tc.fields, body)
				continue
			}
			delete(rows[0], "attributes")
			delete(rows[0], "Id")
			if !reflect.DeepEqual(rows[0], tc.want) {
				t.Errorf("%s: REST %v, want %v", tc.fields, rows[0], tc.want)
			}
			names := make([]string, 0, len(tc.want))
			for name := range tc.want {
				names = append(names, name)
			}
			apex, err := apexSearchValues(t, *f.s.Org, sosl, names)
			if err != nil || !reflect.DeepEqual(apex, tc.want) {
				t.Errorf("%s: Apex %v %v, want %v", tc.fields, apex, err, tc.want)
			}
		}
		// Only toLabel can go without an alias, and FIELDS is no function here.
		for _, fields := range []string{"FORMAT(Amount__c)", "convertCurrency(Amount__c)", "FIELDS(ALL)"} {
			sosl := "FIND {Visible} RETURNING Entry__c(Id, " + fields + ")"
			if code, _, body := f.search(t, sosl); code < 400 {
				t.Errorf("%s: REST accepted %s", fields, body)
			}
			if _, err := apexSearchValues(t, *f.s.Org, sosl, nil); err == nil {
				t.Errorf("%s: Apex accepted", fields)
			}
		}
	})
}

// grantEntryFields gives every reader of Visible__c the same access to fields.
func grantEntryFields(t *testing.T, f signedInFixture, fields ...string) {
	t.Helper()
	permissions := f.s.Org.Objects["FieldPermissions"]
	var grants []storage.Record
	for _, row := range permissions.Records {
		if row.Fields["Field"].String == "Entry__c.Visible__c" {
			grants = append(grants, row)
		}
	}
	if len(grants) == 0 {
		t.Fatal("no field permission to copy")
	}
	gen := storage.NewRuntimeIDGeneratorForOrg(f.s.Org)
	for _, grant := range grants {
		for _, field := range fields {
			id, err := gen.NextUnoccupied("FieldPermissions", permissions.Records)
			if err != nil {
				t.Fatal(err)
			}
			row := grant.Clone()
			row.ID = id
			row.Fields["Field"] = storage.StringValue("Entry__c." + field)
			permissions.PutRecord(id, row)
		}
	}
	f.s.Org.Objects["FieldPermissions"] = permissions
	storage.RebuildObjectIndexes(f.s.Org, "FieldPermissions")
}
