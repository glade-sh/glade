package apextest

import (
	"path/filepath"
	"testing"
)

func TestBillingAddressConstructorProjection(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	class := filepath.Join(root, "force-app/main/default/classes/BillingAddressTest.cls")
	writeFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	writeFile(t, class, `@IsTest
private class BillingAddressTest {
    private class BillingRegion {
        String state;
        String country;

        BillingRegion(Account row) {
            state = row.BillingState;
            country = row.BillingCountry;
        }
    }

    @IsTest static void constructorReadsSelectedAddress() {
        Account parent = new Account(Name = 'Parent');
        insert parent;
        Account child = new Account(Name = 'Child', ParentId = parent.Id,
                                    BillingState = 'Oregon', BillingCountry = 'United States');
        insert child;

        Account selected = [
            SELECT Id, ParentId, BillingState, BillingCountry
            FROM Account WHERE Id = :child.Id
        ];
        System.assertEquals(parent.Id, selected.ParentId);
        BillingRegion region = new BillingRegion(selected);
        System.assertEquals('Oregon', region.state);
        System.assertEquals('United States', region.country);
    }

    @IsTest static void omittedBillingStateThrows() {
        insert new Account(Name = 'Partial', BillingState = 'Oregon', BillingCountry = 'United States');
        Account partial = [SELECT Id, Name FROM Account LIMIT 1];
        try {
            String state = partial.BillingState;
            System.assert(false, 'Reading omitted BillingState should throw');
        } catch (SObjectException e) {
            System.assertEquals('SObject row was retrieved via SOQL without querying the requested field: Account.BillingState',
                                e.getMessage());
        }
    }
}`)

	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"BillingAddressTest"}})
	if summary := run.Summary(); summary.Total != 2 || summary.Passed != 2 {
		t.Fatalf("%+v: %s", summary, firstRunProblem(run))
	}
}
