package apextest

import "testing"

// The save order when workflow and after-update Flows interact. The workflow saves all rows
// before the first flow starts: NATIVE workflow_many/org.tsv item_take_claim_partial,
// item_claim_take_partial, update_w_3_atomic and update_m_3_atomic istest 50.0 62.0 67.0
// 68.0. Up to 0.5.5 each row had its own turn.
func TestDeferredUpdateOrder(t *testing.T) {
	const root = "force-app/main/default/"
	const ns = ` xmlns="http://soap.sforce.com/2006/04/metadata">`
	files := map[string]string{}
	for _, name := range []string{"Item__c", "Log__c"} {
		files[root+"objects/"+name+"/"+name+".object-meta.xml"] = `<CustomObject` + ns + `<deploymentStatus>Deployed</deploymentStatus><label>` + name + `</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>` + name + `</pluralLabel><sharingModel>ReadWrite</sharingModel></CustomObject>`
	}
	for _, name := range []string{"Code__c", "Mode__c"} {
		unique := ""
		if name == "Code__c" {
			unique = "<unique>true</unique>"
		}
		files[root+"objects/Item__c/fields/"+name+".field-meta.xml"] = `<CustomField` + ns + `<fullName>` + name + `</fullName><label>` + name + `</label><length>20</length><type>Text</type>` + unique + `</CustomField>`
	}
	files[root+"objects/Contact/validationRules/Reject.validationRule-meta.xml"] = `<ValidationRule` + ns + `<fullName>Reject</fullName><active>true</active><errorConditionFormula>LastName = "bad"</errorConditionFormula><errorMessage>bad contact</errorMessage></ValidationRule>`
	workflow := func(object, condition, field, value string) {
		files[root+"workflows/"+object+".workflow-meta.xml"] = `<Workflow` + ns + `
			<fieldUpdates><fullName>Mark</fullName><field>` + field + `</field><formula>"` + value + `"</formula><name>Mark</name><operation>Formula</operation></fieldUpdates>
			<rules><fullName>Change</fullName><actions><name>Mark</name><type>FieldUpdate</type></actions><active>true</active><formula>` + condition + `</formula><triggerType>onAllChanges</triggerType></rules>
		</Workflow>`
	}
	workflow("Item__c", `Mode__c = "claim"`, "Code__c", "X")
	workflow("Account", `AccountNumber = "start"`, "AccountNumber", "marked")
	flow := func(name, object, field, value, action string) {
		files[root+"flows/"+name+".flow-meta.xml"] = `<Flow` + ns + `
			<apiVersion>62.0</apiVersion><label>` + name + `</label><processType>AutoLaunchedFlow</processType>` + action + `
			<start><connector><targetReference>Write</targetReference></connector><filterLogic>and</filterLogic>
			<filters><field>` + field + `</field><operator>EqualTo</operator><value><stringValue>` + value + `</stringValue></value></filters>
			<object>` + object + `</object><recordTriggerType>Update</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status>
		</Flow>`
	}
	const logName = `<recordCreates><name>Write</name><label>Write</label><inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Log__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>`
	flow("NoteItem", "Item__c", "Mode__c", "log", logName)
	flow("NoteAccount", "Account", "AccountNumber", "marked", logName)
	flow("ClaimCode", "Item__c", "Mode__c", "take", `<recordUpdates><name>Write</name><label>Write</label><inputAssignments><field>Code__c</field><value><stringValue>X</stringValue></value></inputAssignments><inputReference>$Record</inputReference></recordUpdates>`)
	files[root+"classes/UpdateState.cls"] = `public class UpdateState {
		public static Id mid;
		public static List<Integer> counts;
	}`
	files[root+"triggers/NestedEdit.trigger"] = `trigger NestedEdit on Item__c (after update) {
		if (Trigger.size == 1 && Trigger.new[0].Code__c == 'X' && UpdateState.mid != null) {
			update new Item__c(Id=UpdateState.mid, Mode__c='log');
		}
	}`
	files[root+"triggers/VisibleChanges.trigger"] = `trigger VisibleChanges on Account (after update) {
		if (Trigger.new[0].AccountNumber == 'marked') {
			Integer marked = [SELECT count() FROM Account WHERE AccountNumber='marked'];
			UpdateState.counts.add(marked);
		}
	}`
	files[root+"triggers/OtherEvent.trigger"] = `trigger OtherEvent on Contact (before delete) { System.assert(false); }`
	files[root+"classes/UpdateOrderTest.cls"] = deferredUpdateOrderClass
	for _, name := range []string{"NestedEdit", "VisibleChanges", "OtherEvent"} {
		files[root+"triggers/"+name+".trigger-meta.xml"] = `<ApexTrigger` + ns + `<apiVersion>62.0</apiVersion><status>Active</status></ApexTrigger>`
	}
	for _, name := range []string{"UpdateOrderTest", "UpdateState"} {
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
		if run.Summary().Total != 5 {
			t.Fatalf("expected five updates, got %v", run.Summary())
		}
	})
}

const deferredUpdateOrderClass = `@IsTest private class UpdateOrderTest {
	@IsTest static void workflowClaimsFirst() {
		Item__c lo = new Item__c(Name='lo'), mid = new Item__c(Name='mid'), hi = new Item__c(Name='hi');
		insert new List<Item__c>{lo,mid,hi};
		mid.Mode__c = 'take';
		hi.Mode__c = 'claim';
		Database.SaveResult[] r = Database.update(new List<Item__c>{mid,hi,lo}, false);
		System.assertEquals(false, r[0].isSuccess());
		System.assertEquals('DUPLICATE_VALUE', String.valueOf(r[0].getErrors()[0].getStatusCode()));
		System.assert(r[1].isSuccess());
		System.assert(r[2].isSuccess());
		System.assertEquals(hi.Id, [SELECT Id FROM Item__c WHERE Code__c='X'].Id);
	}
	@IsTest static void nestedEditLogsOnce() {
		Item__c lo = new Item__c(Name='lo'), mid = new Item__c(Name='mid'), hi = new Item__c(Name='hi');
		insert new List<Item__c>{lo,mid,hi};
		UpdateState.mid = mid.Id;
		hi.Mode__c = 'claim';
		update new List<Item__c>{mid,hi,lo};
		System.assertEquals('log', [SELECT Mode__c FROM Item__c WHERE Id=:mid.Id].Mode__c);
		System.assertEquals(1, [SELECT count() FROM Log__c]);
		System.assertEquals('mid', [SELECT Name FROM Log__c].Name);
	}
	@IsTest static void workflowSavesAllRowsOnce() {
		Account lo = new Account(Name='lo'), hi = new Account(Name='hi');
		insert new List<Account>{lo,hi};
		UpdateState.counts = new List<Integer>();
		lo.AccountNumber = 'start';
		hi.AccountNumber = 'start';
		update new List<Account>{hi,lo};
		System.assertEquals(2, [SELECT count() FROM Account WHERE AccountNumber='marked']);
		System.assertEquals(2, [SELECT count() FROM Log__c]);
		System.assertEquals(new List<Integer>{2}, UpdateState.counts);
	}
	@IsTest static void rejectedContactBetweenItems() {
		Item__c lo = new Item__c(Name='lo', Mode__c='log'), hi = new Item__c(Name='hi', Mode__c='log');
		insert new List<Item__c>{lo,hi};
		Contact bad = new Contact(LastName='initial');
		insert bad;
		bad.LastName = 'bad';
		Database.SaveResult[] r = Database.update(new List<SObject>{hi,bad,lo}, false);
		System.assert(r[0].isSuccess());
		System.assertEquals('bad contact', r[1].getErrors()[0].getMessage());
		System.assert(r[2].isSuccess());
		List<Log__c> logs = [SELECT Name FROM Log__c ORDER BY Id];
		System.assertEquals(2, logs.size());
		System.assertEquals('hi', logs[0].Name);
		System.assertEquals('lo', logs[1].Name);
	}
	@IsTest static void mixedUpdateWithoutMatchingTriggers() {
		Contact c = new Contact(LastName='first');
		Log__c l = new Log__c(Name='second');
		insert c;
		insert l;
		c.LastName = 'edited';
		l.Name = 'changed';
		Database.SaveResult[] r = Database.update(new List<SObject>{c,l}, true);
		System.assertEquals(c.Id, r[0].getId());
		System.assertEquals(l.Id, r[1].getId());
		System.assertEquals('edited', [SELECT LastName FROM Contact].LastName);
		System.assertEquals('changed', [SELECT Name FROM Log__c].Name);
	}
}`
