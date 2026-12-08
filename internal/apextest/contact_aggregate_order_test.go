package apextest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestRunContactAggregateOrderAliasMatchesCustomField(t *testing.T) {
	root := t.TempDir()
	field := "force-app/main/default/objects/Contact/fields/V35H_Txt__c.field-meta.xml"
	metadata, err := os.ReadFile(filepath.Join("testdata/conformance/plain_global_describe/project", field))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, field), string(metadata))
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	class := "force-app/main/default/classes/ContactAggregateOrderTest.cls"
	writeFile(t, filepath.Join(root, class+"-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	writeFile(t, filepath.Join(root, class), `
@IsTest
private class ContactAggregateOrderTest {
    @IsTest static void orderByCountAlias() {
        insert new List<Contact>{
            new Contact(LastName = 'Alpha'),
            new Contact(LastName = 'Beta'),
            new Contact(LastName = 'Beta')
        };

        List<AggregateResult> rows = Database.query(
            'SELECT LastName, COUNT(Id) V35H_Txt__c FROM Contact GROUP BY LastName ORDER BY V35H_Txt__c DESC'
        );
        System.assertEquals(2, rows.size());
        System.assertEquals('Beta', rows[0].get('LastName'));
        System.assertEquals(2, rows[0].get('V35H_Txt__c'));
        System.assertEquals('Alpha', rows[1].get('LastName'));
        System.assertEquals(1, rows[1].get('V35H_Txt__c'));
    }
}
`)

	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one test result, got %+v", run.Summary())
	}
	if got := run.Suites[0].Cases[0]; got.Status != testreport.StatusPass {
		t.Fatalf("aggregate alias order: %s, %+v", got.Status, got.Problem)
	}
}
