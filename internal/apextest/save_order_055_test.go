package apextest

import "testing"

// NATIVE process_builder_shapes/org.tsv asu and asubulk, 50.0 to 68.0:
// an after save flow that updates its own $Record makes another save, and
// Trigger.old is the record that the statement saved. v0.5.4 showed the record
// before the statement.
//
// Triggers see a whole number that a flow wrote with a decimal place, also as the
// old value of the next statement; a query shows none.
//
// NATIVE delete_flow_order/org.tsv KUB and KUA amt 10>amt 100.0, 50.0, 62.0, 67.0 and 68.0
// NATIVE process_builder_shapes/org.tsv upd <a/1.0>, 50.0 to 68.0
func TestSelfUpdateShowsTheRecordThatTheStatementSaved(t *testing.T) {
	files := saveRepairFiles()
	files[summaryRoot+"flows/RpSelf.flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><label>RpSelf</label><processType>AutoLaunchedFlow</processType>
<recordUpdates><name>Raise</name><label>Raise</label><locationX>0</locationX><locationY>0</locationY><inputAssignments><field>Seen__c</field><value><numberValue>33</numberValue></value></inputAssignments><inputReference>$Record</inputReference></recordUpdates>
<start><locationX>0</locationX><locationY>0</locationY><connector><targetReference>Raise</targetReference></connector><object>Rp__c</object><recordTriggerType>CreateAndUpdate</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status></Flow>`
	saveRepairSource(files, "classes/RpLog.cls", "ApexClass", `public class RpLog { public static String text = ''; }`)
	saveRepairSource(files, "triggers/RpLogs.trigger", "ApexTrigger", `trigger RpLogs on Rp__c (before update, after update) {
    for (Rp__c p : Trigger.new) RpLog.text += (Trigger.isBefore ? 'B' : 'A') + Trigger.oldMap.get(p.Id).Seen__c + '>' + p.Seen__c + ' ';
}`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void run() {
        List<Rp__c> rows = new List<Rp__c>{ new Rp__c(Name='a', Seen__c=1) };
        insert rows;
        System.assertEquals('B1>33.0 A1>33.0 ', RpLog.text);
        RpLog.text = '';
        rows[0].Seen__c = 20;
        update rows;
        System.assertEquals('B33.0>20 A33.0>20 B20>33.0 A20>33.0 ', RpLog.text);
        System.assertEquals(33, [SELECT Seen__c FROM Rp__c].Seen__c);
    }
}`)
	checkSummaryCases(t, files, 1)
}

// Uncaptured, as in v0.5.4: the middle object of three updates before the top
// one when the top comes back, whatever the names are.
func TestUndeleteUpdatesTheMiddleBeforeTheTop(t *testing.T) {
	files := saveRepairFiles()
	summaryField(files, "Rm__c", "Lines__c", `<summaryForeignKey>Rg__c.P__c</summaryForeignKey><summaryOperation>count</summaryOperation><type>Summary</type>`)
	summaryField(files, "Rp__c", "Lines__c", `<summarizedField>Rm__c.Lines__c</summarizedField><summaryForeignKey>Rm__c.P__c</summaryForeignKey><summaryOperation>sum</summaryOperation><type>Summary</type>`)
	saveRepairSource(files, "classes/RpLog.cls", "ApexClass", `public class RpLog { public static String text = ''; }`)
	for _, object := range []string{"Rp", "Rm"} {
		saveRepairSource(files, "triggers/"+object+"Logs.trigger", "ApexTrigger", `trigger `+object+`Logs on `+object+`__c (before update, after update) { RpLog.text += '`+object+`' + (Trigger.isBefore ? 'B ' : 'A '); }`)
	}
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void run() {
        Rp__c top = new Rp__c(Name='top'); insert top;
        Rm__c mid = new Rm__c(Name='mid', P__c=top.Id); insert mid;
        insert new Rg__c(Name='line', P__c=mid.Id);
        delete top;
        RpLog.text = '';
        undelete top;
        System.assertEquals('RmB RmA RpB RpA ', RpLog.text);
        top = [SELECT Count__c, Lines__c FROM Rp__c];
        System.assertEquals('1/1', top.Count__c + '/' + top.Lines__c);
    }
}`)
	checkSummaryCases(t, files, 1)
}
