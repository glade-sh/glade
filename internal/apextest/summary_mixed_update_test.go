package apextest

import "testing"

// A nested child insert reaches the next parent after the current
// after-update trigger finishes, even with another object in the list.
func TestSummaryMixedParentUpdate(t *testing.T) {
	files := summaryRepairFiles()
	const root = "force-app/main/default/"
	files[root+"triggers/SrtopParent.trigger-meta.xml"] = files[root+"triggers/SrtopTop.trigger-meta.xml"]
	files[root+"triggers/SrtopParent.trigger"] = `trigger SrtopParent on SrtopP__c (after update) {
    if (Sr.active && Sr.depth == 0) {
        Sr.depth++;
        insert new SrtopC__c(Name='nested', P__c=Trigger.new[0].Id, Amount__c=7);
        System.assertEquals(0, Sr.runs, 'grandparent ran inside the parent trigger');
        Sr.depth--;
    }
}`
	files[root+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(Boolean mixed) {
        SrtopG__c g = new SrtopG__c(Name='g'); insert g;
        SrtopP__c p = new SrtopP__c(Name='p', P__c=g.Id); insert p;
        Account a = new Account(Name='a'); insert a;
        Sr.active = true;
        if (mixed) update new List<SObject>{a,p};
        else update p;
        System.assertEquals(1, Sr.runs);
        System.assertEquals(7, [SELECT R__c FROM SrtopG__c].R__c);
    }
    @IsTest static void alone() { check(false); }
    @IsTest static void mixed() { check(true); }
}`
	checkSummaryCases(t, files, 2)
}

// An unrelated row must not split a restored master's own update from its totals.
func TestSummaryMixedMasterRestore(t *testing.T) {
	files := summaryRepairFiles()
	files["force-app/main/default/classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(Integer whereAccount) {
        SrtopG__c g = new SrtopG__c(Name='g'); insert g;
        SrtopP__c p = new SrtopP__c(Name='p', P__c=g.Id); insert p;
        insert new SrtopC__c(Name='child', P__c=p.Id, Amount__c=7);
        Account a = new Account(Name='a'); insert a;
        List<SObject> batch = new List<SObject>{p};
        if (whereAccount == 0) batch.add(0, a);
        if (whereAccount == 1) batch.add(a);
        Sr.active = true;
        delete batch;
        System.assertEquals(1, Sr.runs, 'delete');
        Sr.runs = 0;
        undelete batch;
        System.assertEquals(1, Sr.runs, 'restore');
        System.assertEquals(7, [SELECT R__c FROM SrtopG__c].R__c);
    }
    @IsTest static void alone() { check(-1); }
    @IsTest static void first() { check(0); }
    @IsTest static void last() { check(1); }
}`
	checkSummaryCases(t, files, 3)
}

// NATIVE parents_and_totals_rows childParentZeroPartial and
// childParentFivePartialRefusing. A refusal belongs to the earlier detail.
func TestSummaryMixedChildThenParent(t *testing.T) {
	files := summaryRepairFiles()
	files["force-app/main/default/classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(Integer amount, Boolean refuse) {
        SrsumP__c p = new SrsumP__c(Name='p'); insert p;
        SrsumC__c c = new SrsumC__c(Name='c', P__c=p.Id, Amount__c=amount); insert c;
        Sr.active = true;
        Sr.refuse = refuse;
        Database.DeleteResult[] r = Database.delete(new List<SObject>{c, p}, false);
        System.assertEquals(!refuse, r[0].isSuccess(), 'child');
        if (refuse) System.assertEquals('refused', r[0].getErrors()[0].getMessage());
        System.assert(r[1].isSuccess(), 'parent');
        System.assertEquals(0, [SELECT count() FROM SrsumP__c]);
        System.assertEquals(0, [SELECT count() FROM SrsumC__c]);
        Sr.active = false;
        undelete p;
        System.assertEquals(refuse ? 1 : 0, [SELECT count() FROM SrsumC__c]);
        SrsumP__c stored = [SELECT R__c, Note__c FROM SrsumP__c];
        System.assertEquals(amount, stored.R__c);
        System.assertEquals(refuse ? null : 'changed', stored.Note__c);
    }
    @IsTest static void equalSum() { check(0, false); }
    @IsTest static void refused() { check(5, true); }
}`
	checkSummaryCases(t, files, 2)
}

// NATIVE refused_scalar_and_mixed/org.tsv:114-177. The Account rejects
// only its first save. Repeating it would turn a refusal into a success.
func TestSummaryMixedNestedRefusals(t *testing.T) {
	files := summaryRepairFiles()
	summaryTrigger(files, "OnceOnly", `Account (after update) {
    if (Sr.active && Sr.depth++ == 0 && Sr.refuse) Trigger.new[0].addError('account once');
}`)
	summaryTrigger(files, "SrtopParent", `SrtopP__c (after update) {
    if (Sr.active && !Sr.nest) {
        Sr.nest = true;
        Database.SaveResult saved = Database.insert(new SrtopC__c(Name='nested',P__c=Trigger.new[0].Id,Amount__c=1), false);
        System.assert(saved.isSuccess());
        System.assertEquals(0,Sr.runs);
    }
}`)
	summaryTrigger(files, "SrtopTop", `SrtopG__c (before update) {
    if (Sr.active) {
        Sr.runs++;
        if (Sr.refuse) Trigger.new[0].addError('grand refused');
    }
}`)
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(Boolean reverse, Boolean reject) {
        SrtopG__c g = new SrtopG__c(Name='g'); insert g;
        SrtopP__c p = new SrtopP__c(Name='old',P__c=g.Id); insert p;
        Account a = new Account(Name='old'); insert a;
        Sr.active = true;
        Sr.refuse = reject;
        a.Name='new';
        p.Name='new';
        List<SObject> rows = reverse ? new List<SObject>{p,a} : new List<SObject>{a,p};
        Database.SaveResult[] saved = Database.update(rows,false);
        Integer i = reverse ? 1 : 0;
        System.assertEquals(!reject,saved[i].isSuccess(),'Account');
        System.assertEquals(!reject,saved[1-i].isSuccess(),'parent');
        if (reject) {
            System.assertEquals('account once',saved[i].getErrors()[0].getMessage());
            System.assertEquals('grand refused',saved[1-i].getErrors()[0].getMessage());
        }
        System.assertEquals(1,Sr.depth,'Account runs');
        System.assertEquals(1,Sr.runs,'grandparent runs');
        System.assert(Sr.nest);
        System.assertEquals(reject?'old':'new',[SELECT Name FROM Account].Name);
        System.assertEquals(reject?'old':'new',[SELECT Name FROM SrtopP__c].Name);
        System.assertEquals(reject?0:1,[SELECT COUNT() FROM SrtopC__c]);
    }
    @IsTest static void first() { check(false,true); }
    @IsTest static void last() { check(true,true); }
    @IsTest static void allowed() { check(true,false); }
}`
	checkSummaryCases(t, files, 3)
}
