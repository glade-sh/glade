package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// workflowTurnFiles has one object with update triggers that log each turn, a
// workflow rule that sets Flag__c and, if asked for, a process that sets
// Score__c, a record-triggered flow that adds a Mark__c, and a roll-up.
func workflowTurnFiles(process, flow, parent bool) map[string]string {
	files := map[string]string{"config/project-scratch-def.json": `{"edition":"Developer"}`}
	object := func(name, sharing string) {
		files[summaryRoot+"objects/"+name+"/"+name+".object-meta.xml"] = `<CustomObject` + summaryNS + `<deploymentStatus>Deployed</deploymentStatus><label>` + name + `</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>` + name + `</pluralLabel><sharingModel>` + sharing + `</sharingModel></CustomObject>`
	}
	object("Mark__c", "ReadWrite")
	object("Head__c", "ReadWrite")
	object("Turn__c", map[bool]string{true: "ControlledByParent", false: "ReadWrite"}[parent])
	summaryField(files, "Turn__c", "Note__c", `<length>40</length><type>Text</type>`)
	summaryField(files, "Turn__c", "Flag__c", `<defaultValue>false</defaultValue><type>Checkbox</type>`)
	summaryField(files, "Turn__c", "Score__c", `<precision>10</precision><scale>0</scale><type>Number</type>`)
	summaryField(files, "Turn__c", "Code__c", `<externalId>true</externalId><length>40</length><type>Text</type><unique>true</unique><caseSensitive>false</caseSensitive>`)
	if parent {
		summaryField(files, "Turn__c", "Head__c", `<referenceTo>Head__c</referenceTo><relationshipLabel>Turns</relationshipLabel><relationshipName>Turns</relationshipName><relationshipOrder>0</relationshipOrder><type>MasterDetail</type>`)
		summaryField(files, "Head__c", "Count__c", `<summaryForeignKey>Turn__c.Head__c</summaryForeignKey><summaryOperation>count</summaryOperation><type>Summary</type>`)
	} else {
		summaryField(files, "Turn__c", "Head__c", `<deleteConstraint>SetNull</deleteConstraint><referenceTo>Head__c</referenceTo><relationshipLabel>Turns</relationshipLabel><relationshipName>Turns</relationshipName><type>Lookup</type>`)
	}
	files[summaryRoot+"workflows/Turn__c.workflow-meta.xml"] = `<Workflow` + summaryNS + `
    <fieldUpdates><fullName>Flag</fullName><field>Flag__c</field><literalValue>1</literalValue><name>Flag</name><operation>Literal</operation></fieldUpdates>
    <rules><fullName>Mark</fullName><actions><name>Flag</name><type>FieldUpdate</type></actions><active>true</active><formula>Note__c = "current"</formula><triggerType>onAllChanges</triggerType></rules>
</Workflow>`
	if process {
		files[summaryRoot+"flows/TurnProcess.flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>49.0</apiVersion><decisions><processMetadataValues><name>index</name><value><numberValue>0.0</numberValue></value></processMetadataValues><name>Choose</name><label>Choose</label><locationX>0</locationX><locationY>0</locationY><defaultConnectorLabel>default</defaultConnectorLabel><rules><name>Rule_1</name><conditionLogic>and</conditionLogic><conditions><leftValueReference>myVariable_current.Note__c</leftValueReference><operator>EqualTo</operator><rightValue><stringValue>current</stringValue></rightValue></conditions><connector><targetReference>Rule_1_A1</targetReference></connector><label>Rule_1</label></rules></decisions><interviewLabel>TurnProcess-1_InterviewLabel</interviewLabel><label>TurnProcess</label><processMetadataValues><name>ObjectType</name><value><stringValue>Turn__c</stringValue></value></processMetadataValues><processMetadataValues><name>ObjectVariable</name><value><elementReference>myVariable_current</elementReference></value></processMetadataValues><processMetadataValues><name>OldObjectVariable</name><value><elementReference>myVariable_old</elementReference></value></processMetadataValues><processMetadataValues><name>TriggerType</name><value><stringValue>onAllChanges</stringValue></value></processMetadataValues><processType>Workflow</processType><recordUpdates><processMetadataValues><name>evaluationType</name><value><stringValue>always</stringValue></value></processMetadataValues><processMetadataValues><name>extraTypeInfo</name></processMetadataValues><processMetadataValues><name>isChildRelationship</name><value><booleanValue>false</booleanValue></value></processMetadataValues><processMetadataValues><name>reference</name><value><stringValue>[Turn__c]</stringValue></value></processMetadataValues><processMetadataValues><name>referenceTargetField</name></processMetadataValues><name>Rule_1_A1</name><label>Rule_1_A1</label><locationX>0</locationX><locationY>0</locationY><filterLogic>and</filterLogic><filters><processMetadataValues><name>implicit</name><value><booleanValue>true</booleanValue></value></processMetadataValues><field>Id</field><operator>EqualTo</operator><value><elementReference>myVariable_current.Id</elementReference></value></filters><inputAssignments><field>Score__c</field><value><numberValue>1.0</numberValue></value></inputAssignments><object>Turn__c</object></recordUpdates><startElementReference>Choose</startElementReference><status>Active</status><variables><name>myVariable_current</name><dataType>SObject</dataType><isCollection>false</isCollection><isInput>true</isInput><isOutput>true</isOutput><objectType>Turn__c</objectType></variables><variables><name>myVariable_old</name><dataType>SObject</dataType><isCollection>false</isCollection><isInput>true</isInput><isOutput>false</isOutput><objectType>Turn__c</objectType></variables></Flow>`
	}
	if flow {
		files[summaryRoot+"flows/TurnMark.flow-meta.xml"] = `<Flow` + summaryNS + `
    <apiVersion>62.0</apiVersion><label>TurnMark</label><processType>AutoLaunchedFlow</processType>
    <recordCreates><name>Log</name><label>Log</label><inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Mark__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>
    <start><connector><targetReference>Log</targetReference></connector><filterLogic>and</filterLogic><filters><field>Note__c</field><operator>EqualTo</operator><value><stringValue>current</stringValue></value></filters>
    <object>Turn__c</object><recordTriggerType>CreateAndUpdate</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status>
</Flow>`
	}
	saveRepairSource(files, "classes/Turns.cls", "ApexClass", `public class Turns {
    public static Boolean active = false;
    public static String veto = '';
    public static List<String> log = new List<String>();
    static String show(Turn__c t) { return t.Note__c + '/' + t.Flag__c + '/' + (t.Score__c == null ? 'null' : '1'); }
    public static void run(Boolean before, List<Turn__c> rows, Map<Id, Turn__c> old) {
        if (!active) return;
        String line = (before ? 'B' : 'A') + rows.size();
        for (Turn__c t : rows) {
            line += ' ' + t.Name + ':' + show(old.get(t.Id)) + '>' + show(t);
            if (t.Name == 'bad' && t.Flag__c && t.Score__c == null && veto == (before ? 'before' : 'after')) t.addError('veto refire');
        }
        log.add(line);
    }
}`)
	saveRepairSource(files, "triggers/TurnRun.trigger", "ApexTrigger", `trigger TurnRun on Turn__c (before update, after update) { Turns.run(Trigger.isBefore, Trigger.new, Trigger.oldMap); }`)
	return files
}

// NATIVE workflow_process_flow_turns/org.tsv refire0 to refire3, @IsTest at 50.0,
// 62.0, 67.0 and 68.0: every turn, with the marker of the flow as F.
func TestWorkflowRefusalTurns(t *testing.T) {
	const (
		first   = "older/false/null>current/false/null"
		flagged = "older/false/null>current/true/null"
		seed    = " good:seed/false/null>current/false/null"
		good    = " good:seed/false/null>current/true/null"
		scored  = " good:current/true/null>current/true/1"
	)
	again := []string{"B1" + good, "A1" + good, "B1" + scored, "A1" + scored}
	again = append(again, "F1")
	retry := append([]string{"B1" + seed, "A1" + seed}, again...)
	one := []string{"B1 bad:" + first, "A1 bad:" + first, "B1 bad:" + flagged}
	two := []string{"B2 bad:" + first + seed, "A2 bad:" + first + seed, "B2 bad:" + flagged + good}
	pass := append(append(append([]string{}, two...), "A1"+good), again...)
	var methods strings.Builder
	for i, want := range [][]string{one, one, append(append([]string{}, pass...), retry...), pass} {
		fmt.Fprintf(&methods, "    @IsTest static void refire%d() { check('before', %t, %t, '%s'); }\n", i, i >= 2, i%2 == 1, strings.Join(want, "|"))
	}
	files := workflowTurnFiles(true, true, false)
	saveRepairSource(files, "classes/TurnTest.cls", "ApexClass", `@IsTest private class TurnTest {
    static void check(String veto, Boolean pair, Boolean atomic, String want) {
        Turn__c bad = new Turn__c(Name='bad', Note__c='seed'), good = new Turn__c(Name='good', Note__c='seed');
        List<Turn__c> rows = pair ? new List<Turn__c>{ bad, good } : new List<Turn__c>{ bad };
        insert rows;
        bad.Note__c = 'older'; update bad;
        Turns.active = true; Turns.veto = veto;
        for (Turn__c t : rows) t.Note__c = 'current';
        String got = '';
        try {
            for (Database.SaveResult r : Database.update(rows, atomic)) got += r.isSuccess() ? '+' : '[' + r.getErrors()[0].getStatusCode().name() + ' ' + r.getErrors()[0].getMessage() + ' ' + r.getErrors().size() + ']';
        } catch (DmlException e) { got = 'caught ' + e.getNumDml() + ' ' + e.getDmlIndex(0) + ' ' + e.getDmlType(0).name() + ' ' + e.getDmlMessage(0); }
        Turns.active = false;
        System.assertEquals(want, String.join(Turns.log, '|'));
        System.assertEquals(atomic ? 'caught 1 0 FIELD_CUSTOM_VALIDATION_EXCEPTION veto refire' : '[FIELD_CUSTOM_VALIDATION_EXCEPTION veto refire 1]' + (pair ? '+' : ''), got);
        bad = [SELECT Note__c, Flag__c, Score__c FROM Turn__c WHERE Name='bad'];
        System.assertEquals('older/false/null', bad.Note__c + '/' + bad.Flag__c + '/' + bad.Score__c);
        if (pair) {
            good = [SELECT Note__c, Flag__c FROM Turn__c WHERE Name='good'];
            System.assertEquals(atomic ? 'seed/false' : 'current/true', good.Note__c + '/' + good.Flag__c);
        }
        System.assertEquals(pair && !atomic ? 1 : 0, [SELECT COUNT() FROM Mark__c]);
    }
`+methods.String()+`}`)
	saveRepairSource(files, "triggers/MarkRun.trigger", "ApexTrigger", `trigger MarkRun on Mark__c (before insert) { if (Turns.active) Turns.log.add('F' + Trigger.size); }`)
	checkSummaryCases(t, files, 4)
}

// Each way to a workflow save gives the same refusal: beside parents with
// roll-ups, for a whole batch, and row by row beside record-triggered flows.
func TestWorkflowRefusalKeepsNoRecord(t *testing.T) {
	const body = `
    static Head__c head;
    static List<Turn__c> rows(Integer size) {
        if (head == null) { head = new Head__c(Name='h'); insert head; }
        List<Turn__c> rows = new List<Turn__c>();
        for (Integer i = 0; i < size; i++) rows.add(new Turn__c(Name=i == size - 1 ? 'bad' : 'good', Head__c=head.Id, Code__c='c' + i));
        return rows;
    }
    static void save(String op, List<Turn__c> rows, Boolean atomic, String veto) {
        if (op != 'insert') insert rows;
        for (Turn__c t : rows) t.Note__c = 'current';
        Turns.active = true; Turns.veto = veto;
        String got = '';
        String how = op + ' ' + rows.size() + ' ' + atomic + ' ' + veto;
        try {
            if (op == 'upsert') { for (Database.UpsertResult r : Database.upsert(rows, atomic)) got += r.isSuccess() ? '+' : r.getErrors()[0].getMessage(); }
            else { List<Database.SaveResult> saved = op == 'insert' ? Database.insert(rows, atomic) : Database.update(rows, atomic); for (Database.SaveResult r : saved) got += r.isSuccess() ? '+' : r.getErrors()[0].getMessage(); }
        } catch (DmlException e) { got = e.getDmlIndex(0) + ' ' + e.getDmlMessage(0); }
        Turns.active = false;
        Integer last = rows.size() - 1;
        System.assertEquals(atomic ? last + ' veto refire' : '+'.repeat(last) + 'veto refire', got, how);
        System.assertEquals(0, [SELECT COUNT() FROM Turn__c WHERE Name='bad' AND Note__c='current'], how);
        System.assertEquals(op == 'insert' ? 0 : 1, [SELECT COUNT() FROM Turn__c WHERE Name='bad'], how);
        System.assertEquals(atomic ? 0 : last, [SELECT COUNT() FROM Turn__c WHERE Note__c='current' AND Flag__c=true], how);
        if (op == 'insert') System.assertEquals(null, rows[last].Id, how);
    }
    @IsTest static void inserts() { for (Integer n : new List<Integer>{ 1, 3 }) for (Boolean a : new List<Boolean>{ true, false }) for (String v : new List<String>{ 'before', 'after' }) { save('insert', rows(n), a, v); delete [SELECT Id FROM Turn__c]; } }
    @IsTest static void updates() { for (Integer n : new List<Integer>{ 1, 3 }) for (Boolean a : new List<Boolean>{ true, false }) for (String v : new List<String>{ 'before', 'after' }) { save('update', rows(n), a, v); delete [SELECT Id FROM Turn__c]; } }
    @IsTest static void upserts() { for (Integer n : new List<Integer>{ 1, 3 }) for (Boolean a : new List<Boolean>{ true, false }) for (String v : new List<String>{ 'before', 'after' }) { save('upsert', rows(n), a, v); delete [SELECT Id FROM Turn__c]; } }
    @IsTest static void lateChunk() { save('update', rows(LATE), false, 'before'); }
`
	for name, files := range map[string]map[string]string{
		"batch":  workflowTurnFiles(false, false, false),
		"parent": workflowTurnFiles(false, false, true),
		"flow":   workflowTurnFiles(false, true, false),
	} {
		late := "401"
		if name == "flow" {
			// Workflow and flows take turns row by row here (KNOWN-ISSUES), with
			// one insert of the flow for each row.
			late = "70"
		}
		t.Run(name, func(t *testing.T) {
			saveRepairSource(files, "classes/TurnTest.cls", "ApexClass", `@IsTest private class TurnTest {`+strings.Replace(body, "LATE", late, 1)+`}`)
			checkSummaryCases(t, files, 4)
		})
	}
	t.Run("before API 50", func(t *testing.T) {
		// addError in the after trigger was dropped by v0.5.4.
		files := workflowTurnFiles(false, false, false)
		saveRepairSource(files, "classes/TurnTest.cls", "ApexClass", `@IsTest private class TurnTest {
    @IsTest static void kept() {
        Turns.active = true; Turns.veto = 'after';
        insert new List<Turn__c>{ new Turn__c(Name='bad', Note__c='current'), new Turn__c(Name='good', Note__c='current') };
        System.assertEquals(2, [SELECT COUNT() FROM Turn__c WHERE Flag__c=true]);
    }
}`)
		meta := summaryRoot + "classes/TurnTest.cls-meta.xml"
		files[meta] = strings.Replace(files[meta], "62.0", "49.0", 1)
		checkSummaryCases(t, files, 1)
	})
}

// NATIVE ancestor_workflow_score/org.tsv quiet1 rows, @IsTest at 50.0, 62.0, 67.0
// and 68.0: a workflow that writes the value a record already has starts no
// triggers, for one row as for a list.
func TestWorkflowSameValueStartsNoTriggers(t *testing.T) {
	files := workflowTurnFiles(false, false, false)
	saveRepairSource(files, "classes/TurnTest.cls", "ApexClass", `@IsTest private class TurnTest {
    static void check(Integer size) {
        List<Turn__c> rows = new List<Turn__c>();
        for (Integer i = 0; i < size; i++) rows.add(new Turn__c(Name='bad', Note__c='current', Flag__c=true));
        Turns.active = true; Turns.veto = 'before';
        insert rows;
        System.assertEquals('', String.join(Turns.log, '|'));
        System.assertEquals(size, [SELECT COUNT() FROM Turn__c]);
    }
    @IsTest static void one() { check(1); }
    @IsTest static void two() { check(2); }
}`)
	checkSummaryCases(t, files, 2)
}

// ancestor_workflow_score/org.tsv refire1 rows at 50.0, 62.0, 67.0 and 68.0: a
// parent refused in its own workflow save refuses the detail that moved its
// total, with the parent's error.
func TestWorkflowRefusalOfAParent(t *testing.T) {
	files := saveRepairFiles()
	files[summaryRoot+"workflows/Rp__c.workflow-meta.xml"] = `<Workflow` + summaryNS + `
    <fieldUpdates><fullName>Seen</fullName><field>Seen__c</field><literalValue>5</literalValue><name>Seen</name><operation>Literal</operation></fieldUpdates>
    <rules><fullName>Mark</fullName><actions><name>Seen</name><type>FieldUpdate</type></actions><active>true</active><formula>Total__c &gt; 0</formula><triggerType>onAllChanges</triggerType></rules>
</Workflow>`
	saveRepairSource(files, "triggers/RpVeto.trigger", "ApexTrigger", `trigger RpVeto on Rp__c (before update) {
    for (Rp__c p : Trigger.new) if (p.Seen__c == 5 && p.Name == 'veto') p.addError('refire refused');
}`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void refused() {
        Rp__c p = new Rp__c(Name='veto'), other = new Rp__c(Name='other'); insert new List<Rp__c>{ p, other };
        List<Rm__c> rows = new List<Rm__c>{ new Rm__c(Name='a', P__c=p.Id, Amount__c=1), new Rm__c(Name='b', P__c=other.Id, Amount__c=1) };
        List<Database.SaveResult> saved = Database.insert(rows, false);
        System.assertEquals(false, saved[0].isSuccess());
        System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, saved[0].getErrors()[0].getStatusCode());
        System.assertEquals('refire refused', saved[0].getErrors()[0].getMessage());
        System.assert(saved[1].isSuccess());
        try { insert new Rm__c(Name='c', P__c=p.Id, Amount__c=1); System.assert(false, 'saved'); }
        catch (DmlException e) { System.assertEquals('refire refused', e.getDmlMessage(0)); }
        p = [SELECT Count__c, Total__c, Seen__c FROM Rp__c WHERE Id=:p.Id];
        System.assertEquals(0, p.Count__c); System.assertEquals(0, p.Total__c); System.assertEquals(null, p.Seen__c);
        System.assertEquals(1, [SELECT COUNT() FROM Rm__c]);
    }
}`)
	checkSummaryCases(t, files, 1)
}

// refusalTrigger replaces the trigger of workflowTurnFiles.
func refusalTrigger(files map[string]string, body string) {
	saveRepairSource(files, "triggers/TurnRun.trigger", "ApexTrigger", `trigger TurnRun on Turn__c (before update) {
    if (!Turns.active) return;
`+body+`
}`)
}

// Three rows, one refused: the others do not find what the workflow wrote to it,
// and the flow of the two rows makes one insert in both passes, as in
// workflow_process_flow_turns/org.tsv refire2 for one row.
func TestWorkflowRefusalHidesTheRefusedRow(t *testing.T) {
	files := workflowTurnFiles(true, true, false)
	refusalTrigger(files, `    Boolean refused = false;
    for (Turn__c t : Trigger.new) if (t.Flag__c && t.Name == 'bad') { t.addError('veto refire'); refused = true; }
    if (!refused && Trigger.new[0].Flag__c) Turns.log.add('flags ' + [SELECT COUNT() FROM Turn__c WHERE Name='bad' AND Flag__c=true]);`)
	saveRepairSource(files, "triggers/MarkRun.trigger", "ApexTrigger", `trigger MarkRun on Mark__c (before insert) { if (Turns.active) Turns.log.add('F' + Trigger.size); }`)
	saveRepairSource(files, "classes/TurnTest.cls", "ApexClass", `@IsTest private class TurnTest {
    static void check(Boolean atomic, String want) {
        List<Turn__c> rows = new List<Turn__c>{ new Turn__c(Name='bad'), new Turn__c(Name='one'), new Turn__c(Name='two') }; insert rows;
        for (Turn__c t : rows) t.Note__c = 'current';
        Turns.active = true;
        try { List<Database.SaveResult> saved = Database.update(rows, atomic); System.assert(!saved[0].isSuccess() && saved[1].isSuccess() && saved[2].isSuccess()); }
        catch (DmlException e) { System.assert(atomic); System.assertEquals('veto refire', e.getDmlMessage(0)); }
        System.assertEquals(want, String.join(Turns.log, ' '));
        System.assertEquals(atomic ? 0 : 2, [SELECT COUNT() FROM Mark__c]);
    }
    @IsTest static void partial() { check(false, 'flags 0 flags 0 F2 flags 0 flags 0 F2'); }
    @IsTest static void atomic() { check(true, 'flags 0 flags 0 F2'); }
}`)
	checkSummaryCases(t, files, 2)
}

// 1 and 1.00 are the same number, for one row as for a list.
func TestWorkflowSameNumberStartsNoTriggers(t *testing.T) {
	files := workflowTurnFiles(false, false, false)
	path := summaryRoot + "workflows/Turn__c.workflow-meta.xml"
	files[path] = strings.NewReplacer("<field>Flag__c</field><literalValue>1</literalValue>", "<field>Score__c</field><literalValue>1.00</literalValue>").Replace(files[path])
	refusalTrigger(files, `    Trigger.new[0].addError('ran');`)
	saveRepairSource(files, "classes/TurnTest.cls", "ApexClass", `@IsTest private class TurnTest {
    static void check(Integer size) {
        List<Turn__c> rows = new List<Turn__c>();
        for (Integer i = 0; i < size; i++) rows.add(new Turn__c(Name='a', Note__c='current', Score__c=1));
        Turns.active = true; insert rows;
        System.assertEquals(size, [SELECT COUNT() FROM Turn__c WHERE Score__c=1]);
    }
    @IsTest static void one() { check(1); }
    @IsTest static void two() { check(2); }
}`)
	checkSummaryCases(t, files, 2)
}
