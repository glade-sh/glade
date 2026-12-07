package gladecli

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func execStandardOrgProject(t *testing.T, config string) string {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	if config != "" {
		writeTestFile(t, filepath.Join(root, "glade.yml"), config)
	}
	return root
}

func execCount(root, object string) error {
	return runExec(context.Background(), []string{"--project", root, "--json", "Integer n = [SELECT COUNT() FROM " + object + "];"}, io.Discard)
}

// glade exec builds the same standard org spread as glade test, so platform
// objects that every edition carries are not "not supported" in anonymous Apex.
func TestRunExecProjectOrgHasStandardSpread(t *testing.T) {
	root := execStandardOrgProject(t, "")
	for _, object := range []string{
		"AsyncApexJob", "CronTrigger", "PricebookEntry", "OrgWideEmailAddress",
		"OpportunityLineItem", "ApexClass", "GroupMember", "EmailTemplate",
	} {
		if err := execCount(root, object); err != nil {
			t.Errorf("%s: %v", object, err)
		}
	}
}

// A features list adds to the edition. Quote stays off until Quotes is listed,
// matching org_features_additive/org.tsv, and the spread survives either way.
func TestRunExecFeatureListKeepsSpreadAndGates(t *testing.T) {
	for _, tc := range []struct {
		name, config string
		quote        bool
	}{
		{"communities", "org:\n  features: [Communities]\n", false},
		{"communities and quotes", "org:\n  features: [Communities, Quotes]\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := execStandardOrgProject(t, tc.config)
			for _, object := range []string{"AsyncApexJob", "PricebookEntry", "OrgWideEmailAddress"} {
				if err := execCount(root, object); err != nil {
					t.Errorf("%s: %v", object, err)
				}
			}
			err := execCount(root, "Quote")
			if tc.quote && err != nil {
				t.Errorf("Quote with Quotes listed: %v", err)
			}
			// A declared shape without Quotes rejects the static query at compile
			// time (standard_object_shape_compile fam_Quote_q: Invalid type:
			// Schema.Quote), not as a run-time "not supported" error.
			if !tc.quote && (err == nil || !strings.Contains(err.Error(), `unknown SObject "Quote"`)) {
				t.Errorf("Quote without Quotes: err=%v, want a compile-time unknown SObject", err)
			}
		})
	}
}

// An undeclared shape retains the compatibility fallback, unlike a declared
// plain Developer org (org_object_availability/org.tsv, APIs 62 and 67).
func TestRunExecNoFeatureInputsAvailability(t *testing.T) {
	root := execStandardOrgProject(t, "")
	for _, object := range []string{"Quote", "QuoteLineItem", "AccountContactRelation", "WebStore"} {
		if err := execCount(root, object); err != nil {
			t.Errorf("%s: %v", object, err)
		}
	}
}

func TestRunExecStandardSeedProjectFieldsStayIsolated(t *testing.T) {
	root := execStandardOrgProject(t, "")
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/Account/fields/OwnedMarker__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>OwnedMarker__c</fullName><label>Owned Marker</label><type>Text</type><length>40</length></CustomField>`)
	source := `System.assert(Schema.SObjectType.Account.fields.getMap().containsKey('OwnedMarker__c'));`
	if err := runExec(context.Background(), []string{"--project", root, "--json", source}, io.Discard); err != nil {
		t.Fatal(err)
	}
	other := execStandardOrgProject(t, "")
	source = `System.assert(!Schema.SObjectType.Account.fields.getMap().containsKey('OwnedMarker__c'));`
	if err := runExec(context.Background(), []string{"--project", other, "--json", source}, io.Discard); err != nil {
		t.Fatal(err)
	}
}

func TestRunExecHealthCloudProjectBusinessLicenseApplicationVisibility(t *testing.T) {
	root := execStandardOrgProject(t, "org:\n  features: [HealthCloudAddOn]\n")
	if err := execCount(root, "BusinessLicenseApplication"); err == nil || !strings.Contains(err.Error(), `unknown SObject "BusinessLicenseApplication"`) {
		t.Fatalf("catalog-only BusinessLicenseApplication: err=%v, want a compile-time unknown SObject", err)
	}
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/BusinessLicenseApplication/fields/ProjectNote__c.field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>ProjectNote__c</fullName><label>Project Note</label><type>Text</type><length>80</length></CustomField>`)
	// Guard project-declared visibility across source and persisted exec routes.
	const source = `
Schema.SObjectType application = Schema.getGlobalDescribe().get('BusinessLicenseApplication');
System.assertNotEquals(null, application, 'global describe');
System.assertNotEquals(null, Type.forName('Schema.BusinessLicenseApplication'), 'qualified name');
System.assertNotEquals(null, Type.forName('BusinessLicenseApplication'), 'unqualified name');
System.assert(application.getDescribe().fields.getMap().containsKey('ProjectNote__c'));
System.assertEquals(0, [SELECT ProjectNote__c FROM BusinessLicenseApplication].size());
BusinessLicenseApplication record = new BusinessLicenseApplication(ProjectNote__c = 'installed');
System.assertEquals('installed', record.ProjectNote__c);
`
	db := filepath.Join(root, "dev.sqlite")
	for _, name := range []string{"source", "new-database", "reopened-database"} {
		t.Run(name, func(t *testing.T) {
			args := []string{"--project", root, "--json"}
			if name != "source" {
				args = append(args, "--db", db)
			}
			if err := runExec(context.Background(), append(args, source), io.Discard); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRunExecHealthCloudBusinessLicenseApplicationDeclarationCasing(t *testing.T) {
	root := execStandardOrgProject(t, "org:\n  features: [HealthCloudAddOn]\n")
	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/businesslicenseapplication/fields/ProjectNote__c.field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>ProjectNote__c</fullName><label>Project Note</label><type>Text</type><length>80</length></CustomField>`)
	if err := execCount(root, "BusinessLicenseApplication"); err != nil {
		t.Errorf("static SOQL could not query the declared object: %v", err)
	}
	const source = `
Schema.SObjectType application = Schema.getGlobalDescribe().get('BusinessLicenseApplication');
System.assertNotEquals(null, application, 'global describe');
System.assert(application.getDescribe().fields.getMap().containsKey('ProjectNote__c'));
System.assertNotEquals(null, Type.forName('Schema.BusinessLicenseApplication'));
`
	db := filepath.Join(root, "org.sqlite")
	for _, name := range []string{"source", "new-database", "reopened-database"} {
		t.Run(name, func(t *testing.T) {
			args := []string{"--project", root, "--json"}
			if name != "source" {
				args = append(args, "--db", db)
			}
			if err := runExec(context.Background(), append(args, source), io.Discard); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRunExecHealthCloudBusinessLicenseApplicationFlowDoesNotInstallSchema(t *testing.T) {
	root := execStandardOrgProject(t, "org:\n  features: [HealthCloudAddOn]\n")
	source, err := os.ReadFile("../automation/testdata/flow_merge_format/Format_constant.flow-meta.xml")
	if err != nil {
		t.Fatal(err)
	}
	flow := strings.Replace(string(source), "<object>Account</object>", "<object>BusinessLicenseApplication</object>", 1)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/flows/Application_Check.flow-meta.xml"), flow)

	const body = `
System.assertEquals(null, Schema.getGlobalDescribe().get('BusinessLicenseApplication'), 'global describe');
System.assertEquals(null, Type.forName('Schema.BusinessLicenseApplication'));
System.assertEquals(null, Type.forName('BusinessLicenseApplication'));
`
	if err := runExec(context.Background(), []string{"--project", root, "--json", body}, io.Discard); err != nil {
		t.Error(err)
	}
	if err := execCount(root, "BusinessLicenseApplication"); err == nil || !strings.Contains(err.Error(), "unknown SObject") {
		t.Fatalf("static SOQL with only a Flow: %v, want a compile-time unknown SObject", err)
	}
}

func TestRunExecStandaloneBusinessLicenseApplicationFixture(t *testing.T) {
	for name, profile := range map[string]string{
		"featureless":    "",
		"multi-currency": `"org":{"features":["MultiCurrency"]},`,
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			t.Chdir(root)
			db := filepath.Join(root, "org.sqlite")
			store, err := storage.OpenSQLite(db)
			if err != nil {
				t.Fatal(err)
			}
			if err := store.Save(storageBaseline()); err != nil {
				t.Fatal(err)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			seed := filepath.Join(root, "seed.json")
			writeTestFile(t, seed, `{`+profile+`"objects":[{"name":"BusinessLicenseApplication","records":[{"id":"0f0000000000001"}]}]}`)
			if err := runDB(t.Context(), []string{"seed", "--db", db, seed}, io.Discard, io.Discard); err != nil {
				t.Fatal(err)
			}
			const body = "System.assertNotEquals(null, Schema.getGlobalDescribe().get('BusinessLicenseApplication'));"
			if err := runExec(t.Context(), []string{"--db", db, "--dry-run", "--json", body}, io.Discard); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRunExecHealthCloudBusinessLicenseApplicationDuplicateRuleDoesNotInstallSchema(t *testing.T) {
	root := execStandardOrgProject(t, "org:\n  features: [HealthCloudAddOn]\n")
	writeTestFile(t, filepath.Join(root, "force-app/main/default/duplicateRules/BusinessLicenseApplication.RuleOnly.duplicateRule-meta.xml"),
		`<DuplicateRule xmlns="http://soap.sforce.com/2006/04/metadata"><isActive>true</isActive><masterLabel>Rule only</masterLabel></DuplicateRule>`)
	const body = "System.assertEquals(null, Schema.getGlobalDescribe().get('BusinessLicenseApplication'));"
	if err := runExec(t.Context(), []string{"--project", root, "--json", body}, io.Discard); err != nil {
		t.Fatal(err)
	}
}
