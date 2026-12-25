package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const savedInputState = `public class SaveWatch {
    public static List<Account> callers;
    public static Boolean watching = false, refuse = false;
    public static String meddle = '';
    public static Integer calls = 0, target = 0;
    public static List<String> log = new List<String>();

    // What code outside the save reads in a record of the list that is being
    // saved: whether it has an Id, its two fields, and the fields it lists.
    public static String row(Account a) {
        List<String> keys = new List<String>();
        for (String key : a.getPopulatedFieldsAsMap().keySet()) { keys.add(key.left(1)); }
        keys.sort();
        return (a.Id == null ? '-' : 'id') + (a.isClone() ? '/clone' : '') + (a.hasErrors() ? '/errors' : '') + ' ' + a.Description + (a.Phone == null ? '' : '+' + a.Phone) + ' ' + String.join(keys, '');
    }
    public static String rows() {
        return row(callers[0]) + ', ' + (callers.size() > 2 ? row(callers[1]) + ', ' : '') + (callers.size() > 1 ? row(callers[callers.size() - 1]) : '');
    }
    public static void seen(String at) {
        calls++;
        String line = at + ': ' + rows();
        if (log.isEmpty() || log[log.size() - 1] != line) { log.add(line); }
        if (meddle == at.left(1) && calls <= 2) {
            callers[target].Description = 'trigger';
            callers[target].Phone = '4711';
        }
    }
}`

const savedInputTrigger = `trigger SaveWatchTrigger on Account (before insert, after insert, before update, after update) {
    if (SaveWatch.watching) {
        SaveWatch.seen((Trigger.isBefore ? 'b' : 'a') + (Trigger.isInsert ? 'i' : 'u') + Trigger.new.size());
        if (SaveWatch.refuse && Trigger.isBefore) {
            for (Account a : Trigger.new) { if (a.Name == 'row 0') { a.addError('refused'); } }
        }
    }
}`

const savedInputTests = `@IsTest
private class SaveWatchTest {
    private class Holder { Account held; }

    private static List<Account> rows(String op, Integer n) {
        List<Account> made = new List<Account>();
        for (Integer i = 0; i < n; i++) { made.add(new Account(Name = 'row ' + i, Description = 'm' + i)); }
        if (op == 'insert') { return made; }
        List<Account> old = new List<Account>();
        for (Integer i = 0; i < n; i++) { if (op != 'upsert' || Math.mod(i, 2) == 0) { old.add(made[i]); } }
        insert old;
        if (op == 'queried') {
            List<Account> queried = [SELECT Id, Name, Description, Phone FROM Account ORDER BY CreatedDate, Id];
            Map<String, Account> byName = new Map<String, Account>();
            for (Account a : queried) { byName.put(a.Name, a); }
            List<Account> out = new List<Account>();
            for (Integer i = 0; i < n; i++) { Account a = byName.get('row ' + i); a.Description = 'c' + i; out.add(a); }
            return out;
        }
        List<Account> out = new List<Account>();
        for (Integer i = 0; i < n; i++) {
            Account a = new Account(Name = 'row ' + i, Description = 'c' + i);
            if (made[i].Id != null) { a.Id = made[i].Id; }
            out.add(a);
        }
        return out;
    }

    private static void run(String op, String mode, Integer n) {
        List<Account> saved = rows(op, n);
        List<Account> other = new List<Account>(saved);
        Map<String, Account> byName = new Map<String, Account>{ 'last' => saved[n - 1] };
        Account first = saved[0];
        Holder holder = new Holder();
        holder.held = saved[n - 1];
        SaveWatch.callers = saved;
        SaveWatch.refuse = mode.contains('Refused');
        SaveWatch.meddle = mode.contains('Before') || mode.contains('Own') ? 'b' : mode.contains('After') ? 'a' : '';
        SaveWatch.target = mode.contains('Own') ? Math.min(1, n - 1) : n - 1;
        SaveWatch.watching = true;
        String outcome;
        try {
            Integer good = 0;
            String error = '';
            if (mode.startsWith('part')) {
                if (op == 'insert') {
                    for (Database.SaveResult r : Database.insert(saved, false)) { if (r.isSuccess()) { good++; } else { error = r.getErrors()[0].getMessage(); } }
                } else if (op == 'upsert') {
                    for (Database.UpsertResult r : Database.upsert(saved, false)) { if (r.isSuccess()) { good++; } else { error = r.getErrors()[0].getMessage(); } }
                } else {
                    for (Database.SaveResult r : Database.update(saved, false)) { if (r.isSuccess()) { good++; } else { error = r.getErrors()[0].getMessage(); } }
                }
            } else {
                if (op == 'insert') { insert saved; } else if (op == 'upsert') { upsert saved; } else { update saved; }
                good = n;
            }
            outcome = 'saved ' + good + ' ' + error;
        } catch (DmlException e) {
            outcome = e.getTypeName() + ' rows ' + e.getNumDml();
        }
        SaveWatch.watching = false;
        Integer ids = 0, errors = 0;
        for (Account a : saved) { if (a.Id != null) { ids++; } if (a.hasErrors()) { errors++; } }
        String held = '';
        for (Account a : new List<Account>{ first, other[n - 1], byName.get('last'), holder.held }) { held += (a.Id == null ? 'n' : 'i') + (a.Phone == null ? '' : 't'); }
        String stored = '';
        for (Account a : [SELECT Description, Phone FROM Account WHERE Name = :('row ' + SaveWatch.target)]) { stored += a.Description + (a.Phone == null ? '' : '+' + a.Phone) + ' '; }
        String text = outcome + ' | ' + SaveWatch.calls + ' calls: ' + String.join(SaveWatch.log, '; ') +
            ' | after: ids ' + ids + ', errors ' + errors + ', holders ' + held + ', ' + SaveWatch.rows() +
            ' | stored ' + stored + [SELECT COUNT() FROM Account];
        System.assert(false, 'R|' + text);
    }
TESTS
}`

// These show a save, a refused row, and a trigger's write to a row
// that is saved, waits for its chunk, or is saved once more.
var savedInputModes = []string{"all", "allRefused", "allBefore", "part", "partRefused", "partRefusedBefore"}

// A save converts its input to records once. What the caller's list shows in the
// triggers and afterwards, what is stored, and how often a trigger is called, is
// written down here for 2 records and for 201, which take two chunks.
// NATIVE trigger_writes_to_saved_list/org.tsv shows the saves in which a trigger
// writes; the others are the answers Glade gives today.
func TestSavesShowTheirInput(t *testing.T) {
	const api = "62.0"
	path := filepath.Join("testdata", "saved_input", "saves.tsv")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for line := range strings.Lines(string(data)) {
		name, text, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		want[name] = text
	}
	var tests strings.Builder
	for _, op := range []string{"insert", "queried", "upsert"} {
		for _, mode := range savedInputModes {
			for _, rows := range []int{2, 201} {
				fmt.Fprintf(&tests, "    @IsTest static void %s_%s_%d() { run('%[1]s', '%[2]s', %[3]d); }\n", op, mode, rows)
			}
		}
	}
	classes := map[string]string{"SaveWatch": savedInputState, "SaveWatchTest": strings.Replace(savedInputTests, "TESTS\n", tests.String(), 1)}
	index := flowRefsIndex(t, api, classes, map[string]string{
		"force-app/main/default/triggers/SaveWatchTrigger.trigger":          savedInputTrigger,
		"force-app/main/default/triggers/SaveWatchTrigger.trigger-meta.xml": "<ApexTrigger><apiVersion>" + api + "</apiVersion></ApexTrigger>",
	})
	for _, suite := range Run(index, Options{SelectedClasses: []string{"SaveWatchTest"}, NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			if c.Problem == nil {
				t.Errorf("%s passed", c.MethodName)
				continue
			}
			_, text, _ := strings.Cut(strings.ReplaceAll(c.Problem.Message, "\n", " "), "R|")
			if expected, listed := want[c.MethodName]; !listed || expected != text {
				t.Errorf("%s differs from %s\nSAVED\t%s\t%s\nbefore\t%s\t%s", c.MethodName, path, api, c.MethodName+"\t"+text, api, c.MethodName+"\t"+expected)
			}
			delete(want, c.MethodName)
		}
	}
	for name := range want {
		t.Errorf("%s did not run", name)
	}
}
