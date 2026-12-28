package apextest

import (
	"strings"
	"testing"
)

// Check stored totals against v0.5.3 with no Opportunity trigger to
// overwrite or refuse the computed Amount.
func TestSummaryMixedTotals(t *testing.T) {
	files := summaryRepairFiles()
	const root = "force-app/main/default/classes/"
	setup, _, _ := strings.Cut(builtinTotalClass, "    static void note(")
	files[root+"SrTest.cls"] = strings.Replace(setup, "BuiltinTotalTest", "SrTest", 1) + `
    static void mixed(Boolean reverse) {
        ready();
        OpportunityLineItem a = line(10), b = line(20);
        insert new List<OpportunityLineItem>{a,b};
        SrsumP__c p = new SrsumP__c(Name='p'); insert p;
        SrsumC__c c = new SrsumC__c(Name='c', P__c=p.Id, Amount__c=7); insert c;
        List<SObject> batch = reverse ? new List<SObject>{c,a} : new List<SObject>{a,c};
        delete batch;
        System.assertEquals(20, [SELECT Amount FROM Opportunity WHERE Id=:o.Id].Amount);
        System.assertEquals(0, [SELECT R__c FROM SrsumP__c].R__c);
        undelete batch;
        System.assertEquals(30, [SELECT Amount FROM Opportunity WHERE Id=:o.Id].Amount);
        System.assertEquals(7, [SELECT R__c FROM SrsumP__c].R__c);
    }
    @IsTest static void lineFirst() { mixed(false); }
    @IsTest static void lineLast() { mixed(true); }
}`
	checkSummaryCases(t, files, 2)
}

// NATIVE cascade_meter_views/org.tsv:82-145. Delete visits submitted
// sources in order. Restore visits them in reverse.
func TestSummaryDirectPhaseOrder(t *testing.T) {
	files := summarySiblingFiles()
	summaryTrigger(files, "SrsumParent", `SrsumP__c (before update, after update) {
    if (Sr.active) {
        SrsumP__c prev=Trigger.old[0], next=Trigger.new[0];
        SrsumP__c visible=[SELECT DetailA__c,DetailB__c FROM SrsumP__c];
        System.assertEquals(Trigger.isBefore ? prev.DetailA__c : next.DetailA__c,visible.DetailA__c,'A');
        System.assertEquals(Trigger.isBefore ? prev.DetailB__c : next.DetailB__c,visible.DetailB__c,'B');
        if (Trigger.isBefore) {
            System.assert((prev.DetailA__c != next.DetailA__c) != (prev.DetailB__c != next.DetailB__c));
            Sr.runs=Sr.runs*10+(prev.DetailA__c!=next.DetailA__c?1:2);
        }
    }
}`)
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(Boolean reverse) {
        SrsumP__c p=new SrsumP__c(Name='p'); insert p;
        DetailA__c a=new DetailA__c(Name='a',Parent__c=p.Id); insert a;
        DetailB__c b=new DetailB__c(Name='b',Parent__c=p.Id); insert b;
        List<SObject> rows=reverse?new List<SObject>{b,a}:new List<SObject>{a,b};
        Sr.active=true;
        delete rows;
        System.assertEquals(reverse?21:12,Sr.runs,'delete');
        Sr.runs=0;
        undelete rows;
        System.assertEquals(reverse?12:21,Sr.runs,'restore');
    }
    @IsTest static void forward() {check(false);}
    @IsTest static void backward() {check(true);}
}`
	checkSummaryCases(t, files, 2)
}
