package apextest

import "testing"

// NATIVE cascade_meter_views/org.tsv:2-33.
func TestSummaryFlowSeesOneCountTransition(t *testing.T) {
	files := summarySiblingFiles()
	for _, child := range []string{"DetailA__c", "DetailB__c"} {
		summaryField(files, child, "Master__c", `<referenceTo>SrminP__c</referenceTo><relationshipName>`+child[:7]+`Rows</relationshipName><relationshipOrder>1</relationshipOrder><type>MasterDetail</type>`)
	}
	summaryTrigger(files, "SrsumParent", `SrsumP__c (before update) {
    if (Sr.active && Trigger.old[0].DetailB__c != Trigger.new[0].DetailB__c) Sr.runs++;
}`)
	files[summaryRoot+"flows/LogTransition.flow-meta.xml"] = `<Flow` + summaryNS + `
    <apiVersion>62.0</apiVersion><label>Log transition</label><processType>AutoLaunchedFlow</processType>
    <recordCreates><name>Log</name><label>Log</label><inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Account</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>
    <start><connector><targetReference>Log</targetReference></connector><filterLogic>and</filterLogic><filters><field>DetailB__c</field><operator>IsChanged</operator><value><booleanValue>true</booleanValue></value></filters>
    <object>SrsumP__c</object><recordTriggerType>Update</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status>
</Flow>`
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    @IsTest static void cascade() {
        SrsumP__c p = new SrsumP__c(Name='log'); insert p;
        SrminP__c m = new SrminP__c(Name='m'); insert m;
        insert new DetailA__c(Name='a',Parent__c=p.Id,Master__c=m.Id);
        insert new DetailB__c(Name='b',Parent__c=p.Id,Master__c=m.Id);
        Integer start = [SELECT COUNT() FROM Account WHERE Name='log'];
        Sr.active = true;
        delete m;
        System.assertEquals(1,Sr.runs);
        System.assertEquals(start+1,[SELECT COUNT() FROM Account WHERE Name='log']);
        System.assertEquals(0,[SELECT DetailB__c FROM SrsumP__c].DetailB__c);
        undelete m;
        System.assertEquals(2,Sr.runs);
        System.assertEquals(start+2,[SELECT COUNT() FROM Account WHERE Name='log']);
        System.assertEquals(1,[SELECT DetailB__c FROM SrsumP__c].DetailB__c);
    }
}`
	checkSummaryCases(t, files, 1)
}

// NATIVE cascade_meter_views/org.tsv:2-33,82-113,146-177.
// A Get Records scan must test and return the same value as the trigger.
func TestSummaryPhaseLookup(t *testing.T) {
	for _, byID := range []bool{true, false} {
		files := summarySiblingFiles()
		for _, child := range []string{"DetailA__c", "DetailB__c"} {
			summaryField(files, child, "Master__c", `<referenceTo>SrminP__c</referenceTo><relationshipName>`+child[:7]+`Rows</relationshipName><relationshipOrder>1</relationshipOrder><type>MasterDetail</type>`)
		}
		filter := `<filters><field>DetailB__c</field><operator>EqualTo</operator><value><numberValue>0</numberValue></value></filters><sortField>DetailB__c</sortField><sortOrder>Asc</sortOrder>`
		condition := `<leftValueReference>Read.Id</leftValueReference><operator>IsNull</operator><rightValue><booleanValue>false</booleanValue></rightValue>`
		if byID {
			filter = `<filters><field>Id</field><operator>EqualTo</operator><value><elementReference>$Record.Id</elementReference></value></filters>`
			condition = `<leftValueReference>Read.DetailB__c</leftValueReference><operator>EqualTo</operator><rightValue><numberValue>0</numberValue></rightValue>`
		}
		files[summaryRoot+"flows/LogLookup.flow-meta.xml"] = `<Flow` + summaryNS + `
    <apiVersion>62.0</apiVersion><label>Log lookup</label><processType>AutoLaunchedFlow</processType>
    <decisions><name>Match</name><label>Match</label><defaultConnectorLabel>Other</defaultConnectorLabel><rules><name>Zero</name><conditionLogic>and</conditionLogic><conditions>` + condition + `</conditions><connector><targetReference>Log</targetReference></connector><label>Zero</label></rules></decisions>
    <recordCreates><name>Log</name><label>Log</label><inputAssignments><field>Name</field><value><elementReference>Read.Name</elementReference></value></inputAssignments><object>Account</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>
    <recordLookups><name>Read</name><label>Read</label><connector><targetReference>Match</targetReference></connector><filterLogic>and</filterLogic>` + filter + `<getFirstRecordOnly>true</getFirstRecordOnly><object>SrsumP__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups>
    <start><connector><targetReference>Read</targetReference></connector><object>SrsumP__c</object><recordTriggerType>Update</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status>
</Flow>`
		files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(Boolean cascade) {
        SrsumP__c p = new SrsumP__c(Name='log'); insert p;
        SrminP__c m = new SrminP__c(Name='m'); insert m;
        insert new DetailA__c(Name='a',Parent__c=p.Id,Master__c=m.Id);
        DetailB__c b=new DetailB__c(Name='b',Parent__c=p.Id,Master__c=m.Id); insert b;
        Integer start=[SELECT COUNT() FROM Account WHERE Name='log'];
        if (cascade) delete m; else delete b;
        System.assertEquals(start+1,[SELECT COUNT() FROM Account WHERE Name='log'],'delete');
        if (cascade) undelete m; else undelete b;
        System.assertEquals(start+1,[SELECT COUNT() FROM Account WHERE Name='log'],'restore');
    }
    @IsTest static void sharedMaster() {check(true);}
    @IsTest static void direct() {check(false);}
}`
		checkSummaryCases(t, files, 2)
	}
}
