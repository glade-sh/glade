package apextest

import (
	"strings"
	"testing"
)

// NATIVE workflow_process_flow_turns/org.tsv:98-113 and
// tracked_note_transitions/org.tsv:130-161. The test sees no durable
// history. Check the before-images and the source of the later edit here.
func TestSaveAttemptWorkflowPrior(t *testing.T) {
	files := summaryRepairFiles()
	object := summaryRoot + "objects/SrsumP__c/"
	files[object+"SrsumP__c.object-meta.xml"] = strings.Replace(files[object+"SrsumP__c.object-meta.xml"], "<label>", "<enableHistory>true</enableHistory><label>", 1)
	field := object + "fields/Note__c.field-meta.xml"
	files[field] = strings.Replace(files[field], "<type>Text</type>", "<trackHistory>true</trackHistory><type>Text</type>", 1)
	summaryField(files, "SrsumP__c", "Flag__c", `<defaultValue>false</defaultValue><type>Checkbox</type>`)
	files[summaryRoot+"workflows/SrsumP__c.workflow-meta.xml"] = `<Workflow` + summaryNS + `
    <fieldUpdates><fullName>Flag</fullName><field>Flag__c</field><literalValue>1</literalValue><name>Flag</name><operation>Literal</operation></fieldUpdates>
    <rules><fullName>Mark</fullName><actions><name>Flag</name><type>FieldUpdate</type></actions><active>true</active><formula>Note__c = "current"</formula><triggerType>onAllChanges</triggerType></rules>
</Workflow>`
	files[summaryRoot+"flows/Mark.flow-meta.xml"] = `<Flow` + summaryNS + `
    <apiVersion>62.0</apiVersion><label>Track</label><processType>AutoLaunchedFlow</processType>
    <recordCreates><name>Log</name><label>Log</label><inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Account</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>
    <start><connector><targetReference>Log</targetReference></connector><filterLogic>and</filterLogic><filters><field>Note__c</field><operator>EqualTo</operator><value><stringValue>current</stringValue></value></filters>
    <object>SrsumP__c</object><recordTriggerType>Update</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status>
</Flow>`
	summaryTrigger(files, "SrsumParent", `SrsumP__c (before update) {
    if(Sr.active) for(SrsumP__c p:Trigger.new) {
        System.assertEquals(p.Name=='bad'?'older':'seed',Trigger.oldMap.get(p.Id).Note__c);
        if(p.Note__c=='later') Sr.depth++;
        else if(p.Name=='bad') p.addError('initial');
        else if(p.Flag__c==true) Sr.runs++;
    }
}`)
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(Boolean atomic){
        SrsumP__c bad=new SrsumP__c(Name='bad',Note__c='seed'),good=new SrsumP__c(Name='good',Note__c='seed');
        SrsumP__c[] rows=new SrsumP__c[]{bad,good};insert rows;
        bad.Note__c='older';update bad;
        Sr.active=true;bad.Note__c='current';good.Note__c='current';
        try{
            Database.SaveResult[] saved=Database.update(rows,atomic);
            System.assert(!atomic && !saved[0].isSuccess() && saved[1].isSuccess());
        }catch(DmlException e){System.assert(atomic);System.assertEquals(0,e.getDmlIndex(0));}
        System.assertEquals(atomic?1:2,Sr.runs);
        System.assertEquals('older',[SELECT Note__c FROM SrsumP__c WHERE Id=:bad.Id].Note__c);
        System.assertEquals(atomic?'seed':'current',[SELECT Note__c FROM SrsumP__c WHERE Id=:good.Id].Note__c);
        System.assertEquals(atomic?0:1,[SELECT COUNT() FROM Account]);
        bad.Note__c='later';update bad;
        System.assertEquals(1,Sr.depth);
        System.assertEquals(0,[SELECT COUNT() FROM SrsumP__History]);
    }
    @IsTest static void partial(){check(false);}
    @IsTest static void atomic(){check(true);}
}`
	checkSummaryCases(t, files, 2)
}
