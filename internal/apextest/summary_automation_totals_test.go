package apextest

import "testing"

// Automation changes the amount of a leaf after its save. The stored totals on
// both levels over it then agree with their rows, and no later save finds an old
// one. NATIVE ancestor_workflow_score/org.tsv has the final value of the ancestor.
func TestAutomationTotalsReachEveryLevel(t *testing.T) {
	files := saveRepairFiles()
	summaryField(files, "Rg__c", "Amount__c", `<precision>10</precision><scale>2</scale><type>Number</type>`)
	for _, op := range []string{"sum", "min", "max"} {
		summaryField(files, "Rm__c", op+"__c", `<summarizedField>Rg__c.Amount__c</summarizedField><summaryForeignKey>Rg__c.P__c</summaryForeignKey><summaryOperation>`+op+`</summaryOperation><type>Summary</type>`)
		summaryField(files, "Rp__c", op+"__c", `<summarizedField>Rm__c.`+op+`__c</summarizedField><summaryForeignKey>Rm__c.P__c</summaryForeignKey><summaryOperation>`+op+`</summaryOperation><type>Summary</type>`)
	}
	files[summaryRoot+"workflows/Rg__c.workflow-meta.xml"] = `<Workflow` + summaryNS + `
    <fieldUpdates><fullName>Raise</fullName><field>Amount__c</field><literalValue>1000</literalValue><name>Raise</name><operation>Literal</operation></fieldUpdates>
    <rules><fullName>Raise</fullName><actions><name>Raise</name><type>FieldUpdate</type></actions><active>true</active><formula>Name = "workflow"</formula><triggerType>onAllChanges</triggerType></rules>
</Workflow>`
	files[summaryRoot+"flows/RgSelf.flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><label>RgSelf</label><processType>AutoLaunchedFlow</processType>
<recordUpdates><name>Raise</name><label>Raise</label><locationX>0</locationX><locationY>0</locationY><inputAssignments><field>Amount__c</field><value><numberValue>33</numberValue></value></inputAssignments><inputReference>$Record</inputReference></recordUpdates>
<start><locationX>0</locationX><locationY>0</locationY><connector><targetReference>Raise</targetReference></connector><filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>flow</stringValue></value></filters><object>Rg__c</object><recordTriggerType>CreateAndUpdate</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status></Flow>`
	saveRepairSource(files, "classes/RpState.cls", "ApexClass", `public class RpState { public static String add; public static Integer runs = 0; }`)
	saveRepairSource(files, "triggers/RmRuns.trigger", "ApexTrigger", `trigger RmRuns on Rm__c (after update) {
    RpState.runs++;
    if (RpState.add != null) { String name = RpState.add; RpState.add = null; insert new Rg__c(Name=name, P__c=Trigger.new[0].Id, Amount__c=5); }
}`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static Rp__c top; static List<Rm__c> mids;
    static void build() {
        top = new Rp__c(Name='top'); insert top;
        mids = new List<Rm__c>{ new Rm__c(Name='one', P__c=top.Id), new Rm__c(Name='two', P__c=top.Id) };
        insert mids;
        insert new List<Rg__c>{ new Rg__c(Name='plain', P__c=mids[0].Id, Amount__c=4), new Rg__c(Name='plain', P__c=mids[1].Id, Amount__c=2) };
    }
    static void check(String route) {
        for (Integer pass = 0; pass < 2; pass++) {
            AggregateResult g = [SELECT SUM(Amount__c) s, MIN(Amount__c) n, MAX(Amount__c) x FROM Rg__c];
            Rp__c p = [SELECT sum__c, min__c, max__c FROM Rp__c];
            System.assertEquals(new List<Decimal>{ (Decimal)g.get('s'), (Decimal)g.get('n'), (Decimal)g.get('x') }, new List<Decimal>{ p.sum__c, p.min__c, p.max__c }, route + ' ' + pass);
            for (Rm__c m : [SELECT sum__c, (SELECT Amount__c FROM Rows__r) FROM Rm__c]) {
                Decimal total = 0; for (Rg__c row : m.Rows__r) total += row.Amount__c;
                System.assertEquals(total, m.sum__c, route);
            }
            update new Rm__c(Id=mids[0].Id, Amount__c=pass);
        }
    }
    static void routes(String name) {
        build();
        Rg__c row = new Rg__c(Name=name, P__c=mids[0].Id, Amount__c=1.25);
        insert row; check('insert');
        update new Rg__c(Id=row.Id, Amount__c=7); check('update');
        upsert new Rg__c(Id=row.Id, Amount__c=8); check('upsert');
        List<Rg__c> many = new List<Rg__c>();
        for (Integer i = 0; i < 201; i++) many.add(new Rg__c(Name=name, P__c=mids[Math.mod(i, 2)].Id, Amount__c=i));
        insert many; check('bulk');
        RpState.add = name;
        update new Rm__c(Id=mids[1].Id, Amount__c=9); check('nested');
        delete row; check('delete');
    }
    @IsTest static void workflow() { routes('workflow'); }
    @IsTest static void flow() { routes('flow'); }
    @IsTest static void noMoreTriggerRuns() {
        build(); RpState.runs = 0;
        insert new Rg__c(Name='workflow', P__c=mids[0].Id, Amount__c=1.25);
        System.assertEquals(1, RpState.runs);
    }
}`)
	checkSummaryCases(t, files, 3)
}
