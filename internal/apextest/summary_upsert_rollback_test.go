package apextest

import "testing"

// NATIVE refused_scalar_and_mixed/org.tsv:178-329,426-577.
// The before trigger runs even when its only row is filtered out.
func TestSummaryUpsertRejectedTriggerWork(t *testing.T) {
	for _, summary := range []bool{false, true} {
		files := summaryRepairFiles()
		if !summary {
			for _, name := range []string{"R__c", "B__c"} {
				delete(files, summaryRoot+"objects/SrsumP__c/fields/"+name+".field-meta.xml")
			}
		}
		summaryField(files, "SrsumC__c", "Key__c", `<externalId>true</externalId><length>30</length><type>Text</type><unique>true</unique>`)
		files[summaryRoot+"classes/SideJob.cls-meta.xml"] = files[summaryRoot+"classes/Sr.cls-meta.xml"]
		files[summaryRoot+"classes/SideJob.cls"] = `public class SideJob implements Queueable {
    public static Id parent;
    public static Boolean afterMode = false;
    public static Integer calls = 0;
    public void execute(QueueableContext context) { insert new Account(Name='worker'); }
}`
		summaryTrigger(files, "SrsumChild", `SrsumC__c (before insert, before update, after insert, after update) {
    if (Sr.active && Trigger.isBefore != SideJob.afterMode) {
        SideJob.calls++;
        insert new Account(Name='nested');
        insert new SrminC__c(Name='side',P__c=SideJob.parent,Amount__c=7);
        Messaging.SingleEmailMessage mail = new Messaging.SingleEmailMessage();
        mail.setToAddresses(new String[]{'notice@example.invalid'});
        mail.setSubject('nested'); mail.setPlainTextBody('body');
        System.assert(Messaging.sendEmail(new Messaging.SingleEmailMessage[]{mail})[0].isSuccess());
        System.enqueueJob(new SideJob());
        Trigger.new[0].addError('source refused');
    }
}`)
		files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(String route) {
        SrsumP__c p = new SrsumP__c(Name='p'); insert p;
        SrminP__c q = new SrminP__c(Name='q'); insert q;
        SideJob.parent = q.Id;
        SrsumC__c row = new SrsumC__c(Name='original',Key__c='k',P__c=p.Id,Amount__c=1);
        Boolean stored = route == 'stored' || route == 'external';
        if (stored) insert row;
        if (route == 'external') row = new SrsumC__c(Key__c='k');
        row.Name = 'attempt';
        Sr.active = true; SideJob.afterMode = route == 'after';
        Test.startTest();
        if (route == 'atomic') {
            try { upsert row; System.assert(false); }
            catch (DmlException ex) { System.assertEquals(0,ex.getDmlIndex(0)); }
        } else {
            Database.UpsertResult r;
            if (route == 'external') r = Database.upsert(row,SrsumC__c.Key__c,false);
            else if (route == 'list') r = Database.upsert(new SrsumC__c[]{row},false)[0];
            else r = Database.upsert(row,false);
            System.assertEquals(false,r.isSuccess());
            System.assertEquals('source refused',r.getErrors()[0].getMessage());
        }
        System.assertEquals(1,SideJob.calls);
        System.assertEquals(1,Limits.getDmlStatements());
        System.assertEquals(1,Limits.getDmlRows());
        System.assertEquals(0,Limits.getEmailInvocations());
        System.assertEquals(0,Limits.getQueueableJobs());
        Test.stopTest();
        System.assertEquals(0,[SELECT COUNT() FROM Account WHERE Name IN ('nested','worker')]);
        System.assertEquals(0,[SELECT COUNT() FROM SrminC__c]);
        System.assertEquals(null,[SELECT R__c FROM SrminP__c].R__c);
        System.assertEquals(0,[SELECT COUNT() FROM SrsumC__c WHERE Name='attempt']);
        System.assertEquals(stored ? 1 : 0,[SELECT COUNT() FROM SrsumC__c WHERE Name='original']);
        if (!stored) System.assertEquals(null,row.Id);
    }
    @IsTest static void fresh() { check('fresh'); }
    @IsTest static void stored() { check('stored'); }
    @IsTest static void externalKey() { check('external'); }
    @IsTest static void singleton() { check('list'); }
    @IsTest static void atomic() { check('atomic'); }
    @IsTest static void afterRefusal() { check('after'); }
}`
		name := "plain"
		if summary {
			name = "withTotal"
		}
		t.Run(name, func(t *testing.T) { checkSummaryCases(t, files, 6) })
	}
}
