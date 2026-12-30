package apextest

import "testing"

// A whole number that a flow's Update Records has as a literal reaches triggers with
// a decimal place, and so the total of the parent. A query shows none.
//
// NATIVE capture delete_flow_order/org.tsv, KUB and KUA amt 1>amt 50.0, @IsTest at
// 50.0, 62.0, 67.0 and 68.0; the total follows total_places/org.tsv.
func TestFlowLiteralHasADecimalPlace(t *testing.T) {
	files := workflowTotalFiles()
	delete(files, summaryRoot+"workflows/Rm__c.workflow-meta.xml")
	files[summaryRoot+"flows/Fifty.flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><interviewLabel>Fifty</interviewLabel><label>Fifty</label><processType>AutoLaunchedFlow</processType><recordUpdates><name>Do</name><label>Do</label><locationX>0</locationX><locationY>0</locationY><inputAssignments><field>Amount__c</field><value><numberValue>50</numberValue></value></inputAssignments><inputReference>$Record</inputReference></recordUpdates><start><locationX>0</locationX><locationY>0</locationY><connector><targetReference>Do</targetReference></connector><filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>fifty</stringValue></value></filters><object>Rm__c</object><recordTriggerType>CreateAndUpdate</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status></Flow>`
	saveRepairSource(files, "classes/FiftyLog.cls", "ApexClass", `public class FiftyLog { public static List<String> log = new List<String>(); }`)
	saveRepairSource(files, "triggers/FiftyRow.trigger", "ApexTrigger", `trigger FiftyRow on Rm__c (before update) {
    for (Rm__c r : Trigger.new) FiftyLog.log.add('row ' + Trigger.oldMap.get(r.Id).Amount__c + '>' + r.Amount__c);
}`)
	saveRepairSource(files, "triggers/FiftyUp.trigger", "ApexTrigger", `trigger FiftyUp on Rp__c (before update) {
    for (Rp__c p : Trigger.new) FiftyLog.log.add('total ' + p.Total__c);
}`)
	saveRepairSource(files, "classes/FiftyTest.cls", "ApexClass", `@IsTest private class FiftyTest {
    @IsTest static void one() {
        Rp__c p = new Rp__c(Name = 'p'); insert p;
        insert new Rm__c(Name = 'fifty', P__c = p.Id, Amount__c = 1);
        System.assertEquals('row 1>50.0, total 50.0', String.join(FiftyLog.log, ', '));
        System.assertEquals('50/50', [SELECT Amount__c FROM Rm__c].Amount__c + '/' + [SELECT Total__c FROM Rp__c].Total__c);
    }
}`)
	checkSummaryCases(t, files, 1)
}
