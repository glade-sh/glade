package gladecli

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func siteP1Fixture(records ...storage.FixtureRecord) storage.FixtureObject {
	return storage.FixtureObject{Name: "Site", Records: records}
}

// An ID-less Site seed after a schema refresh must allocate a new ID and keep
// the saved Site.
func TestOpenDBStoreSchemaRefreshKeepsSiteAllocationSequence(t *testing.T) {
	root := t.TempDir()
	writeSiteActivityProject(t, root, ".unused")
	writeSiteTestPrefix(t, root, "")
	store, org := openSiteDB(t, root)
	existing := queryOneSiteDBRow(t, org, "SELECT Id FROM Site WHERE Name = 'SyntheticSite'").ID
	applySiteTestFixture(t, &org, siteP1Fixture(storage.FixtureRecord{ID: existing, Fields: map[string]storage.Value{
		"Name": storage.StringValue("SyntheticSite"), "SiteType": storage.StringValue("Visualforce"),
		"Description": storage.StringValue("Existing community support"),
	}}))
	requireSiteTestSuccess(t, store.Save(org))
	requireSiteTestSuccess(t, store.Close())
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/Account/fields/Added__c.field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Added__c</fullName><label>Added</label><type>Text</type><length>80</length></CustomField>`)
	store, org = openSiteDB(t, root)
	applySiteTestFixture(t, &org, siteP1Fixture(storage.FixtureRecord{Fields: map[string]storage.Value{
		"Name": storage.StringValue("NewPortal"), "SiteType": storage.StringValue("Visualforce"),
	}}))
	requireSiteTestSuccess(t, store.Save(org))
	saved := org.Objects["Site"].Records[existing]
	if saved.Fields["Name"].String != "SyntheticSite" || saved.Fields["Description"].String != "Existing community support" {
		t.Fatalf("ID-less seed overwrote the saved Site: %+v", saved.Fields)
	}
	if got := queryOneSiteDBRow(t, org, "SELECT Id FROM Site WHERE Name = 'NewPortal'").ID; storage.IDsEqual(got, existing) {
		t.Fatalf("new Site reused ID %s", got)
	}
}

// A Site fixture that omits SiteType must not become eligible for the project
// activity refresh on a later read.
func TestOpenDBStoreReadKeepsImportedSiteActivity(t *testing.T) {
	root := t.TempDir()
	writeSiteActivityProject(t, root, ".site-meta.xml")(false)
	store, org := openSiteDB(t, root)
	site := queryOneSiteDBRow(t, org, "SELECT Id, GuestUserId FROM Site WHERE Name = 'SyntheticSite'")
	oldGuest := org.Objects["User"].Records[site.Fields["GuestUserId"].ID]
	applySiteTestFixture(t, &org,
		storage.FixtureObject{Name: "User", Records: []storage.FixtureRecord{{ID: "005000000000ABC", Fields: map[string]storage.Value{
			"Username": storage.StringValue("imported.guest@example.invalid"), "LastName": storage.StringValue("Imported Guest"),
			"ProfileId": oldGuest.Fields["ProfileId"], "UserType": storage.StringValue("Guest"), "IsActive": storage.BooleanValue(true),
		}}}},
		siteP1Fixture(storage.FixtureRecord{ID: site.ID, Fields: map[string]storage.Value{
			"Name": storage.StringValue("SyntheticSite"), "IsActive": storage.BooleanValue(true),
			"GuestUserId": storage.IDValue("005000000000ABC"),
		}}))
	requireSiteTestSuccess(t, store.Save(org))
	requireSiteTestSuccess(t, store.Close())
	_, org = openSiteDB(t, root)
	if !org.Objects["Site"].Records[site.ID].Fields["IsActive"].Boolean || !org.Objects["User"].Records["005000000000ABC"].Fields["IsActive"].Boolean {
		t.Fatal("db read deactivated the imported Site or its guest")
	}
}

// Restoring a full export must remove a field that was added after the backup.
func TestSiteFixtureRestoreDropsFieldAddedAfterBackup(t *testing.T) {
	root := t.TempDir()
	writeSiteActivityProject(t, root, ".unused")
	writeSiteTestPrefix(t, root, "")
	_, org := openSiteDB(t, root)
	id := queryOneSiteDBRow(t, org, "SELECT Id FROM Site WHERE Name = 'SyntheticSite'").ID
	backup := storage.FixtureFromOrg(org)
	sites := org.Objects["Site"]
	row := sites.Records[id].Clone()
	row.Fields["Description"] = storage.StringValue("Temporary maintenance")
	sites.PutRecord(id, row)
	org.Objects["Site"] = sites
	requireSiteTestSuccess(t, storage.ApplyFixture(&org, backup))
	if _, kept := org.Objects["Site"].Records[id].Fields["Description"]; kept {
		t.Fatal("restore kept a Site field added after the backup")
	}
}

// A separately imported Site with the deployed Site's name keeps its own prefix.
func TestOpenDBStoreKeepsPrefixOfSeparateImportedSite(t *testing.T) {
	root := t.TempDir()
	writeSiteActivityProject(t, root, ".unused")
	writeSiteTestPrefix(t, root, "")
	store, org := openSiteDB(t, root)
	applySiteTestFixture(t, &org, siteP1Fixture(storage.FixtureRecord{ID: "0DM000000000XYZ", Fields: map[string]storage.Value{
		"Name": storage.StringValue("SyntheticSite"), "SiteType": storage.StringValue("Visualforce"),
	}}))
	requireSiteTestSuccess(t, store.Save(org))
	requireSiteTestSuccess(t, store.Close())
	writeSiteTestPrefix(t, root, "project-path")
	_, org = openSiteDB(t, root)
	if got, ok := org.Objects["Site"].Records["0DM000000000XYZ"].Fields["UrlPathPrefix"]; ok && got.String != "" {
		t.Fatalf("project prefix was written onto the imported Site: %q", got.String)
	}
}
