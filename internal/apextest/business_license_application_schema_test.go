package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Guard the local installed-schema contract for project metadata. The native
// Health Cloud capture below covers an org without the application.
func TestHealthCloudProjectPreservesBusinessLicenseApplicationSchema(t *testing.T) {
	const object = "BusinessLicenseApplication"
	const field = "ProjectNote__c"

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: [HealthCloudAddOn]\n")
	catalogOrg := orgFromIndex(loadTestIndex(t, root))
	if catalogOrg.AllowsStandardObject(object) {
		t.Fatal("catalog-only project exposed the application")
	}
	writeFile(t, filepath.Join(root, "force-app/main/default/objects", "businesslicenseapplication", "fields", field+".field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>ProjectNote__c</fullName><label>Project Note</label><type>Text</type><length>80</length></CustomField>`)

	org := orgFromIndex(loadTestIndex(t, root))
	definition, exists := org.Objects[object]
	if !exists {
		t.Fatalf("org shape removed the project definition for %s", object)
	}
	if len(definition.Records) != 0 {
		t.Fatalf("expected an empty %s object", object)
	}
	if got := definition.Definition.Fields[field]; got.Type != storage.FieldString || got.Length != 80 {
		t.Fatalf("project field %s.%s = %+v", object, field, got)
	}
	runStandardFieldEvidenceRoutes(t, root, "67.0", `
Schema.SObjectType application = Schema.getGlobalDescribe().get('BusinessLicenseApplication');
System.assertNotEquals(null, application, 'global describe');
System.assertNotEquals(null, Type.forName('Schema.BusinessLicenseApplication'), 'qualified name');
System.assertNotEquals(null, Type.forName('BusinessLicenseApplication'), 'unqualified name');
System.assert(application.getDescribe().fields.getMap().containsKey('ProjectNote__c'));
System.assertEquals(0, [SELECT ProjectNote__c FROM BusinessLicenseApplication].size());
BusinessLicenseApplication record = new BusinessLicenseApplication(ProjectNote__c = 'installed');
System.assertEquals('installed', record.ProjectNote__c);
`)
}

func TestHealthCloudBusinessLicenseApplicationCatalogNativeConformance(t *testing.T) {
	path := filepath.Join("testdata", "conformance", "business_license_application_visibility", "org.tsv")
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 4
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 5 {
		t.Fatalf("expected a header and four native rows, got %d rows: %v", len(rows), err)
	}
	features := map[string]string{
		"health-cloud":                `["HealthCloudAddOn"]`,
		"health-cloud-multi-currency": `["HealthCloudAddOn","MultiCurrency"]`,
	}
	for _, row := range rows[1:] {
		profile, api, anonymous, savedTest := row[0], row[1], row[2], row[3]
		t.Run(profile+"/"+api, func(t *testing.T) {
			if anonymous != savedTest {
				t.Fatalf("anonymous and saved-test observations differ: %v", row)
			}
			if features[profile] == "" {
				t.Fatalf("unknown capture profile %q", profile)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Enterprise","features":`+features[profile]+`,"settings":{}}`)
			runStandardFieldEvidenceRoutes(t, root, api, fmt.Sprintf(`
String obj = 'BusinessLicenseApplication';
Schema.SObjectType token = Schema.getGlobalDescribe().get(obj);
String actual = '' + (token != null) + '|' + (Type.forName('Schema.' + obj) != null) + '|' + (Type.forName(obj) != null);
System.assertEquals('%s', actual);
`, anonymous))
		})
	}
}
