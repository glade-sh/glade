package apextest

import (
	"fmt"
	"testing"
)

// The first custom object an org gets has the key prefix a00 and the next one
// a01, whatever standard objects the org holds.
// NATIVE childProjection probes remaining-21729ffdd4ea997cdd7518f9 and
// remaining-7f9ab33dbb2885936e0cbaa9, isTest 50.0-68.0: parent Id a00..., child
// Id a01...
func TestCustomObjectsTakeFirstKeyPrefixesNativeConformance(t *testing.T) {
	const object = `<?xml version="1.0" encoding="UTF-8"?><CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><enableSharing>true</enableSharing><label>%s</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>%ss</pluralLabel><sharingModel>Private</sharingModel></CustomObject>`
	sources := map[string]string{"PrefixOrderTest": `@IsTest private class PrefixOrderTest {
 @IsTest static void read(){
  T6PrefixA__c a=new T6PrefixA__c(Name='a'); insert a; T6PrefixB__c b=new T6PrefixB__c(Name='b'); insert b;
  System.assertEquals('a00|a01',String.valueOf(a.Id).left(3)+'|'+String.valueOf(b.Id).left(3));
 }
}`}
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		index := flowRefsIndex(t, api, sources, map[string]string{
			"force-app/main/default/objects/T6PrefixA__c/T6PrefixA__c.object-meta.xml":    fmt.Sprintf(object, "T6PrefixA", "T6PrefixA"),
			"force-app/main/default/objects/T6PrefixB__c/T6PrefixB__c.object-meta.xml":    fmt.Sprintf(object, "T6PrefixB", "T6PrefixB"),
			"force-app/main/default/objects/T6PrefixB__c/fields/Parent__c.field-meta.xml": `<?xml version="1.0" encoding="UTF-8"?><CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Parent__c</fullName><label>Parent</label><referenceTo>T6PrefixA__c</referenceTo><relationshipName>Children</relationshipName><type>Lookup</type></CustomField>`,
		})
		report := Run(index, Options{SelectedClasses: []string{"PrefixOrderTest"}, NoDiskCache: true, Parallelism: 1})
		compared := 0
		for _, s := range report.Suites {
			for _, c := range s.Cases {
				compared++
				if c.Problem != nil {
					t.Errorf("api %s: %s %+v", api, c.Status, c.Problem)
				}
			}
		}
		if compared != 1 {
			t.Fatalf("api %s: %d cases", api, compared)
		}
	}
}
