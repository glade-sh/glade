package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// The map of a describe result knows its object. It answers the project's own
// prefix on custom and standard fields and stays read-only, however the code
// got it: in a local variable, a parameter, a static field or a return value.
// The answers are those of v0.5.4, at an API version before and after 50.
func TestDescribeFieldMapKeepsItsObjectWhenPassed(t *testing.T) {
	const source = `@IsTest private class CLASS {
  static Map<String, Schema.SObjectField> kept = Thing__c.SObjectType.getDescribe().fields.getMap();
  static Map<String, Schema.SObjectField> fresh() { return Thing__c.SObjectType.getDescribe().fields.getMap(); }
  static void drop(Map<String, Schema.SObjectField> m, String k) { m.remove(k); }
  static String passed(Map<String, Schema.SObjectField> m, String k) { return m.get(k) + '/' + m.containsKey(k); }
  static String passedShort(Map<String, SObjectField> m, String k) { return m.get(k) + '/' + m.containsKey(k); }
  static String passedTwice(Map<String, Schema.SObjectField> m, String k) { return passedShort(m, k); }
  static void check(String k, String want) {
    Map<String, Schema.SObjectField> m = Thing__c.SObjectType.getDescribe().fields.getMap();
    System.assertEquals(want, m.get(k) + '/' + m.containsKey(k), k + ' local');
    System.assertEquals(want, passed(m, k), k + ' parameter');
    System.assertEquals(want, passedShort(m, k), k + ' parameter without Schema');
    System.assertEquals(want, passedTwice(m, k), k + ' parameter handed on');
    System.assertEquals(want, kept.get(k) + '/' + kept.containsKey(k), k + ' static field');
    System.assertEquals(want, fresh().get(k) + '/' + fresh().containsKey(k), k + ' return value');
  }
  @IsTest static void ownPrefix() {
    check('acme__Name', 'Name/true');
    check('acme__Size__c', 'acme__Size__c/true');
  }
  @IsTest static void noPrefix() {
    check('Name', 'Name/true');
    check('Size__c', 'acme__Size__c/true');
  }
  @IsTest static void declaredPackage() {
    check('lib__Name', 'null/false');
    check('lib__Size__c', 'null/false');
  }
  @IsTest static void undeclaredPrefix() {
    check('other__Name', 'null/false');
    check('other__Size__c', 'null/false');
  }
REMOVES}
`
	root := t.TempDir()
	objects := filepath.Join(root, "force-app/main/default/objects/Thing__c")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"acme","sourceApiVersion":"64.0"}`)
	writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  externalNamespaces: [\"lib\"]\n")
	writeFile(t, filepath.Join(objects, "Thing__c.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><label>Thing</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>Things</pluralLabel><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	writeFile(t, filepath.Join(objects, "fields/Size__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Size__c</fullName><label>Size</label><length>20</length><type>Text</type></CustomField>`)
	var removes strings.Builder
	for _, form := range []struct{ name, code string }{
		{"Local", "Map<String, Schema.SObjectField> m = Thing__c.SObjectType.getDescribe().fields.getMap(); m.remove('KEY');"},
		{"Parameter", "drop(fresh(), 'KEY');"},
		{"Static", "kept.remove('KEY');"},
		{"Returned", "fresh().remove('KEY');"},
	} {
		for _, key := range []string{"acme__Name", "acme__Size__c"} {
			removes.WriteString("  @IsTest static void remove" + form.name + strings.ReplaceAll(key, "__", "") + "() { " + strings.ReplaceAll(form.code, "KEY", key) + " }\n")
		}
	}
	for class, api := range map[string]string{"PassedMapTest": "64.0", "PassedMapOldTest": "41.0"} {
		file := filepath.Join(root, "force-app/main/default/classes", class+".cls")
		writeFile(t, file, strings.NewReplacer("CLASS", class, "REMOVES", removes.String()).Replace(source))
		writeFile(t, file+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	}
	inBothTiers(t, func(t *testing.T) {
		run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
		count := 0
		for _, suite := range run.Suites {
			for _, test := range suite.Cases {
				count++
				message, want := "", ""
				if test.Problem != nil {
					message = test.Problem.Message
				}
				if strings.HasPrefix(test.MethodName, "remove") {
					want = "Collection is read-only"
				}
				if message != want {
					t.Errorf("%s.%s: %q, want %q", test.ClassName, test.MethodName, message, want)
				}
			}
		}
		if count != 24 {
			t.Errorf("%d tests, want 24", count)
		}
	})
}
