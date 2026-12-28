package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// saveRepairFiles has a master with a COUNT, its details, their details, and an
// object whose optional lookups restrict the delete of either end.
func saveRepairFiles() map[string]string {
	files := map[string]string{"config/project-scratch-def.json": `{"edition":"Developer"}`}
	for name, sharing := range map[string]string{"Rp__c": "ReadWrite", "Rm__c": "ControlledByParent", "Rg__c": "ControlledByParent", "Rb__c": "ReadWrite"} {
		files[summaryRoot+"objects/"+name+"/"+name+".object-meta.xml"] = `<CustomObject` + summaryNS + `<deploymentStatus>Deployed</deploymentStatus><label>` + name + `</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>` + name + `</pluralLabel><sharingModel>` + sharing + `</sharingModel></CustomObject>`
	}
	for child, parent := range map[string]string{"Rm__c": "Rp__c", "Rg__c": "Rm__c"} {
		summaryField(files, child, "P__c", `<referenceTo>`+parent+`</referenceTo><relationshipLabel>Rows</relationshipLabel><relationshipName>Rows</relationshipName><relationshipOrder>0</relationshipOrder><type>MasterDetail</type>`)
	}
	for name, parent := range map[string]string{"Line__c": "Rg__c", "Parent__c": "Rp__c"} {
		summaryField(files, "Rb__c", name, `<deleteConstraint>Restrict</deleteConstraint><referenceTo>`+parent+`</referenceTo><relationshipLabel>Blocks</relationshipLabel><relationshipName>Blocks</relationshipName><type>Lookup</type>`)
	}
	summaryField(files, "Rm__c", "Amount__c", `<precision>10</precision><scale>0</scale><type>Number</type>`)
	summaryField(files, "Rp__c", "Count__c", `<summaryForeignKey>Rm__c.P__c</summaryForeignKey><summaryOperation>count</summaryOperation><type>Summary</type>`)
	summaryField(files, "Rp__c", "Total__c", `<summarizedField>Rm__c.Amount__c</summarizedField><summaryForeignKey>Rm__c.P__c</summaryForeignKey><summaryOperation>sum</summaryOperation><type>Summary</type>`)
	summaryField(files, "Rp__c", "Seen__c", `<precision>10</precision><scale>0</scale><type>Number</type>`)
	return files
}

func saveRepairSource(files map[string]string, path, kind, text string) {
	files[summaryRoot+path] = text
	files[summaryRoot+path+"-meta.xml"] = `<` + kind + summaryNS + `<apiVersion>62.0</apiVersion><status>Active</status></` + kind + `>`
}

// A detail whose cascade is refused comes back. The parent and its trigger
// count it again, and keep the count of the detail that went before it.
func TestPartialDeleteCountsTheRefusedDetail(t *testing.T) {
	files := saveRepairFiles()
	saveRepairSource(files, "triggers/RpSeen.trigger", "ApexTrigger", `trigger RpSeen on Rp__c (before update) {
    for (Rp__c p : Trigger.new) p.Seen__c = p.Count__c;
}`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static List<Rm__c> rows(Rp__c first, Rp__c second) {
        List<Rm__c> rows = new List<Rm__c>{ new Rm__c(Name='good', P__c=first.Id, Amount__c=1), new Rm__c(Name='bad', P__c=second.Id, Amount__c=10), new Rm__c(Name='last', P__c=first.Id, Amount__c=100) };
        insert rows;
        Rg__c line = new Rg__c(Name='line', P__c=rows[1].Id);
        insert line;
        insert new Rb__c(Name='block', Line__c=line.Id);
        return rows;
    }
    static void check(Id id, Integer count, Integer total) {
        Rp__c p = [SELECT Count__c, Total__c, Seen__c FROM Rp__c WHERE Id=:id];
        System.assertEquals(count + '/' + total + '/' + count, p.Count__c.intValue() + '/' + p.Total__c.intValue() + '/' + p.Seen__c.intValue());
    }
    static void remove(List<Rm__c> rows, List<Boolean> expected) {
        List<Database.DeleteResult> results = Database.delete(rows, false);
        for (Integer i = 0; i < rows.size(); i++) System.assertEquals(expected[i], results[i].isSuccess(), rows[i].Name);
    }
    @IsTest static void oneParent() {
        Rp__c p = new Rp__c(Name='p'); insert p;
        List<Rm__c> rows = rows(p, p);
        remove(new List<Rm__c>{ rows[0], rows[1] }, new List<Boolean>{ true, false });
        check(p.Id, 2, 110);
    }
    @IsTest static void refusedInTheMiddle() {
        Rp__c p = new Rp__c(Name='p'); insert p;
        remove(rows(p, p), new List<Boolean>{ true, false, true });
        check(p.Id, 1, 10);
    }
    @IsTest static void twoParents() {
        Rp__c p = new Rp__c(Name='p'), q = new Rp__c(Name='q'); insert new List<Rp__c>{ p, q };
        List<Rm__c> rows = rows(p, q);
        remove(new List<Rm__c>{ rows[0], rows[1] }, new List<Boolean>{ true, false });
        check(p.Id, 1, 100);
        check(q.Id, 1, 10);
    }
}`)
	checkSummaryCases(t, files, 3)
}

// The interview of the first row links an unlinked blocker to it. The batch of
// interviews saves that link before the delete, and the link refuses the delete.
func TestBeforeDeleteFlowLinksARestrictingLookup(t *testing.T) {
	files := saveRepairFiles()
	files[summaryRoot+"flows/RpLink.flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><interviewLabel>RpLink</interviewLabel><label>RpLink</label><processType>AutoLaunchedFlow</processType>
<recordUpdates><name>Link</name><label>Link</label><locationX>0</locationX><locationY>0</locationY><filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>block</stringValue></value></filters><inputAssignments><field>Parent__c</field><value><elementReference>$Record.Id</elementReference></value></inputAssignments><object>Rb__c</object></recordUpdates>
<start><locationX>0</locationX><locationY>0</locationY><connector><targetReference>Link</targetReference></connector><filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>a</stringValue></value></filters><object>Rp__c</object><recordTriggerType>Delete</recordTriggerType><triggerType>RecordBeforeDelete</triggerType></start><status>Active</status></Flow>`
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void linked() {
        Rp__c a = new Rp__c(Name='a'), b = new Rp__c(Name='b');
        insert new List<Rp__c>{ a, b };
        insert new Rb__c(Name='block');
        List<Database.DeleteResult> results = Database.delete(new List<Rp__c>{ a, b }, false);
        System.assertEquals(false, results[0].isSuccess());
        System.assertEquals(StatusCode.DELETE_FAILED, results[0].getErrors()[0].getStatusCode());
        System.assertEquals(true, results[1].isSuccess());
        System.assertEquals('a', [SELECT Name FROM Rp__c].Name);
        System.assertEquals(null, [SELECT Parent__c FROM Rb__c].Parent__c);
    }
}`)
	checkSummaryCases(t, files, 1)
}

// NATIVE save_of_a_record_ring/org.tsv RingT.updateItselfById has the refusal.
// A refused row keeps nothing that its before trigger saved.
func TestSelfParentRefusalTakesTheTriggerWritesBack(t *testing.T) {
	files := saveRepairFiles()
	saveRepairSource(files, "triggers/RpMark.trigger", "ApexTrigger", `trigger RpMark on Account (before update) {
    for (Account a : Trigger.new) insert new Contact(LastName='marker ' + a.Name);
}`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void alone() {
        Account a = new Account(Name='a'); insert a;
        a.ParentId = a.Id;
        Database.SaveResult r = Database.update(a, false);
        System.assertEquals(StatusCode.CIRCULAR_DEPENDENCY, r.getErrors()[0].getStatusCode());
        System.assertEquals(0, [SELECT COUNT() FROM Contact]);
    }
    @IsTest static void besideAnother() {
        Account a = new Account(Name='a'), b = new Account(Name='b'); insert new List<Account>{ a, b };
        a.ParentId = a.Id; b.Description = 'edited';
        List<Database.SaveResult> r = Database.update(new List<Account>{ a, b }, false);
        System.assertEquals(false, r[0].isSuccess());
        System.assertEquals(true, r[1].isSuccess());
        System.assertEquals('marker b', [SELECT LastName FROM Contact].LastName);
        System.assertEquals('edited', [SELECT Description FROM Account WHERE Id=:b.Id].Description);
    }
}`)
	checkSummaryCases(t, files, 2)
}

// NATIVE parent_by_shared_external_id/org.tsv has the refusal of a key that two
// records share. No row has records that the user cannot read, so those do not
// count, and a key of hidden records alone names one of them as in v0.5.4.
func TestSharedExternalIDHidesUnreadableParents(t *testing.T) {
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
 Map<String,String> codes = new Map<String,String>{'adm1'=>'hidden','adm2'=>'hidden','adm3'=>'mixed','own1'=>'mixed','own2'=>'three','read'=>'three','edit'=>'pair'};
 List<JsP__c> rows = [SELECT Id, Name FROM JsP__c WITH SYSTEM_MODE];
 for (JsP__c row : rows) row.Code__c = codes.get(row.Name);
 rows.add(new JsP__c(Name='adm4', N__c=1, Code__c='three'));
 Database.upsert(rows, AccessLevel.SYSTEM_MODE);
 }
 static Database.SaveResult save(String code) {
 return Database.insert(new JsL__c(Name=code, P__r=new JsP__c(Code__c=code)), false);
 }
 @IsTest static void checkRows() {
 User actor = JsKit.u();
 System.runAs(actor) {
 Database.SaveResult r = save('hidden');
 System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', JsKit.sr(r));
 for (String n : new List<String>{'adm1','adm2'}) System.assert(!r.getErrors()[0].getMessage().contains(JsKit.id('JsP__c',n)));
 r = save('mixed');
 System.assertEquals('ok', JsKit.sr(r));
 System.assertEquals(JsKit.id('JsP__c','own1'), [SELECT P__c FROM JsL__c WHERE Id=:r.getId() WITH SYSTEM_MODE].P__c);
 r = save('three');
 System.assertEquals('DUPLICATE_EXTERNAL_ID', JsKit.sr(r));
 String message = r.getErrors()[0].getMessage();
 System.assert(message.contains(JsKit.id('JsP__c','own2')) && message.contains(JsKit.id('JsP__c','read')), message);
 System.assert(!message.contains(JsKit.id('JsP__c','adm4')), message);
 }
 }
 }`)
}

// The triggers on the loser run before the save of the winner. Fields that the
// caller did not give keep what those triggers saved.
func TestMergeKeepsWinnerEditsOfTheLosersTriggers(t *testing.T) {
	files := saveRepairFiles()
	saveRepairSource(files, "classes/RpState.cls", "ApexClass", `public class RpState {
    public static Id winner; public static Boolean before = false; public static String old, now;
}`)
	saveRepairSource(files, "triggers/RpWinner.trigger", "ApexTrigger", `trigger RpWinner on Account (before delete, after delete, after update) {
    if (Trigger.isUpdate) { RpState.old = Trigger.old[0].Description; RpState.now = Trigger.new[0].Description; }
    else if (RpState.winner != null && Trigger.isBefore == RpState.before) update new Account(Id=RpState.winner, Description='new');
}`)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void check(Boolean before) {
        Account a = new Account(Name='winner', Description='old', Site='kept'), b = new Account(Name='loser');
        insert new List<Account>{ a, b };
        RpState.winner = a.Id; RpState.before = before;
        System.assert(Database.merge(new Account(Id=a.Id, Name='edited'), b).isSuccess());
        a = [SELECT Name, Description, Site FROM Account];
        System.assertEquals('edited new kept', a.Name + ' ' + a.Description + ' ' + a.Site);
        System.assertEquals('new new', RpState.old + ' ' + RpState.now);
    }
    @IsTest static void afterDelete() { check(false); }
    @IsTest static void beforeDelete() { check(true); }
}`)
	checkSummaryCases(t, files, 2)
}

// Text that begins with the Id of the loser is no lookup.
func TestMergeKeepsTextThatBeginsWithTheLosersId(t *testing.T) {
	files := saveRepairFiles()
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void text() {
        Account a = new Account(Name='winner'), b = new Account(Name='loser');
        insert new List<Account>{ a, b };
        a.Description = b.Id + '-old'; a.ParentId = b.Id;
        update a;
        a.Description = b.Id + '-new';
        System.assert(Database.merge(a, b).isSuccess());
        a = [SELECT Description, ParentId FROM Account];
        System.assertEquals(b.Id + '-new', a.Description);
        System.assertNotEquals(b.Id, a.ParentId);
    }
}`)
	checkSummaryCases(t, files, 1)
}
