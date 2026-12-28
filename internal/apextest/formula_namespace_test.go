package apextest

import (
	"path/filepath"
	"testing"
)

// Local contract: the dependency and project declare two separate fields.
func TestRecalculateFormulaWithSubscriberField(t *testing.T) {
	base := t.TempDir()
	root, dep := filepath.Join(base, "consumer"), filepath.Join(base, "dep")
	const project = `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"`
	writeFile(t, filepath.Join(root, "sfdx-project.json"), project+"}")
	writeFile(t, filepath.Join(dep, "sfdx-project.json"), project+`,"namespace":"pkg"}`)
	writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [\"pkg:../dep\"]\n")
	const field = "force-app/main/default/objects/Account/fields/Echo__c.field-meta.xml"
	const start = `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Echo__c</fullName><label>Echo</label>`
	writeFile(t, filepath.Join(root, field), start+"<length>80</length><type>Text</type></CustomField>")
	writeFile(t, filepath.Join(dep, field), start+"<formula>Name</formula><type>Text</type></CustomField>")
	writeHarnessAccessPermissionSet(t, root, "EchoAccess", "Account", []string{"Echo__c", "pkg__Echo__c"}, false)
	writeCapturedAssignments(t, root, "EchoAccess")
	const path = "force-app/main/default/classes/RecalculateTest.cls"
	writeFile(t, filepath.Join(root, path), `@IsTest private class RecalculateTest {
    @IsTest static void both() {
        Account a = new Account(Name='one', Echo__c='local');
        a.recalculateFormulas();
        System.assertEquals('local', a.Echo__c);
        System.assertEquals('one', a.pkg__Echo__c);
        a.Name = 'two';
        Account result = (Account)Formula.recalculateFormulas(new List<Account>{a})[0].getSObject();
        System.assertEquals('local', result.get('Echo__c'));
        System.assertEquals('two', result.get('pkg__Echo__c'));
    }
}`)
	writeFile(t, filepath.Join(root, path+"-meta.xml"), "<ApexClass><apiVersion>67.0</apiVersion></ApexClass>")
	index := loadTestIndex(t, root)
	if index.HasErrors() {
		t.Fatal(index.Diagnostics)
	}
	inBothTiers(t, func(t *testing.T) {
		run := Run(index, Options{SelectedClasses: []string{"RecalculateTest"}, NoDiskCache: true, Parallelism: 1})
		if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
			t.Fatalf("recalculation: %+v", run.Suites)
		}
	})
}
