package vm

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"testing"
)

// Native rows (pagination_cursor_fetch/org.tsv postCreationDelete, saved-class
// @IsTest runs at APIs 66.0/67.0; the same-day 62.0 capture produced identical
// values): after a row in a pagination cursor's scope is deleted post-creation,
// a fetchPage(0, 1) skips the deleted row, returns the next live row, reports
// one deleted record and advances the next index past the skipped row. The
// control window before the delete returns the first live row, no deleted
// records and next index 1.
func TestPaginationCursorPostCreationDelete(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
insert new List<Account>{
    new Account(Name = 'G4 A'),
    new Account(Name = 'G4 B'),
    new Account(Name = 'G4 C')
};
List<Account> scope = [SELECT Id FROM Account WHERE Name LIKE 'G4 %' ORDER BY Name];
Database.PaginationCursor control = Database.getPaginationCursor('SELECT Id FROM Account WHERE Name LIKE ''G4 %'' ORDER BY Name');
Database.CursorFetchResult before = control.fetchPage(0, 1);
System.assertEquals(1, before.getRecords().size(), 'control page size');
System.assertEquals(scope[0].Id, before.getRecords()[0].get('Id'), 'control returns the first live row');
System.assertEquals(0, before.getNumDeletedRecords(), 'control deleted records');
System.assertEquals(1, before.getNextIndex(), 'control next index');
Database.PaginationCursor cursor = Database.getPaginationCursor('SELECT Id FROM Account WHERE Name LIKE ''G4 %'' ORDER BY Name');
Account victim = new Account(Id = scope[0].Id);
delete victim;
List<Account> remaining = [SELECT Id FROM Account WHERE Id = :victim.Id];
System.assertEquals(true, remaining.isEmpty(), 'victim deleted');
Database.CursorFetchResult page = cursor.fetchPage(0, 1);
System.assertEquals(1, page.getRecords().size(), 'page size');
System.assertEquals(scope[1].Id, page.getRecords()[0].get('Id'), 'first record is the next live row');
System.assertEquals(true, page.getRecords()[0].get('Id') != victim.Id, 'first record is not the victim');
System.assertEquals(1, page.getNumDeletedRecords(), 'deleted records');
System.assertEquals(2, page.getNextIndex(), 'next index');
`, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestPaginationCursorFullPageDeletionRetainsBaseline(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
insert new List<Account>{new Account(Name='Page A'), new Account(Name='Page B'), new Account(Name='Page C')};
List<Account> scope = [SELECT Id FROM Account WHERE Name LIKE 'Page %' ORDER BY Name];
Database.PaginationCursor cursor = Database.getPaginationCursor('SELECT Id FROM Account WHERE Name LIKE ''Page %'' ORDER BY Name');
delete new Account(Id=scope[1].Id);
Database.CursorFetchResult first = cursor.fetchPage(0, 1);
System.assertEquals(scope[0].Id, first.getRecords()[0].get('Id'));
System.assertEquals(1, first.getNumDeletedRecords());
System.assertEquals(2, first.getNextIndex());
Database.CursorFetchResult second = cursor.fetchPage(first.getNextIndex(), 1);
System.assertEquals(scope[2].Id, second.getRecords()[0].get('Id'));
System.assertEquals(0, second.getNumDeletedRecords());
System.assertEquals(0, second.getNextIndex());
`, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// API 50–68 scalar and list updates were captured in disposable Developer
// scratch orgs on both anonymous and saved @IsTest routes.
func TestFailedUpdateGetIDNativeConformance(t *testing.T) {
	f, err := os.Open("testdata/conformance/failed_update_id/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+19*4 {
		t.Fatalf("expected four native rows per API, got %d", len(rows)-1)
	}
	seen := make(map[string]bool)
	for _, row := range rows[1:] {
		key := strings.Join(row[:3], "/")
		if seen[key] {
			t.Fatalf("duplicate native row %s", key)
		}
		seen[key] = true
	}
	for version := 50; version <= 68; version++ {
		for _, route := range []string{"anonymous", "istest"} {
			for _, shape := range []string{"scalar", "list"} {
				key := fmt.Sprintf("%d.0/%s/%s", version, route, shape)
				if !seen[key] {
					t.Fatalf("missing native row %s", key)
				}
			}
		}
	}
	expectedGetID := map[string]string{"null": "null", "recordId": "a.Id"}
	for _, row := range rows[1:] {
		t.Run(row[0]+"/"+row[1]+"/"+row[2], func(t *testing.T) {
			update := `Database.SaveResult result = Database.update(a, false);`
			if row[2] == "list" {
				update = `List<Database.SaveResult> results = Database.update(new List<Account>{a}, false); Database.SaveResult result = results[0];`
			}
			expected, ok := expectedGetID[row[3]]
			if !ok {
				t.Fatalf("unexpected native value %q", row[3])
			}
			source := `Account a = new Account(Name='valid'); insert a; a.Name = null; ` + update +
				` System.assertEquals(false, result.isSuccess()); System.assertEquals(` + expected + `, result.getId());`
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: row[0]})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			org := testDataOrg()
			account := org.Objects["Account"]
			name := account.Definition.Fields["Name"]
			name.Required = true
			account.Definition.Fields["Name"] = name
			org.Objects["Account"] = account
			machine.SetOrg(&org)
			if row[1] == "anonymous" {
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
				return
			}
			if row[1] != "istest" {
				t.Fatalf("unexpected route %q", row[1])
			}
			machine.EnableTestContext()
			method := Method{Name: "GetIDFallback.probe", ClassName: "GetIDFallback", APIVersion: row[0], IsStatic: true, Access: "public", ReturnType: "void", Modifiers: []string{"istest"}, Program: program}
			if err := machine.RegisterClass(Class{Name: "GetIDFallback", APIVersion: row[0], Modifiers: []string{"istest"}, Methods: map[string]Method{"probe": method}}); err != nil {
				t.Fatal(err)
			}
			if _, err := machine.CallStatic(method.Name, nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// The saved-class API 53 list update retains the failed record ID.
func TestFailedUpdateGetIDSavedClassBoundary(t *testing.T) {
	source := `Account a = new Account(Name='valid'); insert a; a.Name = null; List<Database.SaveResult> results = Database.update(new List<Account>{a}, false); System.assertEquals(false, results[0].isSuccess()); System.assertEquals(a.Id, results[0].getId());`
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "53.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	account := org.Objects["Account"]
	name := account.Definition.Fields["Name"]
	name.Required = true
	account.Definition.Fields["Name"] = name
	org.Objects["Account"] = account
	machine.SetOrg(&org)
	machine.EnableTestContext()
	method := Method{Name: "GetIDFallback.probe", ClassName: "GetIDFallback", APIVersion: "53.0", IsStatic: true, Access: "public", ReturnType: "void", Modifiers: []string{"istest"}, Program: program}
	if err := machine.RegisterClass(Class{Name: "GetIDFallback", APIVersion: "53.0", Modifiers: []string{"istest"}, Methods: map[string]Method{"probe": method}}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.CallStatic(method.Name, nil); err != nil {
		t.Fatal(err)
	}
}
