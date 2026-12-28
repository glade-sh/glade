package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const summaryRoot = "force-app/main/default/"
const summaryNS = ` xmlns="http://soap.sforce.com/2006/04/metadata">`

func summaryField(files map[string]string, object, name, body string) {
	files[summaryRoot+"objects/"+object+"/fields/"+name+".field-meta.xml"] = `<CustomField` + summaryNS + `<fullName>` + name + `</fullName><label>` + name + `</label>` + body + `</CustomField>`
}

func summaryTrigger(files map[string]string, name, body string) {
	path := summaryRoot + "triggers/" + name + ".trigger"
	files[path] = "trigger " + name + " on " + body
	files[path+"-meta.xml"] = files[summaryRoot+"triggers/SrsumChild.trigger-meta.xml"]
}

// Two details contribute to separate counts on one parent.
func summarySiblingFiles() map[string]string {
	files := summaryRepairFiles()
	for _, child := range []string{"DetailA__c", "DetailB__c"} {
		files[summaryRoot+"objects/"+child+"/"+child+".object-meta.xml"] = `<CustomObject` + summaryNS + `<deploymentStatus>Deployed</deploymentStatus><label>` + child + `</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>` + child + `</pluralLabel><sharingModel>ControlledByParent</sharingModel></CustomObject>`
		summaryField(files, child, "Parent__c", `<referenceTo>SrsumP__c</referenceTo><relationshipName>`+child[:7]+`Rows</relationshipName><relationshipOrder>0</relationshipOrder><type>MasterDetail</type>`)
		summaryField(files, "SrsumP__c", child, `<summaryForeignKey>`+child+`.Parent__c</summaryForeignKey><summaryOperation>count</summaryOperation><type>Summary</type>`)
	}
	return files
}

func TestSummaryRefusedDeleteKeepsSibling(t *testing.T) {
	files := summarySiblingFiles()
	summaryTrigger(files, "RejectDetail", `DetailA__c (after delete) { Trigger.old[0].addError('keep'); }`)
	summaryTrigger(files, "SrsumParent", `SrsumP__c (before update) {
    if (Sr.active) {
        Sr.runs++;
        if (Trigger.old[0].DetailA__c == Trigger.new[0].DetailA__c &&
            Trigger.old[0].DetailB__c == Trigger.new[0].DetailB__c) Trigger.new[0].addError('no change');
    }
}`)
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    @IsTest static void mixed() {
        SrsumP__c p = new SrsumP__c(Name='p'); insert p;
        DetailA__c a = new DetailA__c(Name='a',Parent__c=p.Id); insert a;
        DetailB__c b = new DetailB__c(Name='b',Parent__c=p.Id); insert b;
        Sr.active = true;
        Database.DeleteResult[] results = Database.delete(new List<SObject>{a,b}, false);
        System.assertEquals(false, results[0].isSuccess());
        System.assertEquals('keep', results[0].getErrors()[0].getMessage());
        System.assert(results[1].isSuccess(), 'sibling refused');
        System.assertEquals(1, Sr.runs);
        System.assertEquals(1, [SELECT COUNT() FROM DetailA__c]);
        System.assertEquals(0, [SELECT COUNT() FROM DetailB__c]);
        p = [SELECT DetailA__c, DetailB__c FROM SrsumP__c];
        System.assertEquals(1, p.DetailA__c);
        System.assertEquals(0, p.DetailB__c);
    }
}`
	checkSummaryCases(t, files, 1)
}

func TestSummaryDiscardedWorkflowEmails(t *testing.T) {
	files := summaryRepairFiles()
	files[summaryRoot+"permissionsets/SummaryAccess.permissionset-meta.xml"] = `<PermissionSet` + summaryNS + `
    <label>Summary access</label>
    <fieldPermissions><editable>true</editable><field>SrsumC__c.Amount__c</field><readable>true</readable></fieldPermissions>
    <fieldPermissions><editable>true</editable><field>SrsumC__c.Mode__c</field><readable>true</readable></fieldPermissions>
    <fieldPermissions><editable>false</editable><field>SrsumP__c.R__c</field><readable>true</readable></fieldPermissions>
</PermissionSet>`
	files[summaryRoot+"workflows/SrsumC__c.workflow-meta.xml"] = `<Workflow` + summaryNS + `
    <alerts><fullName>Notify</fullName><description>Notify</description><recipients><type>owner</type></recipients><senderType>CurrentUser</senderType><template>unfiled$public/Notice</template></alerts>
    <rules><fullName>Send</fullName><actions><name>Notify</name><type>Alert</type></actions><active>true</active><formula>Mode__c = "notify"</formula><triggerType>onAllChanges</triggerType></rules>
</Workflow>`
	// NATIVE workflow_alert_retry_granted/org.tsv. Alert capture is local.
	summaryTrigger(files, "SrsumChild", `SrsumC__c (after update) {
        Sr.depth = Sr.depth*10 + Trigger.size;
        for (SrsumC__c row : Trigger.new) if (row.Mode__c == 'bad') row.addError('bad');
    }`)
	const body = `
        SrsumP__c p = new SrsumP__c(Name='p'); insert p;
        SrsumC__c[] rows = new List<SrsumC__c>();
        for (Integer i=0; i<(reject ? 7 : 6); i++) rows.add(new SrsumC__c(Name='c'+i,P__c=p.Id));
        insert rows;
        for (SrsumC__c c : rows) { c.Mode__c = 'notify'; c.Amount__c = 1; }
        if (reject) rows[0].Mode__c = 'bad';
        if (prior) {
            Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
            m.setToAddresses(new String[]{'before@example.invalid'});
            m.setPlainTextBody('earlier');
            System.assert(Messaging.sendEmail(new Messaging.SingleEmailMessage[]{m})[0].isSuccess());
        }
        Sr.active = true;
        Database.SaveResult[] results = Database.update(rows,false);
        System.assertEquals(reject ? 76 : 6, Sr.depth);
        System.assertEquals(!reject,results[0].isSuccess());
        for (Integer i=1; i<rows.size(); i++) System.assert(results[i].isSuccess());
        System.assertEquals(prior ? 1 : 0,Limits.getEmailInvocations());
        System.assertEquals(6,[SELECT R__c FROM SrsumP__c].R__c);
    `
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
        static void check(Boolean prior, Boolean reject) {` + body + `}
        @IsTest static void retry() { check(false,true); }
        @IsTest static void seeded() { check(true,true); }
        @IsTest static void clean() { check(false,false); }
    }`
	checkSummaryResults(t, files, 3, func(t *testing.T, result vm.Result) {
		seen := make(map[string]bool)
		for _, mail := range result.CapturedEmails {
			if mail.Kind != "WorkflowEmailAlert" || mail.WhatID == "" || seen[mail.WhatID] {
				t.Fatalf("unexpected or duplicate alert for %q", mail.WhatID)
			}
			seen[mail.WhatID] = true
		}
		if len(seen) != 6 {
			t.Fatalf("captured %d distinct alerts, want 6", len(seen))
		}
	}, "Boolean prior=false, reject=true;"+body, "Boolean prior=false, reject=false;"+body)
}

// NATIVE publisher_retry_delivery/org.tsv parentatomic and parentpartial.
func TestSummaryDiscardedParentEvent(t *testing.T) {
	files := summaryRepairFiles()
	files[summaryRoot+"objects/Notice__e/Notice__e.object-meta.xml"] = `<CustomObject` + summaryNS + `<deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><label>Notice</label><pluralLabel>Notices</pluralLabel><publishBehavior>PublishAfterCommit</publishBehavior></CustomObject>`
	summaryTrigger(files, "OnNotice", `Notice__e (after insert) { for (Notice__e e : Trigger.new) insert new Account(Name='delivered'); }`)
	files[summaryRoot+"objects/Signal__e/Signal__e.object-meta.xml"] = `<CustomObject` + summaryNS + `<deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><label>Signal</label><pluralLabel>Signals</pluralLabel><publishBehavior>PublishImmediately</publishBehavior></CustomObject>`
	summaryTrigger(files, "OnSignal", `Signal__e (after insert) { for (Signal__e e : Trigger.new) insert new Account(Name='immediate'); }`)
	summaryTrigger(files, "SrsumParent", `SrsumP__c (after update) {
    if (Sr.active) {
        Sr.runs++;
        EventBus.publish(new Notice__e());
        EventBus.publish(new Signal__e());
    }
}`)
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(Boolean partial) {
        SrsumP__c p = new SrsumP__c(Name='p'); insert p;
        SrsumC__c a = new SrsumC__c(Name='a',P__c=p.Id,Amount__c=1);
        SrsumC__c b = new SrsumC__c(Name='b',P__c=p.Id,Amount__c=2);
        insert new List<SrsumC__c>{a,b};
        EventBus.publish(new Notice__e());
        Sr.active = true; a.Amount__c = 5; b.Mode__c = 'rule';
        if (partial) {
            Database.SaveResult[] saved = Database.update(new List<SrsumC__c>{a,b},false);
            System.assert(saved[0].isSuccess());
            System.assertEquals(false,saved[1].isSuccess());
        } else {
            try { update new List<SrsumC__c>{a,b}; System.assert(false); }
            catch (DmlException ex) { System.assertEquals(1,ex.getDmlIndex(0)); }
        }
        System.assertEquals(partial ? 2 : 1, Sr.runs);
        System.assertEquals(partial ? 1 : 0, Limits.getPublishImmediateDML());
        System.assertEquals(0,[SELECT COUNT() FROM Account]);
        for (Integer i=0;i<2;i++) {
            Test.getEventBus().deliver();
            System.assertEquals(partial ? 3 : 2,[SELECT COUNT() FROM Account WHERE Name='delivered']);
            System.assertEquals(partial ? 2 : 1,[SELECT COUNT() FROM Account WHERE Name='immediate']);
        }
        System.assertEquals(partial ? 7 : 3,[SELECT R__c FROM SrsumP__c].R__c);
    }
    @IsTest static void atomic() { check(false); }
    @IsTest static void partial() { check(true); }
}`
	checkSummaryCases(t, files, 2)
}

// NATIVE sibling_delete_restore/org.tsv:98-129,210-225,306-321,402-417.
// Only the source of the refused transition gets the error.
func TestSummaryPhaseRefusalOwnership(t *testing.T) {
	files := summarySiblingFiles()
	summaryTrigger(files, "SrsumParent", `SrsumP__c (before update) {
    if (Sr.active) {
        SrsumP__c p=Trigger.new[0];
        Sr.runs++;
        if (p.DetailA__c==0 && p.DetailB__c==(Sr.refuse?0:1)) p.addError('veto');
    }
}`)
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(Boolean reverse,Boolean restore,Boolean second,Boolean atomic) {
        SrsumP__c p=new SrsumP__c(Name='p'); insert p;
        DetailA__c a=new DetailA__c(Name='a',Parent__c=p.Id); insert a;
        DetailB__c b=new DetailB__c(Name='b',Parent__c=p.Id); insert b;
        List<SObject> rows=reverse?new List<SObject>{b,a}:new List<SObject>{a,b};
        if (restore) delete rows;
        Sr.refuse=second;
        Sr.active=true;
        if (atomic) {
            try { delete rows; System.assert(false); }
            catch (DmlException e) {
                System.assertEquals(1,e.getNumDml());
                System.assertEquals(second?1:0,e.getDmlIndex(0));
            }
        } else if (restore) {
            Database.UndeleteResult[] saved=Database.undelete(rows,false);
            System.assert(saved[0].isSuccess());
            System.assertEquals(reverse,saved[1].isSuccess());
            if (!reverse) System.assertEquals('veto',saved[1].getErrors()[0].getMessage());
        } else {
            Database.DeleteResult[] saved=Database.delete(rows,false);
            System.assertEquals(reverse||second,saved[0].isSuccess(),'first');
            System.assertEquals(!second,saved[1].isSuccess(),'second');
            if (!reverse) System.assertEquals('veto',saved[second?1:0].getErrors()[0].getMessage());
        }
        Integer countA=atomic||restore||(!reverse&&!second)?1:0;
        Integer countB=atomic||second||(reverse&&restore)?1:0;
        System.assertEquals(countA,[SELECT COUNT() FROM DetailA__c]);
        System.assertEquals(countB,[SELECT COUNT() FROM DetailB__c]);
        p=[SELECT DetailA__c,DetailB__c FROM SrsumP__c];
        System.assertEquals(countA,p.DetailA__c);
        System.assertEquals(countB,p.DetailB__c);
        System.assertEquals(restore&&!reverse?3:2,Sr.runs,'parent turns');
    }
    @IsTest static void removeFirst() {check(false,false,false,false);}
    @IsTest static void removeSecond() {check(false,false,true,false);}
    @IsTest static void reverseDelete() {check(true,false,false,false);}
    @IsTest static void restoreFirst() {check(false,true,false,false);}
    @IsTest static void reverseRestore() {check(true,true,false,false);}
    @IsTest static void atomicFirst() {check(false,false,false,true);}
    @IsTest static void atomicSecond() {check(false,false,true,true);}
}`
	checkSummaryCases(t, files, 7)
}

// A workflow task does not update its source, so the source's update triggers
// do not run again, with or without a trigger on Task.
func TestSummaryWorkflowTaskAloneRefiresNothing(t *testing.T) {
	for _, taskTrigger := range []bool{false, true} {
		files := summaryRepairFiles()
		files[summaryRoot+"workflows/Account.workflow-meta.xml"] = `<Workflow` + summaryNS + `
    <tasks><fullName>Call</fullName><assignedToType>owner</assignedToType><priority>Normal</priority><status>Not Started</status><subject>Call</subject></tasks>
    <rules><fullName>Ring</fullName><actions><name>Call</name><type>Task</type></actions><active>true</active><formula>Name = "go"</formula><triggerType>onAllChanges</triggerType></rules>
</Workflow>`
		summaryTrigger(files, "OnAccount", `Account (after update) { Sr.runs++; }`)
		if taskTrigger {
			summaryTrigger(files, "OnTask", `Task (after insert) { }`)
		}
		files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    @IsTest static void task() {
        Account a = new Account(Name='a'); insert a;
        a.Name = 'go'; update a;
        System.assertEquals(1, [SELECT COUNT() FROM Task]);
        System.assertEquals(1, Sr.runs);
    }
}`
		checkSummaryCases(t, files, 1)
	}
}
