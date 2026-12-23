package apextest

import (
	"path/filepath"
	"testing"
)

// Knowledge__Feed is a standard type; only the feed of a custom object belongs
// to the project namespace.
func TestKnowledgeFeedKeepsNameInNamespacedProject(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"namespace":"nsx","sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(base, "objects/X__c/X__c.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>X</label><pluralLabel>X</pluralLabel><nameField><label>N</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel><enableFeeds>true</enableFeeds></CustomObject>`)
	writeFile(t, filepath.Join(base, "classes/FeedNames.cls"), `@IsTest private class FeedNames {
	static Boolean fails(String soql) { try { Database.query(soql); return false; } catch (QueryException e) { return true; } }
	@IsTest static void observed() {
		Map<String, Schema.SObjectType> g = Schema.getGlobalDescribe();
		System.assertEquals(true, g.containsKey('knowledge__feed'), 'global standard');
		System.assertEquals(false, g.keySet().contains('nsx__knowledge__feed'), 'global prefixed');
		System.assertEquals('Knowledge__Feed', g.get('Knowledge__Feed').getDescribe().getName());
		System.assertEquals('Knowledge__Feed', Schema.describeSObjects(new List<String>{'Knowledge__Feed'})[0].getName());
		System.assertEquals('Knowledge__Feed', String.valueOf(Knowledge__Feed.SObjectType));
		System.assertEquals(0, [SELECT Id FROM Knowledge__Feed].size());
		System.assertEquals(0, Database.query('SELECT Id FROM Knowledge__Feed').size());
		System.assertEquals(null, Type.forName('Schema.nsx__Knowledge__Feed'), 'type prefixed');
		System.assertEquals(true, fails('SELECT Id FROM nsx__Knowledge__Feed'), 'query prefixed');
		System.assertEquals(true, g.keySet().contains('nsx__x__feed'), 'global custom');
		System.assertEquals('nsx__X__Feed', X__Feed.SObjectType.getDescribe().getName());
		System.assertEquals('nsx__X__Feed', nsx__X__Feed.SObjectType.getDescribe().getName());
		System.assertEquals(0, [SELECT Id FROM X__Feed].size());
		System.assertEquals(0, Database.query('SELECT Id FROM nsx__X__Feed').size());
	}
}`)
	writeFile(t, filepath.Join(base, "classes/FeedNames.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	index := loadTestIndex(t, root)
	InvalidateRuntimeCaches()
	run := Run(index, Options{Parallelism: 1, SelectedClasses: []string{"FeedNames"}})
	if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 || summary.Errors != 0 {
		t.Fatalf("%+v; %v", summary, firstRunProblem(run))
	}
}
