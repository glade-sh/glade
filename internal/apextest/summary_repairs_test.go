package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// TestParentSelfUpdateMatchesNative saves child rows in the before update trigger
// of their own parent, which cannot take a new roll-up then.
//
// NATIVE parent_self_update/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0.
func TestParentSelfUpdateMatchesNative(t *testing.T) {
	replayCapturedMethods(t, "testdata/conformance/parent_self_update", selfUpdateGaps)
}

// selfUpdateGaps still differ:
//   - flow methods: a before-save flow gives a parent a value that does not fit
//     (flow_date: a date that does not exist).
var selfUpdateGaps = []string{
	"flow_long", "flow_pick", "flow_small", "flow_ref", "flow_date",
}

// summaryRepairFiles has a parent and a child object for each of SUM, MIN and MAX.
// R__c is the roll-up of Amount__c, B__c the one of a formula over it that keeps
// blanks.
func summaryRepairFiles() map[string]string {
	const root, ns = "force-app/main/default/", ` xmlns="http://soap.sforce.com/2006/04/metadata">`
	files := map[string]string{"config/project-scratch-def.json": `{"edition":"Developer"}`}
	field := func(object, name, body string) {
		files[root+"objects/"+object+"/fields/"+name+".field-meta.xml"] = `<CustomField` + ns + `<fullName>` + name + `</fullName><label>` + name + `</label>` + body + `</CustomField>`
	}
	source := func(path, kind, text string) {
		files[root+path] = text
		files[root+path+"-meta.xml"] = `<` + kind + ns + `<apiVersion>62.0</apiVersion><status>Active</status></` + kind + `>`
	}
	for _, op := range []string{"sum", "min", "max"} {
		parent, child := "Sr"+op+"P__c", "Sr"+op+"C__c"
		for object, sharing := range map[string]string{parent: "ReadWrite", child: "ControlledByParent"} {
			files[root+"objects/"+object+"/"+object+".object-meta.xml"] = `<CustomObject` + ns + `<deploymentStatus>Deployed</deploymentStatus><label>` + object + `</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>` + object + `</pluralLabel><sharingModel>` + sharing + `</sharingModel></CustomObject>`
		}
		field(child, "P__c", `<referenceTo>`+parent+`</referenceTo><relationshipLabel>Rows</relationshipLabel><relationshipName>Rows</relationshipName><relationshipOrder>0</relationshipOrder><type>MasterDetail</type>`)
		field(child, "Amount__c", `<precision>10</precision><scale>0</scale><type>Number</type>`)
		field(child, "Mode__c", `<length>20</length><type>Text</type>`)
		field(child, "Twice__c", `<formula>Amount__c * 2</formula><formulaTreatBlanksAs>BlankAsBlank</formulaTreatBlanksAs><precision>10</precision><scale>0</scale><type>Number</type>`)
		field(parent, "Note__c", `<length>20</length><type>Text</type>`)
		for name, of := range map[string]string{"R__c": "Amount__c", "B__c": "Twice__c"} {
			field(parent, name, `<summarizedField>`+child+`.`+of+`</summarizedField><summaryForeignKey>`+child+`.P__c</summaryForeignKey><summaryOperation>`+op+`</summaryOperation><type>Summary</type>`)
		}
		source("triggers/Sr"+op+"Child.trigger", "ApexTrigger", fmt.Sprintf(`trigger Sr%sChild on %s (before insert, before update, before delete, after insert, after update, after delete, after undelete) {
    if (Sr.active) for (%s r : Trigger.isDelete ? Trigger.old : Trigger.new) {
        String mode = Sr.modes.containsKey(r.Id) ? Sr.modes.get(r.Id) : r.Mode__c;
        if (Trigger.isBefore ? mode == 'before' : mode == 'bad') r.addError('bad');
        if (Trigger.isAfter && mode == 'boom') throw new Sr.BoomException('boom');
        if (Trigger.isAfter && mode == 'back') Database.rollback(Sr.point);
    }
}`, op, child, child))
		files[root+"objects/"+child+"/validationRules/Refuse.validationRule-meta.xml"] = `<ValidationRule` + ns + `<fullName>Refuse</fullName><active>true</active><errorConditionFormula>Mode__c = "rule"</errorConditionFormula><errorMessage>rule</errorMessage></ValidationRule>`
		files[root+"flows/Sr"+op+".flow-meta.xml"] = `<Flow` + ns + `<actionCalls><name>Fail</name><label>Fail</label><locationX>0</locationX><locationY>0</locationY><actionName>SrFail</actionName><actionType>apex</actionType><flowTransactionModel>CurrentTransaction</flowTransactionModel><inputParameters><name>ids</name><value><elementReference>$Record.Id</elementReference></value></inputParameters></actionCalls><apiVersion>62.0</apiVersion><environments>Default</environments><label>Sr` + op + `</label><processType>AutoLaunchedFlow</processType><start><locationX>0</locationX><locationY>0</locationY><connector><targetReference>Fail</targetReference></connector><filterLogic>and</filterLogic><filters><field>Mode__c</field><operator>EqualTo</operator><value><stringValue>flow</stringValue></value></filters><object>` + child + `</object><recordTriggerType>CreateAndUpdate</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status></Flow>`
		source("triggers/Sr"+op+"Parent.trigger", "ApexTrigger", fmt.Sprintf(`trigger Sr%sParent on %s (before update) {
    if (Sr.active) for (%s p : Trigger.new) {
        Sr.runs++; p.Note__c = 'changed';
        if (Sr.refuse && p.Name == 'p') p.addError('refused');
        if (Sr.nest) { Sr.depth++; insert new %s(Name = 'n', P__c = p.Id, Amount__c = 0); }
    }
}`, op, parent, parent, child))
	}
	// SrtopG__c has the greatest total of its SrtopP__c, each the SUM of its rows.
	object := func(name, sharing string) {
		files[root+"objects/"+name+"/"+name+".object-meta.xml"] = `<CustomObject` + ns + `<deploymentStatus>Deployed</deploymentStatus><label>` + name + `</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>` + name + `</pluralLabel><sharingModel>` + sharing + `</sharingModel></CustomObject>`
	}
	object("SrtopG__c", "ReadWrite")
	object("SrtopP__c", "ControlledByParent")
	object("SrtopC__c", "ControlledByParent")
	for child, parent := range map[string]string{"SrtopP__c": "SrtopG__c", "SrtopC__c": "SrtopP__c"} {
		field(child, "P__c", `<referenceTo>`+parent+`</referenceTo><relationshipLabel>Rows</relationshipLabel><relationshipName>Rows</relationshipName><relationshipOrder>0</relationshipOrder><type>MasterDetail</type>`)
	}
	field("SrtopC__c", "Amount__c", `<precision>10</precision><scale>0</scale><type>Number</type>`)
	field("SrtopG__c", "Note__c", `<length>20</length><type>Text</type>`)
	field("SrtopP__c", "R__c", `<summarizedField>SrtopC__c.Amount__c</summarizedField><summaryForeignKey>SrtopC__c.P__c</summaryForeignKey><summaryOperation>sum</summaryOperation><type>Summary</type>`)
	field("SrtopG__c", "R__c", `<summarizedField>SrtopP__c.R__c</summarizedField><summaryForeignKey>SrtopP__c.P__c</summaryForeignKey><summaryOperation>max</summaryOperation><type>Summary</type>`)
	source("triggers/SrtopTop.trigger", "ApexTrigger", `trigger SrtopTop on SrtopG__c (before update) { if (Sr.active) { Sr.runs++; Trigger.new[0].Note__c = 'changed'; } }`)
	source("classes/Sr.cls", "ApexClass", `public class Sr {
    public static Boolean active = false, refuse = false, nest = false;
    public static Integer runs = 0, depth = 0;
    public static Map<Id, String> modes = new Map<Id, String>();
    public static Savepoint point;
    public class BoomException extends Exception {}
}`)
	source("classes/SrFail.cls", "ApexClass", `public class SrFail {
    @InvocableMethod(label='SrFail') public static void fail(List<Id> ids) { throw new Sr.BoomException('flow'); }
}`)
	source("classes/SrTest.cls", "ApexClass", summaryRepairClass)
	return files
}

const summaryRepairClass = `@IsTest
private class SrTest {
    static SObject row(String name, Map<String, Object> values) { SObject r = (SObject) Type.forName(name).newInstance(); for (String f : values.keySet()) r.put(f, values.get(f)); return r; }
    static SObject parent(String op) { SObject p = row('Sr' + op + 'P__c', new Map<String, Object>{'Name' => 'p'}); insert p; return p; }
    static SObject child(String op, SObject p, Decimal amount, String mode) { return row('Sr' + op + 'C__c', new Map<String, Object>{'Name' => 'c', 'P__c' => p.Id, 'Amount__c' => amount, 'Mode__c' => mode}); }
    static SObject change(SObject c, Decimal amount, String mode) { SObject r = c.getSObjectType().newSObject(c.Id); r.put('Amount__c', amount); r.put('Mode__c', mode); return r; }
    static List<SObject> of(String op, List<SObject> rows) { List<SObject> l = (List<SObject>) Type.forName('List<Sr' + op + 'C__c>').newInstance(); l.addAll(rows); return l; }
    static Object stored(String op, String field) { return Database.query('SELECT ' + field + ' FROM Sr' + op + 'P__c')[0].get(field); }

    // The first row, which holds the MIN or MAX, is refused. The other never holds
    // it, so the parent, which refuses everything, is not asked.
    static void survivor(String op, String how) {
        Integer sign = op == 'min' ? 1 : -1; SObject p = parent(op);
        SObject a = child(op, p, 1 * sign, null), b = child(op, p, 3 * sign, null);
        insert of(op, new List<SObject>{a, b});
        Sr.active = true; Sr.refuse = true;
        List<Boolean> ok = new List<Boolean>();
        if (how == 'insert' || how == 'upsertNew') {
            List<SObject> l = of(op, new List<SObject>{child(op, p, 0, 'bad'), child(op, p, 5 * sign, null)});
            if (how == 'insert') for (Database.SaveResult r : Database.insert(l, false)) ok.add(r.isSuccess());
            else for (Database.UpsertResult r : Database.upsert(l, false)) ok.add(r.isSuccess());
        } else {
            List<SObject> l = of(op, new List<SObject>{change(a, 10 * sign, 'bad'), change(b, 4 * sign, null)});
            if (how == 'update') for (Database.SaveResult r : Database.update(l, false)) ok.add(r.isSuccess());
            else for (Database.UpsertResult r : Database.upsert(l, false)) ok.add(r.isSuccess());
        }
        System.assertEquals(new List<Boolean>{false, true}, ok, op + ' ' + how);
        System.assertEquals(1 * sign, stored(op, 'R__c'));
    }
    @IsTest static void survivorMin() { survivor('min', 'insert'); }
    @IsTest static void survivorMinUpdate() { survivor('min', 'update'); }
    @IsTest static void survivorMinUpsert() { survivor('min', 'upsert'); }
    @IsTest static void survivorMinUpsertNew() { survivor('min', 'upsertNew'); }
    @IsTest static void survivorMax() { survivor('max', 'insert'); }
    @IsTest static void survivorMaxUpdate() { survivor('max', 'update'); }
    @IsTest static void survivorMaxUpsert() { survivor('max', 'upsert'); }
    @IsTest static void survivorMaxUpsertNew() { survivor('max', 'upsertNew'); }
    // A survivor that held the value with a tie still asks.
    @IsTest static void survivorTie() {
        SObject p = parent('min'), a = child('min', p, 1, null), b = child('min', p, 1, null);
        insert of('min', new List<SObject>{a, b}); Sr.active = true;
        Database.upsert(of('min', new List<SObject>{change(a, 10, 'bad'), change(b, 4, null)}), false);
        System.assertEquals(1, stored('min', 'R__c')); System.assertEquals('changed', stored('min', 'Note__c'));
    }
    // A row out of the recycle bin asks always.
    static void undeleted(String op) {
        SObject p = parent(op), a = child(op, p, 1, 'bad'), b = child(op, p, 3, null), c = child(op, p, op == 'min' ? 0 : 9, null);
        insert of(op, new List<SObject>{a, b, c}); delete of(op, new List<SObject>{a, b}); Sr.active = true;
        List<Database.UndeleteResult> r = Database.undelete(of(op, new List<SObject>{a, b}), false);
        System.assert(!r[0].isSuccess() && r[1].isSuccess(), '' + r); System.assertEquals('changed', stored(op, 'Note__c'));
    }
    @IsTest static void undeletedMin() { undeleted('min'); }
    @IsTest static void undeletedMax() { undeleted('max'); }

    // NATIVE parents_and_totals_rows childParentZero and childParentZeroRefusing.
    @IsTest static void deletedParent() {
        SObject p = parent('sum'), c = child('sum', p, 0, null); insert c; Sr.active = true;
        delete new List<SObject>{c, p}; System.assertEquals(1, Sr.runs);
        Sr.active = false; undelete p; System.assertEquals('changed', stored('sum', 'Note__c'));
    }
    @IsTest static void deletedRefusingParent() {
        SObject p = parent('sum'), c = child('sum', p, 0, null); insert c; Sr.active = true; Sr.refuse = true;
        try { delete new List<SObject>{c, p}; System.assert(false); }
        catch (DmlException e) {
            System.assertEquals(0, e.getDmlIndex(0));
            System.assertEquals('refused', e.getDmlMessage(0));
        }
        System.assertEquals(1, [SELECT COUNT() FROM SrsumP__c]);
        System.assertEquals(1, [SELECT COUNT() FROM SrsumC__c]);
    }

    static void deletedTop(List<Decimal> under) {
        SrtopG__c g = new SrtopG__c(Name = 'g'); insert g;
        List<SrtopP__c> p = new List<SrtopP__c>{new SrtopP__c(Name = 'a', P__c = g.Id), new SrtopP__c(Name = 'b', P__c = g.Id)}; insert p;
        List<SrtopC__c> c = new List<SrtopC__c>();
        for (Decimal amount : under) c.add(new SrtopC__c(Name = 'c', P__c = p[0].Id, Amount__c = amount));
        insert c; insert new SrtopC__c(Name = 'e', P__c = p[1].Id, Amount__c = 9);
        List<SObject> gone = new List<SObject>(); gone.addAll((List<SObject>) c); gone.add(g);
        Sr.active = true; delete gone; System.assertEquals(0, Sr.runs);
        System.assertEquals(0, [SELECT COUNT() FROM SrtopP__c]);
        Sr.active = false; undelete g;
        System.assertEquals(9, [SELECT R__c FROM SrtopG__c].R__c);
        System.assertEquals(0, [SELECT R__c FROM SrtopP__c WHERE Name = 'a'].R__c);
        System.assertEquals(0, [SELECT COUNT() FROM SrtopC__c WHERE Name = 'c']);
    }
    @IsTest static void deletedGrandparentOfOneRow() { deletedTop(new List<Decimal>{4}); }
    @IsTest static void deletedGrandparentOfSeveralRows() { deletedTop(new List<Decimal>{1, 4, 2}); }

    @IsTest static void deletedGrandparent() {
        SrtopG__c g = new SrtopG__c(Name = 'g'); insert g;
        List<SrtopP__c> p = new List<SrtopP__c>{new SrtopP__c(Name = 'a', P__c = g.Id), new SrtopP__c(Name = 'b', P__c = g.Id)}; insert p;
        List<SrtopC__c> c = new List<SrtopC__c>{new SrtopC__c(Name = 'c', P__c = p[0].Id, Amount__c = 1), new SrtopC__c(Name = 'd', P__c = p[0].Id, Amount__c = 4), new SrtopC__c(Name = 'e', P__c = p[1].Id, Amount__c = 5)}; insert c;
        Sr.active = true; delete new List<SObject>{c[0], g}; System.assertEquals(0, Sr.runs);
        Sr.active = false; undelete g; System.assertEquals(null, [SELECT Note__c FROM SrtopG__c].Note__c);
    }

    static void blank(String op, Integer sign) {
        SObject p = parent(op), five = child(op, p, 5 * sign, null);
        insert of(op, new List<SObject>{five, child(op, p, null, null)});
        System.assertEquals(10 * sign, stored(op, 'B__c'));
        update change(five, null, null); Object none = stored(op, 'B__c');
        System.assertEquals(op == 'sum' ? 0 : null, none);
    }
    @IsTest static void blankMin() { blank('min', 1); }
    @IsTest static void blankMax() { blank('max', -1); }
    @IsTest static void blankSum() { blank('sum', 1); }

    // Every way to refuse a save or to take it back, for a row that leaves the
    // roll-up of p as it is. A list also saves a row of q. The parent p, its rows
    // and its note are as before.
    static void refusals(String how, Boolean all) {
        Boolean stored = how == 'update' || how == 'upsertOld', isDelete = how == 'delete' || how == 'undelete';
        String op = stored ? 'min' : 'sum'; List<String> wrong = new List<String>();
        for (String mode : new List<String>{'before', 'rule', 'bad', 'flow', 'boom', 'back', 'parent'}) for (Boolean isList : new List<Boolean>{false, true}) {
            if (isDelete && (mode == 'rule' || mode == 'flow') || how == 'undelete' && mode == 'before') continue;
            Sr.active = false; Sr.refuse = mode == 'parent';
            SObject p = parent(op), q = row('Sr' + op + 'P__c', new Map<String, Object>{'Name' => 'q'}); insert q;
            SObject a = child(op, p, stored ? 1 : 0, null), b = child(op, q, stored ? 1 : 0, null);
            if (stored) insert of(op, new List<SObject>{a, child(op, p, 1, null), b, child(op, q, 1, null)});
            if (isDelete) insert of(op, new List<SObject>{a, b});
            if (how == 'undelete') delete of(op, new List<SObject>{a, b});
            if (isDelete) Sr.modes.put(a.Id, mode);
            if (stored) { a = change(a, 2, mode); b = change(b, 2, null); } else if (!isDelete) a.put('Mode__c', mode);
            String before = state(op, p);
            Sr.active = true; Sr.point = Database.setSavepoint(); String result = '';
            try {
                List<SObject> l = of(op, new List<SObject>{a, b});
                if (how == 'insert') { if (isList) Database.insert(l, all); else Database.insert(a, all); }
                if (how == 'update') { if (isList) Database.update(l, all); else Database.update(a, all); }
                if (how.startsWith('upsert')) upserted(l, a, isList, all);
                if (how == 'delete') { if (isList) Database.delete(l, all); else Database.delete(a, all); }
                if (how == 'undelete') { if (isList) Database.undelete(l, all); else Database.undelete(a, all); }
            } catch (DmlException e) { result = ' thrown'; }
            String after = state(op, p);
            if (before != after) wrong.add(how + ' ' + mode + (isList ? ' list' : ' scalar') + (all ? ' all' : ' part') + result + ': ' + before + ' -> ' + after);
        }
        System.assert(wrong.isEmpty(), '\n' + String.join(wrong, '\n'));
    }
    static void upserted(List<SObject> l, SObject a, Boolean isList, Boolean all) {
        if (l instanceof List<SrminC__c>) { if (isList) Database.upsert((List<SrminC__c>) l, all); else Database.upsert((SrminC__c) a, all); }
        else { if (isList) Database.upsert((List<SrsumC__c>) l, all); else Database.upsert((SrsumC__c) a, all); }
    }
    static String state(String op, SObject p) {
        SObject r = Database.query('SELECT R__c, Note__c, (SELECT Amount__c, Mode__c FROM Rows__r ORDER BY Id) FROM Sr' + op + 'P__c WHERE Id = \'' + p.Id + '\'');
        String s = r.get('R__c') + ' ' + r.get('Note__c'); List<SObject> rows = r.getSObjects('Rows__r');
        if (rows != null) for (SObject c : rows) s += ' ' + c.get('Amount__c') + '/' + c.get('Mode__c');
        return s;
    }
    @IsTest static void insertPart() { refusals('insert', false); }
    @IsTest static void insertAll() { refusals('insert', true); }
    @IsTest static void updatePart() { refusals('update', false); }
    @IsTest static void updateAll() { refusals('update', true); }
    @IsTest static void upsertNewPart() { refusals('upsertNew', false); }
    @IsTest static void upsertNewAll() { refusals('upsertNew', true); }
    @IsTest static void upsertOldPart() { refusals('upsertOld', false); }
    @IsTest static void upsertOldAll() { refusals('upsertOld', true); }
    @IsTest static void deletePart() { refusals('delete', false); }
    @IsTest static void deleteAll() { refusals('delete', true); }
    @IsTest static void undeletePart() { refusals('undelete', false); }
    @IsTest static void undeleteAll() { refusals('undelete', true); }

    @IsTest static void nested() {
        SObject p = parent('sum'); Sr.active = true; Sr.nest = true; String message;
        try { update p.getSObjectType().newSObject(p.Id); } catch (DmlException e) { message = e.getMessage(); }
        System.assert(message.contains('SELF_REFERENCE_FROM_TRIGGER'), message); System.assertEquals(1, Sr.depth);
    }
}
`

// TestSummaryRepairs has the forms of the review of the equal totals: a row that
// is undone, a parent that the statement deletes too, blank formulas and a parent
// in its own trigger. The refusals methods are a table over all ways to take a row
// back.
func TestSummaryRepairs(t *testing.T) {
	run := Run(newConformanceProjectCache(t).index(t, "62.0", summaryRepairFiles()), Options{NoDiskCache: true})
	for _, suite := range run.Suites {
		for _, result := range suite.Cases {
			if result.Problem != nil {
				t.Errorf("%s: %s", result.MethodName, result.Problem.Message)
			}
		}
	}
	if want := strings.Count(summaryRepairClass, "@IsTest static"); run.Summary().Passed != want {
		t.Errorf("%d of %d tests passed", run.Summary().Passed, want)
	}
}
