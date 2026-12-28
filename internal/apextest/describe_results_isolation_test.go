package apextest

import (
	"path/filepath"
	"testing"
)

// Every describe call gives a result of its own: a change to the record type
// map of one does not reach the next.
// NATIVE platform_collection_getters/org.tsv PlfRecordTypesOneDescribeT
func TestRecordTypeMapsOfSeparateDescribeCalls(t *testing.T) {
	root := t.TempDir()
	classes := filepath.Join(root, "force-app/main/default/classes")
	writeFile(t, filepath.Join(classes, "OwnMapTest.cls"), `@IsTest private class OwnMapTest {
 @IsTest static void describeSObjects() {
  List<String> names = new List<String>{'Account'};
  Schema.describeSObjects(names)[0].getRecordTypeInfosByName().clear();
  System.assert(!Schema.describeSObjects(names)[0].getRecordTypeInfosByName().isEmpty(), 'describeSObjects');
 }
 @IsTest static void typeProperty() {
  Schema.SObjectType.Account.getRecordTypeInfosByName().clear();
  System.assert(!Schema.SObjectType.Account.getRecordTypeInfosByName().isEmpty(), 'Schema.SObjectType');
 }
 @IsTest static void oneResult() {
  Schema.DescribeSObjectResult one = Schema.describeSObjects(new List<String>{'Account'})[0];
  one.getRecordTypeInfosByName().clear();
  System.assert(one.getRecordTypeInfosByName().isEmpty(), 'one result');
 }
}`)
	writeFile(t, filepath.Join(classes, "OwnMapTest.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion></ApexClass>`)
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	ran := 0
	for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true}).Suites {
		for _, result := range suite.Cases {
			ran++
			if result.Problem != nil {
				t.Errorf("%s: %s %s", result.MethodName, result.Problem.Type, result.Problem.Message)
			}
		}
	}
	if ran != 3 {
		t.Fatalf("ran %d tests", ran)
	}
}
