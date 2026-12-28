package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const flowAt = `<locationX>0</locationX><locationY>0</locationY>`

// orderedFlow is one of two flows of a moment. The order sorts the names.
func orderedFlow(files map[string]string, name, object, moment, first, body string, order int) {
	ops := map[string]string{"RecordAfterSave": "Create", "RecordBeforeDelete": "Delete"}[moment]
	files[summaryRoot+"flows/"+name+".flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><label>` + name + `</label><processType>AutoLaunchedFlow</processType>` + body +
		`<start>` + flowAt + `<connector><targetReference>` + first + `</targetReference></connector><object>` + object + `</object><recordTriggerType>` + ops + `</recordTriggerType><triggerType>` + moment + `</triggerType></start><triggerOrder>` + string(rune('0'+order)) + `</triggerOrder><status>Active</status></Flow>`
}

// The second flow of a moment reads what the first one created, for every row of
// the batch. Uncaptured for these pairs; v0.5.4 stored each create at once.
func TestSecondFlowReadsWhatTheFirstCreated(t *testing.T) {
	const mine = `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><elementReference>$Record.Name</elementReference></value></filters>`
	create := `<recordCreates><name>Make</name><label>Make</label>` + flowAt + `<inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Rb__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordCreates>`
	update := `<recordUpdates><name>Mark</name><label>Mark</label>` + flowAt + mine + `<inputAssignments><field>Note__c</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Rb__c</object></recordUpdates>`
	remove := `<recordDeletes><name>Drop</name><label>Drop</label>` + flowAt + mine + `<object>Rb__c</object></recordDeletes>`
	get := `<recordLookups><name>Find</name><label>Find</label>` + flowAt + `<connector><targetReference>Copy</targetReference></connector>` + mine + `<getFirstRecordOnly>true</getFirstRecordOnly><object>Rb__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups><recordCreates><name>Copy</name><label>Copy</label>` + flowAt + `<inputAssignments><field>Name</field><value><elementReference>Find.Name</elementReference></value></inputAssignments><object>Rc__c</object></recordCreates>`
	for _, moment := range []string{"RecordAfterSave", "RecordBeforeDelete"} {
		for kind, second := range map[string][3]string{
			"get":    {"Find", get, "[SELECT COUNT() FROM Rc__c WHERE Name LIKE 'n%']"},
			"update": {"Mark", update, "[SELECT COUNT() FROM Rb__c WHERE Note__c LIKE 'n%']"},
			"delete": {"Drop", remove, "(n - [SELECT COUNT() FROM Rb__c])"},
		} {
			if moment == "RecordBeforeDelete" && kind == "delete" {
				continue // Glade refuses this element, as v0.5.4 did.
			}
			// After a save each of these creates still takes a statement.
			full, passed := "    @IsTest static void full() { run(200); }\n", 3
			if moment == "RecordAfterSave" {
				full, passed = "", 2
			}
			t.Run(moment+"/"+kind, func(t *testing.T) {
				files := saveRepairFiles()
				summaryField(files, "Rb__c", "Note__c", `<length>40</length><type>Text</type>`)
				for path, text := range files {
					if strings.HasPrefix(path, summaryRoot+"objects/Rb__c/Rb__c.") {
						files[summaryRoot+"objects/Rc__c/Rc__c.object-meta.xml"] = strings.ReplaceAll(text, "Rb__c", "Rc__c")
					}
				}
				orderedFlow(files, "First", "Rp__c", moment, "Make", create, 1)
				orderedFlow(files, "Second", "Rp__c", moment, second[0], second[1], 2)
				saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void run(Integer n) {
        List<Rp__c> rows = new List<Rp__c>();
        for (Integer i = 0; i < n; i++) rows.add(new Rp__c(Name='n' + i));
        insert rows;
        if ('`+moment+`' == 'RecordBeforeDelete') { Test.startTest(); for (Database.DeleteResult r : Database.delete(rows, false)) System.assert(r.isSuccess()); }
        if (n == 200) System.assert(Limits.getDmlStatements() <= 4, 'statements ' + Limits.getDmlStatements());
        System.assertEquals(n, `+second[2]+`);
    }
    @IsTest static void one() { run(1); }
    @IsTest static void two() { run(2); }
`+full+`}`)
				checkSummaryCases(t, files, passed)
			})
		}
	}
}

// The first flow creates a record and the second links it to the source through
// a restricting lookup. Both deletes fail, alone and together, and leave nothing.
func TestSecondFlowLinksTheCreatedBlocker(t *testing.T) {
	files := saveRepairFiles()
	orderedFlow(files, "First", "Rp__c", "RecordBeforeDelete", "Make", `<recordCreates><name>Make</name><label>Make</label>`+flowAt+`<inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Rb__c</object></recordCreates>`, 1)
	orderedFlow(files, "Second", "Rp__c", "RecordBeforeDelete", "Link", `<recordUpdates><name>Link</name><label>Link</label>`+flowAt+`<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><elementReference>$Record.Name</elementReference></value></filters><inputAssignments><field>Parent__c</field><value><elementReference>$Record.Id</elementReference></value></inputAssignments><object>Rb__c</object></recordUpdates>`, 2)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void both() {
        List<Rp__c> rows = new List<Rp__c>{ new Rp__c(Name='a'), new Rp__c(Name='b') };
        insert rows;
        for (Database.DeleteResult r : Database.delete(rows, false)) System.assertEquals(false, r.isSuccess());
        System.assertEquals(2, [SELECT COUNT() FROM Rp__c]);
        System.assertEquals(0, [SELECT COUNT() FROM Rb__c]);
    }
}`)
	checkSummaryCases(t, files, 1)
}

// A refused row sends the others through their flows again. The rows and
// statements of the first attempt went with it. A trigger on the log refuses the
// interview of one record, so the first attempt has saved the logs of another flow.
func TestRefusedDeleteChargesItsFlowsOnce(t *testing.T) {
	files := saveRepairFiles()
	log := func(kind string) string {
		return `<recordCreates><name>Make</name><label>Make</label>` + flowAt + `<inputAssignments><field>Name</field><value><stringValue>` + kind + `</stringValue></value></inputAssignments><object>Rb__c</object></recordCreates>`
	}
	orderedFlow(files, "First", "Rp__c", "RecordBeforeDelete", "Make", log("log"), 1)
	orderedFlow(files, "Second", "Rp__c", "RecordBeforeDelete", "Stop", `<customErrors><name>Stop</name><label>Stop</label>`+flowAt+`<customErrorMessages><errorMessage>stop</errorMessage><isFieldError>false</isFieldError></customErrorMessages></customErrors>`, 2)
	path := summaryRoot + "flows/Second.flow-meta.xml"
	files[path] = strings.Replace(files[path], `<object>Rp__c</object>`, `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>b</stringValue></value></filters><object>Rp__c</object>`, 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static List<Rp__c> rows() {
        List<Rp__c> rows = new List<Rp__c>{ new Rp__c(Name='a'), new Rp__c(Name='b'), new Rp__c(Name='c') };
        insert rows;
        return rows;
    }
    static String remove(List<Rp__c> rows) {
        Integer statements = Limits.getDmlStatements(), lines = Limits.getDmlRows();
        String text = '';
        for (Database.DeleteResult r : Database.delete(rows, false)) text += r.isSuccess() ? 'ok ' : 'no ';
        return text + (Limits.getDmlStatements() - statements) + '/' + (Limits.getDmlRows() - lines) + ' logs ' + [SELECT COUNT() FROM Rb__c];
    }
    @IsTest static void byFlow() { System.assertEquals('ok no ok 2/6 logs 2', remove(rows())); }
    @IsTest static void byLookup() {
        List<Rp__c> rows = rows(); rows[1].Name = 'd'; update rows;
        insert new Rb__c(Name='block', Parent__c=rows[1].Id);
        System.assertEquals('ok no ok 2/5 logs 3', remove(rows));
    }
}`)
	checkSummaryCases(t, files, 2)
}

// The caller holds the lookup to the loser that it saved before. A trigger on
// the loser gives the winner another parent, and that one stays.
func TestMergeKeepsTheParentThatATriggerStored(t *testing.T) {
	files := saveRepairFiles()
	saveRepairSource(files, "classes/RpState.cls", "ApexClass", `public class RpState { public static Id winner, parent; public static Boolean before = false; }`)
	saveRepairSource(files, "triggers/RpRepair.trigger", "ApexTrigger", `trigger RpRepair on Account (before delete, after delete) {
    if (RpState.winner != null && Trigger.isBefore == RpState.before) update new Account(Id=RpState.winner, ParentId=RpState.parent);
}`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void check(Boolean before, Boolean atomic) {
        Account a = new Account(Name='a'), b = new Account(Name='b'), c = new Account(Name='c');
        insert new List<Account>{ a, b, c };
        a.ParentId = b.Id; update a;
        RpState.winner = a.Id; RpState.parent = c.Id; RpState.before = before;
        a.Description = 'edited';
        Database.MergeResult r = Database.merge(a, b, atomic);
        System.assert(r.isSuccess(), String.valueOf(r.getErrors()));
        Account stored = [SELECT ParentId, Description FROM Account WHERE Id=:a.Id];
        System.assertEquals(c.Id, stored.ParentId);
        System.assertEquals('edited', stored.Description);
    }
    @IsTest static void after() { check(false, false); }
    @IsTest static void before() { check(true, false); }
    @IsTest static void atomic() { check(false, true); }
}`)
	checkSummaryCases(t, files, 3)
}

// A key that one readable and one hidden master share names the readable one. As
// for a single match, an update leaves out a master that cannot change.
func TestHiddenDuplicateOfALockedMaster(t *testing.T) {
	runSharingProgram(t, func(project string) {
		base := filepath.Join(project, "force-app", "main", "default")
		writeFile(t, filepath.Join(base, "objects", "JsP__c", "fields", "Code__c.field-meta.xml"), `<CustomField`+summaryNS+`<fullName>Code__c</fullName><label>Code</label><externalId>true</externalId><unique>false</unique><length>40</length><type>Text</type></CustomField>`)
		path := filepath.Join(base, "permissionsets", "JsUse.permissionset-meta.xml")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, path, strings.Replace(string(raw), "<fieldPermissions>", "<fieldPermissions><editable>true</editable><field>JsP__c.Code__c</field><readable>true</readable></fieldPermissions><fieldPermissions>", 1))
	}, `@IsTest private with sharing class SharingCheck {
 @TestSetup static void setup() {
 JsKit.setup();
 Map<String,String> codes = new Map<String,String>{'adm1'=>'mixed','own1'=>'single','own2'=>'mixed'};
 List<JsP__c> rows = [SELECT Id, Name FROM JsP__c WITH SYSTEM_MODE];
 for (JsP__c row : rows) row.Code__c = codes.get(row.Name);
 Database.update(rows, AccessLevel.SYSTEM_MODE);
 }
 @IsTest static void checkRows() {
 User actor = JsKit.u();
 System.runAs(actor) {
 Id own = JsKit.id('JsP__c','edit');
 JsC__c child = new JsC__c(Name='start', P__c=own);
 insert child;
 String single = JsKit.sr(Database.update(new JsC__c(Id=child.Id, Name='single', P__r=new JsP__c(Code__c='single')), false));
 String mixed = JsKit.sr(Database.update(new JsC__c(Id=child.Id, Name='mixed', P__r=new JsP__c(Code__c='mixed')), false));
 System.assertEquals(single, mixed);
 JsC__c stored = [SELECT Name, P__c FROM JsC__c WHERE Id=:child.Id];
 System.assertEquals(single == 'ok' ? 'mixed' : 'start', stored.Name);
 System.assertEquals(own, stored.P__c);
 }
 }
 }`)
}
