package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSiteDetailInternalRecordReadsAPI67(t *testing.T) {
	for _, tc := range []struct {
		name string
		apex string
	}{
		{"cursor-fetch", "Database.Cursor handle = Database.getCursor(query); System.assertEquals(1, handle.getNumRecords()); SiteDetail detail = (SiteDetail)handle.fetch(0, 1)[0];"},
		{"locator-next", "Database.QueryLocatorIterator rows = Database.getQueryLocator(query).iterator(); System.assert(rows.hasNext()); SiteDetail detail = (SiteDetail)rows.next(); System.assert(!rows.hasNext());"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.SeedProjectVisualforceSite(&org, "Root", "Root", "", true, false, false, nil, "")
			storage.SeedProjectVisualforceSite(&org, "Other", "Other", "other", true, false, false, nil, "")
			program, err := CompileAnonymousWithOptions(`
String query = 'SELECT Id, DurableId FROM SiteDetail WHERE DurableId = \'0DM000000000001\'';
`+tc.apex+`
System.assertEquals('0DM000000000001', detail.DurableId);
Id detailId = detail.Id;
List<List<SObject>> groups = Search.query('FIND {needle} RETURNING SiteDetail(Id)');
System.assertEquals(1, groups.size());
System.assertEquals(0, groups[0].size());
try {
    Database.query('SELECT Id FROM SiteDetail WHERE Id = :detailId');
    System.assert(false, 'A user query still requires DurableId');
} catch (QueryException e) {
    System.assert(e.getMessage().contains('a filter on a reified column is required'), e.getMessage());
}
`, CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}

	t.Run("visualforce-projection", func(t *testing.T) {
		org := storage.NewOrgState()
		org.APIVersion = "67.0"
		storage.SeedProjectVisualforceSite(&org, "Root", "Root", "", true, false, false, nil, "")
		machine := New(nil)
		machine.SetOrg(&org)
		machine.currentMethod = Method{APIVersion: "67.0"}

		details := storage.SiteDetailReadView(&org).Objects["SiteDetail"].Records
		if len(details) != 1 {
			t.Fatalf("derived %d Site details, want 1", len(details))
		}
		for id := range details {
			for _, lookupID := range []storage.ID{id, storage.IDIdentityKey(id)} {
				partial := Object("SiteDetail")
				partial.Fields["Id"] = platformScalar("Id", string(lookupID))
				projection, err := machine.standardControllerFieldProjection(partial, List(String("DurableId")))
				if err != nil {
					t.Fatal(err)
				}
				if _, value, present := objectFieldValue(projection, "DurableId"); !present || value.Text != "0DM000000000001" {
					t.Errorf("projected DurableId = %v, present=%t", value, present)
				}
			}
		}
	})
}
