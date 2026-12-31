package apextest

import (
	"maps"
	"testing"
)

// The workflow of the details runs before their parent's turn, and their
// after-save flow follows with the rows together: its creates are saved once for
// each element, and the parent sees the final total. A row that the update
// trigger refuses after the workflow leaves nothing of the flow behind.
func TestFlowCreatesAfterTheWorkflowOfDetails(t *testing.T) {
	files := createRoundFiles()
	maps.Copy(files, workflowTotalFiles())
	orderedFlow(files, "Make", "Rm__c", "RecordAfterSave", "First", createRoundLog("First", "Second", "one", "")+createRoundLog("Second", "", "two", createRoundRef("First")), 1)
	saveRepairSource(files, "triggers/RmLate.trigger", "ApexTrigger", `trigger RmLate on Rm__c (before update) {
    for (Rm__c r : Trigger.new) if (r.Note__c == 'no') r.addError('late');
}`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static List<Rm__c> rows(Id parent) {
        List<Rm__c> out = new List<Rm__c>();
        for (Integer i = 0; i < 3; i++) out.add(new Rm__c(Name='wf', P__c=parent, Amount__c=1));
        return out;
    }
    static void linked(Integer n) {
        Map<String, Lg__c> first = new Map<String, Lg__c>();
        for (Lg__c r : [SELECT Src__c FROM Lg__c WHERE Kind__c='one']) first.put(r.Src__c, r);
        System.assertEquals(n, first.size());
        List<Lg__c> second = [SELECT Src__c, Ref__c FROM Lg__c WHERE Kind__c='two'];
        System.assertEquals(n, second.size());
        for (Lg__c r : second) System.assertEquals(first.get(r.Src__c).Id, (Id) r.Ref__c);
    }
    @IsTest static void together() {
        Rp__c p = new Rp__c(Name='p'); insert p; RpState.take();
        Integer s = Limits.getDmlStatements();
        insert rows(p.Id);
        System.assertEquals(3, Limits.getDmlStatements() - s);
        System.assertEquals('B0>30/10 A0>30/10', RpState.take());
        linked(3);
    }
    @IsTest static void refused() {
        Rp__c p = new Rp__c(Name='p'); insert p;
        List<Rm__c> details = rows(p.Id); details[1].Note__c = 'no';
        List<Database.SaveResult> results = Database.insert(details, false);
        System.assert(results[0].isSuccess() && results[2].isSuccess());
        System.assertEquals('late', results[1].getErrors()[0].getMessage());
        linked(2);
        System.assertEquals(20, [SELECT Total__c FROM Rp__c WHERE Id=:p.Id].Total__c);
    }
}`)
	checkSummaryCases(t, files, 2)
}
