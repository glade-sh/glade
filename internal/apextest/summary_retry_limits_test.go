package apextest

import "testing"

// NATIVE upsert_order/org.tsv:10,16,100. The repeated trigger runs are
// visible. Only the nested writes of the successful attempt remain charged.
// NATIVE save_nested_charges_granted/org.tsv. Observe before reading the stored rows.
func TestSummaryRetryDMLCharges(t *testing.T) {
	files := summaryRepairFiles()
	const root = "force-app/main/default/"
	files[root+"triggers/SrsumParent.trigger"] = `trigger SrsumParent on SrsumP__c (before update, after update) {
    if (Sr.active) for (SrsumP__c p : Trigger.new) {
        if (Trigger.isBefore && p.Name == 'bad') p.addError('refused');
        if (Trigger.isAfter) { Sr.runs++; insert new Account(Name='saved'); System.assertEquals(2, [SELECT Id FROM SrsumP__c].size()); }
    }
}`
	files[root+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(Boolean all) {
        SrsumP__c p = new SrsumP__c(Name='bad'), q = new SrsumP__c(Name='good');
        insert new List<SrsumP__c>{p,q};
        Sr.active = true;
        List<SrsumC__c> l = new List<SrsumC__c>{
            new SrsumC__c(Name='a', P__c=p.Id, Amount__c=0),
            new SrsumC__c(Name='b', P__c=q.Id, Amount__c=1)
        };
        Integer st = Limits.getDmlStatements(), rows = Limits.getDmlRows();
        Integer q0 = Limits.getQueries(), qr = Limits.getQueryRows();
        if (all) {
            try { insert l; System.assert(false); }
            catch (DmlException ex) { System.assertEquals(0, ex.getDmlIndex(0)); }
        } else {
            Database.SaveResult[] res = Database.insert(l,false);
            System.assertEquals(false,res[0].isSuccess());
            System.assertEquals(true,res[1].isSuccess());
        }
        System.assertEquals(all ? 2 : 3, Sr.runs);
        System.assertEquals(all ? 0 : 1, Limits.getQueries() - q0);
        System.assertEquals(all ? 0 : 2, Limits.getQueryRows() - qr);
        System.assertEquals(all ? 0 : 1, [SELECT COUNT() FROM Account WHERE Name='saved']);
        System.assertEquals(all ? 2 : 3, Limits.getDmlRows() - rows);
        System.assertEquals(all ? 1 : 2, Limits.getDmlStatements() - st);
    }
    @IsTest static void atomic() { check(true); }
    @IsTest static void partial() { check(false); }
}`
	checkSummaryCases(t, files, 2)
}

// NATIVE queueable_retry_counts/org.tsv. The validation rule removes
// the last row after the trigger has already submitted 26 jobs.
func TestSummaryQueueableRetry(t *testing.T) {
	t.Run("insertWithSummary", func(t *testing.T) { checkQueueableRetry(t, false) })
	t.Run("ordinaryUpdate", func(t *testing.T) { checkQueueableRetry(t, true) })
}

func checkQueueableRetry(t *testing.T, update bool) {
	files := summaryRepairFiles()
	files[summaryRoot+"classes/PassJob.cls-meta.xml"] = files[summaryRoot+"classes/Sr.cls-meta.xml"]
	files[summaryRoot+"classes/PassJob.cls"] = `public class PassJob implements Queueable {
        String label;
        public PassJob(String value) { label=value; }
        public void execute(QueueableContext ctx) { insert new Account(Name=label); }
    }`
	op, setup := "insert", ""
	if update {
		op, setup = "update", "insert rows;"
		for _, field := range []string{"R__c", "B__c"} {
			delete(files, summaryRoot+"objects/SrsumP__c/fields/"+field+".field-meta.xml")
		}
	}
	summaryTrigger(files, "SrsumChild", `SrsumC__c (before `+op+`) {
        Sr.depth++;
        System.assertEquals(Sr.nest ? 1 : 0, Limits.getQueueableJobs());
        System.assertEquals(Sr.depth==1 ? 27 : 26, Trigger.size);
        for (SrsumC__c row : Trigger.new) if (row.Mode__c != 'rule')
            System.enqueueJob(new PassJob(Sr.depth+'.'+row.Name));
        System.assertEquals(Sr.nest ? 27 : 26, Limits.getQueueableJobs());
    }`)
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
        static void save(Boolean prior, Boolean atomic) {
            SrsumP__c p=new SrsumP__c(Name='parent'); insert p;
            SrsumC__c[] rows=new SrsumC__c[]{};
            for (Integer i=0;i<27;i++) rows.add(new SrsumC__c(Name='row'+i,P__c=p.Id,Amount__c=1));
            ` + setup + `
            rows[26].Mode__c='rule';
            Sr.nest=prior;
            Test.startTest();
            if (prior) System.enqueueJob(new PassJob('prior'));
            if (atomic) {
                try { ` + op + ` rows; System.assert(false); }
                catch (DmlException ex) { System.assertEquals(26,ex.getDmlIndex(0)); }
            } else {
                Database.SaveResult[] saved=Database.` + op + `(rows,false);
                for (Integer i=0;i<27;i++) System.assertEquals(i!=26,saved[i].isSuccess());
            }
            System.assertEquals(atomic ? 1 : 2,Sr.depth);
            Integer kept = (prior ? 1 : 0) + (atomic ? 0 : 26);
            System.assertEquals(kept,Limits.getQueueableJobs());
            System.assertEquals(kept,Limits.getAsyncJobs());
            System.enqueueJob(new PassJob('later'));
            Test.stopTest();
            Set<String> labels=new Set<String>();
            for (Account a : [SELECT Name FROM Account]) labels.add(a.Name);
            System.assertEquals(kept+1,[SELECT COUNT() FROM Account]);
            System.assertEquals(kept+1,labels.size());
            System.assertEquals(prior,labels.contains('prior'));
            System.assert(labels.contains('later'));
            for (Integer i=0;i<26;i++) System.assertEquals(!atomic,labels.contains('2.row'+i));
        }
        @IsTest static void retry() { save(false,false); }
        @IsTest static void seeded() { save(true,false); }
        @IsTest static void rejected() { save(true,true); }
    }`
	checkSummaryCases(t, files, 3)
}
