package apextest

import (
	"path/filepath"
	"testing"
)

// The project's own prefix names a standard field and a custom one in a
// describe field map, wherever the map comes from, as in v0.5.4.
func TestOwnPrefixInDescribeFieldMap(t *testing.T) {
	const maps = "Thing__c.SObjectType.getDescribe().fields.getMap()"
	for _, api := range []string{"49.0", "64.0"} {
		t.Run(api, func(t *testing.T) {
			root := emptyProjectAtAPI(t, api)
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"namespace":"acme","packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			meta := func(kind, body string) string {
				return `<` + kind + ` xmlns="http://soap.sforce.com/2006/04/metadata">` + body + `</` + kind + `>`
			}
			object := filepath.Join(root, "force-app/main/default/objects/Thing__c")
			writeFile(t, filepath.Join(object, "Thing__c.object-meta.xml"), meta("CustomObject", "<label>O</label><pluralLabel>Os</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel>"))
			writeFile(t, filepath.Join(object, "fields/Size__c.field-meta.xml"), meta("CustomField", "<fullName>Size__c</fullName><label>L</label><type>Text</type><length>20</length>"))
			class := filepath.Join(root, "force-app/main/default/classes/OwnMapTest.cls")
			writeFile(t, class, `@IsTest private class OwnMapTest {
 static Map<String, SObjectField> held = `+maps+`;
 Map<String, Schema.SObjectField> kept = `+maps+`;
 static Map<String, Schema.SObjectField> made() { return `+maps+`; }
 static String wrong = '';
 static void same(String want, String got, String source) {
  if (want != got) wrong += source + ': ' + got + '; ';
 }
 static String ask(Map<String, SObjectField> x, String key) {
  return x.get(key) + '|' + x.containsKey(key);
 }
 static String askSchema(Map<String, Schema.SObjectField> x, String key) { return x.get(key) + '|' + x.containsKey(key); }
 static String askHeld(String key) {
  return held.get(key) + '|' + held.containsKey(key);
 }
 String askKept(String key) {
  return kept.get(key) + '|' + kept.containsKey(key);
 }
 static void check(String key, String name) {
  Map<String, SObjectField> x = `+maps+`;
  same(name + '|true', x.get(key) + '|' + x.containsKey(key), 'local variable');
  same(name + '|true', ask(`+maps+`, key), 'parameter');
  same(name + '|true', askSchema(`+maps+`, key), 'Schema parameter');
  same(name + '|true', ask(x, key), 'passed variable');
  same(name + '|true', askHeld(key), 'static field');
  same(name + '|true', new OwnMapTest().askKept(key), 'instance field');
  same(name + '|true', made().get(key) + '|' + made().containsKey(key), 'return value');
  // Only a copy can be changed: remove on the describe map itself ends the test.
  Map<String, SObjectField> copied = new Map<String, SObjectField>(`+maps+`);
  same(name == 'Name' ? 'null|false|null|Name|false' : name + '|true|null|Name|false', copied.get(key) + '|' + copied.containsKey(key) + '|' + copied.remove(key) + '|' + copied.remove('name') + '|' + copied.containsKey('name'), 'copy');
  System.assertEquals('', wrong);
 }
 @IsTest static void standardField() { check('acme__Name', 'Name'); }
 @IsTest static void customField() { check('acme__Size__c', 'acme__Size__c'); }
}`)
			writeFile(t, class+"-meta.xml", meta("ApexClass", "<apiVersion>"+api+"</apiVersion><status>Active</status>"))
			index := loadTestIndex(t, root)
			inBothTiers(t, func(t *testing.T) {
				run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
				for _, result := range run.Suites {
					for _, test := range result.Cases {
						if test.Problem != nil {
							t.Errorf("%s: %s", test.Name, test.Problem.Message)
						}
					}
				}
				if got := run.Summary(); got.Total != 2 || got.Passed != 2 {
					t.Errorf("%+v %s", got, firstRunProblem(run))
				}
			})
		})
	}
}
