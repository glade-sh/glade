package apextest

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// describeCollectionProbe reads every collection a describe result gives, by
// getter and by name, then changes all of them, and reads what a new describe
// gives. The tests of the run do the same one after another.
const describeCollectionProbe = `public class CollectionProbe {
  static List<String> out = new List<String>();
  static String read() {
    Schema.DescribeFieldResult status = CollectionThing__c.Status__c.getDescribe();
    Schema.DescribeFieldResult owner = CollectionThing__c.Owner__c.getDescribe();
    Schema.DescribeSObjectResult thing = CollectionThing__c.SObjectType.getDescribe();
    Schema.DescribeSObjectResult account = Account.SObjectType.getDescribe();
    List<String> values = new List<String>();
    for (Schema.PicklistEntry e : status.getPicklistValues()) { values.add(e == null ? 'null' : e.getValue()); }
    for (Schema.PicklistEntry e : status.picklistValues) { values.add(e == null ? 'null' : e.getLabel()); }
    return String.join(values, ',') + '|' + owner.getReferenceTo() + '|' + owner.referenceTo + '|' + thing.getRecordTypeInfos().size() + '|' + thing.getRecordTypeInfosByName().size()
      + '|' + thing.getRecordTypeInfosByDeveloperName().size() + '|' + thing.getRecordTypeInfosById().size() + '|' + (account.getChildRelationships().size() > 5) + '|' + (account.childRelationships.size() > 5)
      + '|' + thing.fields.getMap().containsKey('status__c') + '|' + Schema.getGlobalDescribe().containsKey('collectionthing__c');
  }
  static void change(Integer how) {
    Schema.DescribeFieldResult status = CollectionThing__c.Status__c.getDescribe();
    Schema.DescribeFieldResult owner = CollectionThing__c.Owner__c.getDescribe();
    Schema.DescribeSObjectResult thing = CollectionThing__c.SObjectType.getDescribe();
    Schema.DescribeSObjectResult account = Account.SObjectType.getDescribe();
    List<List<Object>> lists = new List<List<Object>>();
    list1(status.getPicklistValues(), how); list1(status.picklistValues, how); list2(owner.getReferenceTo(), how); list2(owner.referenceTo, how);
    list3(thing.getRecordTypeInfos(), how); list4(account.getChildRelationships(), how); list4(account.childRelationships, how);
    if (how == 0) { thing.getRecordTypeInfosByName().clear(); thing.getRecordTypeInfosByDeveloperName().clear(); thing.getRecordTypeInfosById().clear(); thing.fields.getMap().clear(); Schema.getGlobalDescribe().clear(); }
  }
  static void list1(List<Schema.PicklistEntry> l, Integer how) { if (how == 0) { l.clear(); } else if (how == 1) { l.set(0, null); } else { l.remove(0); l.add(null); } }
  static void list2(List<Schema.SObjectType> l, Integer how) { if (how == 0) { l.clear(); } else if (how == 1) { l.set(0, Contact.SObjectType); } else { l.add(Contact.SObjectType); } }
  static void list3(List<Schema.RecordTypeInfo> l, Integer how) { if (how == 0) { l.clear(); } else if (how == 1) { l.set(0, null); } else { l.remove(0); } }
  static void list4(List<Schema.ChildRelationship> l, Integer how) { if (how == 0) { l.clear(); } else if (how == 1) { l.set(0, null); } else { while (l.size() > 1) { l.remove(0); } } }
  public static String run(Integer how) { String before = read(); change(how); return before; }
}`

// Tests of one run share describe results. What one of them does to a list or a
// map of a result does not reach the next: each finds what the first one found.
func TestChangedDescribeCollectionsStayInTheTest(t *testing.T) {
	defer vm.SetKeptDescribeVerification(false)()
	field := func(name, definition string) string {
		return `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>` + name + `</fullName>` + definition + `</CustomField>`
	}
	const object = "objects/CollectionThing__c/"
	const want = "Open,Closed,Still open,Closed|(Account)|(Account)|1|1|1|1|true|true|true|true"
	for _, api := range []string{"50.0", "62.0", "67.0"} {
		index := loadTestIndex(t, gapNeighborProject(t, api, map[string]string{
			object + "CollectionThing__c.object-meta.xml": gapObject("Collection Thing", ""),
			object + "fields/Status__c.field-meta.xml": field("Status__c", `<label>Status</label><type>Picklist</type><valueSet><valueSetDefinition><sorted>false</sorted>`+
				`<value><fullName>Open</fullName><default>true</default><label>Still open</label></value><value><fullName>Closed</fullName><default>false</default><label>Closed</label></value></valueSetDefinition></valueSet>`),
			object + "fields/Owner__c.field-meta.xml": field("Owner__c", `<label>Owner</label><type>Lookup</type><referenceTo>Account</referenceTo><relationshipName>CollectionThings</relationshipName>`),
			"classes/CollectionProbe.cls":             describeCollectionProbe,
			"classes/CollectionProbe.cls-meta.xml":    gapClassMeta(api),
			"classes/CollectionProbeTest.cls": `@IsTest private class CollectionProbeTest {
  @IsTest static void a() { System.assert(false, 'read ' + CollectionProbe.run(0)); }
  @IsTest static void b() { System.assert(false, 'read ' + CollectionProbe.run(1)); }
  @IsTest static void c() { System.assert(false, 'read ' + CollectionProbe.run(2)); }
  @IsTest static void d() { System.assert(false, 'read ' + CollectionProbe.run(0)); }
}`,
			"classes/CollectionProbeTest.cls-meta.xml": gapClassMeta(api),
		}))
		built := vm.FieldDescribeBuilds()
		tests := 0
		for _, suite := range Run(index, Options{SelectedClasses: []string{"CollectionProbeTest"}, NoDiskCache: true, Parallelism: 1}).Suites {
			for _, c := range suite.Cases {
				tests++
				if _, got, _ := strings.Cut(c.Problem.Message, "read "); got != want {
					t.Errorf("API %s, test %s:\n got %s\nwant %s", api, c.MethodName, c.Problem.Message, want)
				}
			}
		}
		if built = vm.FieldDescribeBuilds() - built; tests != 4 || built > 6 {
			t.Errorf("API %s: %d tests built %d describes of 2 fields: they do not share them", api, tests, built)
		}
	}
}
