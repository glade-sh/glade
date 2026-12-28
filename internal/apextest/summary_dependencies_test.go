package apextest

import (
	"strings"
	"testing"
)

// NATIVE refused_scalar_and_mixed/org.tsv:26-49,402-425.
// Opportunity.Amount has no declared summary. A refusal still rolls back the line.
func TestSummaryBuiltinRefusalWithoutDetailTrigger(t *testing.T) {
	files := summaryRepairFiles()
	summaryTrigger(files, "RefuseAmount", `Opportunity (before update) {
    for (Opportunity o : Trigger.new) if (o.Amount == 5) {
        Sr.runs++;
        o.addError('refused');
    }
}`)
	factory, _, _ := strings.Cut(builtinTotalClass, "    static void note(")
	files[summaryRoot+"classes/SrTest.cls"] = strings.Replace(factory, "BuiltinTotalTest", "SrTest", 1) + `
    @IsTest static void refusedLine() {
        ready();
        OpportunityLineItem rejected = line(5);
        Database.SaveResult res = Database.insert(rejected,false);
        System.assertEquals(null,rejected.Id);
        System.assertEquals(1,Sr.runs);
        System.assertEquals(false,res.isSuccess());
        System.assertEquals('refused',res.getErrors()[0].getMessage());
        System.assertEquals(0,[SELECT COUNT() FROM OpportunityLineItem]);
        OpportunityLineItem good = line(3); insert good;
        good.UnitPrice = 5;
        System.assertEquals(false, Database.update(good,false).isSuccess());
        System.assertEquals(3,[SELECT UnitPrice FROM OpportunityLineItem].UnitPrice);
        System.assertEquals(3,[SELECT Amount FROM Opportunity].Amount);
        System.assertEquals(2,Sr.runs);
    }
    @IsTest static void sparseAndAtomic() {
        ready();
        OpportunityLineItem rejected = line(5);
        try { insert rejected; System.assert(false); }
        catch (DmlException e) { System.assertEquals(0,e.getDmlIndex(0)); }
        System.assertEquals(0,[SELECT COUNT() FROM OpportunityLineItem]);
        OpportunityLineItem good = line(3); insert good;
        OpportunityLineItem patch = new OpportunityLineItem(Id=good.Id, UnitPrice=5);
        Database.SaveResult result = Database.update(patch,false);
        System.assertEquals(false,result.isSuccess());
        System.assertEquals('refused',result.getErrors()[0].getMessage());
        System.assertEquals(2,Sr.runs);
        System.assertEquals(3,[SELECT UnitPrice FROM OpportunityLineItem].UnitPrice);
        System.assertEquals(3,[SELECT Amount FROM Opportunity].Amount);
        patch.UnitPrice = 4;
        update patch;
        System.assertEquals(4,[SELECT Amount FROM Opportunity].Amount);
    }
}`
	checkSummaryCases(t, files, 2)
}

// NATIVE sibling_delete_restore/org.tsv:18-65,450-497.
func TestSummaryFilteredCountRefusesMixedDelete(t *testing.T) {
	files := summaryRepairFiles()
	summaryField(files, "SrtopG__c", "R__c", `<summaryFilterItems><field>SrtopP__c.R__c</field><operation>greaterThan</operation><value>0</value></summaryFilterItems><summaryForeignKey>SrtopP__c.P__c</summaryForeignKey><summaryOperation>count</summaryOperation><type>Summary</type>`)
	summaryTrigger(files, "SrtopTop", `SrtopG__c (before update) {
    if (Sr.active) Sr.depth++;
    if (Sr.active && Trigger.old[0].R__c > Trigger.new[0].R__c) Trigger.new[0].addError('decrease');
}`)
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(Boolean mixed) {
        SrtopG__c g = new SrtopG__c(Name='g'); insert g;
        SrtopP__c p = new SrtopP__c(Name='p',P__c=g.Id); insert p;
        SrtopC__c a = new SrtopC__c(Name='a',P__c=p.Id,Amount__c=2); insert a;
        SrsumP__c q = new SrsumP__c(Name='q'); insert q;
        SrsumC__c b = new SrsumC__c(Name='b',P__c=q.Id,Amount__c=3); insert b;
        System.assertEquals(1,[SELECT R__c FROM SrtopG__c].R__c);
        Sr.active = true;
        List<SObject> rows = new List<SObject>{a};
        if (mixed) rows.add(b);
        try { delete rows; System.assert(false,'missed refusal'); }
        catch (DmlException ex) { System.assertEquals('decrease',ex.getDmlMessage(0)); }
        System.assertEquals(1,[SELECT COUNT() FROM SrtopC__c]);
        System.assertEquals(1,[SELECT COUNT() FROM SrsumC__c]);
        System.assertEquals(1,[SELECT R__c FROM SrtopG__c].R__c);
    }
    @IsTest static void staysPositive() {
        SrtopG__c g = new SrtopG__c(Name='g'); insert g;
        SrtopP__c p = new SrtopP__c(Name='p',P__c=g.Id); insert p;
        SrtopC__c a = new SrtopC__c(Name='a',P__c=p.Id,Amount__c=3); insert a;
        insert new SrtopC__c(Name='retained',P__c=p.Id,Amount__c=2);
        SrsumP__c q = new SrsumP__c(Name='q'); insert q;
        SrsumC__c b = new SrsumC__c(Name='b',P__c=q.Id,Amount__c=3); insert b;
        Sr.active = true;
        delete new List<SObject>{a,b};
        System.assertEquals(0,Sr.depth,'unchanged filtered count');
        System.assertEquals(1,Sr.runs,'unrelated SUM');
        System.assertEquals(1,[SELECT R__c FROM SrtopG__c].R__c);
        System.assertEquals(2,[SELECT R__c FROM SrtopP__c].R__c);
    }
    @IsTest static void singleSource() { check(false); }
    @IsTest static void twoSources() { check(true); }
}`
	checkSummaryCases(t, files, 3)
}
