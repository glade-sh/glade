package apextest

import (
	"strings"
	"testing"
)

// The second flow refuses one row, and the delete is made again for the other. In a
// test the events of both attempts are delivered. The job and the email count once.
// NATIVE flow_refused_delete_effects/org.tsv istest 50.0 62.0 67.0 68.0.
func TestRefusedDeleteKeepsItsEvents(t *testing.T) {
	files := saveRepairFiles()
	files[summaryRoot+"objects/Re__e/Re__e.object-meta.xml"] = `<CustomObject` + summaryNS + `<deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><label>Re</label><pluralLabel>Re</pluralLabel><publishBehavior>PublishImmediately</publishBehavior></CustomObject>`
	summaryField(files, "Re__e", "Name__c", `<length>40</length><type>Text</type>`)
	good := func(name string, order int, first, body, match string) {
		orderedFlow(files, name, "Rp__c", "RecordBeforeDelete", first, body, order)
		path := summaryRoot + "flows/" + name + ".flow-meta.xml"
		files[path] = strings.Replace(files[path], `<object>Rp__c</object>`, `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>`+match+`</stringValue></value></filters><object>Rp__c</object>`, 1)
	}
	good("First", 1, "Tell", `<actionCalls><name>Act</name><label>Act</label>`+flowAt+`<actionName>RpAct</actionName><actionType>apex</actionType><flowTransactionModel>CurrentTransaction</flowTransactionModel><inputParameters><name>ids</name><value><elementReference>$Record.Id</elementReference></value></inputParameters></actionCalls>
<recordCreates><name>Tell</name><label>Tell</label>`+flowAt+`<connector><targetReference>Act</targetReference></connector><inputAssignments><field>Name__c</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Re__e</object></recordCreates>`, "good")
	good("Second", 2, "Stop", `<customErrors><name>Stop</name><label>Stop</label>`+flowAt+`<customErrorMessages><errorMessage>stop</errorMessage><isFieldError>false</isFieldError></customErrorMessages></customErrors>`, "bad")
	saveRepairSource(files, "classes/RpAct.cls", "ApexClass", `public class RpAct {
    public class Job implements Queueable { public void execute(QueueableContext c) { insert new Rb__c(Name='job'); } }
    @InvocableMethod public static void act(List<Id> ids) {
        System.enqueueJob(new Job());
        EventBus.publish(new Re__e(Name__c='apex'));
        Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
        m.setToAddresses(new List<String>{ 'a@example.test' }); m.setSubject('s'); m.setPlainTextBody('b');
        Messaging.sendEmail(new List<Messaging.SingleEmailMessage>{ m });
    }
}`)
	saveRepairSource(files, "triggers/ReSaved.trigger", "ApexTrigger", `trigger ReSaved on Re__e (after insert) { for (Re__e e : Trigger.new) insert new Rb__c(Name='event ' + e.Name__c); }`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void run(List<String> names) {
        List<Rp__c> rows = new List<Rp__c>();
        for (String name : names) rows.add(new Rp__c(Name=name));
        insert rows;
        Test.startTest();
        Integer ok = 0;
        for (Database.DeleteResult r : Database.delete(rows, false)) if (r.isSuccess()) ok++;
        System.assertEquals(1, ok);
        String charged = Limits.getQueueableJobs() + ' ' + Limits.getEmailInvocations();
        Test.getEventBus().deliver();
        Test.stopTest();
        List<String> found = new List<String>();
        for (Rb__c row : [SELECT Name FROM Rb__c ORDER BY Name]) found.add(row.Name);
        System.assertEquals('event apex,event apex,event good,event good,job 1 1', String.join(found, ',') + ' ' + charged);
    }
    @IsTest static void refusedFirst() { run(new List<String>{ 'bad', 'good' }); }
    @IsTest static void refusedLast() { run(new List<String>{ 'good', 'bad' }); }
}`)
	checkSummaryCases(t, files, 2)
}

// The caller's own edit reaches the update trigger, also when it names the
// loser. If the trigger allows it, the merge saves no lookup to a deleted record.
func TestMergeShowsTheCallersParentToTheTrigger(t *testing.T) {
	files := saveRepairFiles()
	saveRepairSource(files, "classes/RpState.cls", "ApexClass", `public class RpState { public static Boolean guard = true; public static String seen = ''; }`)
	saveRepairSource(files, "triggers/RpGuard.trigger", "ApexTrigger", `trigger RpGuard on Account (before update) {
    for (Account a : Trigger.new) if (a.ParentId != Trigger.oldMap.get(a.Id).ParentId) { RpState.seen += 'changed '; if (RpState.guard) a.addError('Parent change prohibited'); }
}`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static List<Account> rows() { List<Account> rows = new List<Account>{ new Account(Name='a'), new Account(Name='b') }; insert rows; return rows; }
    @IsTest static void refused() {
        List<Account> rows = rows(); rows[0].ParentId = rows[1].Id;
        Database.MergeResult r = Database.merge(rows[0], rows[1], false);
        System.assertEquals(false, r.isSuccess());
        System.assertEquals('Parent change prohibited', r.getErrors()[0].getMessage());
        System.assertEquals(2, [SELECT COUNT() FROM Account]);
    }
    @IsTest static void allowed() {
        List<Account> rows = rows(); rows[0].ParentId = rows[1].Id; RpState.guard = false;
        System.assert(Database.merge(rows[0], rows[1], false).isSuccess());
        System.assertEquals('changed ', RpState.seen);
        System.assertNotEquals(rows[1].Id, [SELECT ParentId FROM Account].ParentId);
    }
    @IsTest static void unchanged() {
        List<Account> rows = rows(); RpState.guard = false; rows[0].ParentId = rows[1].Id; update rows[0];
        RpState.guard = true; RpState.seen = '';
        System.assert(Database.merge(rows[0], rows[1], false).isSuccess());
        System.assertEquals('', RpState.seen);
    }
}`)
	checkSummaryCases(t, files, 3)
}
