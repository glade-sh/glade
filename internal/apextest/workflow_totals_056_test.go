package apextest

import (
	"strings"
	"testing"
)

// workflowTotalFiles has a workflow on the detail that raises (name "wf") or
// puts back (name "back") the amount which its parent sums.
func workflowTotalFiles() map[string]string {
	files := saveRepairFiles()
	summaryField(files, "Rm__c", "Note__c", `<length>40</length><type>Text</type>`)
	summaryField(files, "Rp__c", "Most__c", `<summarizedField>Rm__c.Amount__c</summarizedField><summaryForeignKey>Rm__c.P__c</summaryForeignKey><summaryOperation>max</summaryOperation><type>Summary</type>`)
	files[summaryRoot+"workflows/Rm__c.workflow-meta.xml"] = `<Workflow` + summaryNS + `
    <fieldUpdates><fullName>Raise</fullName><field>Amount__c</field><literalValue>10</literalValue><name>Raise</name><operation>Literal</operation></fieldUpdates>
    <fieldUpdates><fullName>Reset</fullName><field>Amount__c</field><literalValue>1</literalValue><name>Reset</name><operation>Literal</operation></fieldUpdates>
    <rules><fullName>Back</fullName><actions><name>Reset</name><type>FieldUpdate</type></actions><active>true</active><formula>Name = "back"</formula><triggerType>onAllChanges</triggerType></rules>
    <rules><fullName>Raise</fullName><actions><name>Raise</name><type>FieldUpdate</type></actions><active>true</active><formula>Name = "wf"</formula><triggerType>onAllChanges</triggerType></rules>
</Workflow>`
	files[summaryRoot+"objects/Rp__c/validationRules/Limit.validationRule-meta.xml"] = `<ValidationRule` + summaryNS + `<fullName>Limit</fullName><active>true</active><errorConditionFormula>AND(Name = "ruled", Total__c &gt; 5)</errorConditionFormula><errorMessage>rule limit</errorMessage></ValidationRule>`
	saveRepairSource(files, "classes/RpState.cls", "ApexClass", `public class RpState {
    public static List<String> log = new List<String>();
    public static Id add;
    public static String n(Decimal d) { return d == null ? '0' : String.valueOf(d.intValue()); }
    public static String take() { String s = String.join(log, ' '); log.clear(); return s; }
}`)
	saveRepairSource(files, "triggers/RpRun.trigger", "ApexTrigger", `trigger RpRun on Rp__c (before update, after update) {
    for (Rp__c p : Trigger.new) {
        RpState.log.add((Trigger.isBefore ? 'B' : 'A') + RpState.n(Trigger.oldMap.get(p.Id).Total__c) + '>' + RpState.n(p.Total__c) + '/' + RpState.n(p.Most__c));
        if (Trigger.isBefore && p.Name == 'guard' && p.Total__c > 5) p.addError('guard limit');
        if (Trigger.isAfter && RpState.add != null) { Id to = RpState.add; RpState.add = null; insert new Rm__c(Name='wf', P__c=to, Amount__c=2); }
    }
}`)
	return files
}

// The parent's turn comes after the workflow of the details. The rows are one
// level up: ancestor_workflow_score/org.tsv refuse1 and allow1 at 50.0, 62.0,
// 67.0 and 68.0, where a guard over a summed field judges the value that the
// workflow left.
func TestParentsSeeTheTotalAfterTheWorkflow(t *testing.T) {
	files := workflowTotalFiles()
	const body = `
    static Rp__c parent(String name) { Rp__c p = new Rp__c(Name=name); insert p; return p; }
    static void total(Rp__c p, Integer count, Integer total) {
        p = [SELECT Count__c, Total__c, Most__c FROM Rp__c WHERE Id=:p.Id];
        System.assertEquals(count + '/' + total, RpState.n(p.Count__c) + '/' + RpState.n(p.Total__c));
    }
    @IsTest static void inserted() {
        Rp__c p = parent('p');
        insert new Rm__c(Name='wf', P__c=p.Id, Amount__c=1);
        System.assertEquals('B0>10/10 A0>10/10', RpState.take()); total(p, 1, 10);
        insert new List<Rm__c>{ new Rm__c(Name='wf', P__c=p.Id, Amount__c=1), new Rm__c(Name='plain', P__c=p.Id, Amount__c=3), new Rm__c(Name='wf', P__c=p.Id) };
        System.assertEquals('B10>33/10 A10>33/10', RpState.take()); total(p, 4, 33);
    }
    @IsTest static void updated() {
        Rp__c p = parent('p');
        List<Rm__c> rows = new List<Rm__c>{ new Rm__c(Name='a', P__c=p.Id, Amount__c=1), new Rm__c(Name='b', P__c=p.Id, Amount__c=2) }; insert rows; RpState.take();
        rows[0].Name = 'wf'; rows[0].Amount__c = 4; update rows;
        System.assertEquals('B3>12/10 A3>12/10', RpState.take()); total(p, 2, 12);
        // Nothing but the workflow changes the total here.
        update new Rm__c(Id=rows[1].Id, Name='wf');
        System.assertEquals('B12>20/10 A12>20/10', RpState.take()); total(p, 2, 20);
        update new Rm__c(Id=rows[1].Id, Note__c='same');
        System.assertEquals('', RpState.take()); total(p, 2, 20);
    }
    @IsTest static void upserted() {
        Rp__c p = parent('p');
        Rm__c old = new Rm__c(Name='a', P__c=p.Id, Amount__c=1); insert old; RpState.take();
        old.Name = 'wf';
        upsert old;
        System.assertEquals('B1>10/10 A1>10/10', RpState.take());
        upsert new List<Rm__c>{ new Rm__c(Name='wf', P__c=p.Id, Amount__c=1), new Rm__c(Name='wf', P__c=p.Id, Amount__c=1) };
        System.assertEquals('B10>30/10 A10>30/10', RpState.take()); total(p, 3, 30);
    }
    @IsTest static void putBack() {
        Rp__c p = parent('p');
        Rm__c row = new Rm__c(Name='back', P__c=p.Id, Amount__c=3); insert row;
        System.assertEquals('B0>1/1 A0>1/1', RpState.take());
        update new Rm__c(Id=row.Id, Amount__c=9);
        System.assertEquals('', RpState.take()); total(p, 1, 1);
    }
    @IsTest static void refused() {
        for (String name : new List<String>{ 'guard', 'ruled' }) {
            Rp__c p = parent(name), free = parent('free');
            String want = name == 'guard' ? 'guard limit' : 'rule limit';
            try { insert new Rm__c(Name='wf', P__c=p.Id, Amount__c=1); System.assert(false, name); }
            catch (DmlException e) { System.assertEquals(want, e.getDmlMessage(0)); }
            total(p, 0, 0);
            // Each way to save one row asks the parent: update, upsert of a record and of a list.
            Rm__c low = new Rm__c(Name='low', P__c=p.Id, Amount__c=1); insert low;
            for (String way : new List<String>{ 'update', 'upsert', 'list', 'new' }) {
                Rm__c row = way == 'new' ? new Rm__c(Name='wf', P__c=p.Id, Amount__c=1) : new Rm__c(Id=low.Id, Name='wf');
                try { if (way == 'update') update row; else if (way == 'list') upsert new List<Rm__c>{ row }; else upsert row; System.assert(false, name + ' ' + way); }
                catch (DmlException e) { System.assertEquals(want, e.getDmlMessage(0), way); }
                total(p, 1, 1);
            }
            delete low;
            List<Database.SaveResult> saved = Database.insert(new List<Rm__c>{ new Rm__c(Name='wf', P__c=p.Id, Amount__c=1), new Rm__c(Name='wf', P__c=free.Id, Amount__c=1) }, false);
            System.assertEquals(want, saved[0].getErrors()[0].getMessage()); System.assert(saved[1].isSuccess());
            total(p, 0, 0); total(free, 1, 10);
            // A transient total over the limit refuses nobody.
            insert new Rm__c(Name='back', P__c=p.Id, Amount__c=50); total(p, 1, 1);
        }
    }
    @IsTest static void nested() {
        Rp__c p = parent('p'), q = parent('q'); RpState.add = q.Id;
        insert new Rm__c(Name='wf', P__c=p.Id, Amount__c=1);
        System.assertEquals('B0>10/10 A0>10/10 B0>10/10 A0>10/10', RpState.take());
        total(p, 1, 10); total(q, 1, 10);
        RpState.add = p.Id;
        insert new Rm__c(Name='wf', P__c=p.Id, Amount__c=1);
        total(p, 3, 30);
    }
    @IsTest static void chunks() {
        Rp__c p = parent('p'); List<Rm__c> rows = new List<Rm__c>();
        for (Integer i = 0; i < 401; i++) rows.add(new Rm__c(Name='wf', P__c=p.Id, Amount__c=1));
        insert rows;
        System.assertEquals('B0>2000/10 A0>2000/10 B2000>4000/10 A2000>4000/10 B4000>4010/10 A4000>4010/10', RpState.take());
        total(p, 401, 4010);
    }
`
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {`+body+`}`)
	t.Run("plain", func(t *testing.T) { checkSummaryCases(t, files, 7) })
	// After triggers hold the parents' totals until the save lands.
	saveRepairSource(files, "triggers/RmAfter.trigger", "ApexTrigger", `trigger RmAfter on Rm__c (after insert, after update) { Integer n = Trigger.new.size(); }`)
	t.Run("held", func(t *testing.T) { checkSummaryCases(t, files, 7) })
}

// The update triggers of the workflow save can change the amount once more.
func TestParentsSeeTheAmountOfTheWorkflowTrigger(t *testing.T) {
	files := workflowTotalFiles()
	saveRepairSource(files, "triggers/RmLater.trigger", "ApexTrigger", `trigger RmLater on Rm__c (before update) {
    for (Rm__c m : Trigger.new) if (m.Amount__c == 10) m.Amount__c = 4;
}`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void lower() {
        Rp__c p = new Rp__c(Name='guard'); insert p;
        insert new Rm__c(Name='wf', P__c=p.Id, Amount__c=1);
        System.assertEquals('B0>4/4 A0>4/4', RpState.take());
        System.assertEquals(4, [SELECT Total__c FROM Rp__c].Total__c);
    }
}`)
	checkSummaryCases(t, files, 1)
}

// The workflow writes another field and a trigger answers it with the amount. A
// process that does not match the row changes nothing about the order.
func TestParentsSeeAnIndirectChange(t *testing.T) {
	for _, process := range []bool{false, true} {
		files := workflowTotalFiles()
		path := summaryRoot + "workflows/Rm__c.workflow-meta.xml"
		files[path] = strings.Replace(files[path], "</Workflow>", `    <fieldUpdates><fullName>Tell</fullName><field>Note__c</field><formula>"told"</formula><name>Tell</name><operation>Formula</operation></fieldUpdates>
    <rules><fullName>Tell</fullName><actions><name>Tell</name><type>FieldUpdate</type></actions><active>true</active><formula>Note__c = "ask"</formula><triggerType>onAllChanges</triggerType></rules>
</Workflow>`, 1)
		if process {
			files[summaryRoot+"flows/RmProcess.flow-meta.xml"] = rmProcess("nobody")
		}
		saveRepairSource(files, "triggers/RmTold.trigger", "ApexTrigger", `trigger RmTold on Rm__c (before update) {
    for (Rm__c m : Trigger.new) if (m.Note__c == 'told') m.Amount__c = 10;
}`)
		saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void asked() {
        Rp__c p = new Rp__c(Name='p'), guard = new Rp__c(Name='guard'); insert new List<Rp__c>{ p, guard };
        List<Rm__c> rows = new List<Rm__c>{ new Rm__c(Name='a', P__c=p.Id, Amount__c=1), new Rm__c(Name='b', P__c=guard.Id, Amount__c=1) }; insert rows; RpState.take();
        update new Rm__c(Id=rows[0].Id, Note__c='ask');
        System.assertEquals('B1>10/10 A1>10/10', RpState.take());
        try { update new Rm__c(Id=rows[1].Id, Note__c='ask'); System.assert(false, 'saved'); }
        catch (DmlException e) { System.assertEquals('guard limit', e.getDmlMessage(0)); }
        System.assertEquals(1, [SELECT Total__c FROM Rp__c WHERE Name='guard'].Total__c);
    }
}`)
		checkSummaryCases(t, files, 1)
	}
}

// rmProcess is a process on Rm__c that writes Note__c of the rows with a name.
func rmProcess(name string) string {
	process := workflowTurnFiles(true, false, false)[summaryRoot+"flows/TurnProcess.flow-meta.xml"]
	return strings.NewReplacer("Turn__c", "Rm__c", "TurnProcess", "RmProcess", "myVariable_current.Note__c", "myVariable_current.Name", "<stringValue>current<", "<stringValue>"+name+"<",
		"<field>Score__c</field><value><numberValue>1.0</numberValue>", "<field>Note__c</field><value><stringValue>done</stringValue>").Replace(process)
}

// Apex saved before API 50 keeps the order and the parent's view of v0.5.4.
func TestParentsSeeTheFirstTotalBeforeAPI50(t *testing.T) {
	files := workflowTotalFiles()
	saveRepairSource(files, "triggers/RmRun.trigger", "ApexTrigger", `trigger RmRun on Rm__c (after update) { RpState.log.add('C'); }`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void first() {
        Rp__c p = new Rp__c(Name='guard'); insert p;
        insert new Rm__c(Name='wf', P__c=p.Id, Amount__c=1);
        System.assertEquals('B0>1/1 A0>1/1 C', RpState.take());
        System.assertEquals(10, [SELECT Total__c FROM Rp__c].Total__c);
    }
}`)
	meta := summaryRoot + "classes/RpTest.cls-meta.xml"
	files[meta] = strings.Replace(files[meta], "62.0", "49.0", 1)
	checkSummaryCases(t, files, 1)
}

// Processes and after-save flows come before the parents too: a flow that writes
// the amount of its own record, a flow that creates records, and a workflow on
// an object with an active process. upsert_order/org.tsv flowAfter has the order
// for an upsert at 50.0, 62.0, 67.0 and 68.0 (the marks before the parent).
func TestParentsSeeTheTotalAfterTheFlows(t *testing.T) {
	const start = `<start><locationX>0</locationX><locationY>0</locationY><connector><targetReference>Do</targetReference></connector><filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>flow</stringValue></value></filters><object>Rm__c</object><recordTriggerType>CreateAndUpdate</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status></Flow>`
	const head = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><label>After</label><processType>AutoLaunchedFlow</processType>`
	const body = `
    static Rp__c parent(String name) { Rp__c p = new Rp__c(Name=name); insert p; return p; }
    static void total(Rp__c p, Integer count, Integer total) {
        p = [SELECT Count__c, Total__c FROM Rp__c WHERE Id=:p.Id];
        System.assertEquals(count + '/' + total, RpState.n(p.Count__c) + '/' + RpState.n(p.Total__c));
    }
    @IsTest static void raised() {
        Rp__c p = parent('p');
        Rm__c row = new Rm__c(Name='NAME', P__c=p.Id, Amount__c=1); insert row;
        System.assertEquals('MARKB0>10/10 A0>10/10', RpState.take()); total(p, 1, 10);
        List<Rm__c> rows = new List<Rm__c>{ new Rm__c(Name='plain', P__c=p.Id, Amount__c=1), new Rm__c(Name='plain', P__c=p.Id, Amount__c=2) }; insert rows; RpState.take();
        for (Rm__c r : rows) { r.Name = 'NAME'; r.Amount__c = 3; }
        update rows;
        System.assertEquals('MARKSB13>30/10 A13>30/10', RpState.take()); total(p, 3, 30);
    }
    @IsTest static void refused() {
        Rp__c p = parent('guard'), free = parent('free');
        try { insert new Rm__c(Name='NAME', P__c=p.Id, Amount__c=1); System.assert(false, 'saved'); }
        catch (DmlException e) { System.assertEquals('guard limit', e.getDmlMessage(0)); }
        List<Database.SaveResult> saved = Database.insert(new List<Rm__c>{ new Rm__c(Name='NAME', P__c=p.Id, Amount__c=1), new Rm__c(Name='NAME', P__c=free.Id, Amount__c=1) }, false);
        System.assertEquals('guard limit', saved[0].getErrors()[0].getMessage()); System.assert(saved[1].isSuccess());
        total(p, 0, 0); total(free, 1, 10);
        System.assertEquals(LEFT, [SELECT COUNT() FROM Rb__c]);
    }
`
	check := func(t *testing.T, files map[string]string, name, mark, marks, left string) {
		t.Helper()
		source := strings.NewReplacer("NAME", name, "MARKS", marks, "MARK", mark, "LEFT", left).Replace(body)
		saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {`+source+`}`)
		checkSummaryCases(t, files, 2)
	}
	t.Run("own record", func(t *testing.T) {
		files := workflowTotalFiles()
		files[summaryRoot+"flows/After.flow-meta.xml"] = head + `<recordUpdates><name>Do</name><label>Do</label><locationX>0</locationX><locationY>0</locationY><inputAssignments><field>Amount__c</field><value><numberValue>10</numberValue></value></inputAssignments><inputReference>$Record</inputReference></recordUpdates>` + start
		check(t, files, "flow", "", "", "0")
	})
	t.Run("created record", func(t *testing.T) {
		files := workflowTotalFiles()
		// The workflow raises the amount, the flow leaves a mark.
		files[summaryRoot+"flows/After.flow-meta.xml"] = head + `<recordCreates><name>Do</name><label>Do</label><locationX>0</locationX><locationY>0</locationY><inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Rb__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>` + strings.Replace(start, "<stringValue>flow<", "<stringValue>wf<", 1)
		saveRepairSource(files, "triggers/RbMark.trigger", "ApexTrigger", `trigger RbMark on Rb__c (before insert) { RpState.log.add('M' + Trigger.size); }`)
		check(t, files, "wf", "M1 ", "M2 ", "1")
	})
	t.Run("process", func(t *testing.T) {
		files := workflowTotalFiles()
		files[summaryRoot+"flows/RmProcess.flow-meta.xml"] = rmProcess("wf")
		check(t, files, "wf", "", "", "0")
	})
}

// The turn of a parent in a pass that is given up judges the final total too: the
// other detail is refused, and this one ends at 1.
func TestParentsSeeTheFinalTotalInAFailedPass(t *testing.T) {
	files := workflowTotalFiles()
	saveRepairSource(files, "triggers/RmRefuse.trigger", "ApexTrigger", `trigger RmRefuse on Rm__c (before insert) {
    for (Rm__c m : Trigger.new) if (m.Name == 'bad') m.addError('refused');
}`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void survivor() {
        Rp__c p = new Rp__c(Name='guard'); insert p;
        List<Database.SaveResult> saved = Database.insert(new List<Rm__c>{ new Rm__c(Name='bad', P__c=p.Id, Amount__c=1), new Rm__c(Name='back', P__c=p.Id, Amount__c=10) }, false);
        System.assertEquals('refused', saved[0].getErrors()[0].getMessage());
        System.assert(saved[1].isSuccess(), '' + saved[1].getErrors());
        System.assertEquals(1, [SELECT Total__c FROM Rp__c].Total__c);
    }
}`)
	checkSummaryCases(t, files, 1)
}

// A process that writes the saved row is a part of the save: the parent has one
// turn (NATIVE workflow_total/org.tsv Vplain at 50.0, 62.0, 67.0 and 68.0). Another
// row that a trigger saves meanwhile gives the parent its own change, and the turn
// of the outer save goes on from there, as in nested_rollup/org.tsv afterInsert1.
func TestParentTurnsOfASaveInsideTheAutomation(t *testing.T) {
	files := workflowTotalFiles()
	path := summaryRoot + "flows/RmProcess.flow-meta.xml"
	files[path] = strings.Replace(rmProcess("raise"), "<field>Note__c</field><value><stringValue>done</stringValue>", "<field>Amount__c</field><value><numberValue>10.0</numberValue>", 1)
	saveRepairSource(files, "classes/RmState.cls", "ApexClass", `public class RmState { public static Boolean add = false; }`)
	saveRepairSource(files, "triggers/RmAdd.trigger", "ApexTrigger", `trigger RmAdd on Rm__c (after update) {
    if (RmState.add && Trigger.new[0].Name == 'wf') { RmState.add = false; insert new Rm__c(Name='plain', P__c=Trigger.new[0].P__c, Amount__c=5); }
}`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static Rp__c p = new Rp__c(Name='p');
    @IsTest static void process() {
        insert p;
        insert new Rm__c(Name='raise', P__c=p.Id, Amount__c=1);
        System.assertEquals('B0>10/10 A0>10/10', RpState.take());
        System.assertEquals(10, [SELECT Total__c FROM Rp__c].Total__c);
    }
    @IsTest static void refire() {
        insert p; RmState.add = true;
        insert new Rm__c(Name='wf', P__c=p.Id, Amount__c=1);
        System.assertEquals('B0>5 A0>5 B5>15 A5>15', RpState.take().replaceAll('/[0-9]+', ''));
        System.assertEquals(15, [SELECT Total__c FROM Rp__c].Total__c);
    }
}`)
	checkSummaryCases(t, files, 2)
}
