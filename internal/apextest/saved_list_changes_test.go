package apextest

import (
	"fmt"
	"strings"
	"testing"
)

const savedListShelf = `public class ListShelf {
    public static List<SObject> callers; // the list that is being saved, for the first trigger call
    public static SObject other;
    public static String change;

    public static void alter(List<SObject> rows, String how, SObject other) {
        if (how == 'add') { rows.add(other); }
        if (how == 'insertFirst') { rows.add(0, other); }
        if (how == 'removeFirst') { rows.remove(0); }
        if (how == 'removeLast') { rows.remove(rows.size() - 1); }
        if (how == 'clear') { rows.clear(); }
        if (how == 'replaceFirst') { rows[0] = other; }
        if (how == 'replaceLast') { rows[rows.size() - 1] = other; }
        if (how == 'reverse' || how == 'refill') {
            List<SObject> turned = new List<SObject>();
            for (Integer i = rows.size() - 1; i >= 0; i--) { turned.add(rows[i]); }
            if (how == 'refill') { rows.clear(); rows.addAll(turned); }
            else { for (Integer i = 0; i < turned.size(); i++) { rows[i] = turned[i]; } }
        }
    }
    // After the save of a record: its fields are cleared, or it gets another Id.
    public static List<Account> saved;
    public static String afterwards;
    public static void actAfter() {
        String how = afterwards;
        afterwards = null;
        if (how == 'clear') { saved[1].clear(); }
        if (how == 'otherId') { saved[1].Id = saved[0].Id; }
    }
    public static void act() {
        List<SObject> rows = callers;
        callers = null;
        if (rows != null) { alter(rows, change, other); }
    }
}`

const savedListTrigger = `trigger ListShelfTrigger on Account (before insert, before update, after insert, after update) {
    if (Trigger.isAfter) { ListShelf.actAfter(); return; }
    ListShelf.act();
    for (Account a : Trigger.new) { if (a.Name == 'refused') { a.addError('refused'); } }
}`

const savedListTests = `@IsTest
private class ListShelfTest {
    private static List<Account> rows(String op, Integer n) {
        List<Account> made = new List<Account>(), old = new List<Account>();
        for (Integer i = 0; i < n; i++) {
            made.add(new Account(Name = op + ' ' + i));
            if (op == 'update' || (op == 'upsert' && Math.mod(i, 2) == 0)) { old.add(made[i]); }
        }
        insert old;
        return made;
    }
    // The list has what the trigger made of it, and each record its own Id.
    private static void check(String at, List<Account> saved, List<SObject> want, List<Account> kept) {
        System.assertEquals(want.size(), saved.size(), at);
        for (Integer i = 0; i < want.size(); i++) { System.assert(want[i] === saved[i], at + ', place ' + i); }
        Map<Id, String> names = new Map<Id, String>();
        for (Account a : [SELECT Id, Name FROM Account]) { names.put(a.Id, a.Name); }
        for (Account a : kept) { System.assertEquals(a.Name, names.get(a.Id), at); }
        System.assertEquals(null, ListShelf.other.Id, at);
    }
    private static List<SObject> start(String change, List<SObject> saved) {
        ListShelf.other = new Account(Name = 'other');
        ListShelf.change = change;
        ListShelf.callers = saved;
        List<SObject> want = new List<SObject>(saved);
        ListShelf.alter(want, change, ListShelf.other);
        return want;
    }
    private static void statement(String op, String change, Integer n) {
        List<Account> saved = rows(op, n), kept = new List<Account>(saved);
        List<SObject> want = start(change, saved);
        if (op == 'insert') { insert saved; } else if (op == 'update') { update saved; } else { upsert saved; }
        check(op + ' ' + change + ' ' + n, saved, want, kept);
    }
    private static void database(String op, String change, Integer n) {
        List<Account> saved = rows(op, n), kept = new List<Account>(saved);
        List<SObject> want = start(change, saved);
        List<Id> ids = new List<Id>();
        if (op == 'insert') { for (Database.SaveResult r : Database.insert(saved, false)) { ids.add(r.getId()); } }
        else if (op == 'update') { for (Database.SaveResult r : Database.update(saved, false)) { ids.add(r.getId()); } }
        else { for (Database.UpsertResult r : Database.upsert(saved, false)) { ids.add(r.getId()); } }
        check('Database ' + op + ' ' + change + ' ' + n, saved, want, kept);
        System.assertEquals(n, ids.size());
        for (Integer i = 0; i < n; i++) { System.assertEquals(kept[i].Id, ids[i], 'result ' + i); }
    }
    // One row is refused: the others go through the triggers once more.
    private static void refused(String op, String change, Integer n) {
        List<Account> saved = rows(op, n), kept = new List<Account>(saved);
        kept[0].Name = 'refused';
        Id before = kept[0].Id;
        List<SObject> want = start(change, saved);
        Integer good = 0;
        if (op == 'insert') { for (Database.SaveResult r : Database.insert(saved, false)) { good += r.isSuccess() ? 1 : 0; } }
        else if (op == 'update') { for (Database.SaveResult r : Database.update(saved, false)) { good += r.isSuccess() ? 1 : 0; } }
        else { for (Database.UpsertResult r : Database.upsert(saved, false)) { good += r.isSuccess() ? 1 : 0; } }
        System.assertEquals(n - 1, good);
        System.assertEquals(before, kept.remove(0).Id);
        check('refused ' + op + ' ' + change + ' ' + n, saved, want, kept);
    }
    // The error names the row by its place in the list that was given.
    private static void thrown(String change) {
        List<Account> saved = rows('update', 3), kept = new List<Account>(saved);
        kept[1].Name = 'refused';
        start(change, saved);
        try { update saved; System.assert(false, 'saved'); }
        catch (DmlException e) {
            System.assertEquals(1, e.getNumDml());
            System.assertEquals(1, e.getDmlIndex(0));
            System.assertEquals(kept[1].Id, e.getDmlId(0));
        }
    }
    private static void all(String change) {
        for (String op : new List<String>{ 'insert', 'update', 'upsert' }) { statement(op, change, 3); database(op, change, 3); refused(op, change, 3); }
        statement('insert', change, 201);
        refused('update', change, 201);
        thrown(change);
    }
TESTS
    // The statement has the last word on the Ids of its records.
    @IsTest static void idsAfterTheTriggers() {
        for (String op : new List<String>{ 'insert', 'update', 'upsert' }) {
            for (String how : new List<String>{ 'clear', 'otherId' }) {
                List<Account> saved = rows(op, 3);
                ListShelf.saved = saved;
                ListShelf.afterwards = how;
                if (op == 'insert') { insert saved; } else if (op == 'update') { update saved; } else { upsert saved; }
                System.assertEquals(null, ListShelf.afterwards);
                for (Integer i = 0; i < 3; i++) { System.assertEquals(op + ' ' + i, [SELECT Name FROM Account WHERE Id = :saved[i].Id].Name, how); }
            }
        }
    }
    // The rows of a list of SObject, saved by a trigger that runs in a save.
    @IsTest static void inAnotherSave() {
        List<SObject> contacts = new List<SObject>{ new Contact(LastName = 'one'), new Contact(LastName = 'two') };
        insert contacts;
        List<Account> kept = new List<Account>();
        for (SObject row : ContactShelf.saved) { kept.add((Account) row); }
        System.assertEquals(3, kept.size());
        System.assertEquals('inner 0', [SELECT Name FROM Account WHERE Id = :kept[0].Id].Name);
        System.assertEquals('inner 1', [SELECT Name FROM Account WHERE Id = :kept[1].Id].Name);
        System.assertEquals(null, ListShelf.other.Id);
        System.assertEquals('two', [SELECT LastName FROM Contact WHERE Id = :contacts[1].Id].LastName);
    }
}`

// A trigger can hold the very list that is being saved and change it. The save
// goes on with the records it was given: each gets its own Id, results and
// errors follow their places, and the list keeps what the trigger made of it.
// NATIVE trigger_writes_to_saved_list/org.tsv shows it for add, remove, clear
// and replace.
func TestATriggerChangesTheListThatIsBeingSaved(t *testing.T) {
	changes := []string{"add", "insertFirst", "removeFirst", "removeLast", "clear", "replaceFirst", "replaceLast", "reverse", "refill"}
	var tests strings.Builder
	for _, change := range changes {
		fmt.Fprintf(&tests, "    @IsTest static void %s() { all('%[1]s'); }\n", change)
	}
	const api = "67.0"
	classes := map[string]string{
		"ListShelf":     savedListShelf,
		"ContactShelf":  `public class ContactShelf { public static List<SObject> saved; }`,
		"ListShelfTest": strings.Replace(savedListTests, "TESTS\n", tests.String(), 1),
	}
	const meta = "<ApexTrigger><apiVersion>" + api + "</apiVersion></ApexTrigger>"
	index := flowRefsIndex(t, api, classes, map[string]string{
		"force-app/main/default/triggers/ListShelfTrigger.trigger":          savedListTrigger,
		"force-app/main/default/triggers/ListShelfTrigger.trigger-meta.xml": meta,
		"force-app/main/default/triggers/ContactShelfTrigger.trigger": `trigger ContactShelfTrigger on Contact (after insert) {
    ContactShelf.saved = new List<SObject>{ new Account(Name = 'inner 0'), new Account(Name = 'inner 1') };
    ListShelf.other = new Account(Name = 'other');
    ListShelf.change = 'add';
    ListShelf.callers = ContactShelf.saved;
    insert ContactShelf.saved;
}`,
		"force-app/main/default/triggers/ContactShelfTrigger.trigger-meta.xml": meta,
	})
	ran := 0
	for _, suite := range Run(index, Options{SelectedClasses: []string{"ListShelfTest"}, NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			ran++
			if c.Problem != nil {
				t.Errorf("%s: %s", c.MethodName, c.Problem.Message)
			}
		}
	}
	if ran != len(changes)+2 {
		t.Errorf("%d methods ran, want %d", ran, len(changes)+2)
	}
}
