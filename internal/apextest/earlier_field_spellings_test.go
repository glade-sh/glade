package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Before API 50 a declared package's prefix and the local name are one field:
// whichever a query asked for, both read, write and test it, as Glade 0.5.4 did.
func TestEarlierFieldSpellingsAreOneField(t *testing.T) {
	const ns = " xmlns=\"http://soap.sforce.com/2006/04/metadata\""
	root := t.TempDir()
	write := func(path, body string) { writeFile(t, filepath.Join(root, path), body) }
	write("sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"45.0"}`)
	write("glade.yml", "project:\n  externalNamespaces: [pkg]\n")
	write("force-app/main/default/objects/Child__c/Child__c.object-meta.xml", "<CustomObject"+ns+"><label>Child</label><pluralLabel>Children</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel><enableSearch>true</enableSearch></CustomObject>")
	write("force-app/main/default/objects/Child__c/fields/Tag__c.field-meta.xml", "<CustomField"+ns+"><fullName>Tag__c</fullName><label>Tag</label><type>Text</type><length>20</length></CustomField>")
	const reads = `
    System.assertEquals('red', r.get('pkg__Tag__c'));
    System.assertEquals('red', r.get('Tag__c'));
    System.assertEquals('red', r.Tag__c);
    System.assert(r.isSet('pkg__Tag__c') && r.isSet('Tag__c'));
    System.assertEquals('red', r.getPopulatedFieldsAsMap().get('Tag__c'));
    System.assert(JSON.serialize(r).contains('"Tag__c":"red"'));
    r.put('pkg__Tag__c', 'blue');
    System.assertEquals('blue', r.get('Tag__c'));
    System.assertEquals('blue', r.get('pkg__Tag__c'));
    System.assertEquals('blue', r.Tag__c);
    r.put('Tag__c', 'green');
    System.assertEquals('green', r.get('pkg__Tag__c'));`
	queries := []string{
		"Child__c r = [SELECT pkg__Tag__c FROM Child__c];",
		"Child__c r = [SELECT Tag__c FROM Child__c];",
		"Child__c r = (Child__c) Database.query('SELECT pkg__Tag__c FROM Child__c')[0];",
		"Child__c r = (Child__c) Database.query('SELECT Tag__c FROM Child__c')[0];",
		"Child__c r = (Child__c) Search.query('FIND {red} RETURNING Child__c(Tag__c)')[0][0];",
	}
	for i, query := range queries {
		name := fmt.Sprintf("Spelling%dTest", i)
		write("force-app/main/default/classes/"+name+".cls", "@IsTest private class "+name+" { @IsTest static void run() { Child__c seed = new Child__c(Name='a', Tag__c='red'); insert seed; Test.setFixedSearchResults(new List<Id>{seed.Id}); "+query+reads+" } }")
		write("force-app/main/default/classes/"+name+".cls-meta.xml", "<ApexClass"+ns+"><apiVersion>45.0</apiVersion><status>Active</status></ApexClass>")
	}
	report := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	passed := 0
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			if c.Status == testreport.StatusPass {
				passed++
			} else if c.Problem != nil {
				t.Errorf("%s: %s", suite.Name, c.Problem.Message)
			}
		}
	}
	if passed != len(queries) {
		t.Errorf("passed %d of %d %v", passed, len(queries), report.ExcludedClasses)
	}
}
