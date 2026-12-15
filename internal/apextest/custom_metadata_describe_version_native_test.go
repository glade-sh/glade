package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

// See share_mdt_runas_access/describe_versions/org.tsv. The acquired result
// carries its access decision across a source API boundary.
func TestCustomMetadataDescribeAcquisitionVersionNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/share_mdt_runas_access/project"
	root := copyNativeBehaviorProject(t, fixture, "68.0")
	writeClass := func(name, api, source string) {
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}
	for _, major := range []int{50, 53, 54, 68} {
		name := fmt.Sprintf("MetadataDescribe%d", major)
		writeClass(name, fmt.Sprintf("%d.0", major), "public class "+name+` {
	public static List<Schema.DescribeSObjectResult> acquire() {
		Schema.DescribeSObjectResult implicit = Schema.SObjectType.Synth__mdt;
		return new List<Schema.DescribeSObjectResult>{
			Synth__mdt.SObjectType.getDescribe(),
			implicit,
			Schema.getGlobalDescribe().get('Synth__mdt').getDescribe(),
			Schema.describeSObjects(new List<String>{'Synth__mdt'})[0]
		};
	}
	public static void consume(List<Schema.DescribeSObjectResult> descriptions, Boolean expected) {
		for (Integer i = 0; i < descriptions.size(); i++) {
			System.assertEquals(expected, descriptions[i].isAccessible(), 'acquisition route ' + i);
		}
	}
}`)
	}
	const class = "MetadataDescribeVersionTest"
	writeClass(class, "68.0", `@IsTest private class MetadataDescribeVersionTest {
	static User actor(Boolean granted) {
		Profile profile = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce'];
		User user = new User(
			Username = 'describe@example.invalid', Alias = 'desc', Email = 'describe@example.invalid',
			LastName = 'Describe', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US',
			LocaleSidKey = 'en_US', TimeZoneSidKey = 'America/Los_Angeles', ProfileId = profile.Id
		);
		insert user;
		if (granted) {
			insert new PermissionSetAssignment(
				AssigneeId = user.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'SynthFull'].Id
			);
		}
		return user;
	}
	@IsTest static void ungrantedLegacyFirst() {
		System.runAs(actor(false)) {
			MetadataDescribe68.consume(MetadataDescribe50.acquire(), true);
			MetadataDescribe50.consume(MetadataDescribe68.acquire(), false);
		}
	}
	@IsTest static void ungrantedModernFirst() {
		System.runAs(actor(false)) {
			MetadataDescribe53.consume(MetadataDescribe54.acquire(), false);
			MetadataDescribe54.consume(MetadataDescribe53.acquire(), true);
		}
	}
	@IsTest static void granted() {
		System.runAs(actor(true)) {
			MetadataDescribe68.consume(MetadataDescribe50.acquire(), true);
			MetadataDescribe50.consume(MetadataDescribe68.acquire(), true);
		}
	}
}`)
	project := &shareMdtProject{index: loadTestIndex(t, root), api: "68.0"}
	got := project.runTestClass(t, class)
	for _, method := range []string{"ungrantedLegacyFirst", "ungrantedModernFirst", "granted"} {
		if got[method] != "pass" {
			t.Errorf("%s: %v", method, got[method])
		}
	}
}
