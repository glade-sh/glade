package apextest

import "testing"

// NATIVE ancestor_workflow_score/org.tsv:2-25,66-89.
func TestSummaryAncestorSeesParentEditsOnce(t *testing.T) {
	files := summaryRepairFiles()
	const number = `<precision>10</precision><scale>0</scale><type>Number</type>`
	files[summaryRoot+"objects/SrtopH__c/SrtopH__c.object-meta.xml"] = `<CustomObject` + summaryNS + `<deploymentStatus>Deployed</deploymentStatus><label>Head</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>Heads</pluralLabel><sharingModel>ReadWrite</sharingModel></CustomObject>`
	summaryField(files, "SrtopP__c", "Score__c", number)
	summaryField(files, "SrtopG__c", "Bonus__c", number)
	summaryField(files, "SrtopG__c", "P__c", `<referenceTo>SrtopH__c</referenceTo><relationshipName>Groups</relationshipName><relationshipOrder>0</relationshipOrder><type>MasterDetail</type>`)
	summaryField(files, "SrtopG__c", "R__c", `<summarizedField>SrtopP__c.Score__c</summarizedField><summaryForeignKey>SrtopP__c.P__c</summaryForeignKey><summaryOperation>sum</summaryOperation><type>Summary</type>`)
	for _, name := range []string{"R__c", "Bonus__c"} {
		summaryField(files, "SrtopH__c", name, `<summarizedField>SrtopG__c.`+name+`</summarizedField><summaryForeignKey>SrtopG__c.P__c</summaryForeignKey><summaryOperation>sum</summaryOperation><type>Summary</type>`)
	}
	summaryTrigger(files, "SrtopParent", `SrtopP__c (before update) {
    if (Sr.active) Trigger.new[0].Score__c = 7;
}`)
	summaryTrigger(files, "SrtopTop", `SrtopG__c (before update) {
    if (Sr.active) { Sr.depth++; Trigger.new[0].Bonus__c = 3; }
}`)
	summaryTrigger(files, "SrtopHead", `SrtopH__c (before update) {
    if (Sr.active) {
        Sr.runs++;
        if (Trigger.new[0].Bonus__c != 3 || Trigger.new[0].R__c != 7) Trigger.new[0].addError('early');
        System.assertEquals(1, Trigger.old[0].R__c);
        System.assertEquals(2, Trigger.old[0].Bonus__c);
    }
}`)
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    @IsTest static void threeLevels() {
        SrtopH__c h = new SrtopH__c(Name='h'); insert h;
        SrtopG__c g = new SrtopG__c(Name='g',P__c=h.Id,Bonus__c=2); insert g;
        SrtopP__c p = new SrtopP__c(Name='p',P__c=g.Id,Score__c=1); insert p;
        Sr.active = true;
        insert new SrtopC__c(Name='a',P__c=p.Id,Amount__c=1);
        System.assertEquals(1,Sr.depth);
        System.assertEquals(1,Sr.runs);
        h = [SELECT R__c,Bonus__c FROM SrtopH__c];
        System.assertEquals(7,h.R__c);
        System.assertEquals(3,h.Bonus__c);
    }
}`
	t.Run("new", func(t *testing.T) { checkSummaryCases(t, files, 1) })
	// The detail total already queued G before the score edit.
	summaryField(files, "SrtopG__c", "Amounts__c", `<summarizedField>SrtopP__c.R__c</summarizedField><summaryForeignKey>SrtopP__c.P__c</summaryForeignKey><summaryOperation>sum</summaryOperation><type>Summary</type>`)
	t.Run("waiting", func(t *testing.T) { checkSummaryCases(t, files, 1) })
}

// NATIVE ancestor_workflow_score/org.tsv:26-49,90-113.
// A workflow puts a transient trigger edit back before ancestors run.
func TestSummaryAncestorAfterRefire(t *testing.T) {
	files := summaryRepairFiles()
	summaryField(files, "SrtopP__c", "Score__c", `<precision>10</precision><scale>0</scale><type>Number</type>`)
	summaryField(files, "SrtopG__c", "R__c", `<summarizedField>SrtopP__c.Score__c</summarizedField><summaryForeignKey>SrtopP__c.P__c</summaryForeignKey><summaryOperation>sum</summaryOperation><type>Summary</type>`)
	summaryTrigger(files, "SrtopParent", `SrtopP__c (before update) {
    if (Sr.active && Sr.depth++ == 0) Trigger.new[0].Score__c=7;
}`)
	summaryTrigger(files, "SrtopTop", `SrtopG__c (before update) {
    if (Sr.active) {
        Sr.runs++;
        System.assertEquals(1,Trigger.old[0].R__c,'stored score');
        if (Sr.refuse && Trigger.new[0].R__c>1) Trigger.new[0].addError('increased');
    }
}`)
	files[summaryRoot+"workflows/SrtopP__c.workflow-meta.xml"] = `<Workflow` + summaryNS + `
    <fieldUpdates><fullName>Reset</fullName><field>Score__c</field><literalValue>1</literalValue><name>Reset</name><operation>Literal</operation></fieldUpdates>
    <rules><fullName>Restore</fullName><actions><name>Reset</name><type>FieldUpdate</type></actions><active>true</active><formula>Score__c = 7</formula><triggerType>onAllChanges</triggerType></rules>
</Workflow>`
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(Boolean refuse) {
        SrtopG__c g=new SrtopG__c(Name='g'); insert g;
        SrtopP__c p=new SrtopP__c(Name='p',P__c=g.Id,Score__c=1);insert p;
        Sr.active=true; Sr.refuse=refuse;
        Database.SaveResult res=Database.insert(new SrtopC__c(Name='c',P__c=p.Id,Amount__c=1),false);
        System.assert(res.isSuccess(),'phantom increase');
        System.assertEquals(2,Sr.depth,'workflow');
        System.assertEquals(0,Sr.runs,'ancestor turns');
        System.assertEquals(1,[SELECT Score__c FROM SrtopP__c].Score__c);
        update new SrtopG__c(Id=g.Id);
        System.assertEquals(1,Sr.runs);
    }
    @IsTest static void guarded() {check(true);}
    @IsTest static void ordinary() {check(false);}
}`
	checkSummaryCases(t, files, 2)
}

// NATIVE ancestor_workflow_score/org.tsv:114-161. A trigger reparents
// the row and workflow restores its score. Both masters need their turn.
func TestSummaryAncestorMoveAfterRefire(t *testing.T) {
	files := summaryRepairFiles()
	summaryField(files, "SrtopP__c", "Score__c", `<precision>10</precision><scale>0</scale><type>Number</type>`)
	summaryField(files, "SrtopP__c", "P__c", `<referenceTo>SrtopG__c</referenceTo><relationshipName>Rows</relationshipName><relationshipOrder>0</relationshipOrder><reparentableMasterDetail>true</reparentableMasterDetail><type>MasterDetail</type>`)
	summaryField(files, "SrtopG__c", "R__c", `<summarizedField>SrtopP__c.Score__c</summarizedField><summaryForeignKey>SrtopP__c.P__c</summaryForeignKey><summaryOperation>sum</summaryOperation><type>Summary</type>`)
	summaryTrigger(files, "SrtopParent", `SrtopP__c (before update) {
    if(Sr.active && Sr.depth++==0) {
        Trigger.new[0].Score__c=7;
        Trigger.new[0].P__c=[SELECT Id FROM SrtopG__c WHERE Name='b'].Id;
    }
}`)
	summaryTrigger(files, "SrtopTop", `SrtopG__c (before update) {
    if(Sr.active) for(SrtopG__c g:Trigger.new) {
        Sr.runs++;
        System.assertEquals(g.Name=='a'?1:0,Trigger.oldMap.get(g.Id).R__c);
        System.assertEquals(g.Name=='a'?0:1,g.R__c);
    }
}`)
	files[summaryRoot+"workflows/SrtopP__c.workflow-meta.xml"] = `<Workflow` + summaryNS + `
    <fieldUpdates><fullName>Reset</fullName><field>Score__c</field><literalValue>1</literalValue><name>Reset</name><operation>Literal</operation></fieldUpdates>
    <rules><fullName>Restore</fullName><actions><name>Reset</name><type>FieldUpdate</type></actions><active>true</active><formula>Score__c = 7</formula><triggerType>onAllChanges</triggerType></rules>
</Workflow>`
	files[summaryRoot+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    @IsTest static void move() {
        SrtopG__c a=new SrtopG__c(Name='a'),b=new SrtopG__c(Name='b');
        insert new SrtopG__c[]{a,b};
        SrtopP__c p=new SrtopP__c(Name='p',P__c=a.Id,Score__c=1);insert p;
        Savepoint point=Database.setSavepoint();
        Sr.active=true;
        insert new SrtopC__c(Name='c',P__c=p.Id,Amount__c=1);
        System.assertEquals(2,Sr.depth);
        System.assertEquals(2,Sr.runs);
        System.assertEquals(b.Id,[SELECT P__c FROM SrtopP__c].P__c);
        System.assertEquals(0,[SELECT R__c FROM SrtopG__c WHERE Id=:a.Id].R__c);
        System.assertEquals(1,[SELECT R__c FROM SrtopG__c WHERE Id=:b.Id].R__c);
        Database.rollback(point);
        System.assertEquals(a.Id,[SELECT P__c FROM SrtopP__c].P__c);
        System.assertEquals(1,[SELECT R__c FROM SrtopG__c WHERE Id=:a.Id].R__c);
        System.assertEquals(0,[SELECT R__c FROM SrtopG__c WHERE Id=:b.Id].R__c);
    }
}`
	checkSummaryCases(t, files, 1)
}
