package apextest

import (
	"strings"
	"testing"
)

// createRoundFiles has a source object, a log that flows create, and a trigger
// on the log that queries and refuses the first record of a source named bad.
func createRoundFiles() map[string]string {
	files := saveRepairFiles()
	for _, name := range []string{"Src__c", "Lg__c"} {
		files[summaryRoot+"objects/"+name+"/"+name+".object-meta.xml"] = strings.ReplaceAll(files[summaryRoot+"objects/Rb__c/Rb__c.object-meta.xml"], "Rb__c", name)
	}
	for _, field := range []string{"Kind__c", "Ref__c", "Src__c"} {
		summaryField(files, "Lg__c", field, `<length>80</length><type>Text</type>`)
	}
	summaryField(files, "Src__c", "Parent__c", `<deleteConstraint>SetNull</deleteConstraint><referenceTo>Rp__c</referenceTo><relationshipLabel>Sources</relationshipLabel><relationshipName>Sources</relationshipName><type>Lookup</type>`)
	summaryField(files, "Src__c", "Note__c", `<length>80</length><type>Text</type>`)
	summaryField(files, "Rp__c", "Note__c", `<length>80</length><type>Text</type>`)
	saveRepairSource(files, "triggers/LgSeen.trigger", "ApexTrigger", `trigger LgSeen on Lg__c (before insert) {
    Integer n = [SELECT COUNT() FROM Rb__c];
    for (Lg__c r : Trigger.new) if (r.Kind__c == 'one' && r.Name.startsWith('bad')) r.addError('refused');
}`)
	return files
}

func createRoundElement(tag, name, next, body string) string {
	if next != "" {
		next = `<connector><targetReference>` + next + `</targetReference></connector>`
	}
	return `<` + tag + `><name>` + name + `</name><label>` + name + `</label>` + flowAt + next + body + `</` + tag + `>`
}

func createRoundLog(name, next, kind, extra string) string {
	return createRoundElement("recordCreates", name, next, extra+`<inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><inputAssignments><field>Kind__c</field><value><stringValue>`+kind+`</stringValue></value></inputAssignments><inputAssignments><field>Src__c</field><value><elementReference>$Record.Id</elementReference></value></inputAssignments><object>Lg__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`)
}

func createRoundRef(source string) string {
	return `<inputAssignments><field>Ref__c</field><value><elementReference>` + source + `</elementReference></value></inputAssignments>`
}

const createRoundRun = `@IsTest private class RpTest {
    static List<Database.SaveResult> save(Integer n, Integer statements) {
        List<Src__c> rows = new List<Src__c>();
        for (Integer i = 0; i < n; i++) rows.add(new Src__c(Name=(i == n / 2 ? 'bad' : 'n') + i));
        Integer s = Limits.getDmlStatements(), q = Limits.getQueries();
        List<Database.SaveResult> results = Database.insert(rows, false);
        System.assertEquals(statements, Limits.getDmlStatements() - s);
        System.assert(Limits.getQueries() - q <= 8, 'queries ' + (Limits.getQueries() - q));
        return results;
    }
    static Integer count(String kind) { return [SELECT COUNT() FROM Lg__c WHERE Kind__c=:kind]; }
    static void linked(String kind, Integer n) {
        Map<Id, Lg__c> all = new Map<Id, Lg__c>([SELECT Name, Kind__c, Ref__c, Src__c FROM Lg__c]);
        Integer seen = 0;
        for (Lg__c r : all.values()) if (r.Kind__c == kind) {
            System.assertEquals('one', all.get((Id) r.Ref__c).Kind__c);
            System.assertEquals(r.Src__c, all.get((Id) r.Ref__c).Src__c);
            seen++;
        }
        System.assertEquals(n, seen);
    }
`

// Each interview gets the result of its own row: the created Id, or the fault
// that its fault path handles. The refused record leaves the others saved.
// NATIVE flow_fault_chunks/org.tsv runflow200t0, runflow200t4 istest 50.0 62.0
// 67.0 68.0 show the statements and results of one element with a fault path.
func TestFlowCreateRoundsKeepInterviewsApart(t *testing.T) {
	fault := `<faultConnector><targetReference>Second</targetReference></faultConnector>`
	find := createRoundElement("recordLookups", "Find", "Second", `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><elementReference>$Record.Name</elementReference></value></filters><getFirstRecordOnly>true</getFirstRecordOnly><object>Lg__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`)
	record := `<variables><name>made</name><dataType>SObject</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput><objectType>Lg__c</objectType></variables>` +
		createRoundElement("assignments", "Fill", "First", `<assignmentItems><assignToReference>made.Name</assignToReference><operator>Assign</operator><value><elementReference>$Record.Name</elementReference></value></assignmentItems><assignmentItems><assignToReference>made.Kind__c</assignToReference><operator>Assign</operator><value><stringValue>one</stringValue></value></assignmentItems><assignmentItems><assignToReference>made.Src__c</assignToReference><operator>Assign</operator><value><elementReference>$Record.Id</elementReference></value></assignmentItems>`) +
		createRoundElement("recordCreates", "First", "Second", `<inputReference>made</inputReference>`)
	for name, tc := range map[string]struct{ first, body, checks string }{
		// A refused row fails its own source, the others pass both elements.
		"id":     {"First", createRoundLog("First", "Second", "one", "") + createRoundLog("Second", "", "two", createRoundRef("First")), "refused"},
		"get":    {"First", createRoundLog("First", "Find", "one", "") + find + createRoundLog("Second", "", "two", createRoundRef("Find.Id")), "refused"},
		"record": {"Fill", record + createRoundLog("Second", "", "two", createRoundRef("made.Id")), "refused"},
		// The fault path takes the refused row only.
		"fault": {"First", createRoundLog("First", "", "one", fault) + createRoundLog("Second", "", "two", ""), "handled"},
	} {
		t.Run(name, func(t *testing.T) {
			files := createRoundFiles()
			orderedFlow(files, "Make", "Src__c", "RecordAfterSave", tc.first, tc.body, 1)
			saveRepairSource(files, "classes/RpTest.cls", "ApexClass", createRoundRun+`
    static void refused(Integer n) {
        List<Database.SaveResult> results = save(n, 3);
        for (Integer i = 0; i < n; i++) {
            System.assertEquals(i != n / 2, results[i].isSuccess());
            if (i == n / 2) System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, results[i].getErrors()[0].getStatusCode());
        }
        System.assertEquals(n - 1, count('one')); linked('two', n - 1);
    }
    static void handled(Integer n) {
        for (Database.SaveResult r : save(n, 3)) System.assert(r.isSuccess());
        System.assertEquals(n - 1, count('one')); System.assertEquals(1, count('two'));
        System.assert([SELECT Name FROM Lg__c WHERE Kind__c='two'].Name.startsWith('bad'));
    }
    @IsTest static void few() { `+tc.checks+`(3); }
    @IsTest static void many() { `+tc.checks+`(200); }
}`)
			checkSummaryCases(t, files, 2)
		})
	}
}

// Get Records runs for all interviews before the creates that follow it, as
// the counter rows show for an update (NATIVE flow_parent_counter/org.tsv:2-5
// istest 50.0 62.0 67.0 68.0). A later save sees the creates of the earlier one.
// Uncaptured for creates. Apex saved before API 50 keeps the answer of v0.5.4.
func TestFlowGetRunsBeforeTheCreatesOfTheSave(t *testing.T) {
	files := createRoundFiles()
	orderedFlow(files, "Make", "Src__c", "RecordAfterSave", "Find", createRoundElement("recordLookups", "Find", "Second", `<filterLogic>and</filterLogic><filters><field>Kind__c</field><operator>EqualTo</operator><value><stringValue>two</stringValue></value></filters><getFirstRecordOnly>true</getFirstRecordOnly><object>Lg__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`)+createRoundLog("Second", "", "two", createRoundRef("Find.Name")), 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void together() {
        Integer s = Limits.getDmlStatements();
        insert new List<Src__c>{ new Src__c(Name='a'), new Src__c(Name='b'), new Src__c(Name='c') };
        System.assertEquals(2, Limits.getDmlStatements() - s);
        for (Lg__c r : [SELECT Ref__c FROM Lg__c]) System.assertEquals(null, r.Ref__c);
        insert new List<Src__c>{ new Src__c(Name='d'), new Src__c(Name='e') };
        for (Lg__c r : [SELECT Ref__c FROM Lg__c WHERE Name IN ('d', 'e')]) System.assertNotEquals(null, r.Ref__c);
    }
}`)
	saveRepairSource(files, "classes/OldTest.cls", "ApexClass", `@IsTest private class OldTest {
    @IsTest static void inTurn() {
        insert new List<Src__c>{ new Src__c(Name='a'), new Src__c(Name='b'), new Src__c(Name='c') };
        System.assertEquals(null, [SELECT Ref__c FROM Lg__c WHERE Name='a'].Ref__c);
        for (Lg__c r : [SELECT Ref__c FROM Lg__c WHERE Name IN ('b', 'c')]) System.assertNotEquals(null, r.Ref__c);
    }
}`)
	meta := summaryRoot + "classes/OldTest.cls-meta.xml"
	files[meta] = strings.Replace(files[meta], "62.0", "48.0", 1)
	checkSummaryCases(t, files, 2)
}

// An Apex action whose failure sends all interviews down a fault path that
// creates a record: one call, one insert, also in an atomic save.
func TestFlowActionFaultCreatesSaveOnce(t *testing.T) {
	files := createRoundFiles()
	orderedFlow(files, "Make", "Src__c", "RecordAfterSave", "Act", createRoundElement("actionCalls", "Act", "", `<faultConnector><targetReference>Second</targetReference></faultConnector><actionName>RpFail</actionName><actionType>apex</actionType><flowTransactionModel>CurrentTransaction</flowTransactionModel><inputParameters><name>names</name><value><elementReference>$Record.Name</elementReference></value></inputParameters>`)+createRoundLog("Second", "", "two", ""), 1)
	saveRepairSource(files, "classes/RpFail.cls", "ApexClass", `public class RpFail { public class FailException extends Exception {} @InvocableMethod public static void act(List<String> names) { throw new FailException('stop'); } }`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void run(Boolean atomic) {
        List<Src__c> rows = new List<Src__c>();
        for (Integer i = 0; i < 200; i++) rows.add(new Src__c(Name='n' + i));
        Integer s = Limits.getDmlStatements();
        for (Database.SaveResult r : Database.insert(rows, atomic)) System.assert(r.isSuccess());
        System.assertEquals(2, Limits.getDmlStatements() - s);
        System.assertEquals(200, [SELECT COUNT() FROM Lg__c WHERE Kind__c='two']);
    }
    @IsTest static void atomic() { run(true); }
    @IsTest static void partial() { run(false); }
}`)
	checkSummaryCases(t, files, 2)
}

// Many refused rows of one delete, whose flows start a trigger with a query, are
// charged as one run. Each keeps its own error, and nothing of its flows.
func TestRefusedDeletesShareTheirFlowCharges(t *testing.T) {
	files := createRoundFiles()
	summaryField(files, "Rb__c", "Src__c", `<deleteConstraint>Restrict</deleteConstraint><referenceTo>Src__c</referenceTo><relationshipLabel>Blocks</relationshipLabel><relationshipName>SrcBlocks</relationshipName><type>Lookup</type>`)
	orderedFlow(files, "Make", "Src__c", "RecordBeforeDelete", "Second", createRoundLog("Second", "", "two", ""), 1)
	orderedFlow(files, "Stop", "Src__c", "RecordBeforeDelete", "Refuse", `<customErrors><name>Refuse</name><label>Refuse</label>`+flowAt+`<customErrorMessages><errorMessage>stop</errorMessage><isFieldError>false</isFieldError></customErrorMessages></customErrors>`, 2)
	path := summaryRoot + "flows/Stop.flow-meta.xml"
	files[path] = strings.Replace(files[path], `<object>Src__c</object>`, `<filterLogic>and</filterLogic><filters><field>Note__c</field><operator>EqualTo</operator><value><stringValue>stop</stringValue></value></filters><object>Src__c</object>`, 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void run(Integer stopped, Integer locked) {
        List<Src__c> rows = new List<Src__c>(); List<Rb__c> locks = new List<Rb__c>();
        for (Integer i = 0; i < 200; i++) rows.add(new Src__c(Name='n' + i, Note__c=i < stopped ? 'stop' : null));
        insert rows;
        for (Integer i = stopped; i < stopped + locked; i++) locks.add(new Rb__c(Name='lock', Src__c=rows[i].Id));
        insert locks;
        Test.startTest();
        Integer q = Limits.getQueries(), s = Limits.getDmlStatements();
        List<Database.DeleteResult> results = Database.delete(rows, false);
        System.assert(Limits.getQueries() - q <= 2, 'queries ' + (Limits.getQueries() - q));
        System.assert(Limits.getDmlStatements() - s <= 3, 'statements ' + (Limits.getDmlStatements() - s));
        Test.stopTest();
        for (Integer i = 0; i < 200; i++) {
            System.assertEquals(i >= stopped + locked, results[i].isSuccess());
            if (i < stopped) System.assertEquals('stop', results[i].getErrors()[0].getMessage());
            else if (i < stopped + locked) System.assertEquals(StatusCode.DELETE_FAILED, results[i].getErrors()[0].getStatusCode());
        }
        System.assertEquals(200 - stopped - locked, [SELECT COUNT() FROM Lg__c]);
        System.assertEquals(stopped + locked, [SELECT COUNT() FROM Src__c]);
    }
    @IsTest static void none() { run(0, 0); }
    @IsTest static void stopped() { run(150, 0); }
    @IsTest static void locked() { run(0, 150); }
    @IsTest static void both() { run(70, 80); }
    @IsTest static void all() { run(200, 0); }
}`)
	checkSummaryCases(t, files, 5)
}

// An upsert saves its new and its stored rows apart, each with its own flows
// (NATIVE upsert_order/org.tsv flowAfter istest 50.0 62.0 67.0 68.0: three
// statements for one row of each kind). Interviews that give one parent different
// values share one statement of at most twelve parts, for each kind apart (NATIVE
// refused_pass_upsert/org.tsv three and fifty, the same versions).
func TestUpsertFlowChargesEachKindAndValue(t *testing.T) {
	files := createRoundFiles()
	orderedFlow(files, "Touch", "Src__c", "RecordAfterSave", "Upd", createRoundElement("recordUpdates", "Upd", "", `<filterLogic>and</filterLogic><filters><field>Id</field><operator>EqualTo</operator><value><elementReference>$Record.Parent__c</elementReference></value></filters><inputAssignments><field>Note__c</field><value><elementReference>$Record.Note__c</elementReference></value></inputAssignments><object>Rp__c</object>`), 1)
	path := summaryRoot + "flows/Touch.flow-meta.xml"
	files[path] = strings.Replace(files[path], "<recordTriggerType>Create<", "<recordTriggerType>CreateAndUpdate<", 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void run(Integer n, Integer values, Integer expected) {
        List<Rp__c> parents = new List<Rp__c>{ new Rp__c(Name='new'), new Rp__c(Name='old') }; insert parents;
        List<Src__c> rows = new List<Src__c>(), old = new List<Src__c>();
        for (Integer i = 0; i < n / 2; i++) old.add(new Src__c(Name='o' + i));
        insert old;
        for (Integer i = 0; i < n / 2; i++) {
            String note = 'v' + Math.mod(i, values);
            old[i].Parent__c = parents[1].Id; old[i].Note__c = note; rows.add(old[i]);
            rows.add(new Src__c(Name='n' + i, Parent__c=parents[0].Id, Note__c=note));
        }
        Integer s = Limits.getDmlStatements();
        upsert rows;
        System.assertEquals(expected, Limits.getDmlStatements() - s);
        for (Rp__c p : [SELECT Note__c FROM Rp__c]) System.assertEquals('v' + (values - 1), p.Note__c);
    }
    @IsTest static void pair() { run(2, 1, 3); }
    @IsTest static void equal() { run(200, 1, 3); }
    @IsTest static void three() { run(200, 3, 3); }
    @IsTest static void twelve() { run(100, 12, 3); }
    @IsTest static void each() {
        try { run(100, 50, 3); System.assert(false, 'saved'); } catch (DmlException e) {
            System.assertEquals(76, e.getNumDml());
            System.assertEquals(StatusCode.DUPLICATE_VALUE, e.getDmlType(0));
        }
    }
}`)
	checkSummaryCases(t, files, 5)
}

// All rows that one insert refuses fail before the partial save runs again, so
// three refused sources of four do not use up its two retries. Two refused rows
// of one insert are uncaptured; flow_fault_chunks/org.tsv runraised2t2 names both
// rows that a trigger exception refused.
func TestFlowCreateRefusalsFailTogether(t *testing.T) {
	for name, body := range map[string]string{
		"end":    createRoundLog("First", "", "one", ""),
		"id":     createRoundLog("First", "Second", "one", "") + createRoundLog("Second", "", "two", createRoundRef("First")),
		"before": createRoundLog("First", "Find", "one", "") + createRoundElement("recordLookups", "Find", "", `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><elementReference>$Record.Name</elementReference></value></filters><getFirstRecordOnly>true</getFirstRecordOnly><object>Lg__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`),
	} {
		t.Run(name, func(t *testing.T) {
			files := createRoundFiles()
			orderedFlow(files, "Make", "Src__c", "RecordAfterSave", "First", body, 1)
			saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static List<Src__c> rows() { return new List<Src__c>{ new Src__c(Name='bad1'), new Src__c(Name='bad2'), new Src__c(Name='bad3'), new Src__c(Name='good') }; }
    @IsTest static void partial() {
        List<Database.SaveResult> results = Database.insert(rows(), false);
        for (Integer i = 0; i < 4; i++) System.assertEquals(i == 3, results[i].isSuccess(), i + ' ' + results[i]);
        for (Integer i = 0; i < 3; i++) System.assert(results[i].getErrors()[0].getMessage().contains('refused'), results[i].getErrors()[0].getMessage());
        System.assertEquals(1, [SELECT COUNT() FROM Src__c]); System.assertEquals(1, [SELECT COUNT() FROM Lg__c WHERE Kind__c='one']);
    }
    @IsTest static void atomic() {
        try { insert rows(); System.assert(false); } catch (DmlException e) { System.assertEquals(0, e.getDmlIndex(0)); System.assert(e.getMessage().contains('refused')); }
        System.assertEquals(0, [SELECT COUNT() FROM Src__c]);
    }
}`)
			checkSummaryCases(t, files, 2)
		})
	}
}

// The creates of one interview save in the order of its elements, also if a
// later element saves them together: a trigger on the second object sees the
// first create and not the third.
func TestFlowCreateRoundsKeepElementOrder(t *testing.T) {
	files := createRoundFiles()
	summaryField(files, "Rb__c", "Note__c", `<length>40</length><type>Text</type>`)
	saveRepairSource(files, "triggers/RbSeen.trigger", "ApexTrigger", `trigger RbSeen on Rb__c (before insert) { String seen = String.valueOf([SELECT COUNT() FROM Lg__c]); for (Rb__c r : Trigger.new) r.Note__c = seen; }`)
	orderedFlow(files, "Make", "Src__c", "RecordAfterSave", "First", createRoundLog("First", "Other", "two", "")+
		createRoundElement("recordCreates", "Other", "Third", `<inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Rb__c</object>`)+
		createRoundLog("Third", "Find", "two", "")+
		createRoundElement("recordLookups", "Find", "", `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><elementReference>$Record.Name</elementReference></value></filters><getFirstRecordOnly>true</getFirstRecordOnly><object>Lg__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`), 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void run(Integer n) {
        List<Src__c> rows = new List<Src__c>(); for (Integer i = 0; i < n; i++) rows.add(new Src__c(Name='n' + i));
        Integer s = Limits.getDmlStatements(); insert rows; System.assertEquals(4, Limits.getDmlStatements() - s);
        for (Rb__c r : [SELECT Note__c FROM Rb__c]) System.assertEquals(String.valueOf(n), r.Note__c);
        System.assertEquals(2 * n, [SELECT COUNT() FROM Lg__c]);
    }
    @IsTest static void one() { run(1); }
    @IsTest static void three() { run(3); }
}`)
	checkSummaryCases(t, files, 2)
}

// A subflow's create gives its Id to the subflow, also if the calling flow has a
// create of the same name whose Id nothing reads.
func TestSubflowCreateOfTheSameNameKeepsItsId(t *testing.T) {
	files := createRoundFiles()
	orderedFlow(files, "Make", "Src__c", "RecordAfterSave", "First", createRoundLog("First", "Sub", "outer", "")+createRoundElement("subflows", "Sub", "", `<flowName>Inner</flowName>`), 1)
	literal := func(name, next, kind, extra string) string {
		return createRoundElement("recordCreates", name, next, extra+`<inputAssignments><field>Name</field><value><stringValue>inner</stringValue></value></inputAssignments><inputAssignments><field>Kind__c</field><value><stringValue>`+kind+`</stringValue></value></inputAssignments><object>Lg__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`)
	}
	files[summaryRoot+"flows/Inner.flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><label>Inner</label><processType>AutoLaunchedFlow</processType>` + literal("First", "Second", "one", "") + literal("Second", "", "two", createRoundRef("First")) + `<start>` + flowAt + `<connector><targetReference>First</targetReference></connector></start><status>Active</status></Flow>`
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void run(Integer n) {
        List<Src__c> rows = new List<Src__c>(); for (Integer i = 0; i < n; i++) rows.add(new Src__c(Name='n' + i));
        insert rows;
        Set<Id> made = new Map<Id, Lg__c>([SELECT Id FROM Lg__c WHERE Kind__c='one']).keySet(); Set<Id> used = new Set<Id>();
        System.assertEquals(n, made.size());
        for (Lg__c r : [SELECT Ref__c FROM Lg__c WHERE Kind__c='two']) { System.assertNotEquals(null, r.Ref__c); used.add((Id) r.Ref__c); }
        System.assertEquals(made, used);
    }
    @IsTest static void one() { run(1); }
    @IsTest static void three() { run(3); }
}`)
	checkSummaryCases(t, files, 2)
}

// Nothing of a refused attempt is charged but the rows of the delete, also at the
// limit. NATIVE flow_refused_delete/org.tsv flow_2_all istest 50.0 62.0 67.0 68.0.
func TestRefusedDeleteChargesEachElementOnce(t *testing.T) {
	files := createRoundFiles()
	files[summaryRoot+"objects/Lh__c/Lh__c.object-meta.xml"] = strings.ReplaceAll(files[summaryRoot+"objects/Rb__c/Rb__c.object-meta.xml"], "Rb__c", "Lh__c")
	saveRepairSource(files, "triggers/LhSeen.trigger", "ApexTrigger", `trigger LhSeen on Lh__c (before insert) { Integer n = [SELECT COUNT() FROM Rb__c]; }`)
	when := func(flow, note string) {
		path := summaryRoot + "flows/" + flow + ".flow-meta.xml"
		files[path] = strings.Replace(files[path], `<object>Src__c</object><recordTriggerType>`, `<filterLogic>and</filterLogic><filters><field>Note__c</field><operator>EqualTo</operator><value><stringValue>`+note+`</stringValue></value></filters><object>Src__c</object><recordTriggerType>`, 1)
	}
	orderedFlow(files, "MakeG", "Src__c", "RecordBeforeDelete", "Second", createRoundLog("Second", "", "two", ""), 1)
	when("MakeG", "g")
	orderedFlow(files, "MakeH", "Src__c", "RecordBeforeDelete", "Second", createRoundElement("recordCreates", "Second", "", `<inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Lh__c</object>`), 1)
	when("MakeH", "h")
	orderedFlow(files, "Stop", "Src__c", "RecordBeforeDelete", "Refuse", `<customErrors><name>Refuse</name><label>Refuse</label>`+flowAt+`<customErrorMessages><errorMessage>stop</errorMessage><isFieldError>false</isFieldError></customErrorMessages></customErrors>`, 2)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void run(List<String> notes, Integer used, Integer queries, Integer written) {
        List<Src__c> rows = new List<Src__c>(); for (String note : notes) rows.add(new Src__c(Name='n', Note__c=note));
        insert rows;
        Test.startTest();
        for (Integer i = 0; i < used; i++) { Integer n = [SELECT COUNT() FROM Rb__c]; }
        Integer q = Limits.getQueries(), w = Limits.getDmlRows();
        for (Database.DeleteResult r : Database.delete(rows, false)) System.assertEquals('stop', r.getErrors()[0].getMessage());
        System.assertEquals(queries + ' queries ' + written + ' rows', (Limits.getQueries() - q) + ' queries ' + (Limits.getDmlRows() - w) + ' rows');
    }
    @IsTest static void atTheLimit() { run(new List<String>{ 'g', 'g' }, 99, 0, 2); }
    @IsTest static void twoElements() { run(new List<String>{ 'g', 'h' }, 0, 0, 2); }
}`)
	checkSummaryCases(t, files, 2)
}

// Refused rows part the list. The parts between them share the charge too, and
// an element that needs a save for each value still pays for each.
func TestSplitDeleteChargesEachElementOnce(t *testing.T) {
	files := createRoundFiles()
	saveRepairSource(files, "triggers/RpSeen.trigger", "ApexTrigger", `trigger RpSeen on Rp__c (before update) { Integer n = [SELECT COUNT() FROM Rb__c]; }`)
	summaryField(files, "Rb__c", "Src__c", `<deleteConstraint>Restrict</deleteConstraint><referenceTo>Src__c</referenceTo><relationshipLabel>Blocks</relationshipLabel><relationshipName>SrcBlocks</relationshipName><type>Lookup</type>`)
	orderedFlow(files, "Make", "Src__c", "RecordBeforeDelete", "Second", createRoundLog("Second", "", "two", ""), 1)
	orderedFlow(files, "Touch", "Src__c", "RecordBeforeDelete", "Upd", createRoundElement("recordUpdates", "Upd", "", `<filterLogic>and</filterLogic><filters><field>Id</field><operator>EqualTo</operator><value><elementReference>$Record.Parent__c</elementReference></value></filters><inputAssignments><field>Note__c</field><value><elementReference>$Record.Note__c</elementReference></value></inputAssignments><object>Rp__c</object>`), 2)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void run(Integer n, Integer values, Boolean lock, String expected) {
        Rp__c parent = new Rp__c(Name='p'); insert parent;
        List<Src__c> rows = new List<Src__c>(); List<Rb__c> locks = new List<Rb__c>();
        for (Integer i = 0; i < n; i++) rows.add(new Src__c(Name='n' + i, Parent__c=values == 0 ? null : parent.Id, Note__c='v' + Math.mod(i, Math.max(values, 1))));
        insert rows;
        if (lock) for (Integer i = 1; i < n; i += 2) locks.add(new Rb__c(Name='lock', Src__c=rows[i].Id));
        insert locks;
        Test.startTest();
        Integer q = Limits.getQueries(), s = Limits.getDmlStatements(), i = 0;
        for (Database.DeleteResult r : Database.delete(rows, false)) System.assertEquals(!lock || Math.mod(i++, 2) == 0, r.isSuccess());
        System.assertEquals(expected, 'S=' + (Limits.getDmlStatements() - s) + ' Q=' + (Limits.getQueries() - q));
        System.assertEquals(lock ? n - n / 2 : n, [SELECT COUNT() FROM Lg__c]);
    }
    // The log's trigger and the flow's filtered update query once each.
    @IsTest static void whole() { run(200, 0, false, 'S=2 Q=2'); }
    @IsTest static void alternating() { run(200, 0, true, 'S=2 Q=2'); }
    // Three values for the parent take three saves, and its trigger runs for each.
    @IsTest static void values() { run(6, 3, false, 'S=5 Q=5'); }
    // The rows with v0 and v2 are parted. Their edits still need a save each, and
    // the refused row runs no flow. Four parts with one value share a save.
    @IsTest static void parted() { run(3, 3, true, 'S=4 Q=4'); }
    @IsTest static void partedSame() { run(7, 1, true, 'S=3 Q=3'); }
}`)
	checkSummaryCases(t, files, 5)
}

// The same for an insert and an update, a trigger's and a validation rule's
// refusal, and a full batch. Three rows of one insert are uncaptured; up to
// v0.5.5 all other records failed too, with "Too many retries".
func TestFlowCreateRefusalsKeepTheOtherRecords(t *testing.T) {
	files := createRoundFiles()
	files[summaryRoot+"objects/Lg__c/validationRules/Rule.validationRule-meta.xml"] = `<ValidationRule` + summaryNS + `<fullName>Rule</fullName><active>true</active><errorConditionFormula>BEGINS(Name, &quot;rule&quot;)</errorConditionFormula><errorMessage>rule says no</errorMessage></ValidationRule>`
	orderedFlow(files, "Make", "Src__c", "RecordAfterSave", "First", createRoundLog("First", "", "one", ""), 1)
	path := summaryRoot + "flows/Make.flow-meta.xml"
	files[path] = strings.Replace(files[path], "<recordTriggerType>Create<", "<recordTriggerType>CreateAndUpdate<", 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void run(String refused, String message, Integer n, Boolean edit) {
        List<Src__c> rows = new List<Src__c>();
        for (Integer i = 0; i < n; i++) rows.add(new Src__c(Name=edit ? 'start' : (i < 3 ? refused : 'good') + i));
        if (edit) {
            insert rows; delete [SELECT Id FROM Lg__c];
            for (Integer i = 0; i < n; i++) rows[i].Name = (i < 3 ? refused : 'good') + i;
        }
        List<Database.SaveResult> results = edit ? Database.update(rows, false) : Database.insert(rows, false);
        for (Integer i = 0; i < n; i++) {
            System.assertEquals(i >= 3, results[i].isSuccess(), i + ' ' + results[i]);
            if (i >= 3) continue;
            System.assertEquals(1, results[i].getErrors().size());
            System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, results[i].getErrors()[0].getStatusCode());
            System.assert(results[i].getErrors()[0].getMessage().contains(message), results[i].getErrors()[0].getMessage());
        }
        System.assertEquals(n - 3, [SELECT COUNT() FROM Src__c WHERE Name LIKE 'good%']);
        System.assertEquals(edit ? 3 : 0, [SELECT COUNT() FROM Src__c WHERE NOT Name LIKE 'good%']);
        System.assertEquals(n - 3, [SELECT COUNT() FROM Lg__c]);
    }
    @IsTest static void triggerInsertFew() { run('bad', 'refused', 4, false); }
    @IsTest static void triggerInsertMany() { run('bad', 'refused', 200, false); }
    @IsTest static void triggerUpdateFew() { run('bad', 'refused', 4, true); }
    @IsTest static void triggerUpdateMany() { run('bad', 'refused', 200, true); }
    @IsTest static void ruleInsertFew() { run('rule', 'rule says no', 4, false); }
    @IsTest static void ruleInsertMany() { run('rule', 'rule says no', 200, false); }
    @IsTest static void ruleUpdateFew() { run('rule', 'rule says no', 4, true); }
    @IsTest static void ruleUpdateMany() { run('rule', 'rule says no', 200, true); }
}`)
	checkSummaryCases(t, files, 8)
}

// optionalLog sends sources with a note through a create before the element that
// all of them reach.
func optionalLog(next string) string {
	return `<decisions><name>Choose</name><label>Choose</label>` + flowAt + `<defaultConnector><targetReference>` + next + `</targetReference></defaultConnector><defaultConnectorLabel>no</defaultConnectorLabel><rules><name>Yes</name><conditionLogic>and</conditionLogic><conditions><leftValueReference>$Record.Note__c</leftValueReference><operator>EqualTo</operator><rightValue><stringValue>log</stringValue></rightValue></conditions><connector><targetReference>First</targetReference></connector><label>Yes</label></rules></decisions>` + createRoundLog("First", next, "one", "")
}

// Interviews with and without a create before a shared element run that element
// together, as in v0.5.5, in either order. Uncaptured for these pairs.
func TestFlowElementAfterAnOptionalCreateRunsOnce(t *testing.T) {
	mine := `<filterLogic>and</filterLogic><filters><field>Kind__c</field><operator>EqualTo</operator><value><stringValue>one</stringValue></value></filters>`
	for name, tc := range map[string][2]string{
		"action": {createRoundElement("actionCalls", "Shared", "", `<actionName>RpSum</actionName><actionType>apex</actionType><flowTransactionModel>CurrentTransaction</flowTransactionModel><inputParameters><name>names</name><value><elementReference>$Record.Name</elementReference></value></inputParameters>`),
			`System.assertEquals('size' + n, [SELECT Name FROM Rb__c].Name);`},
		"update": {createRoundElement("recordUpdates", "Shared", "", `<filterLogic>and</filterLogic><filters><field>Id</field><operator>EqualTo</operator><value><elementReference>$Record.Parent__c</elementReference></value></filters><inputAssignments><field>Note__c</field><value><stringValue>seen</stringValue></value></inputAssignments><object>Rp__c</object>`),
			`System.assertEquals('size1', [SELECT Name FROM Rb__c].Name);`},
		"id": {createRoundLog("Shared", "Last", "shared", "") + createRoundLog("Last", "", "two", createRoundRef("Shared")),
			`linked('two', 'shared', n);`},
		"get": {createRoundElement("recordLookups", "Shared", "Last", mine+`<getFirstRecordOnly>true</getFirstRecordOnly><object>Lg__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`) + createRoundLog("Last", "", "two", createRoundRef("Shared.Name")),
			`if (notes[0] == 'log') System.assertEquals(0, [SELECT COUNT() FROM Lg__c WHERE Kind__c='two' AND Ref__c=null]);`},
	} {
		t.Run(name, func(t *testing.T) {
			files := createRoundFiles()
			orderedFlow(files, "Make", "Src__c", "RecordAfterSave", "Choose", optionalLog("Shared")+tc[0], 1)
			saveRepairSource(files, "classes/RpSum.cls", "ApexClass", `public class RpSum { @InvocableMethod public static void act(List<String> names) { insert new Rb__c(Name='size' + names.size()); } }`)
			saveRepairSource(files, "triggers/RpSeen.trigger", "ApexTrigger", `trigger RpSeen on Rp__c (after update) { insert new Rb__c(Name='size' + Trigger.new.size()); }`)
			saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void linked(String kind, String to, Integer n) {
        Map<Id, Lg__c> all = new Map<Id, Lg__c>([SELECT Kind__c, Ref__c, Src__c FROM Lg__c]); Integer seen = 0;
        for (Lg__c r : all.values()) if (r.Kind__c == kind) { System.assertEquals(to, all.get((Id) r.Ref__c).Kind__c); System.assertEquals(r.Src__c, all.get((Id) r.Ref__c).Src__c); seen++; }
        System.assertEquals(n, seen);
    }
    static void run(List<String> notes) {
        Rp__c parent = new Rp__c(Name='p'); insert parent; Integer n = notes.size(), logs = 0;
        List<Src__c> rows = new List<Src__c>(); for (String note : notes) { rows.add(new Src__c(Name='n', Note__c=note, Parent__c=parent.Id)); if (note == 'log') logs++; }
        insert rows;
        System.assertEquals(logs, [SELECT COUNT() FROM Lg__c WHERE Kind__c='one']);
        `+tc[1]+`
    }
    @IsTest static void createFirst() { run(new List<String>{ 'log', 'no' }); }
    @IsTest static void createLast() { run(new List<String>{ 'no', 'log' }); }
    @IsTest static void mixed() { run(new List<String>{ 'log', 'no', 'no', 'log', 'no' }); }
}`)
			checkSummaryCases(t, files, 3)
		})
	}
}

// Apex saved before API 50 keeps an insert for each interview, also if a subflow
// or another flow makes the save go on in rounds.
func TestFlowCreatesBeforeAPI50SaveInTurn(t *testing.T) {
	files := createRoundFiles()
	summaryField(files, "Rb__c", "Note__c", `<length>40</length><type>Text</type>`)
	saveRepairSource(files, "triggers/RbSize.trigger", "ApexTrigger", `trigger RbSize on Rb__c (before insert) { for (Rb__c r : Trigger.new) r.Note__c = 'size' + Trigger.new.size(); }`)
	block := func(name, next string) string {
		return createRoundElement("recordCreates", name, next, `<inputAssignments><field>Name</field><value><stringValue>made</stringValue></value></inputAssignments><object>Rb__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`)
	}
	orderedFlow(files, "Make", "Src__c", "RecordAfterSave", "Sub", createRoundElement("subflows", "Sub", "", `<flowName>Inner</flowName>`), 1)
	files[summaryRoot+"flows/Inner.flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><label>Inner</label><processType>AutoLaunchedFlow</processType>` + block("First", "") + `<start>` + flowAt + `<connector><targetReference>First</targetReference></connector></start><status>Active</status></Flow>`
	orderedFlow(files, "Staged", "Rm__c", "RecordAfterSave", "First", block("First", ""), 1)
	orderedFlow(files, "Reads", "Rm__c", "RecordAfterSave", "Find", createRoundElement("recordLookups", "Find", "", `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>made</stringValue></value></filters><getFirstRecordOnly>true</getFirstRecordOnly><object>Rb__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`), 2)
	for name, size := range map[string]string{"RpTest": "size2", "OldTest": "size1"} {
		saveRepairSource(files, "classes/"+name+".cls", "ApexClass", `@IsTest private class `+name+` {
    static void check() { List<Rb__c> made = [SELECT Note__c FROM Rb__c]; System.assertEquals(2, made.size()); for (Rb__c r : made) System.assertEquals('`+size+`', r.Note__c); }
    @IsTest static void subflow() { insert new List<Src__c>{ new Src__c(Name='a'), new Src__c(Name='b') }; check(); }
    @IsTest static void otherFlow() { Rp__c p = new Rp__c(Name='p'); insert p; insert new List<Rm__c>{ new Rm__c(Name='a', P__c=p.Id), new Rm__c(Name='b', P__c=p.Id) }; check(); }
}`)
	}
	meta := summaryRoot + "classes/OldTest.cls-meta.xml"
	files[meta] = strings.Replace(files[meta], "62.0", "49.0", 1)
	checkSummaryCases(t, files, 4)
}

// sizeTrigger stores in a record how many rows its trigger got and how many logs
// it could see.
func sizeTrigger(files map[string]string) {
	summaryField(files, "Rb__c", "Note__c", `<length>40</length><type>Text</type>`)
	saveRepairSource(files, "triggers/RbSize.trigger", "ApexTrigger", `trigger RbSize on Rb__c (before insert) { Integer seen = [SELECT COUNT() FROM Lg__c]; for (Rb__c r : Trigger.new) r.Note__c = Trigger.new.size() + '/' + seen; }`)
}

func sizedCreate(name, next string) string {
	return createRoundElement("recordCreates", name, next, `<inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Rb__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`)
}

// The creates that wait for the end of a save also keep the order of an
// interview's elements, and one element of all interviews stays one insert if
// some of them come to it past another create. Uncaptured. Apex saved before API
// 50 keeps one insert for each object, as in v0.5.4.
func TestLastFlowCreatesKeepElementOrder(t *testing.T) {
	files := createRoundFiles()
	sizeTrigger(files)
	orderedFlow(files, "Between", "Src__c", "RecordAfterSave", "First", createRoundLog("First", "Other", "two", "")+sizedCreate("Other", "Third")+createRoundLog("Third", "", "two", ""), 1)
	orderedFlow(files, "Optional", "Rp__c", "RecordAfterSave", "Choose", optionalLog("Shared")+sizedCreate("Shared", ""), 1)
	for name, want := range map[string][3]string{"RpTest": {"4", "2/2,2/2", "3/1,3/1,3/1"}, "OldTest": {"3", "2/4,2/4", "1/0,1/1,1/1"}} {
		saveRepairSource(files, "classes/"+name+".cls", "ApexClass", `@IsTest private class `+name+` {
    static void check(String notes) { List<String> made = new List<String>(); for (Rb__c r : [SELECT Note__c FROM Rb__c ORDER BY Name, Id]) made.add(r.Note__c); System.assertEquals(notes, String.join(made, ',')); }
    @IsTest static void between() {
        Integer s = Limits.getDmlStatements(); insert new List<Src__c>{ new Src__c(Name='a'), new Src__c(Name='b') };
        System.assertEquals(`+want[0]+`, Limits.getDmlStatements() - s); check('`+want[1]+`');
    }
    @IsTest static void optional() { insert new List<Rp__c>{ new Rp__c(Name='a'), new Rp__c(Name='b', Note__c='log'), new Rp__c(Name='c') }; check('`+want[2]+`'); }
}`)
	}
	meta := summaryRoot + "classes/OldTest.cls-meta.xml"
	files[meta] = strings.Replace(files[meta], "62.0", "49.0", 1)
	checkSummaryCases(t, files, 4)
}

// The rows that nothing refuses run their before-delete flows together once more
// (NATIVE flow_refused_delete/org.tsv istest 50.0 62.0 67.0 68.0), and all rows
// are deleted in the order of the list. A row that a later one blocks is refused,
// as in v0.5.4, and goes if the other one is deleted first. Uncaptured.
func TestDeleteAroundARefusedRowStaysTogether(t *testing.T) {
	files := createRoundFiles()
	sizeTrigger(files)
	summaryField(files, "Src__c", "Up__c", `<deleteConstraint>Restrict</deleteConstraint><referenceTo>Src__c</referenceTo><relationshipLabel>Downs</relationshipLabel><relationshipName>Downs</relationshipName><type>Lookup</type>`)
	orderedFlow(files, "Make", "Src__c", "RecordBeforeDelete", "First", sizedCreate("First", ""), 1)
	orderedFlow(files, "Stop", "Src__c", "RecordBeforeDelete", "Refuse", `<customErrors><name>Refuse</name><label>Refuse</label>`+flowAt+`<customErrorMessages><errorMessage>stop</errorMessage><isFieldError>false</isFieldError></customErrorMessages></customErrors>`, 2)
	path := summaryRoot + "flows/Stop.flow-meta.xml"
	files[path] = strings.Replace(files[path], `<object>Src__c</object>`, `<filterLogic>and</filterLogic><filters><field>Note__c</field><operator>EqualTo</operator><value><stringValue>stop</stringValue></value></filters><object>Src__c</object>`, 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    // names: x is stopped by a flow, c blocks b.
    static void run(String names, String gone, String sizes) {
        Map<String, Src__c> all = new Map<String, Src__c>(); List<Src__c> rows = new List<Src__c>();
        for (String name : names.split('')) { Src__c r = new Src__c(Name=name, Note__c=name == 'x' ? 'stop' : null); all.put(name, r); rows.add(r); }
        insert rows;
        if (all.containsKey('c')) update new Src__c(Id=all.get('c').Id, Up__c=all.get('b').Id);
        List<Database.DeleteResult> results = Database.delete(rows, false);
        String ok = ''; for (Integer i = 0; i < rows.size(); i++) if (results[i].isSuccess()) ok += rows[i].Name;
        String made = ''; for (Rb__c r : [SELECT Name, Note__c FROM Rb__c ORDER BY Name]) made += r.Name + r.Note__c.substringBefore('/');
        System.assertEquals(gone + ' ' + sizes, ok + ' ' + made);
        System.assertEquals(names.length() - gone.length(), [SELECT COUNT() FROM Src__c]);
    }
    @IsTest static void none() { run('ade', 'ade', 'a3d3e3'); }
    @IsTest static void middle() { run('axd', 'ad', 'a2d2'); }
    @IsTest static void several() { run('axdxe', 'ade', 'a3d3e3'); }
    @IsTest static void ends() { run('xadx', 'ad', 'a2d2'); }
    @IsTest static void blockedByALater() { run('abcd', 'acd', 'a3c3d3'); }
    @IsTest static void unblockedAtTheEnd() { run('acb', 'acb', 'a3b3c3'); }
    @IsTest static void unblockedBetween() { run('acbde', 'acbde', 'a5b5c5d5e5'); }
    @IsTest static void both() { run('axbcd', 'acd', 'a3c3d3'); }
    @IsTest static void all() { run('xxx', '', ''); }
}`)
	checkSummaryCases(t, files, 9)
}

// The faults of a flow's Delete Records with an Apex host, as without one
// (dml.TestFlowDelete...).
func TestFlowDeleteRecordsFaults(t *testing.T) {
	files := createRoundFiles()
	find := createRoundElement("recordLookups", "Find", "Drop", `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>gone</stringValue></value></filters><getFirstRecordOnly>true</getFirstRecordOnly><object>Rp__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`)
	drop := func(name, next, input string) string {
		return createRoundElement("recordDeletes", name, next, `<inputReference>`+input+`</inputReference>`)
	}
	orderedFlow(files, "Twice", "Src__c", "RecordAfterSave", "Find", find+drop("Drop", "Again", "Find")+drop("Again", "", "Find"), 1)
	add := func(name, next string) string {
		return createRoundElement("assignments", name, next, `<assignmentItems><assignToReference>rows</assignToReference><operator>Add</operator><value><elementReference>Each</elementReference></value></assignmentItems>`)
	}
	each := createRoundElement("loops", "Each", "", `<collectionReference>Find</collectionReference><iterationOrder>Asc</iterationOrder><nextValueConnector><targetReference>Add1</targetReference></nextValueConnector><noMoreValuesConnector><targetReference>Drop</targetReference></noMoreValuesConnector>`)
	orderedFlow(files, "Same", "Rb__c", "RecordAfterSave", "Find", strings.NewReplacer("<targetReference>Drop<", "<targetReference>Each<", "<getFirstRecordOnly>true<", "<getFirstRecordOnly>false<").Replace(find)+each+add("Add1", "Add2")+add("Add2", "Each")+drop("Drop", "", "rows")+`<variables><name>rows</name><dataType>SObject</dataType><isCollection>true</isCollection><isInput>false</isInput><isOutput>false</isOutput><objectType>Rp__c</objectType></variables>`, 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void twice() { insert new Rp__c(Name='gone'); insert new Src__c(Name='s'); }
    @IsTest static void same() {
        insert new Rp__c(Name='gone'); Database.SaveResult r = Database.insert(new Rb__c(Name='s'), false);
        System.assertEquals(StatusCode.CANNOT_EXECUTE_FLOW_TRIGGER, r.getErrors()[0].getStatusCode());
        System.assertEquals(1, [SELECT COUNT() FROM Rp__c]); System.assertEquals(0, [SELECT COUNT() FROM Rb__c]);
    }
}`)
	// The second delete of the record that Get Records found ends the test, as in v0.5.4.
	inBothTiers(t, func(t *testing.T) {
		run := Run(newConformanceProjectCache(t).index(t, "62.0", files), Options{NoDiskCache: true})
		for _, suite := range run.Suites {
			for _, row := range suite.Cases {
				if want := row.MethodName == "twice"; (row.Problem != nil) != want || want && !strings.Contains(row.Problem.Message, "entity is deleted") {
					t.Errorf("%s: %+v", row.MethodName, row.Problem)
				}
			}
		}
		if passed := run.Summary().Passed; passed != 1 {
			t.Errorf("passed %d of 1", passed)
		}
	})
}

// Apex saved before API 50 deletes row by row. The runs of a trigger on what the
// flows create still count their queries once.
func TestDeleteBeforeAPI50SharesItsCharges(t *testing.T) {
	files := createRoundFiles()
	orderedFlow(files, "Make", "Src__c", "RecordBeforeDelete", "Second", createRoundLog("Second", "", "two", ""), 1)
	saveRepairSource(files, "classes/OldTest.cls", "ApexClass", `@IsTest private class OldTest {
    @IsTest static void many() {
        List<Src__c> rows = new List<Src__c>(); for (Integer i = 0; i < 150; i++) rows.add(new Src__c(Name='n' + i)); insert rows;
        Test.startTest(); Integer q = Limits.getQueries(); delete rows;
        System.assertEquals(1, Limits.getQueries() - q); System.assertEquals(150, [SELECT COUNT() FROM Lg__c]);
    }
}`)
	meta := summaryRoot + "classes/OldTest.cls-meta.xml"
	files[meta] = strings.Replace(files[meta], "62.0", "49.0", 1)
	checkSummaryCases(t, files, 1)
}

// A flow before a delete calls its action once for the rows of each attempt, and
// the query of the action counts once (NATIVE flow_refused_delete_effects/org.tsv
// action_none, action_mid and action_atomic, delete-flow-order FoBigTest.act_201
// istest 50.0 62.0 67.0 68.0). The elements around the action are uncaptured.
func TestDeleteFlowCallsItsActionOnce(t *testing.T) {
	files := createRoundFiles()
	saveRepairSource(files, "classes/RpCount.cls", "ApexClass", `public class RpCount { public static List<String> calls = new List<String>();
    @InvocableMethod(label='RpCount') public static void call(List<String> names) { calls.add(names.size() + '/' + [SELECT COUNT() FROM Lg__c]); } }`)
	orderedFlow(files, "Act", "Src__c", "RecordBeforeDelete", "First", createRoundLog("First", "Count", "two", "")+createRoundElement("actionCalls", "Count", "Second", `<actionName>RpCount</actionName><actionType>apex</actionType><flowTransactionModel>CurrentTransaction</flowTransactionModel><inputParameters><name>names</name><value><elementReference>$Record.Name</elementReference></value></inputParameters>`)+createRoundLog("Second", "", "two", ""), 1)
	orderedFlow(files, "Stop", "Src__c", "RecordBeforeDelete", "Refuse", `<customErrors><name>Refuse</name><label>Refuse</label>`+flowAt+`<customErrorMessages><errorMessage>stop</errorMessage><isFieldError>false</isFieldError></customErrorMessages></customErrors>`, 2)
	path := summaryRoot + "flows/Stop.flow-meta.xml"
	files[path] = strings.Replace(files[path], `<object>Src__c</object>`, `<filterLogic>and</filterLogic><filters><field>Note__c</field><operator>EqualTo</operator><value><stringValue>stop</stringValue></value></filters><object>Src__c</object>`, 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void run(Integer n, Integer bad, Boolean atomic, String calls, Integer logs) {
        List<Src__c> rows = new List<Src__c>(); for (Integer i = 0; i < n; i++) rows.add(new Src__c(Name='n' + i, Note__c=i == bad ? 'stop' : null)); insert rows;
        String error; Integer gone = 0;
        try { for (Database.DeleteResult r : Database.delete(rows, atomic)) if (r.isSuccess()) gone++; else error = r.getErrors()[0].getMessage(); } catch (DmlException e) { error = e.getDmlMessage(0); }
        System.assertEquals(calls, String.join(RpCount.calls, ' ')); System.assertEquals(bad < 0 ? null : 'stop', error);
        System.assertEquals(logs, [SELECT COUNT() FROM Lg__c]); System.assertEquals(n - gone, [SELECT COUNT() FROM Src__c]);
    }
    @IsTest static void all() { run(3, -1, false, '3/3', 6); }
    @IsTest static void middle() { run(3, 1, false, '3/3 2/2', 4); }
    @IsTest static void atomic() { run(3, 1, true, '3/3', 0); }
    @IsTest static void parts() { run(201, -1, false, '201/201', 402); }
}`)
	checkSummaryCases(t, files, 4)
}

// Apex saved before API 50 keeps a write with a fault path for each record, as in
// v0.5.4. From API 50 it is one for all (NATIVE flow_fault_path_writes/org.tsv
// own_good_partial istest 50.0 62.0 67.0 68.0).
func TestFaultPathWriteBeforeAPI50RunsForEachRecord(t *testing.T) {
	files := createRoundFiles()
	saveRepairSource(files, "triggers/RpSeen.trigger", "ApexTrigger", `trigger RpSeen on Rp__c (before update) { for (Rp__c r : Trigger.new) r.Note__c += '/' + Trigger.new.size(); }`)
	orderedFlow(files, "Mark", "Src__c", "RecordAfterSave", "Upd", createRoundElement("recordUpdates", "Upd", "", `<faultConnector><targetReference>Second</targetReference></faultConnector><filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><elementReference>$Record.Name</elementReference></value></filters><inputAssignments><field>Note__c</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Rp__c</object>`)+createRoundLog("Second", "", "two", ""), 1)
	for name, want := range map[string]string{"RpTest": "2 a/3,b/3,c/3", "OldTest": "4 a/1,b/1,c/1"} {
		saveRepairSource(files, "classes/"+name+".cls", "ApexClass", `@IsTest private class `+name+` {
    @IsTest static void write() {
        List<Rp__c> kids = new List<Rp__c>(); List<Src__c> rows = new List<Src__c>();
        for (String n : new List<String>{ 'a', 'b', 'c' }) { kids.add(new Rp__c(Name=n)); rows.add(new Src__c(Name=n)); }
        insert kids; Integer s = Limits.getDmlStatements(); insert rows; s = Limits.getDmlStatements() - s;
        List<String> notes = new List<String>(); for (Rp__c r : [SELECT Note__c FROM Rp__c ORDER BY Name]) notes.add(r.Note__c);
        System.assertEquals('`+want+`', s + ' ' + String.join(notes, ','));
    }
}`)
	}
	meta := summaryRoot + "classes/OldTest.cls-meta.xml"
	files[meta] = strings.Replace(files[meta], "62.0", "49.0", 1)
	checkSummaryCases(t, files, 2)
}

// A formula of the flow reaches an Apex action as its value, also with a field of a
// Get Records and for each interview of a save (NATIVE delete-flow-order/org.tsv
// FoSelfTest istest 50.0 62.0 67.0 68.0, before a delete; after a save, and formulas
// of other types than text, are uncaptured).
func TestFlowFormulaReachesAnApexAction(t *testing.T) {
	files := createRoundFiles()
	saveRepairSource(files, "classes/RpNote.cls", "ApexClass", `public class RpNote { public static List<String> seen = new List<String>();
    public class Row { @InvocableVariable public String name; @InvocableVariable public String note; @InvocableVariable public Decimal size; @InvocableVariable public Boolean big; }
    @InvocableMethod(label='RpNote') public static void call(List<Row> rows) { for (Row r : rows) seen.add(r.name + ':' + r.note + ':' + r.size + ':' + r.big); } }`)
	input := func(name, reference string) string {
		return `<inputParameters><name>` + name + `</name><value><elementReference>` + reference + `</elementReference></value></inputParameters>`
	}
	formula := func(name, kind, expression string) string {
		return `<formulas><name>` + name + `</name><dataType>` + kind + `</dataType><expression>` + expression + `</expression></formulas>`
	}
	body := createRoundElement("recordLookups", "Own", "Tell", `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><elementReference>$Record.Name</elementReference></value></filters><getFirstRecordOnly>true</getFirstRecordOnly><object>Rp__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`) +
		createRoundElement("actionCalls", "Tell", "", `<actionName>RpNote</actionName><actionType>apex</actionType><flowTransactionModel>CurrentTransaction</flowTransactionModel>`+input("name", "$Record.Name")+input("note", "both")+input("size", "length")+input("big", "isBig")) +
		formula("both", "String", `&quot;record &quot; &amp; {!$Record.Note__c} &amp; &quot; get &quot; &amp; {!Own.Note__c}`) + formula("length", "Number", `LEN({!$Record.Note__c})`) + formula("isBig", "Boolean", `LEN({!$Record.Note__c}) &gt; 1`)
	orderedFlow(files, "After", "Src__c", "RecordAfterSave", "Own", body, 1)
	orderedFlow(files, "Before", "Src__c", "RecordBeforeDelete", "Own", body, 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void both() {
        insert new List<Rp__c>{ new Rp__c(Name='a', Note__c='A'), new Rp__c(Name='b', Note__c='B') };
        List<Src__c> rows = new List<Src__c>{ new Src__c(Name='a', Note__c='x'), new Src__c(Name='b', Note__c='yy') };
        insert rows; String want = 'a:record x get A:1:false b:record yy get B:2:true';
        System.assertEquals(want, String.join(RpNote.seen, ' ')); RpNote.seen.clear(); delete rows; System.assertEquals(want, String.join(RpNote.seen, ' '));
        RpNote.seen.clear(); insert new Src__c(Name='a', Note__c='x'); System.assertEquals('a:record x get A:1:false', String.join(RpNote.seen, ' '));
    }
}`)
	checkSummaryCases(t, files, 1)
}

// The count of a collection assigned to a field of the triggering record is saved
// (NATIVE flow-query-rows/org.tsv bAll_1, bAll_3 istest 50.0 62.0 67.0 68.0). The
// field of a record variable is uncaptured.
func TestFlowAssignsACountToARecordField(t *testing.T) {
	files := createRoundFiles()
	summaryField(files, "Src__c", "Cnt__c", `<precision>8</precision><scale>0</scale><type>Number</type>`)
	summaryField(files, "Lg__c", "Cnt__c", `<precision>8</precision><scale>0</scale><type>Number</type>`)
	get := createRoundElement("recordLookups", "G", "Put", `<filterLogic>and</filterLogic><filters><field>Note__c</field><operator>EqualTo</operator><value><elementReference>$Record.Name</elementReference></value></filters><getFirstRecordOnly>false</getFirstRecordOnly><object>Rp__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`)
	put := func(target, next string) string {
		return createRoundElement("assignments", "Put", next, `<assignmentItems><assignToReference>`+target+`</assignToReference><operator>AssignCount</operator><value><elementReference>G</elementReference></value></assignmentItems>`)
	}
	orderedFlow(files, "Before", "Src__c", "RecordBeforeSave", "G", get+put("$Record.Cnt__c", ""), 1)
	path := summaryRoot + "flows/Before.flow-meta.xml"
	files[path] = strings.Replace(files[path], `<recordTriggerType></recordTriggerType>`, `<recordTriggerType>CreateAndUpdate</recordTriggerType>`, 1)
	orderedFlow(files, "After", "Src__c", "RecordAfterSave", "G", get+put("log.Cnt__c", "Make")+createRoundElement("recordCreates", "Make", "", `<inputReference>log</inputReference>`)+`<variables><name>log</name><dataType>SObject</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput><objectType>Lg__c</objectType></variables>`, 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void count() {
        insert new List<Rp__c>{ new Rp__c(Name='k', Note__c='a'), new Rp__c(Name='k', Note__c='a'), new Rp__c(Name='k', Note__c='b') };
        insert new List<Src__c>{ new Src__c(Name='a'), new Src__c(Name='b'), new Src__c(Name='c') };
        List<String> got = new List<String>(); for (Src__c r : [SELECT Name, Cnt__c FROM Src__c ORDER BY Name]) got.add(r.Name + r.Cnt__c);
        for (Lg__c r : [SELECT Cnt__c FROM Lg__c ORDER BY Cnt__c]) got.add('' + r.Cnt__c);
        System.assertEquals('a2 b1 c0 0 1 2', String.join(got, ' '));
    }
}`)
	checkSummaryCases(t, files, 1)
}

// An update that a validation rule refuses, without a fault path, fails its source
// with the text of Salesforce, for one record and for many (NATIVE
// collection-parent-and-flow-text/org.tsv flow.single.fault, flow.insert.fault
// rest and bulk2 50.0 62.0 67.0 68.0; the same by Apex is uncaptured).
func TestRefusedFlowUpdateNamesItsFlow(t *testing.T) {
	files := createRoundFiles()
	files[summaryRoot+"objects/Rp__c/validationRules/Keep.validationRule-meta.xml"] = `<ValidationRule` + summaryNS + `<fullName>Keep</fullName><active>true</active><errorConditionFormula>Note__c = "x"</errorConditionFormula><errorMessage>rule refuses the parent</errorMessage></ValidationRule>`
	orderedFlow(files, "Mark", "Src__c", "RecordAfterSave", "Upd", createRoundElement("recordUpdates", "Upd", "", `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><elementReference>$Record.Name</elementReference></value></filters><inputAssignments><field>Note__c</field><value><stringValue>x</stringValue></value></inputAssignments><object>Rp__c</object>`), 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static final String TEXT = 'We can\'t save this record because the “Mark” process failed. Give your Salesforce admin these details. CANNOT_EXECUTE_FLOW_TRIGGER: This error occurred when the flow tried to update records: FIELD_CUSTOM_VALIDATION_EXCEPTION: rule refuses the parent. You can look up ExceptionCode values in the SOAP API Developer Guide.';
    static void check(List<Src__c> rows, Integer targets) {
        for (Integer i = 0; i < targets; i++) insert new Rp__c(Name='p');
        List<Database.SaveResult> results = Database.insert(rows, false);
        for (Database.SaveResult r : results) {
            System.assertEquals(TEXT, r.getErrors()[0].getMessage()); System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, r.getErrors()[0].getStatusCode());
        }
        try { insert new Src__c(Name='p'); System.assert(false); } catch (DmlException e) { System.assertEquals(TEXT, e.getDmlMessage(0)); System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, e.getDmlType(0)); }
        System.assertEquals(0, [SELECT COUNT() FROM Src__c]);
    }
    @IsTest static void one() { check(new List<Src__c>{ new Src__c(Name='p') }, 1); }
    @IsTest static void two() { check(new List<Src__c>{ new Src__c(Name='p'), new Src__c(Name='p') }, 1); }
    @IsTest static void twoTargets() { check(new List<Src__c>{ new Src__c(Name='p') }, 2); }
}`)
	checkSummaryCases(t, files, 3)
}

// Two rows of a delete share what an element costs. If the save around the delete is
// refused, only what was charged goes back: Apex keeps its own aggregate query.
func TestSharedFlowQueriesGoBackOnce(t *testing.T) {
	files := createRoundFiles()
	orderedFlow(files, "Count", "Lg__c", "RecordAfterSave", "Any", createRoundElement("recordLookups", "Any", "", `<getFirstRecordOnly>true</getFirstRecordOnly><object>Rp__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`), 1)
	orderedFlow(files, "Make", "Src__c", "RecordBeforeDelete", "First", createRoundLog("First", "Second", "two", "")+createRoundLog("Second", "", "two", createRoundRef("First")), 1)
	saveRepairSource(files, "triggers/RpDrop.trigger", "ApexTrigger", `trigger RpDrop on Rp__c (before insert) { delete [SELECT Id FROM Src__c]; RpSeen.inside = Limits.getAggregateQueries(); for (Rp__c r : Trigger.new) if (r.Name == 'bad') r.addError('stop'); }`)
	saveRepairSource(files, "classes/RpSeen.cls", "ApexClass", `public class RpSeen { public static Integer inside; }`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static Integer run(String name) {
        insert new List<Src__c>{ new Src__c(Name='a'), new Src__c(Name='b') };
        List<AggregateResult> own = [SELECT COUNT(Id) FROM Src__c]; Integer before = Limits.getAggregateQueries();
        Database.insert(new Rp__c(Name=name), false); System.assert(RpSeen.inside > before, RpSeen.inside + ' ' + before);
        return Limits.getAggregateQueries() - before;
    }
    @IsTest static void refused() { System.assertEquals(0, run('bad')); System.assertEquals(2, [SELECT COUNT() FROM Src__c]); }
    @IsTest static void kept() { Integer added = run('good'); System.assert(added > 0, added); System.assertEquals(RpSeen.inside, Limits.getAggregateQueries()); System.assertEquals(0, [SELECT COUNT() FROM Src__c]); }
}`)
	checkSummaryCases(t, files, 2)
}
