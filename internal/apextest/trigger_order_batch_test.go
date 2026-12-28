package apextest

import "testing"

// The order seen by a trigger or Flow must leave the save batch intact.
func TestTriggerOrderSaveBatch(t *testing.T) {
	const root = "force-app/main/default/"
	const ns = ` xmlns="http://soap.sforce.com/2006/04/metadata">`
	files := map[string]string{}
	for _, name := range []string{"Item__c", "Log__c", "Invoice__c", "Line__c"} {
		sharing := "ReadWrite"
		if name == "Line__c" {
			sharing = "ControlledByParent"
		}
		files[root+"objects/"+name+"/"+name+".object-meta.xml"] = `<CustomObject` + ns + `<deploymentStatus>Deployed</deploymentStatus><label>` + name + `</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>` + name + `</pluralLabel><sharingModel>` + sharing + `</sharingModel></CustomObject>`
	}
	field := func(object, name, body string) {
		files[root+"objects/"+object+"/fields/"+name+".field-meta.xml"] = `<CustomField` + ns + `<fullName>` + name + `</fullName><label>` + name + `</label>` + body + `</CustomField>`
	}
	field("Line__c", "Invoice__c", `<referenceTo>Invoice__c</referenceTo><relationshipName>Lines</relationshipName><relationshipOrder>0</relationshipOrder><type>MasterDetail</type>`)
	field("Line__c", "Amount__c", `<precision>10</precision><scale>0</scale><type>Number</type>`)
	field("Invoice__c", "Total__c", `<summarizedField>Line__c.Amount__c</summarizedField><summaryForeignKey>Line__c.Invoice__c</summaryForeignKey><summaryOperation>sum</summaryOperation><type>Summary</type>`)
	field("Item__c", "Code__c", `<length>20</length><type>Text</type><unique>true</unique>`)
	field("Item__c", "Mode__c", `<length>20</length><type>Text</type>`)
	files[root+"objects/Invoice__c/validationRules/LimitTotal.validationRule-meta.xml"] = `<ValidationRule` + ns + `<fullName>LimitTotal</fullName><active>true</active><errorConditionFormula>Total__c &gt; 4</errorConditionFormula><errorMessage>over limit</errorMessage></ValidationRule>`
	files[root+"objects/Contact/validationRules/Reject.validationRule-meta.xml"] = `<ValidationRule` + ns + `<fullName>Reject</fullName><active>true</active><errorConditionFormula>LastName = "bad"</errorConditionFormula><errorMessage>bad contact</errorMessage></ValidationRule>`
	files[root+"objects/Notice__e/Notice__e.object-meta.xml"] = `<CustomObject` + ns + `<deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><label>Notice</label><pluralLabel>Notices</pluralLabel><publishBehavior>PublishAfterCommit</publishBehavior></CustomObject>`
	files[root+"triggers/OnNotice.trigger"] = `trigger OnNotice on Notice__e (after insert) { insert new Log__c(Name='delivered'); }`
	files[root+"triggers/CheckContact.trigger"] = `trigger CheckContact on Contact (before delete) { System.assertEquals(1, Trigger.size); }`
	files[root+"triggers/OnAccount.trigger"] = `trigger OnAccount on Account (after update, before delete) {
		if (Trigger.isUpdate) {
			for (Account a : Trigger.new) if (a.Name == 'publish') EventBus.publish(new Notice__e());
		} else {
			for (Account a : Trigger.old) if (a.Name.startsWith('keep')) a.addError(a.Name);
		}
	}`
	files[root+"workflows/Item__c.workflow-meta.xml"] = `<Workflow` + ns + `
		<fieldUpdates><fullName>SetCode</fullName><field>Code__c</field><formula>"same"</formula><name>SetCode</name><operation>Formula</operation></fieldUpdates>
		<rules><fullName>Claim</fullName><actions><name>SetCode</name><type>FieldUpdate</type></actions><active>true</active><formula>Mode__c = "claim"</formula><triggerType>onAllChanges</triggerType></rules>
	</Workflow>`
	files[root+"flows/RecordName.flow-meta.xml"] = `<Flow` + ns + `
		<apiVersion>62.0</apiVersion><label>RecordName</label><processType>AutoLaunchedFlow</processType>
		<recordCreates><name>CreateEntry</name><label>Create entry</label><inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Log__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>
		<start><connector><targetReference>CreateEntry</targetReference></connector><filterLogic>and</filterLogic><filters><field>Mode__c</field><operator>EqualTo</operator><value><stringValue>log</stringValue></value></filters>
		<object>Item__c</object><recordTriggerType>Update</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status>
	</Flow>`
	files[root+"classes/SaveBatchTest.cls"] = saveBatchTestClass
	files[root+"classes/SaveBatchTest.cls-meta.xml"] = `<ApexClass` + ns + `<apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`
	for _, name := range []string{"OnAccount", "CheckContact", "OnNotice"} {
		files[root+"triggers/"+name+".trigger-meta.xml"] = `<ApexTrigger` + ns + `<apiVersion>62.0</apiVersion><status>Active</status></ApexTrigger>`
	}
	inBothTiers(t, func(t *testing.T) {
		mixedOrder := false
		index := newConformanceProjectCache(t).index(t, "62.0", files)
		run := Run(index, Options{NoDiskCache: true})
		for _, suite := range run.Suites {
			for _, result := range suite.Cases {
				mixedOrder = mixedOrder || result.MethodName == "mixedFlowOrder"
				t.Run(result.MethodName, func(t *testing.T) {
					if result.Status != "pass" || result.Problem != nil {
						t.Fatalf("%s: %+v", result.Status, result.Problem)
					}
				})
			}
		}
		if !mixedOrder {
			t.Error("missing mixedFlowOrder")
		}
		if run.Summary().Total != 9 {
			t.Fatalf("expected nine saves, got %v", run.Summary())
		}
	})
}

const saveBatchTestClass = `@IsTest private class SaveBatchTest {
	@IsTest static void deletedPartners() {
		Account a = new Account(Name='a'), b = new Account(Name='b');
		insert new List<Account>{a,b};
		SObject partner = Schema.getGlobalDescribe().get('AccountPartner').newSObject();
		partner.put('AccountFromId', a.Id);
		partner.put('AccountToId', b.Id);
		partner.put('Role', 'Agency');
		insert partner;
		Contact c = new Contact(LastName='middle');
		insert c;
		System.assertEquals(2, Database.query('SELECT Id FROM AccountPartner').size());
		delete new List<SObject>{a,c,b};
		System.assertEquals(0, Database.query('SELECT Id FROM AccountPartner').size());
		System.assertEquals(2, Database.query('SELECT Id FROM AccountPartner WHERE IsDeleted = true ALL ROWS').size());
	}
	@IsTest static void validateFinalTotal() {
		Invoice__c p = new Invoice__c(Name='invoice');
		insert p;
		Line__c x = new Line__c(Name='x', Invoice__c=p.Id, Amount__c=2);
		Line__c y = new Line__c(Name='y', Invoice__c=p.Id, Amount__c=2);
		insert new List<Line__c>{x,y};
		Account a = new Account(Name='middle');
		insert a;
		x = new Line__c(Id=x.Id, Amount__c=3);
		y = new Line__c(Id=y.Id, Amount__c=1);
		// NATIVE mixed_save_runs totals. A separate run checks the intermediate sum.
		Database.SaveResult[] split = Database.update(new List<SObject>{x,a,y}, false);
		System.assertEquals(false, split[0].isSuccess());
		System.assertEquals('over limit', split[0].getErrors()[0].getMessage());
		System.assert(split[1].isSuccess() && split[2].isSuccess());
		System.assertEquals(2, [SELECT Amount__c FROM Line__c WHERE Id=:x.Id].Amount__c);
		System.assertEquals(1, [SELECT Amount__c FROM Line__c WHERE Id=:y.Id].Amount__c);
		System.assertEquals(3, [SELECT Total__c FROM Invoice__c WHERE Id=:p.Id].Total__c);
		update new Line__c(Id=y.Id, Amount__c=2);
		Database.SaveResult[] r = Database.update(new List<SObject>{x,y,a}, false);
		for (Database.SaveResult s : r) System.assert(s.isSuccess(), s.getErrors());
		System.assertEquals(3, [SELECT Amount__c FROM Line__c WHERE Id=:x.Id].Amount__c);
		System.assertEquals(1, [SELECT Amount__c FROM Line__c WHERE Id=:y.Id].Amount__c);
		System.assertEquals(4, [SELECT Total__c FROM Invoice__c WHERE Id=:p.Id].Total__c);
	}
	@IsTest static void workflowWinner() {
		Item__c lo = new Item__c(Name='lo'), hi = new Item__c(Name='hi');
		insert new List<Item__c>{lo,hi};
		lo.Mode__c='claim';
		hi.Mode__c='claim';
		Database.SaveResult[] r = Database.update(new List<Item__c>{hi,lo}, false);
		System.assert(r[0].isSuccess());
		System.assertEquals(false, r[1].isSuccess());
		System.assertEquals('DUPLICATE_VALUE', String.valueOf(r[1].getErrors()[0].getStatusCode()));
		System.assertEquals(hi.Id, [SELECT Id FROM Item__c WHERE Code__c='same'].Id);
		System.assertEquals(0, [SELECT count() FROM Log__c]);
	}
	@IsTest static void swapAcrossBoundary() {
		List<Item__c> rows = new List<Item__c>();
		for (Integer i=0; i<201; i++) rows.add(new Item__c(Name='item'+i, Mode__c='log'));
		rows[0].Code__c='A';
		rows[200].Code__c='B';
		insert rows;
		rows[0].Code__c='B';
		rows[200].Code__c='A';
		update rows;
		System.assertEquals(rows[0].Id, [SELECT Id FROM Item__c WHERE Code__c='B'].Id);
		System.assertEquals(rows[200].Id, [SELECT Id FROM Item__c WHERE Code__c='A'].Id);
		System.assertEquals(201, [SELECT count() FROM Log__c]);
		Account mid = new Account(Name='middle');
		insert mid;
		rows[0].Code__c='A';
		rows[200].Code__c='B';
		// NATIVE mixed_key_exchange/org.tsv:2, split and joined.
		try {
			update new List<SObject>{rows[0],mid,rows[200]};
			System.assert(false, 'separate runs cannot swap');
		} catch (DmlException e) {
			System.assertEquals(2, e.getNumDml());
			System.assertEquals(0, e.getDmlIndex(0));
			System.assertEquals(2, e.getDmlIndex(1));
			System.assertEquals('DUPLICATE_VALUE', String.valueOf(e.getDmlStatusCode(0)));
			System.assertEquals('DUPLICATE_VALUE', String.valueOf(e.getDmlStatusCode(1)));
		}
		System.assertEquals(rows[0].Id, [SELECT Id FROM Item__c WHERE Code__c='B'].Id);
		System.assertEquals(rows[200].Id, [SELECT Id FROM Item__c WHERE Code__c='A'].Id);
		System.assertEquals(201, [SELECT count() FROM Log__c]);
		update new List<SObject>{rows[0],rows[200],mid};
		System.assertEquals(rows[0].Id, [SELECT Id FROM Item__c WHERE Code__c='A'].Id);
		System.assertEquals(rows[200].Id, [SELECT Id FROM Item__c WHERE Code__c='B'].Id);
	}
	@IsTest static void savepointAcrossRuns() {
		Account a = new Account(Name='a'), b = new Account(Name='b');
		Contact c = new Contact(LastName='before');
		insert new List<Account>{a,b};
		insert c;
		Savepoint priorSave = Database.setSavepoint();
		a.Name='saved a'; b.Name='saved b'; c.LastName='saved';
		update new List<SObject>{a,c,b};
		a.Name='lost'; c.LastName='bad'; b.Name='lost';
		try {
			update new List<SObject>{a,c,b};
			System.assert(false);
		} catch (DmlException e) {
			System.assertEquals(1, e.getDmlIndex(0));
		}
		System.assertEquals('saved a', [SELECT Name FROM Account WHERE Id=:a.Id].Name);
		System.assertEquals('saved b', [SELECT Name FROM Account WHERE Id=:b.Id].Name);
		System.assertEquals('saved', [SELECT LastName FROM Contact WHERE Id=:c.Id].LastName);
		Database.rollback(priorSave);
		System.assertEquals('a', [SELECT Name FROM Account WHERE Id=:a.Id].Name);
		System.assertEquals('b', [SELECT Name FROM Account WHERE Id=:b.Id].Name);
		System.assertEquals('before', [SELECT LastName FROM Contact WHERE Id=:c.Id].LastName);
	}
	@IsTest static void noEventAfterRollback() {
		Account a = new Account(Name='initial');
		Contact c = new Contact(LastName='ok');
		insert a;
		insert c;
		a.Name='publish';
		c.LastName='bad';
		try {
			update new List<SObject>{a,c};
			System.assert(false);
		} catch (DmlException e) {
			System.assertEquals(1, e.getDmlIndex(0));
			System.assertEquals('bad contact', e.getDmlMessage(0));
		}
		Test.getEventBus().deliver();
		System.assertEquals(0, [SELECT count() FROM Log__c]);
		update a;
		Test.getEventBus().deliver();
		System.assertEquals(1, [SELECT count() FROM Log__c WHERE Name='delivered']);
		EventBus.publish(new Notice__e());
		Integer statements = Limits.getDmlStatements(), rows = Limits.getDmlRows();
		try {
			update new List<SObject>{a,c};
			System.assert(false);
		} catch (DmlException e) {
			System.assertEquals(1, e.getDmlIndex(0));
		}
		System.assertEquals(statements+1, Limits.getDmlStatements());
		System.assertEquals(rows+2, Limits.getDmlRows());
		Test.getEventBus().deliver();
		System.assertEquals(2, [SELECT count() FROM Log__c WHERE Name='delivered']);
	}
	@IsTest static void rejectBothLines() {
		WorkOrder w = new WorkOrder(Subject='order');
		Product2 p = new Product2(Name='product', IsActive=true);
		Account a = new Account(Name='middle');
		insert w;
		insert p;
		insert a;
		WorkOrderLineItem x = new WorkOrderLineItem(WorkOrderId=w.Id, Subject='old');
		WorkOrderLineItem y = new WorkOrderLineItem(WorkOrderId=w.Id);
		insert new List<WorkOrderLineItem>{x,y};
		x.Subject='edited';
		y.Product2Id=p.Id;
		Database.SaveResult[] r = Database.update(new List<SObject>{x,a,y}, false);
		System.assert(r[1].isSuccess());
		for (Integer i : new List<Integer>{0,2}) {
			System.assertEquals(false, r[i].isSuccess());
			System.assertEquals('FIELD_INTEGRITY_EXCEPTION', String.valueOf(r[i].getErrors()[0].getStatusCode()));
		}
		System.assertEquals('old', [SELECT Subject FROM WorkOrderLineItem WHERE Id=:x.Id].Subject);
	}
	@IsTest static void reportBothDeleteErrors() {
		List<SObject> rows = new List<SObject>();
		for (Integer i=0; i<201; i++) rows.add(new Account(Name='row'+i));
		rows[0].put('Name','keep first');
		rows[200].put('Name','keep last');
		insert rows;
		try {
			delete rows;
			System.assert(false);
		} catch (DmlException e) {
			System.assertEquals(2, e.getNumDml());
			System.assertEquals(0, e.getDmlIndex(0));
			System.assertEquals(200, e.getDmlIndex(1));
			System.assertEquals('keep first', e.getDmlMessage(0));
			System.assertEquals('keep last', e.getDmlMessage(1));
		}
		System.assertEquals(201, [SELECT count() FROM Account]);
	}
	@IsTest static void mixedFlowOrder() {
		List<Item__c> p = new List<Item__c>();
		for (Integer i=0; i<4; i++) p.add(new Item__c(Name='p'+i, Mode__c='log'));
		insert p;
		Account a = new Account(Name='middle');
		insert a;
		update new List<SObject>{p[3],p[1],a,p[2],p[0]};
		List<String> names = new List<String>();
		for (Log__c log : [SELECT Name FROM Log__c ORDER BY Id]) names.add(log.Name);
		System.assertEquals(new List<String>{'p1','p3','p0','p2'}, names);
	}
}`
