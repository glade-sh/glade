package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The short lookup and long Account key force an identity scan on each
// uncached parent lookup. Count scans across the search, including setup
// of the sharing pass, without opening a pass in the test.
func TestSharingSearchControlledContacts(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer SetBoundTier(bound)()
			m := junctionMatrixMachine(t, "62.0", "no_shares", "U1")
			storage.EnsureStandardObject(m.Org, "Account")
			storage.EnsureStandardObject(m.Org, "Contact")
			accounts := storage.NewObjectState(m.Org.Objects["Account"].Definition)
			contacts := storage.NewObjectState(m.Org.Objects["Contact"].Definition)
			accounts.Definition.SharingModel = "Private"
			contacts.Definition.SharingModel = "ControlledByParent"
			const short = "001000000000001"
			full := storage.ID(storage.ID18(short))
			accounts.PutRecord(full, storage.Record{Object: "Account", ID: full, System: storage.SystemFields{OwnerID: storage.ID(junctionMatrixUsers["U2"])}})
			const count = 2000
			m.fixedSearchResultsSet = true
			for i := range count {
				id := storage.ID(fmt.Sprintf("003%012d", i+1))
				contacts.PutRecord(id, storage.Record{Object: "Contact", ID: id, System: storage.SystemFields{OwnerID: storage.ID(m.currentUserID())}, Fields: map[string]storage.Value{"AccountId": storage.IDValue(short), "LastName": storage.StringValue("Match")}})
				m.fixedSearchResults = append(m.fixedSearchResults, String(string(id)))
			}
			m.Org.Objects["Account"], m.Org.Objects["Contact"] = accounts, contacts
			body, err := CompileAnonymousWithOptions(`
    List<List<SObject>> rows=Search.query('FIND {Match} RETURNING Contact(Id)');
    return rows[0].size();
   `, CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			class := Class{Name: "SearchReader", APIVersion: "62.0", Modifiers: []string{"with sharing"}}
			if err := m.RegisterClass(class); err != nil {
				t.Fatal(err)
			}
			method := Method{Name: class.Name + ".count", ClassName: class.Name, IsStatic: true, APIVersion: class.APIVersion, SourceContextBound: true, SharingMode: "with sharing", Program: body}
			before := storage.RecordIdentityScanCount()
			rows, err := m.callMethod(method, nil, &Result{})
			if err != nil {
				t.Fatal(err)
			}
			if rows.Kind != ValueInt || rows.Int != count {
				t.Fatalf("found %v, want %d Contacts", rows, count)
			}
			scans := storage.RecordIdentityScanCount() - before
			t.Logf("%d contacts, %d identity scans", count, scans)
			if scans != 1 || m.recordAccess != nil {
				t.Fatalf("search used %d scans, open pass = %v", scans, m.recordAccess != nil)
			}
		})
	}
}
