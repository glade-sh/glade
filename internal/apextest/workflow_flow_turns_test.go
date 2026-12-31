package apextest

import "testing"

// A workflow rule and record-triggered flows on one object each run once per
// row of a save. The field update refires the update triggers once for the
// batch, in an update (NATIVE workflow_many/org.tsv update_m_3_atomic istest
// 50.0 62.0 67.0 68.0) as in an upsert (upsert_order workflowOne). A second
// workflow pass would add tasks.
func TestWorkflowAndRecordFlowRunOncePerSave(t *testing.T) {
	const root = "force-app/main/default/"
	const ns = ` xmlns="http://soap.sforce.com/2006/04/metadata">`
	files := map[string]string{}
	for _, name := range []string{"Item__c", "Log__c"} {
		files[root+"objects/"+name+"/"+name+".object-meta.xml"] = `<CustomObject` + ns + `<deploymentStatus>Deployed</deploymentStatus><enableActivities>true</enableActivities><label>` + name + `</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>` + name + `</pluralLabel><sharingModel>ReadWrite</sharingModel></CustomObject>`
	}
	for _, name := range []string{"Mode__c", "Stamp__c"} {
		files[root+"objects/Item__c/fields/"+name+".field-meta.xml"] = `<CustomField` + ns + `<fullName>` + name + `</fullName><label>` + name + `</label><length>20</length><type>Text</type></CustomField>`
	}
	files[root+"workflows/Item__c.workflow-meta.xml"] = `<Workflow` + ns + `
		<fieldUpdates><fullName>Stamp</fullName><field>Stamp__c</field><formula>"w"</formula><name>Stamp</name><operation>Formula</operation></fieldUpdates>
		<rules><fullName>Go</fullName><actions><name>Stamp</name><type>FieldUpdate</type></actions><actions><name>Note</name><type>Task</type></actions><active>true</active><formula>Mode__c = "go"</formula><triggerType>onAllChanges</triggerType></rules>
		<tasks><fullName>Note</fullName><assignedToType>owner</assignedToType><dueDateOffset>0</dueDateOffset><notifyAssignee>false</notifyAssignee><priority>Normal</priority><protected>false</protected><status>Not Started</status><subject>noted</subject></tasks>
	</Workflow>`
	for _, name := range []string{"NoteOne", "NoteTwo"} {
		files[root+"flows/"+name+".flow-meta.xml"] = `<Flow` + ns + `
			<apiVersion>62.0</apiVersion><label>` + name + `</label><processType>AutoLaunchedFlow</processType>
			<recordCreates><name>Write</name><label>Write</label><inputAssignments><field>Name</field><value><stringValue>` + name + `</stringValue></value></inputAssignments><object>Log__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>
			<start><connector><targetReference>Write</targetReference></connector><filterLogic>and</filterLogic><filters><field>Mode__c</field><operator>EqualTo</operator><value><stringValue>go</stringValue></value></filters>
			<object>Item__c</object><recordTriggerType>Update</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status>
		</Flow>`
	}
	files[root+"classes/Runs.cls"] = `public class Runs { public static List<Integer> sizes = new List<Integer>(); }`
	files[root+"triggers/CountRuns.trigger"] = `trigger CountRuns on Item__c (after update) { Runs.sizes.add(Trigger.size); }`
	files[root+"triggers/CountRuns.trigger-meta.xml"] = `<ApexTrigger` + ns + `<apiVersion>62.0</apiVersion><status>Active</status></ApexTrigger>`
	files[root+"classes/TurnsTest.cls"] = `@IsTest private class TurnsTest {
		static List<Item__c> rows() {
			List<Item__c> rows = new List<Item__c>{new Item__c(Name='one'), new Item__c(Name='two')};
			insert rows;
			for (Item__c row : rows) row.Mode__c = 'go';
			return rows;
		}
		static void check(List<Integer> sizes) {
			System.assertEquals(sizes, Runs.sizes);
			System.assertEquals(2, [SELECT count() FROM Task]);
			System.assertEquals(2, [SELECT count() FROM Log__c WHERE Name='NoteOne']);
			System.assertEquals(2, [SELECT count() FROM Log__c WHERE Name='NoteTwo']);
			System.assertEquals(2, [SELECT count() FROM Item__c WHERE Stamp__c='w']);
		}
		@IsTest static void updated() {
			update rows();
			check(new List<Integer>{2,2});
		}
		@IsTest static void upserted() {
			upsert rows();
			check(new List<Integer>{2,2});
		}
	}`
	for _, name := range []string{"TurnsTest", "Runs"} {
		files[root+"classes/"+name+".cls-meta.xml"] = `<ApexClass` + ns + `<apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`
	}
	inBothTiers(t, func(t *testing.T) {
		index := newConformanceProjectCache(t).index(t, "62.0", files)
		run := Run(index, Options{NoDiskCache: true})
		for _, suite := range run.Suites {
			for _, result := range suite.Cases {
				t.Run(result.MethodName, func(t *testing.T) {
					if result.Status != "pass" || result.Problem != nil {
						t.Fatalf("%s: %+v", result.Status, result.Problem)
					}
				})
			}
		}
		if run.Summary().Total != 2 {
			t.Fatalf("expected two saves, got %v", run.Summary())
		}
	})
}
