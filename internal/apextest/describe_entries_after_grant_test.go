package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Picklist entries of two describes are the same objects until the test saves a
// row that holds grants. Then they are new ones, in the test that built the
// shared describe and in the ones that took it.
func TestPicklistEntriesAreNewAfterASavedGrant(t *testing.T) {
	defer vm.SetKeptDescribeVerification(false)()
	const body = `
    Schema.PicklistEntry first = EntryThing__c.Status__c.getDescribe().getPicklistValues()[0];
    Schema.PicklistEntry again = EntryThing__c.Status__c.getDescribe().getPicklistValues()[0];
    insert new PermissionSet(Name = 'Entries', Label = 'Entries');
    Schema.PicklistEntry after = EntryThing__c.Status__c.getDescribe().getPicklistValues()[0];
    System.assert(false, 'same ' + (first === again) + ' ' + (first === after));`
	for _, namespace := range []string{"", "acme"} {
		for _, api := range []string{"50.0", "62.0", "67.0"} {
			files := map[string]string{
				"objects/EntryThing__c/EntryThing__c.object-meta.xml": gapObject("Entry Thing", ""),
				"objects/EntryThing__c/fields/Status__c.field-meta.xml": `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Status__c</fullName><label>Status</label><type>Picklist</type><valueSet><valueSetDefinition><sorted>false</sorted>` +
					`<value><fullName>Open</fullName><default>true</default><label>Open</label></value><value><fullName>Closed</fullName><default>false</default><label>Closed</label></value></valueSetDefinition></valueSet></CustomField>`,
				"classes/EntryTest.cls":          "@IsTest private class EntryTest {\n  @IsTest static void a() {" + body + "\n  }\n  @IsTest static void b() {" + body + "\n  }\n  @IsTest static void c() {" + body + "\n  }\n}",
				"classes/EntryTest.cls-meta.xml": gapClassMeta(api),
			}
			root := gapNeighborProject(t, api, files)
			if namespace != "" {
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"namespace":%q,"sourceApiVersion":%q}`, namespace, api))
			}
			tests := 0
			for _, suite := range Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"EntryTest"}, NoDiskCache: true, Parallelism: 1}).Suites {
				for _, c := range suite.Cases {
					tests++
					if _, got, _ := strings.Cut(c.Problem.Message, "same "); got != "true false" {
						t.Errorf("API %s, namespace %q, test %s: %s, want true false", api, namespace, c.MethodName, c.Problem.Message)
					}
				}
			}
			if tests != 3 {
				t.Errorf("API %s, namespace %q: %d tests ran", api, namespace, tests)
			}
		}
	}
}
