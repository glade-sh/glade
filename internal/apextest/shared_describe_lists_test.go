package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The tests of a run share the describes of fields. What one test adds to a list
// of such a describe stays with it, also when the list was empty: the next test
// finds the list as the schema has it. All methods are the same, so that every
// one but the first would see the change of another.
func TestAListOfASharedDescribeStaysInItsTest(t *testing.T) {
	// The check would build each describe again.
	defer vm.SetKeptDescribeVerification(false)()
	const method = ` {
        System.assertEquals(0, Shelf__c.Text__c.getDescribe().picklistValues.size(), 'picklistValues');
        System.assertEquals(0, Shelf__c.Text__c.getDescribe().referenceTo.size(), 'referenceTo');
        Shelf__c.Text__c.getDescribe().picklistValues.add(Account.Industry.getDescribe().getPicklistValues()[0]);
        Shelf__c.Text__c.getDescribe().referenceTo.add(Account.SObjectType);
    }
`
	index := flowRefsIndex(t, "67.0", map[string]string{
		"SharedDescribeTest": "@IsTest\nprivate class SharedDescribeTest {\n    @IsTest static void first()" + method + "    @IsTest static void second()" + method + "    @IsTest static void third()" + method + "}",
	}, map[string]string{
		"force-app/main/default/objects/Shelf__c/Shelf__c.object-meta.xml":      `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Shelf</label><pluralLabel>Shelves</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`,
		"force-app/main/default/objects/Shelf__c/fields/Text__c.field-meta.xml": `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Text__c</fullName><label>Text</label><length>20</length><type>Text</type></CustomField>`,
	})
	ran := 0
	for _, suite := range Run(index, Options{SelectedClasses: []string{"SharedDescribeTest"}, NoDiskCache: true, Parallelism: 1}).Suites {
		for _, c := range suite.Cases {
			ran++
			if c.Problem != nil {
				t.Errorf("%s: %s", c.MethodName, c.Problem.Message)
			}
		}
	}
	if ran != 3 {
		t.Errorf("%d methods ran, want 3", ran)
	}
}
