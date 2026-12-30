package gladecli

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestProjectRefreshUpdatesOrganizationSeedEdition(t *testing.T) {
	current := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&current)
	projectOrg := current.Clone()
	storage.ApplyProjectOrgShape(&projectOrg, []string{project.StandardFieldEditionEnterprise})
	for _, fixture := range []bool{false, true} {
		want := "Enterprise Edition"
		if fixture {
			want = "Developer Edition"
			// Import the exact generated fields, including the current edition.
			seed := current.Objects["Organization"].Records[storage.ID(storage.DefaultOrgID)]
			rows := []storage.FixtureRecord{{ID: seed.ID, Fields: seed.Fields}}
			org := storage.Fixture{Objects: []storage.FixtureObject{{Name: "Organization", Records: rows}}}
			if err := storage.ApplyFixture(&current, org); err != nil {
				t.Fatal(err)
			}
		}
		for _, schemaChanged := range []bool{false, true} {
			refreshed, err := refreshDBProjectBinding("", "", current.Clone(), projectOrg, storage.ProjectBinding{}, nil, 0, schemaChanged, false)
			if err != nil {
				t.Fatal(err)
			}
			edition := refreshed.Objects["Organization"].Records[storage.ID(storage.DefaultOrgID)].Fields["OrganizationType"]
			if edition.String != want {
				t.Errorf("fixture %t, schema changed %t: got %q, want %q", fixture, schemaChanged, edition.String, want)
			}
		}
	}
}

func TestDBUpgradeFromV0316PreservesFixtureObject(t *testing.T) {
	run := restoreV0316UpgradeDB(t)

	for range 2 {
		var query struct {
			TotalSize int
			Records   []struct{ ID string }
		}
		decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Id FROM UpgradeLocal__c"), "db query", &query)
		if query.TotalSize != 1 || len(query.Records) != 1 || query.Records[0].ID != "a99000000000001" {
			t.Fatalf("query did not return the original fixture row: %+v", query)
		}
	}
	fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
	if err != nil {
		t.Fatal(err)
	}
	for _, object := range fixture.Objects {
		if object.Name == "UpgradeLocal__c" {
			if len(object.Records) != 1 || object.Records[0].ID != "a99000000000001" ||
				!storage.ValuesEqual(object.Records[0].Fields["Name"], storage.StringValue("Upgrade local data")) {
				t.Fatal("export did not preserve the original fixture row")
			}
			return
		}
	}
	t.Fatal("export omitted UpgradeLocal__c")
}

func TestDBReseedPreservesLegacySalesforceLicenseUsage(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	dbPath := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, dbPath)
	run("inspect")

	// Simulate a legacy database that persisted a noncanonical field key.
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	_, updateErr := db.Exec(`update records
		set record_json = json_set(json_remove(record_json, '$.fields.UsedLicenses'),
			'$.fields.usedlicenses', json('{"kind":"integer","integer":2}'))
		where object_name = 'UserLicense' and id = ?`, "100000000000001")
	closeErr := db.Close()
	if updateErr != nil {
		t.Fatal(updateErr)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}

	checkUsage := func(run func(...string) []byte) {
		t.Helper()
		var query struct {
			Records []struct{ TotalLicenses, UsedLicenses int }
		}
		decodeCLIEnvelopeData(t, run("query", "--json",
			"SELECT TotalLicenses, UsedLicenses FROM UserLicense WHERE Name = 'Salesforce'"), "db query", &query)
		if len(query.Records) != 1 || query.Records[0].TotalLicenses != 2 || query.Records[0].UsedLicenses != 2 {
			t.Errorf("Salesforce license rows = %+v, want one row with 2 total and 2 used", query.Records)
		}
	}

	checkUsage(run)
	seedPath := filepath.Join(root, "empty.json")
	writeTestFile(t, seedPath, `{"objects":[]}`)
	run("seed", seedPath)
	checkUsage(run)

	exportPath := filepath.Join(root, "export.json")
	writeTestFile(t, exportPath, string(run("export")))
	reimport := dbUpgradeRunner(t, root, filepath.Join(root, "reimport.sqlite"))
	reimport("seed", exportPath)
	checkUsage(reimport)
}

func TestDBSalesforceLicenseUsageIsReturnedAsStored(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")

	usedLicenses := func(t *testing.T, run func(...string) []byte) *int {
		t.Helper()
		var query struct {
			Records []struct{ UsedLicenses *int }
		}
		decodeCLIEnvelopeData(t, run("query", "--json",
			"SELECT UsedLicenses FROM UserLicense WHERE Id = '"+storage.DefaultSalesforceLicenseID+"'"), "db query", &query)
		if len(query.Records) != 1 {
			t.Fatalf("Salesforce license rows = %+v, want one", query.Records)
		}
		return query.Records[0].UsedLicenses
	}
	exportedLicense := func(t *testing.T, run func(...string) []byte) storage.FixtureRecord {
		t.Helper()
		fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
		if err != nil {
			t.Fatal(err)
		}
		for _, object := range fixture.Objects {
			if object.Name != "UserLicense" {
				continue
			}
			for _, record := range object.Records {
				if record.ID == storage.DefaultSalesforceLicenseID {
					return record
				}
			}
		}
		t.Fatal("export omitted the Salesforce license")
		return storage.FixtureRecord{}
	}

	t.Run("legacy row reopens as stored", func(t *testing.T) {
		dbPath := filepath.Join(root, "legacy.sqlite")
		run := dbUpgradeRunner(t, root, dbPath)
		run("inspect")
		// A database saved before the seed has no UsedLicenses on the row.
		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			t.Fatal(err)
		}
		_, updateErr := db.Exec(`update records set record_json = json_remove(record_json, '$.fields.UsedLicenses')
			where object_name = 'UserLicense' and id = ?`, storage.DefaultSalesforceLicenseID)
		closeErr := db.Close()
		if updateErr != nil {
			t.Fatal(updateErr)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
		if got := usedLicenses(t, run); got != nil {
			t.Fatalf("reopened legacy UsedLicenses = %d, want the stored null", *got)
		}
		if record := exportedLicense(t, run); len(record.Fields) == 0 || record.Fields["UsedLicenses"].Kind != "" {
			t.Fatalf("exported legacy license fields = %v, want the stored row without UsedLicenses", record.Fields)
		}
	})

	t.Run("explicit null survives reseed and reopen", func(t *testing.T) {
		dbPath := filepath.Join(root, "null.sqlite")
		run := dbUpgradeRunner(t, root, dbPath)
		seedPath := filepath.Join(root, "null-license.json")
		writeTestFile(t, seedPath, `{"objects":[{"name":"UserLicense","records":[{"id":"`+storage.DefaultSalesforceLicenseID+`",
			"fields":{"Name":{"kind":"string","string":"Salesforce"}},"explicitNulls":["usedlicenses"]}]}]}`)
		run("seed", seedPath)
		if got := usedLicenses(t, run); got != nil {
			t.Fatalf("UsedLicenses after explicit-null seed = %d, want null", *got)
		}
		record := exportedLicense(t, run)
		if _, present := record.Fields["UsedLicenses"]; present || !slices.ContainsFunc(record.ExplicitNulls, func(name string) bool {
			return strings.EqualFold(name, "UsedLicenses")
		}) {
			t.Fatalf("exported license fields=%v explicitNulls=%v, want only the UsedLicenses null marker", record.Fields, record.ExplicitNulls)
		}
	})
}

func TestDBUpgradeFromV0316PreservesSeededStandardObject(t *testing.T) {
	run := restoreV0316UpgradeDB(t, "seeded-standard-object.sql")
	for range 2 {
		var query struct {
			TotalSize int
			Records   []struct{ Title string }
		}
		decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Title FROM ContentNote"), "db query", &query)
		if query.TotalSize != 1 || len(query.Records) != 1 || query.Records[0].Title != "Saved note" {
			t.Fatal("query did not return the original note")
		}
	}
	fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
	if err != nil {
		t.Fatal(err)
	}
	if fixture.IDSequences["ContentNote"] != 1 {
		t.Fatal("export did not preserve the note's sequence")
	}
}

func TestDBUpgradeFromV0316PreservesSeededObjectWithCatalogChanges(t *testing.T) {
	run := restoreV0316UpgradeDB(t, "seeded-old-catalog-object.sql")
	fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(fixture.Objects, func(object storage.FixtureObject) bool {
		return object.Name == "WorkType" && len(object.Records) == 1 &&
			storage.ValuesEqual(object.Records[0].Fields["Name"], storage.StringValue("Saved work type"))
	}) || fixture.IDSequences["WorkType"] != 1 {
		t.Fatal("export did not preserve the v0.3.16 work type record and sequence")
	}
}

func TestDBUpgradeFromV0316PreservesSeededFeatures(t *testing.T) {
	run := restoreV0316UpgradeDB(t, "seeded-feature.sql")
	for range 2 {
		fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(fixture.Org.Features, "PlatformCache") {
			t.Fatal("export omitted the locally seeded PlatformCache feature")
		}
		if !slices.ContainsFunc(fixture.Objects, func(object storage.FixtureObject) bool {
			return object.Name == "PlatformCachePartition"
		}) {
			t.Fatal("export omitted the seeded PlatformCachePartition definition")
		}
	}
}

func TestDBUpgradeFromV0316PreservesFixtureObjectAfterSecondSeed(t *testing.T) {
	run := restoreV0316UpgradeDB(t, "seeded-overlaid-fixture-object.sql")
	for range 2 {
		fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(fixture.Org.Features, "PlatformCache") {
			t.Fatal("export omitted the feature added by the second seed")
		}
		if !slices.ContainsFunc(fixture.Objects, func(object storage.FixtureObject) bool {
			return object.Name == "UpgradeLocal__c" && len(object.Records) == 1 &&
				object.Records[0].ID == "a99000000000001" &&
				storage.ValuesEqual(object.Records[0].Fields["Name"], storage.StringValue("Upgrade local data"))
		}) {
			t.Fatal("export omitted the fixture row created by the first seed")
		}
	}
}

func TestDBUpgradeFromV0316PreservesEmptyFixtureObjectSequence(t *testing.T) {
	run := restoreV0316UpgradeDB(t, "seeded-empty-fixture-object.sql")
	for range 2 {
		fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
		if err != nil {
			t.Fatal(err)
		}
		if fixture.IDSequences["UpgradeLocal__c"] != 42 || fixture.IDSequences["SequenceOnly__c"] != 43 {
			t.Fatal("export did not preserve fixture ID sequences")
		}
		if !slices.ContainsFunc(fixture.Objects, func(object storage.FixtureObject) bool {
			return object.Name == "UpgradeLocal__c" && len(object.Records) == 0
		}) {
			t.Fatal("export omitted the empty fixture object")
		}
	}
}

func TestDBSchemaRefreshPreservesFixtureObjectAfterMultiCurrencySeed(t *testing.T) {
	for _, tc := range []struct {
		name, records string
		count         int
	}{
		{"saved row", `[{"id":"a99000000000001","fields":{"Name":{"kind":"string","string":"Saved row"}}}]`, 1},
		{"empty object", "[]", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeProjectWithWidgetField(t, root, "Original__c")
			run := dbUpgradeRunner(t, root, filepath.Join(root, "org.sqlite"))
			fixturePath := filepath.Join(root, "seed.json")
			writeTestFile(t, fixturePath, `{"objects":[{"name":"UpgradeLocal__c","records":`+tc.records+`}],
				"idSequences":{"UpgradeLocal__c":42}}`)
			run("seed", fixturePath)
			writeTestFile(t, fixturePath, `{"org":{"features":["MultiCurrency"]},"objects":[]}`)
			run("seed", fixturePath)
			writeProjectWithWidgetField(t, root, "Refreshed__c")

			for range 2 {
				fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
				if err != nil {
					t.Fatal(err)
				}
				if fixture.IDSequences["UpgradeLocal__c"] != 42 {
					t.Fatalf("exported fixture sequence = %d, want 42", fixture.IDSequences["UpgradeLocal__c"])
				}
				if !slices.Contains(fixture.Org.Features, "MultiCurrency") {
					t.Fatal("export omitted seeded MultiCurrency")
				}
				if !slices.ContainsFunc(fixture.Objects, func(object storage.FixtureObject) bool {
					return object.Name == "UpgradeLocal__c" && len(object.Records) == tc.count &&
						(tc.count == 0 || (object.Records[0].ID == "a99000000000001" &&
							storage.ValuesEqual(object.Records[0].Fields["Name"], storage.StringValue("Saved row"))))
				}) {
					t.Fatal("export omitted the fixture object or its original data")
				}
			}
		})
	}
}

// Guard saved fixture rows across both feature-only and schema refreshes.
func TestDBSchemaRefreshPreservesSeededBusinessLicenseApplication(t *testing.T) {
	for _, tc := range []struct {
		name, config, next   string
		addField, clearShape bool
	}{
		{"unspecified to Health Cloud", "", "HealthCloudAddOn", true, false},
		{"unrelated field in Health Cloud", "org:\n  features: [HealthCloudAddOn]\n", "HealthCloudAddOn", true, false},
		{"Public Sector to Health Cloud", "org:\n  features: [PublicSectorAccess]\n", "HealthCloudAddOn", false, false},
		{"Public Sector to unspecified", "org:\n  features: [PublicSectorAccess]\n", "", false, true},
		{"Public Sector to Health Cloud with MultiCurrency", "org:\n  features: [PublicSectorAccess, MultiCurrency]\n", "HealthCloudAddOn, MultiCurrency", false, false},
		{"unrelated field in Health Cloud with MultiCurrency", "org:\n  features: [HealthCloudAddOn, MultiCurrency]\n", "HealthCloudAddOn, MultiCurrency", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := execStandardOrgProject(t, tc.config)
			path := filepath.Join(root, "org.sqlite")
			run := dbUpgradeRunner(t, root, path)
			fixturePath := filepath.Join(root, "seed.json")
			const id = "0f0000000000001"
			writeTestFile(t, fixturePath, `{"objects":[{"name":"BusinessLicenseApplication","records":[
		{"id":"`+id+`","fields":{"Name":{"kind":"string","string":"Saved application"}}}
	]}]}`)
			run("seed", fixturePath)

			configPath := filepath.Join(root, "glade.yml")
			if !tc.clearShape {
				writeTestFile(t, configPath, "org:\n  features: ["+tc.next+"]\n")
			} else if err := os.Remove(configPath); err != nil {
				t.Fatal(err)
			}
			if tc.addField {
				writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/Account/fields/ProjectNote__c.field-meta.xml"),
					`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>ProjectNote__c</fullName><label>Project Note</label><type>Text</type><length>80</length></CustomField>`)
			}
			run("inspect", "--json")

			if tc.addField {
				var account dbDescribeObjectJSON
				decodeCLIEnvelopeData(t, run("describe", "--json", "Account"), "db describe", &account)
				if !slices.ContainsFunc(account.Fields, func(field dbDescribeFieldJSON) bool {
					return field.Name == "ProjectNote__c"
				}) {
					t.Fatal("schema refresh omitted Account.ProjectNote__c")
				}
			}
			for range 2 {
				source := fmt.Sprintf("System.assertEquals(%t, Schema.getGlobalDescribe().containsKey('BusinessLicenseApplication'));", tc.clearShape)
				if err := runExec(context.Background(), []string{"--project", root, "--db", path, "--dry-run", "--json", source}, io.Discard); err != nil {
					t.Fatalf("unexpected visibility after refresh: %v", err)
				}
				fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
				if err != nil {
					t.Fatal(err)
				}
				if slices.Contains(fixture.Org.Features, "HealthCloud") == tc.clearShape || slices.Contains(fixture.Org.Features, "PublicSectorAccess") {
					t.Fatalf("refresh retained the wrong features: %v", fixture.Org.Features)
				}
				if strings.Contains(tc.next, "MultiCurrency") && !slices.Contains(fixture.Org.Features, "MultiCurrency") {
					t.Fatal("refresh dropped MultiCurrency")
				}
				if !slices.ContainsFunc(fixture.Objects, func(object storage.FixtureObject) bool {
					return object.Name == "BusinessLicenseApplication" && len(object.Records) == 1 &&
						object.Records[0].ID == id &&
						storage.ValuesEqual(object.Records[0].Fields["Name"], storage.StringValue("Saved application"))
				}) {
					t.Fatal("export omitted the saved business license application")
				}
			}
		})
	}
}

func TestDBSchemaRefreshPreservesBusinessLicenseApplicationOccupiedIDSequence(t *testing.T) {
	const name = "BusinessLicenseApplication"
	root := execStandardOrgProject(t, "org:\n  features: [PublicSectorAccess]\n")
	path := filepath.Join(root, "org.sqlite")
	store, org, err := openDBStore(nil, path, root)
	if err != nil {
		t.Fatal(err)
	}
	object, exists := org.Objects[name]
	if !exists || len(object.Records) != 0 {
		t.Fatalf("expected an empty %s object", name)
	}
	object.OccupiedIDSequence = 42
	org.Objects[name] = object
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: [HealthCloudAddOn]\n")
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/Account/fields/ProjectNote__c.field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>ProjectNote__c</fullName><label>Project Note</label><type>Text</type><length>80</length></CustomField>`)
	dbUpgradeRunner(t, root, path)("inspect")

	store, err = storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org, err = store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := org.Objects[name].OccupiedIDSequence; got != 42 {
		t.Fatalf("saved occupied ID sequence = %d, want 42", got)
	}
	if org.AllowsStandardObject(name) {
		t.Fatal("saved allocation state made the object available")
	}
}

// Guard the saved value of a project field on refresh and reopen.
func TestDBSchemaRefreshPreservesDeclaredBusinessLicenseApplication(t *testing.T) {
	root := execStandardOrgProject(t, "org:\n  features: [HealthCloudAddOn]\n")
	path := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, path)
	exec := func(source string) {
		t.Helper()
		if err := runExec(context.Background(), []string{"--project", root, "--db", path, "--dry-run", "--json", source}, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	fixturePath := filepath.Join(root, "seed.json")
	writeTestFile(t, fixturePath, `{"objects":[{"name":"BusinessLicenseApplication","records":[]}]}`)
	run("seed", fixturePath)
	exec("System.assertEquals(null, Schema.getGlobalDescribe().get('BusinessLicenseApplication'));")

	const field = `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>ProjectNote__c</fullName><label>Project Note</label><type>Text</type><length>80</length></CustomField>`
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/BusinessLicenseApplication/fields/ProjectNote__c.field-meta.xml"), field)
	writeTestFile(t, fixturePath, `{"objects":[{"name":"BusinessLicenseApplication","records":[
		{"id":"0f0000000000001","fields":{"ProjectNote__c":{"kind":"string","string":"Saved note"}}}
	]}]}`)
	run("seed", fixturePath)

	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/Account/fields/ProjectNote__c.field-meta.xml"), field)
	for range 2 {
		var result struct {
			Records []struct {
				ID   string
				Note string `json:"ProjectNote__c"`
			}
		}
		decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Id, ProjectNote__c FROM BusinessLicenseApplication"), "db query", &result)
		if len(result.Records) != 1 || result.Records[0].ID != "0f0000000000001" || result.Records[0].Note != "Saved note" {
			t.Fatalf("refresh lost the saved project field: %+v", result)
		}
		exec("System.assertNotEquals(null, Schema.getGlobalDescribe().get('BusinessLicenseApplication'));")
	}
}

func TestDBSchemaRefreshPreservesFixtureRecordKeyPrefix(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	run := dbUpgradeRunner(t, root, filepath.Join(root, "org.sqlite"))
	fixturePath := filepath.Join(root, "seed.json")
	const id = "a00000000000001"
	writeTestFile(t, fixturePath, `{"objects":[{"name":"UpgradeLocal__c","records":[{"id":"`+id+`"}]}]}`)
	run("seed", fixturePath)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/Added__c/Added__c.object-meta.xml"),
		`<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Added</label><pluralLabel>Added</pluralLabel></CustomObject>`)

	for range 2 {
		var schema dbDescribeListJSON
		decodeCLIEnvelopeData(t, run("describe", "--json"), "db describe", &schema)
		prefixes := make(map[string]string)
		for _, object := range schema.Objects {
			prefixes[object.Name] = object.KeyPrefix
		}
		if fixture, added := prefixes["UpgradeLocal__c"], prefixes["Added__c"]; fixture != "a00" || added == "" || added == fixture {
			t.Fatalf("key prefixes after refresh: UpgradeLocal__c = %q, Added__c = %q", fixture, added)
		}
	}
	var query struct {
		Records []struct{ ID string }
	}
	decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Id FROM UpgradeLocal__c"), "db query", &query)
	if len(query.Records) != 1 || query.Records[0].ID != id {
		t.Fatalf("schema refresh changed the saved fixture record: %+v", query)
	}
}

func TestDBSchemaRefreshRejectsCaseOnlyFixtureObjectCollision(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	dbPath := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, dbPath)
	fixturePath := filepath.Join(root, "seed.json")
	writeTestFile(t, fixturePath, `{"objects":[{"name":"UpgradeLocal__c","records":[{"id":"a99000000000001"}]}]}`)
	run("seed", fixturePath)
	objectMeta := filepath.Join(root, "force-app/main/default/objects/Upgradelocal__c/Upgradelocal__c.object-meta.xml")
	writeTestFile(t, objectMeta, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Upgrade</label><pluralLabel>Upgrades</pluralLabel></CustomObject>`)

	for _, name := range []string{"UpgradeLocal__c", "Upgradelocal__c"} {
		requireDBQueryRejectsDestructiveRefresh(t, root, dbPath, "SELECT Id FROM "+name, "UpgradeLocal__c")
	}
	if err := os.Remove(objectMeta); err != nil {
		t.Fatal(err)
	}
	var query struct {
		Records []struct{ ID string }
	}
	decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Id FROM UpgradeLocal__c"), "db query", &query)
	if len(query.Records) != 1 || query.Records[0].ID != "a99000000000001" {
		t.Fatalf("rejected refresh changed the saved fixture row: %+v", query)
	}
}

func TestDBSchemaRefreshRejectsNamespacedFixtureObjectCollision(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"pkg","sourceApiVersion":"65.0"}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Smoke.cls"), "public class Smoke {}")
	dbPath := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, dbPath)
	fixturePath := filepath.Join(root, "seed.json")
	const id = "a99000000000001"
	writeTestFile(t, fixturePath, `{"objects":[{"name":"UpgradeLocal__c","records":[{"id":"`+id+`"}]}]}`)
	run("seed", fixturePath)
	objectMeta := filepath.Join(root, "force-app/main/default/objects/UpgradeLocal__c/UpgradeLocal__c.object-meta.xml")
	writeTestFile(t, objectMeta, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Upgrade</label><pluralLabel>Upgrades</pluralLabel></CustomObject>`)

	const query = "SELECT Id FROM UpgradeLocal__c"
	requireDBQueryRejectsDestructiveRefresh(t, root, dbPath, query, "UpgradeLocal__c")
	if err := os.Remove(objectMeta); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Records []struct{ ID string }
	}
	decodeCLIEnvelopeData(t, run("query", "--json", query), "db query", &result)
	if len(result.Records) != 1 || result.Records[0].ID != id {
		t.Fatalf("rejected refresh changed the saved fixture row: %+v", result)
	}
}

func TestDBSchemaRefreshRejectsFixtureNamespaceObjectCollision(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	dbPath := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, dbPath)
	fixturePath := filepath.Join(root, "seed.json")
	const id = "a99000000000001"
	writeTestFile(t, fixturePath, `{"org":{"namespace":"local"},"objects":[{"name":"UpgradeLocal__c","records":[{"id":"`+id+`"}]}]}`)
	run("seed", fixturePath)
	var metas []string
	for _, name := range []string{"local__UpgradeLocal__c", "other__UpgradeLocal__c"} {
		meta := filepath.Join(root, "force-app/main/default/objects", name, name+".object-meta.xml")
		writeTestFile(t, meta, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Upgrade</label><pluralLabel>Upgrades</pluralLabel></CustomObject>`)
		metas = append(metas, meta)
	}

	const query = "SELECT Id FROM UpgradeLocal__c"
	requireDBQueryRejectsDestructiveRefresh(t, root, dbPath, query, "UpgradeLocal__c")
	for _, meta := range metas {
		if err := os.Remove(meta); err != nil {
			t.Fatal(err)
		}
	}
	var result struct {
		Records []struct{ ID string }
	}
	decodeCLIEnvelopeData(t, run("query", "--json", query), "db query", &result)
	if len(result.Records) != 1 || result.Records[0].ID != id {
		t.Fatalf("rejected refresh changed the saved fixture row: %+v", result)
	}
}

func TestDBSchemaRefreshRejectsCaseOnlyFixtureSequenceCollision(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	dbPath := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, dbPath)
	fixturePath := filepath.Join(root, "seed.json")
	writeTestFile(t, fixturePath, `{"objects":[{"name":"UpgradeLocal__c","records":[]}],"idSequences":{"UpgradeLocal__c":42}}`)
	run("seed", fixturePath)
	objectMeta := filepath.Join(root, "force-app/main/default/objects/Upgradelocal__c/Upgradelocal__c.object-meta.xml")
	writeTestFile(t, objectMeta, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Upgrade</label><pluralLabel>Upgrades</pluralLabel></CustomObject>`)

	for range 2 {
		var stdout, stderr bytes.Buffer
		code := Run(t.Context(), []string{"db", "export", "--project", root, "--db", dbPath}, &stdout, &stderr)
		if code == 0 || !strings.Contains(stderr.String(), "would drop local ID sequences") ||
			!strings.Contains(stderr.String(), "UpgradeLocal__c resolves to Upgradelocal__c") {
			t.Fatalf("db export should reject a case-only sequence collision (exit %d): %s", code, stderr.String())
		}
	}
	if err := os.Remove(objectMeta); err != nil {
		t.Fatal(err)
	}
	fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
	if err != nil {
		t.Fatal(err)
	}
	if fixture.IDSequences["UpgradeLocal__c"] != 42 {
		t.Fatalf("rejected refresh changed the saved sequence: %d", fixture.IDSequences["UpgradeLocal__c"])
	}
	if sequence, ok := fixture.IDSequences["Upgradelocal__c"]; ok {
		t.Fatalf("rejected refresh wrote a sequence for Upgradelocal__c: %d", sequence)
	}
}

// A declaration that takes over a saved name must not leave that name's ID
// sequence behind: the next seed would resolve to the new object and restart
// at 1.
func TestDBSchemaRefreshRejectsStrandedFixtureSequence(t *testing.T) {
	for _, tc := range []struct {
		name      string
		namespace string
		seed      string
		saved     string
		sequence  uint64
		occupied  uint64
		declared  string
		resolved  string
	}{
		{name: "namespaced declaration over an empty fixture object", namespace: "pkg",
			seed:  `{"objects":[{"name":"UpgradeLocal__c","records":[]}],"idSequences":{"UpgradeLocal__c":42}}`,
			saved: "UpgradeLocal__c", sequence: 42, declared: "UpgradeLocal__c", resolved: "pkg__UpgradeLocal__c"},
		{name: "namespaced declaration over an occupied slot", namespace: "pkg",
			seed:  `{"objects":[{"name":"UpgradeLocal__c","records":[]}]}`,
			saved: "UpgradeLocal__c", occupied: 9, declared: "UpgradeLocal__c", resolved: "pkg__UpgradeLocal__c"},
		{name: "namespaced declaration over a sequence without a definition", namespace: "pkg",
			seed:  `{"objects":[],"idSequences":{"SequenceOnly__c":43}}`,
			saved: "SequenceOnly__c", sequence: 43, declared: "SequenceOnly__c", resolved: "pkg__SequenceOnly__c"},
		{name: "case-only declaration over a sequence without a definition",
			seed:  `{"objects":[],"idSequences":{"SequenceOnly__c":43}}`,
			saved: "SequenceOnly__c", sequence: 43, declared: "Sequenceonly__c", resolved: "Sequenceonly__c"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			namespace := ""
			if tc.namespace != "" {
				namespace = `,"namespace":"` + tc.namespace + `"`
			}
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]`+namespace+`,"sourceApiVersion":"65.0"}`)
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Smoke.cls"), "public class Smoke {}")
			dbPath := filepath.Join(root, "org.sqlite")
			run := dbUpgradeRunner(t, root, dbPath)
			fixturePath := filepath.Join(root, "seed.json")
			writeTestFile(t, fixturePath, tc.seed)
			run("seed", fixturePath)
			if tc.occupied != 0 {
				db, err := sql.Open("sqlite", dbPath)
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				if _, err := db.Exec("insert or replace into org_meta(key,value) values('glade.org.occupiedSequences', ?)", fmt.Sprintf(`{"%s":%d}`, tc.saved, tc.occupied)); err != nil {
					t.Fatal(err)
				}
			}
			objectMeta := filepath.Join(root, "force-app/main/default/objects", tc.declared, tc.declared+".object-meta.xml")
			writeTestFile(t, objectMeta, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Upgrade</label><pluralLabel>Upgrades</pluralLabel></CustomObject>`)

			want := fmt.Sprintf("%s resolves to %s", tc.saved, tc.resolved)
			for range 2 {
				var stdout, stderr bytes.Buffer
				code := Run(t.Context(), []string{"db", "export", "--project", root, "--db", dbPath}, &stdout, &stderr)
				if code == 0 || !strings.Contains(stderr.String(), "would drop local ID sequences") || !strings.Contains(stderr.String(), want) {
					t.Fatalf("db export should reject the stranded sequence (exit %d): %s", code, stderr.String())
				}
			}
			if err := os.Remove(objectMeta); err != nil {
				t.Fatal(err)
			}
			fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
			if err != nil {
				t.Fatal(err)
			}
			if fixture.IDSequences[tc.saved] != tc.sequence {
				t.Fatalf("rejected refresh changed the saved sequence: %d", fixture.IDSequences[tc.saved])
			}
			if sequence, ok := fixture.IDSequences[tc.resolved]; ok {
				t.Fatalf("rejected refresh wrote a sequence for %s: %d", tc.resolved, sequence)
			}
		})
	}
}

// The counters of an object the project stops defining stay under its name,
// so allocation resumes where it stopped if the object comes back.
func TestDBSchemaRefreshKeepsSequenceOfRemovedProjectObject(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	const gadget = `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Gadget</label><pluralLabel>Gadgets</pluralLabel></CustomObject>`
	gadgetMeta := filepath.Join(root, "force-app/main/default/objects/Gadget__c/Gadget__c.object-meta.xml")
	writeTestFile(t, gadgetMeta, gadget)
	dbPath := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, dbPath)
	fixturePath := filepath.Join(root, "seed.json")
	writeTestFile(t, fixturePath, `{"objects":[],"idSequences":{"Gadget__c":7}}`)
	run("seed", fixturePath)
	readSequence := func() uint64 {
		t.Helper()
		fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
		if err != nil {
			t.Fatal(err)
		}
		return fixture.IDSequences["Gadget__c"]
	}

	if err := os.Remove(gadgetMeta); err != nil {
		t.Fatal(err)
	}
	if got := readSequence(); got != 7 {
		t.Fatalf("removing the project object dropped its sequence: %d", got)
	}
	writeTestFile(t, gadgetMeta, gadget)
	if got := readSequence(); got != 7 {
		t.Fatalf("restoring the project object restarted its sequence: %d", got)
	}
}

func requireDBQueryRejectsDestructiveRefresh(t *testing.T, root, dbPath, query, objectName string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(t.Context(), []string{"db", "query", "--json", "--project", root, "--db", dbPath, query}, &stdout, &stderr)
	// --json reports the rejection as a diagnostic in the stdout envelope;
	// return the decoded messages so callers see the text a user reads.
	var result commandJSONResult
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil || result.ExitCode == nil || *result.ExitCode != code {
		t.Fatalf("query --json must print one envelope with exit code %d: %v\n%s%s", code, err, stdout.String(), stderr.String())
	}
	messages := make([]string, 0, len(result.Diagnostics))
	for _, diag := range result.Diagnostics {
		messages = append(messages, diag.Message)
	}
	output := strings.Join(messages, "\n")
	if code == 0 || !strings.Contains(output, "schema refresh would drop local records") ||
		!strings.Contains(output, objectName+": 1") {
		t.Fatalf("query should reject destructive schema refresh (exit %d): %s%s", code, stdout.String(), stderr.String())
	}
	return output
}

func TestDBInspectReadOnlyLegacyProjectBinding(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	dbPath := filepath.Join(root, "org.sqlite")
	dbUpgradeRunner(t, root, dbPath)("inspect")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("delete from org_meta where key = 'glade.project.features'"); err != nil {
		t.Fatal(err)
	}

	t.Chdir(root)
	readonly := "file:org.sqlite?mode=ro"
	dbUpgradeRunner(t, root, readonly)("inspect")

	// Applying a real project change still needs a writable store.
	writeProjectWithWidgetField(t, root, "Added__c")
	var stdout, stderr bytes.Buffer
	code := Run(t.Context(), []string{"db", "inspect", "--project", root, "--db", readonly}, &stdout, &stderr)
	if code == 0 || !strings.Contains(strings.ToLower(stderr.String()), "readonly") {
		t.Fatalf("db inspect with changed schema exited %d: %s", code, stderr.String())
	}
}

func TestDBInspectLegacyBindingAtPageLimit(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	path := filepath.Join(root, "org.sqlite")
	dbUpgradeRunner(t, root, path)("inspect")
	db := openLegacyUpgradeDB(t, path)
	if _, err := db.Exec("pragma page_size=512; vacuum"); err != nil {
		t.Fatal(err)
	}
	var pages int
	if err := db.QueryRow("pragma page_count").Scan(&pages); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(fmt.Sprintf("pragma max_page_count=%d", pages)); err != nil {
		t.Fatal(err)
	}
	// Fill the remaining space in the metadata table before inspecting.
	for i := 0; ; i++ {
		_, err := db.Exec("insert into org_meta values (?, '')", fmt.Sprintf("p%d", i))
		if err == nil {
			continue
		}
		if !strings.Contains(err.Error(), "database or disk is full") {
			t.Fatal(err)
		}
		break
	}
	t.Chdir(root)
	dsn := fmt.Sprintf("file:org.sqlite?_pragma=max_page_count(%d)", pages)
	dbUpgradeRunner(t, root, dsn)("inspect")
	var baselines int
	if err := db.QueryRow("select count(*) from org_meta where key in ('glade.project.features','glade.project.customAppCount')").Scan(&baselines); err != nil || baselines != 0 {
		t.Fatalf("optional backfill at page limit wrote %d keys, error %v", baselines, err)
	}
}

func TestDBSeedAfterProjectCapabilityRemoval(t *testing.T) {
	const feature = "EnableSetPasswordInApi"
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	config := filepath.Join(root, "glade.yml")
	writeTestFile(t, config, "org:\n  features: ["+feature+"]\n")
	run := dbUpgradeRunner(t, root, filepath.Join(root, "org.sqlite"))
	run("inspect")
	writeTestFile(t, config, "org:\n  features: []\n")
	checkRemoved := func() {
		t.Helper()
		fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(fixture.Org.Features, feature) {
			t.Fatalf("export contains removed project capability %s", feature)
		}
	}
	checkRemoved()
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"objects":[]}`)
	run("seed", seed)
	checkRemoved()
}

func TestDBCapabilityRefreshPreservesFixtureOrgSettings(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	config := filepath.Join(root, "glade.yml")
	writeTestFile(t, config, "org:\n  features: []\n")
	run := dbUpgradeRunner(t, root, filepath.Join(root, "org.sqlite"))
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"org":{"apiVersion":"61.0","namespace":"local"},"objects":[]}`)
	run("seed", seed)

	const feature = "EnableSetPasswordInApi"
	writeTestFile(t, config, "org:\n  features: ["+feature+"]\n")
	for range 2 {
		fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(fixture.Org.Features, feature) {
			t.Fatalf("export omitted project capability %s", feature)
		}
		if fixture.Org.APIVersion != "61.0" || fixture.Org.Namespace != "local" {
			t.Fatalf("exported API version %q and namespace %q, want 61.0 and local", fixture.Org.APIVersion, fixture.Org.Namespace)
		}
	}
}

func TestDBSchemaChangingCapabilityRefreshPreservesFixtureOrgSettings(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	config := filepath.Join(root, "glade.yml")
	writeTestFile(t, config, "org:\n  features: []\n")
	run := dbUpgradeRunner(t, root, filepath.Join(root, "org.sqlite"))
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"org":{"apiVersion":"61.0","namespace":"local"},"objects":[]}`)
	run("seed", seed)

	// This capability changes the project schema fingerprint.
	writeTestFile(t, config, "org:\n  features: [AddCustomApps:1]\n")
	for range 2 {
		fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
		if err != nil {
			t.Fatal(err)
		}
		if fixture.Org.APIVersion != "61.0" || fixture.Org.Namespace != "local" {
			t.Fatalf("exported API version %q and namespace %q, want 61.0 and local", fixture.Org.APIVersion, fixture.Org.Namespace)
		}
	}
}

func TestDBCapabilityRefreshShapesFixtureOnlyObject(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	config := filepath.Join(root, "glade.yml")
	writeTestFile(t, config, "org:\n  features: []\n")
	run := dbUpgradeRunner(t, root, filepath.Join(root, "org.sqlite"))
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"objects":[{"name":"UpgradeLocal__c","records":[{"id":"a00000000000001"}]}]}`)
	run("seed", seed)

	writeTestFile(t, config, "org:\n  features: [MultiCurrency]\n")
	for range 2 {
		if describe := run("describe", "--json", "UpgradeLocal__c"); !bytes.Contains(describe, []byte(`"CurrencyIsoCode"`)) {
			t.Fatalf("MultiCurrency refresh left CurrencyIsoCode off the fixture-only object: %s", describe)
		}
	}
}

func TestDBCapabilityRemovalKeepsEmptyFixtureOnlyObject(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	config := filepath.Join(root, "glade.yml")
	writeTestFile(t, config, "org:\n  features: []\n")
	run := dbUpgradeRunner(t, root, filepath.Join(root, "org.sqlite"))
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"objects":[{"name":"UpgradeLocal__c","records":[]}]}`)
	run("seed", seed)

	writeTestFile(t, config, "org:\n  features: [MultiCurrency]\n")
	run("reset")
	writeTestFile(t, config, "org:\n  features: []\n")
	run("describe", "--json", "UpgradeLocal__c")
	// An unrelated schema change must still recognize the fixture object.
	writeProjectWithWidgetField(t, root, "Refreshed__c")
	for range 2 {
		if describe := run("describe", "--json", "UpgradeLocal__c"); bytes.Contains(describe, []byte(`"CurrencyIsoCode"`)) {
			t.Fatalf("removed MultiCurrency left CurrencyIsoCode on the fixture-only object: %s", describe)
		}
	}
}

func TestDBCapabilityRefreshPreservesRuntimeFlow(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	config := filepath.Join(root, "glade.yml")
	writeTestFile(t, config, "org:\n  features: []\n")
	path := filepath.Join(root, "org.sqlite")
	store, org, err := openDBStore(nil, path, root)
	if err != nil {
		t.Fatal(err)
	}
	user := org.Objects["User"]
	user.Definition.FlowRules = append(user.Definition.FlowRules, storage.FlowRule{Name: "RuntimeOnly", Active: true})
	org.Objects["User"] = user
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	writeTestFile(t, config, "org:\n  features: [EnableSetPasswordInApi]\n")
	dbUpgradeRunner(t, root, path)("inspect")
	store, err = storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org, err = store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(org.Objects["User"].Definition.FlowRules, func(rule storage.FlowRule) bool {
		return rule.Name == "RuntimeOnly" && rule.Active
	}) {
		t.Fatal("capability refresh discarded the saved User Flow")
	}
}

func TestDBSchemaRefreshesKeepEmptyFixtureObjectRuntimeFlow(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	config := filepath.Join(root, "glade.yml")
	writeTestFile(t, config, "org:\n  features: []\n")
	path := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, path)
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"objects":[{"name":"UpgradeLocal__c","records":[]}]}`)
	run("seed", seed)
	store, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	org, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	object := org.Objects["UpgradeLocal__c"]
	object.Definition.FlowRules = append(object.Definition.FlowRules, storage.FlowRule{Name: "RuntimeOnly", Active: true})
	org.Objects["UpgradeLocal__c"] = object
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	writeTestFile(t, config, "org:\n  features: [MultiCurrency]\n")
	run("inspect")
	writeProjectWithWidgetField(t, root, "Refreshed__c")
	if describe := run("describe", "--json", "UpgradeLocal__c"); !bytes.Contains(describe, []byte(`"CurrencyIsoCode"`)) {
		t.Fatalf("second schema refresh lost the shaped fixture-only object: %s", describe)
	}
	store, err = storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org, err = store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(org.Objects["UpgradeLocal__c"].Definition.FlowRules, func(rule storage.FlowRule) bool {
		return rule.Name == "RuntimeOnly" && rule.Active
	}) {
		t.Fatal("second schema refresh discarded the fixture-only object's saved Flow")
	}
}

func TestDBSchemaRefreshRejectsCaseOnlyCollisionWithRuntimeFlow(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	path := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, path)
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"objects":[{"name":"UpgradeLocal__c","records":[]}]}`)
	run("seed", seed)
	store, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	org, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	object := org.Objects["UpgradeLocal__c"]
	object.Definition.FlowRules = append(object.Definition.FlowRules, storage.FlowRule{Name: "RuntimeOnly", Active: true})
	org.Objects["UpgradeLocal__c"] = object
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	objectMeta := filepath.Join(root, "force-app/main/default/objects/upgradelocal__c/upgradelocal__c.object-meta.xml")
	writeTestFile(t, objectMeta, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Upgrade</label><pluralLabel>Upgrades</pluralLabel></CustomObject>`)

	var stdout, stderr bytes.Buffer
	code := Run(t.Context(), []string{"db", "inspect", "--project", root, "--db", path}, &stdout, &stderr)
	if code == 0 || !strings.Contains(stdout.String()+stderr.String(), "UpgradeLocal__c: RuntimeOnly") {
		t.Fatalf("refresh should reject dropping the saved Flow (exit %d): %s%s", code, stdout.String(), stderr.String())
	}
	if err := os.Remove(objectMeta); err != nil {
		t.Fatal(err)
	}
	run("inspect")
	store, err = storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org, err = store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(org.Objects["UpgradeLocal__c"].Definition.FlowRules, func(rule storage.FlowRule) bool {
		return rule.Name == "RuntimeOnly" && rule.Active
	}) {
		t.Fatal("rejected refresh discarded the fixture-only object's saved Flow")
	}
}

func TestDBExportAfterFixtureNamespaceCollision(t *testing.T) {
	// The shell must preserve both interior and trailing spaces in the path.
	root := filepath.Join(t.TempDir(), "project dir ")
	writeProjectWithWidgetField(t, root, "Original__c")
	dbPath := filepath.Join(root, "saved org.sqlite")
	run := dbUpgradeRunner(t, root, dbPath)
	fixturePath := filepath.Join(root, "seed.json")
	const id = "a99000000000001"
	writeTestFile(t, fixturePath, `{"org":{"namespace":"local"},"objects":[{"name":"UpgradeLocal__c","records":[{"id":"`+id+`"}]}]}`)
	run("seed", fixturePath)
	for _, name := range []string{"local__UpgradeLocal__c", "other__UpgradeLocal__c"} {
		meta := filepath.Join(root, "force-app/main/default/objects", name, name+".object-meta.xml")
		writeTestFile(t, meta, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Upgrade</label><pluralLabel>Upgrades</pluralLabel></CustomObject>`)
	}
	rejection := requireDBQueryRejectsDestructiveRefresh(t, root, dbPath, "SELECT Id FROM UpgradeLocal__c", "UpgradeLocal__c")

	// The rejection prints this backup command; run it through a shell and it
	// must export the saved rows.
	exported := runPrintedBackupCommand(t, rejection)
	fixture, err := storage.ReadFixture(bytes.NewReader(exported))
	if err != nil {
		t.Fatalf("export after rejected refresh: %v\n%s", err, exported)
	}
	if fixture.Org.Namespace != "local" || !slices.ContainsFunc(fixture.Objects, func(object storage.FixtureObject) bool {
		return object.Name == "UpgradeLocal__c" && slices.ContainsFunc(object.Records, func(record storage.FixtureRecord) bool {
			return string(record.ID) == id
		})
	}) {
		t.Fatalf("export omitted the saved fixture row: %s", exported)
	}
	requireDBQueryRejectsDestructiveRefresh(t, root, dbPath, "SELECT Id FROM UpgradeLocal__c", "UpgradeLocal__c")
}

// runPrintedBackupCommand runs the backup command from a rejection message
// through sh, with this test binary standing in for glade, and returns the
// file the command's redirect wrote.
func runPrintedBackupCommand(t *testing.T, rejection string) []byte {
	t.Helper()
	const prefix = "Export a backup first: "
	start := strings.Index(rejection, prefix)
	if start < 0 {
		t.Fatalf("rejection has no backup command: %s", rejection)
	}
	command, _, _ := strings.Cut(rejection[start+len(prefix):], "\n")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// A temporary directory can contain the PATH list separator. Bind glade
	// in the shell itself so the printed command still receives its exact argv.
	stub := "glade() { " + gladeCLITestBinaryEnv + "=1 " + shellQuoteArg(executable) + " \"$@\"; }\n"
	cmd := exec.Command("sh", "-c", stub+command)
	cmd.Dir = t.TempDir()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("printed backup command %q failed: %v\n%s", command, err, out)
	}
	exported, err := os.ReadFile(filepath.Join(cmd.Dir, "exported-fixture.json"))
	if err != nil {
		t.Fatal(err)
	}
	return exported
}

func TestDBCapabilityRefreshPreservesEmptyStandardObject(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	config := filepath.Join(root, "glade.yml")
	writeTestFile(t, config, "org:\n  features: []\n")
	run := dbUpgradeRunner(t, root, filepath.Join(root, "org.sqlite"))
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"objects":[{"name":"ContentNote","records":[]}]}`)
	run("seed", seed)
	before := run("describe", "--json", "ContentNote")
	writeTestFile(t, config, "org:\n  features: [EnableSetPasswordInApi]\n")
	for range 2 {
		if after := run("describe", "--json", "ContentNote"); !bytes.Equal(before, after) {
			t.Fatal("capability refresh changed the empty ContentNote definition")
		}
	}
}

func TestDBLegacyAppCountPreservesDeletedMenuItem(t *testing.T) {
	checkDBLegacyAppDeletion(t, "AppMenuItem", "0DS000000000002", "0DS000000000001")
}

func TestDBLegacyAppCountPreservesDeletedApplication(t *testing.T) {
	checkDBLegacyAppDeletion(t, "CustomApplication", "02u000000000002", "02u000000000001")
}

func checkDBLegacyAppDeletion(t *testing.T, object, deletedID, remainingID string) {
	t.Helper()
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	writeTestFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: [AddCustomApps:2]\n")
	path := projectEnvDBPath(root, "dev")
	run := dbUpgradeRunner(t, root, path)
	run("inspect")
	db := openLegacyUpgradeDB(t, path)
	result, err := db.Exec(`delete from records where object_name = ? and id = ?`, object, deletedID)
	if err != nil {
		t.Fatal(err)
	}
	if rows, err := result.RowsAffected(); err != nil || rows != 1 {
		t.Fatalf("deleted %d %s rows, want 1 (error %v)", rows, object, err)
	}
	if info := doctorLocalData(root); !info.OK {
		t.Errorf("doctor reported a change for the original configuration: %s", info.Detail)
	}
	for range 2 {
		var rows struct{ Records []struct{ ID string } }
		decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Id FROM "+object), "db query", &rows)
		if len(rows.Records) != 1 || rows.Records[0].ID != remainingID {
			t.Fatalf("opening the unchanged legacy database restored the deleted %s", object)
		}
	}
}

func TestDBProjectFeatureRemovalPreservesExplicitFixtureFeature(t *testing.T) {
	const feature = "EnableSetPasswordInApi"
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	config := filepath.Join(root, "glade.yml")
	writeTestFile(t, config, "org:\n  features: ["+feature+"]\n")
	run := dbUpgradeRunner(t, root, filepath.Join(root, "org.sqlite"))
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"org":{"features":["`+feature+`"]},"objects":[]}`)
	run("seed", seed)

	writeTestFile(t, config, "org:\n  features: []\n")
	for range 2 {
		fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(fixture.Org.Features, feature) {
			t.Fatalf("project removal dropped fixture capability %s", feature)
		}
	}
}

func TestDBLegacyProjectFeatureRemovalAfterFixtureShapeChange(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	config := filepath.Join(root, "glade.yml")
	writeTestFile(t, config, "org:\n  features: [PlatformCache]\n")
	path := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, path)
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"org":{"features":["ContactsToMultipleAccounts"]},"objects":[]}`)
	run("seed", seed)
	openLegacyUpgradeDB(t, path)
	writeTestFile(t, config, "org:\n  features: []\n")
	writeProjectWithWidgetField(t, root, "Refreshed__c")
	for range 2 {
		fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(fixture.Org.Features, "PlatformCache") || !slices.Contains(fixture.Org.Features, "ContactsToMultipleAccounts") {
			t.Fatalf("expected only the fixture capability to survive, got %v", fixture.Org.Features)
		}
		run("describe", "--json", "AccountContactRelation")
	}
}

func TestDBInspectLegacyBindingDuringWALWrite(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	path := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, path)
	run("inspect")
	db := openLegacyUpgradeDB(t, path)
	var mode string
	if err := db.QueryRow("pragma journal_mode=WAL").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("journal mode = %q, want wal (error %v)", mode, err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`insert into org_meta values ('pending', 'uncommitted')`); err != nil {
		t.Fatal(err)
	}
	run("inspect")
}

// Open the original binding format without either of the new baselines.
func openLegacyUpgradeDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec("delete from org_meta where key in ('glade.project.features','glade.project.customAppCount')"); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestDBProjectFeatureChangeWithoutSchemaChange(t *testing.T) {
	const feature = "EnableSetPasswordInApi"
	const seeded = "ContactsToMultipleAccounts"
	for _, tc := range []struct {
		name    string
		legacy  bool
		initial bool
	}{
		{"saved profile", false, true},
		{"first legacy open records project profile", true, true},
		{"first legacy open adds project capability", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeProjectWithWidgetField(t, root, "Original__c")
			setFeature := func(enabled bool) {
				value := ""
				if enabled {
					value = feature
				}
				writeTestFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: ["+value+"]\n")
			}
			setFeature(tc.initial)
			dbPath := projectEnvDBPath(root, "dev")
			run := dbUpgradeRunner(t, root, dbPath)
			seed := filepath.Join(root, "seed.json")
			writeTestFile(t, seed, `{"org":{"features":["`+seeded+`"]},"objects":[]}`)
			run("seed", seed)

			check := func(want bool) {
				t.Helper()
				fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
				if err != nil {
					t.Fatal(err)
				}
				if slices.Contains(fixture.Org.Features, feature) != want || !slices.Contains(fixture.Org.Features, seeded) {
					t.Fatalf("want project capability %v and seeded capability active, got %v", want, fixture.Org.Features)
				}
			}
			check(tc.initial)
			if tc.legacy {
				db, err := sql.Open("sqlite", dbPath)
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				if _, err := db.Exec("delete from org_meta where key = 'glade.project.features'"); err != nil {
					t.Fatal(err)
				}
				if tc.initial {
					check(true)
				}
			}
			for _, want := range []bool{!tc.initial, tc.initial} {
				setFeature(want)
				if info := doctorLocalData(root); info.OK || !strings.Contains(info.Detail, "project features changed") {
					t.Errorf("doctor missed the changed project profile: %s", info.Detail)
				}
				check(want)
				check(want)
			}
		})
	}
}

func TestDBRefreshIncreasesConfiguredAppCount(t *testing.T) {
	for _, tc := range []struct {
		name         string
		changeField  bool
		legacy       bool
		seedRow      bool
		seedMenuLink bool
		reset        bool
	}{
		{name: "count only"},
		{name: "with field change", changeField: true},
		{name: "legacy binding", legacy: true, seedRow: true},
		{name: "legacy binding with fixture menu link", legacy: true, seedMenuLink: true},
		{name: "saved application", seedRow: true},
		{name: "after reset", reset: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeProjectWithWidgetField(t, root, "Original__c")
			config := filepath.Join(root, "glade.yml")
			writeTestFile(t, config, "org:\n  features: [AddCustomApps:1]\n")
			dbPath := projectEnvDBPath(root, "dev")
			run := dbUpgradeRunner(t, root, dbPath)
			readIDs := func(run func(...string) []byte, object string) []string {
				t.Helper()
				var rows struct{ Records []struct{ ID string } }
				decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Id FROM "+object+" ORDER BY Id"), "db query", &rows)
				var ids []string
				for _, record := range rows.Records {
					ids = append(ids, record.ID)
				}
				return ids
			}
			if n := len(readIDs(run, "CustomApplication")); n != 1 {
				t.Fatalf("initial database has %d apps, want 1", n)
			}
			if tc.reset {
				run("reset")
				if n := len(readIDs(run, "CustomApplication")); n != 0 {
					t.Fatalf("reopen restored %d reset apps", n)
				}
			}
			// The newly configured second slot can already hold a saved row.
			if tc.seedRow {
				seed := filepath.Join(root, "seed.json")
				writeTestFile(t, seed, `{"objects":[{"name":"CustomApplication","records":[{"id":"02u000000000002","fields":{"Label":{"kind":"string","string":"Saved label"}}}]}]}`)
				run("seed", seed)
			}
			if tc.seedMenuLink {
				seed := filepath.Join(root, "seed.json")
				writeTestFile(t, seed, `{"objects":[{"name":"AppMenuItem","records":[{"id":"0DS000000000002","fields":{"ApplicationId":{"kind":"id","id":"02u000000000002"}}}]}]}`)
				run("seed", seed)
			}
			if tc.legacy {
				openLegacyUpgradeDB(t, dbPath)
				// An unchanged legacy open establishes the baseline before
				// the first config change can be detected.
				run("inspect")
			}
			writeTestFile(t, config, "org:\n  features: [AddCustomApps:3]\n")
			if tc.changeField {
				writeProjectWithWidgetField(t, root, "Refreshed__c")
			} else if info := doctorLocalData(root); info.OK || !strings.Contains(info.Detail, "project features changed") {
				t.Errorf("doctor missed the configured app count change: %s", info.Detail)
			}
			fresh := dbUpgradeRunner(t, root, filepath.Join(root, "fresh.sqlite"))
			for _, object := range []string{"CustomApplication", "AppMenuItem"} {
				want := readIDs(fresh, object)
				if len(want) != 3 {
					t.Fatalf("fresh database has %d %s rows, want 3", len(want), object)
				}
				if tc.reset {
					want = want[1:] // Only slots two and three were added.
				}
				for range 2 {
					if got := readIDs(run, object); !slices.Equal(got, want) {
						t.Errorf("reopened database %s IDs = %v, want %v", object, got, want)
					}
				}
			}
			if tc.seedRow {
				var rows struct{ TotalSize int }
				decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Id FROM CustomApplication WHERE Label = 'Saved label'"), "db query", &rows)
				if rows.TotalSize != 1 {
					t.Fatal("count increase overwrote the saved application")
				}
			}
		})
	}
}

func TestDBSeedKeepsAppCountRefreshCommittedByAnotherOpen(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	config := filepath.Join(root, "glade.yml")
	writeTestFile(t, config, "org:\n  features: [AddCustomApps:1]\n")
	dbPath := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, dbPath)
	appIDs := func() []string {
		t.Helper()
		var rows struct{ Records []struct{ ID string } }
		decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Id FROM CustomApplication ORDER BY Id"), "db query", &rows)
		var ids []string
		for _, record := range rows.Records {
			ids = append(ids, record.ID)
		}
		return ids
	}
	if n := len(appIDs()); n != 1 {
		t.Fatalf("initial database has %d apps, want 1", n)
	}
	writeTestFile(t, config, "org:\n  features: [AddCustomApps:2]\n")
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"objects":[{"name":"UpgradeLocal__c","records":[]}]}`)

	// The other open refreshes the binding and rows after the seed has read
	// the saved state.
	fired := false
	restore := setDBOpenAfterLoadHookForTesting(func() {
		if fired {
			return
		}
		fired = true
		run("inspect")
	})
	run("seed", seed)
	restore()
	if !fired {
		t.Fatal("the concurrent open did not run")
	}
	for range 2 {
		if got := appIDs(); len(got) != 2 {
			t.Fatalf("after a concurrent refresh the database has apps %v, want the 2 configured apps", got)
		}
	}
}

func TestDBLegacyRefreshSeparatesProjectAndFixtureCapabilities(t *testing.T) {
	for _, exact := range []bool{false, true} {
		t.Run(fmt.Sprintf("seed preserves fingerprint %t", exact), func(t *testing.T) {
			root := t.TempDir()
			if exact {
				// These source fields retain their declared display types during a seed.
				dir := filepath.Join(root, "force-app/main/default/objects/Account")
				writeTestFile(t, filepath.Join(dir, "Account.object-meta.xml"), `<CustomObject><label>Account</label></CustomObject>`)
				for field, kind := range map[string]string{"AccountNumber": "Text", "Sic": "Text", "TickerSymbol": "Text", "Site": "Text", "Rating": "Picklist", "Ownership": "Picklist"} {
					writeTestFile(t, filepath.Join(dir, "fields", field+".field-meta.xml"), fmt.Sprintf("<CustomField><fullName>%s</fullName><type>%s</type></CustomField>", field, kind))
				}
			}
			writeProjectWithWidgetField(t, root, "Original__c")
			config := filepath.Join(root, "glade.yml")
			writeTestFile(t, config, "org:\n  features: [PlatformCache]\n")
			dbPath := filepath.Join(root, "org.sqlite")
			run := dbUpgradeRunner(t, root, dbPath)
			seed := filepath.Join(root, "seed.json")
			writeTestFile(t, seed, `{"org":{"features":["EnableSetPasswordInApi"]},"objects":[]}`)
			run("seed", seed)

			// Legacy bindings saved the project schema fingerprint and only the
			// combined feature profile left by the seed.
			store, err := storage.OpenSQLite(dbPath)
			if err != nil {
				t.Fatal(err)
			}
			saved, err := store.Load()
			if err != nil {
				t.Fatal(err)
			}
			binding, _, err := store.ProjectBinding()
			if err != nil {
				t.Fatal(err)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			hash, err := storage.SchemaFingerprint(saved)
			if err != nil || (hash == binding.SchemaFingerprint) != exact {
				t.Fatalf("fixture fingerprint matches project = %t, want %t (error %v)", hash == binding.SchemaFingerprint, exact, err)
			}
			db, err := sql.Open("sqlite", dbPath)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err := db.Exec("delete from org_meta where key = 'glade.project.features'"); err != nil {
				t.Fatal(err)
			}
			if exact {
				if err := os.Remove(config); err != nil {
					t.Fatal(err)
				}
			} else {
				writeTestFile(t, config, "org:\n  features: []\n")
			}
			writeProjectWithWidgetField(t, root, "Refreshed__c")
			for range 2 {
				fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
				if err != nil {
					t.Fatal(err)
				}
				if slices.Contains(fixture.Org.Features, "PlatformCache") ||
					!slices.Contains(fixture.Org.Features, "EnableSetPasswordInApi") {
					t.Errorf("refreshed capabilities = %v, want only the fixture capability", fixture.Org.Features)
				}
				if slices.ContainsFunc(fixture.Objects, func(obj storage.FixtureObject) bool { return obj.Name == "PlatformCachePartition" }) {
					t.Error("refreshed database retained the removed project's cache partition object")
				}
			}
		})
	}
}

func TestDBSchemaRefreshRemovesProjectFeature(t *testing.T) {
	for _, tc := range []struct {
		name        string
		legacy      bool
		seedObject  string
		seedRecords string
	}{
		{name: "saved project features"},
		{name: "legacy binding", legacy: true},
		{name: "legacy binding with unrelated fixture object", legacy: true, seedObject: "Unrelated__c"},
		{name: "legacy binding with empty standard fixture object", legacy: true, seedObject: "ContentNote"},
		{name: "legacy binding with populated standard fixture object", legacy: true, seedObject: "ContentNote",
			seedRecords: `[{"id":"069000000000001","fields":{"Title":{"kind":"string","string":"Saved note"}}}]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeProjectWithWidgetField(t, root, "Original__c")
			config := filepath.Join(root, "glade.yml")
			writeTestFile(t, config, "org:\n  features: [PlatformCache]\n")
			dbPath := filepath.Join(root, "org.sqlite")
			run := dbUpgradeRunner(t, root, dbPath)
			readExport := func() storage.Fixture {
				t.Helper()
				fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
				if err != nil {
					t.Fatal(err)
				}
				return fixture
			}
			if !slices.Contains(readExport().Org.Features, "PlatformCache") {
				t.Fatal("initial database omitted configured PlatformCache")
			}
			if tc.seedObject != "" {
				fixturePath := filepath.Join(root, "seed.json")
				records := tc.seedRecords
				if records == "" {
					records = "[]"
				}
				writeTestFile(t, fixturePath, `{"objects":[{"name":"`+tc.seedObject+`","records":`+records+`}]}`)
				run("seed", fixturePath)
			}
			if tc.legacy {
				db, err := sql.Open("sqlite", dbPath)
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				if _, err := db.Exec("delete from org_meta where key = 'glade.project.features'"); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Remove(config); err != nil {
				t.Fatal(err)
			}
			writeProjectWithWidgetField(t, root, "Refreshed__c")
			for range 2 {
				fixture := readExport()
				if slices.Contains(fixture.Org.Features, "PlatformCache") || slices.ContainsFunc(fixture.Objects, func(object storage.FixtureObject) bool {
					return object.Name == "PlatformCachePartition"
				}) {
					t.Fatal("schema refresh restored removed PlatformCache")
				}
				if tc.seedRecords != "" && !slices.ContainsFunc(fixture.Objects, func(object storage.FixtureObject) bool {
					return object.Name == "ContentNote" && len(object.Records) == 1 &&
						object.Records[0].ID == "069000000000001" &&
						storage.ValuesEqual(object.Records[0].Fields["Title"], storage.StringValue("Saved note"))
				}) {
					t.Fatal("schema refresh changed the saved note")
				}
			}
			var schema dbDescribeObjectJSON
			decodeCLIEnvelopeData(t, run("describe", "--json", "Widget__c"), "db describe", &schema)
			if !slices.ContainsFunc(schema.Fields, func(field dbDescribeFieldJSON) bool {
				return field.Name == "Refreshed__c"
			}) {
				t.Fatal("schema refresh omitted the new project field")
			}
		})
	}
}

func TestDBSchemaRefreshRejectsRemovingMultiCurrencyWithSavedRows(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	config := filepath.Join(root, "glade.yml")
	const enabled = "org:\n  features: [MultiCurrency]\n"
	writeTestFile(t, config, enabled)
	dbPath := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, dbPath)
	const query = "SELECT Id, IsoCode FROM CurrencyType"
	readCurrency := func() (string, string) {
		t.Helper()
		var result struct {
			Records []struct{ ID, IsoCode string }
		}
		decodeCLIEnvelopeData(t, run("query", "--json", query), "db query", &result)
		if len(result.Records) != 1 {
			t.Fatalf("expected one saved currency row, got %+v", result)
		}
		return result.Records[0].ID, result.Records[0].IsoCode
	}
	id, currency := readCurrency()
	if id == "" || currency != "USD" {
		t.Fatalf("unexpected corporate currency row: %q %q", id, currency)
	}

	writeTestFile(t, config, "org:\n  features: []\n")
	requireDBQueryRejectsDestructiveRefresh(t, root, dbPath, query, "CurrencyType")

	writeTestFile(t, config, enabled)
	if gotID, gotCurrency := readCurrency(); gotID != id || gotCurrency != currency {
		t.Fatalf("rejected refresh changed saved currency: %q %q", gotID, gotCurrency)
	}
}

func restoreV0316UpgradeDB(t *testing.T, additionalDumps ...string) func(...string) []byte {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"glade.yml", "sfdx-project.json"} {
		data, err := os.ReadFile(filepath.Join("testdata", "v0316-upgrade", name))
		if err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(root, name), string(data))
	}
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Smoke.cls"), "public class Smoke {}")

	dbPath := filepath.Join(root, "org.sqlite")
	loadV0316SQL(t, root, dbPath, append([]string{"state.sql"}, additionalDumps...))
	return dbUpgradeRunner(t, root, dbPath)
}

func dbUpgradeRunner(t *testing.T, root, dbPath string) func(...string) []byte {
	t.Helper()
	return func(command ...string) []byte {
		t.Helper()
		var stdout, stderr bytes.Buffer
		args := append([]string{"db"}, command...)
		args = append(args, "--project", root, "--db", dbPath)
		if code := Run(t.Context(), args, &stdout, &stderr); code != 0 {
			t.Fatalf("db %s exited %d: %s", command[0], code, stderr.String())
		}
		return stdout.Bytes()
	}
}

func loadV0316SQL(t *testing.T, root, dbPath string, dumps []string) {
	t.Helper()
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, name := range dumps {
		dump, err := os.ReadFile(filepath.Join("testdata", "v0316-upgrade", name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(dump)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`insert into org_meta values ('glade.project.root', ?), (
		'glade.org.metadata', json_object('projectFlowOwnershipVersion', 1, 'projectFlowRootId', ?))`,
		root, localProjectRootID(root)); err != nil {
		t.Fatal(err)
	}
}
