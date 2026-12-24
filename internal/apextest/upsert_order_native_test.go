package apextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var upsertOrderCase = regexp.MustCompile(`^(\S.* (?:part|all|statement|save|insert|update)(?: extn?)?)=`)

// Glade names the unique field and the record of a duplicate value where these
// rows have <unknown> for both.
var upsertOrderDuplicate = regexp.MustCompile(`\w+ duplicates value on record with id: (?:<id>|\w+)`)

// upsertOrderGaps are the cases with a difference, by method. A case that differs
// at some API versions only names them after "@".
//
// All upserts report the same results. What is left:
//   - Plain inserts and updates, which these rows cover too: they show stored
//     rows in list order, run no roll-up trigger before a retry or after a
//     refusal, count the statements of a refused nested upsert, and keep the Id
//     of a row that a retry refuses.
//   - A plain insert, and before 67.0 a plain update, runs the roll-up triggers
//     before the workflow update.
//   - A workflow update of several stored rows runs their triggers row by row.
//   - A row that a flow refuses ends its group's run before the roll-up triggers
//     of the other parents, so the log is shorter.
//   - A value that is too long is refused after the before triggers, not before.
//   - An exception after an addError of the same trigger leaves only the addError.
//   - A flow's failed Apex action has the code UNKNOWN_EXCEPTION at 50.0.
var upsertOrderGaps = map[string][]string{
	"bigOneSave":          {"202 n save", "202 s save"},
	"flowApexAll":         {"n:fi s statement @50.0", "n:fi s:nob statement @50.0", "n:nob s:fi statement @50.0", "s:fi n statement @50.0", "s:fi n:nob statement @50.0", "s:nob n:fi statement @50.0"},
	"flowApexPart":        {"n:fi s part @50.0", "n:fi s:nob part @50.0", "n:nob s:fi part @50.0", "s:fi n part @50.0", "s:fi n:nob part @50.0", "s:nob n:fi part @50.0"},
	"flowApexTwo":         {"n:fi n s all", "n:noa s:fi all @50.0", "s:noa n:fi all @50.0"},
	"flowFaultTwo":        {"n:fx n s all"},
	"lateSave":            {"n:late n:late n save", "n:late n:late n:late n save"},
	"longName":            {"long n n:noa n:boom s part", "long n n:nob n s part", "long n n:nob n s statement", "long s s:noa s n part", "long s s:noa s n statement"},
	"markOrder":           {""},
	"nestedUncaught":      {"n:vt > s:nob n:noa statement insert"},
	"oneKindInsert":       {"n n:fx insert", "n n:noa insert", "n n:nob insert"},
	"oneKindSave":         {"n n:boom save", "n n:noa save", "n n:nob save", "n:noa save", "s s:noa save", "s s:nob save"},
	"oneKindUpdate":       {"s s:fx update", "s s:noa update", "s s:nob update"},
	"savepointThenInsert": {"n:sp n insert", "n:sp n save", "n:spx insert", "n:spx save"},
	"savepointThenUpdate": {"second n s update"},
	"storedOrder":         {"turned s s s save"},
	"workflowOne":         {"n:wf n save", "n:wf save", "s:wf s:wf part", "s:wf s:wf save @50.0 62.0", "s:wf s:wf statement", "s:wf save @50.0 62.0"},
}

// upsertOrderGap reports whether a case of a method is a known difference.
func upsertOrderGap(method, name, api string) bool {
	for _, gap := range upsertOrderGaps[method] {
		gap, apis, some := strings.Cut(gap, " @")
		if gap == name && (!some || slices.Contains(strings.Fields(apis), api)) {
			return true
		}
	}
	return false
}

// upsertOrderCases maps each case of an outcome to its text.
func upsertOrderCases(outcome string) map[string]string {
	cases, name := map[string]string{}, ""
	for _, line := range strings.Split(outcome, "\n") {
		if match := upsertOrderCase.FindStringSubmatch(line); match != nil {
			name = match[1]
			line = line[len(match[0]):]
		} else {
			line = "\n" + line
		}
		cases[name] += line
	}
	return cases
}

// upsertOrderFiles is the captured project with its classes at one API version.
func upsertOrderFiles(t *testing.T, api string) map[string]string {
	t.Helper()
	return capturedProjectFiles(t, "testdata/conformance/upsert_order", api)
}

// capturedProjectFiles reads a captured project whose classes and triggers are
// stored at 50.0 and gives them one API version.
func capturedProjectFiles(t *testing.T, dir, api string) map[string]string {
	t.Helper()
	files := map[string]string{"config/project-scratch-def.json": `{"edition":"Developer"}`}
	// A project file of its own keeps metadata that the oldest API cannot deploy.
	if project, err := os.ReadFile(dir + "/sfdx-project.json"); err == nil {
		files["sfdx-project.json"] = string(project)
	}
	err := filepath.WalkDir(dir+"/force-app", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(dir, path)
		text := string(source)
		if strings.HasSuffix(path, ".cls-meta.xml") || strings.HasSuffix(path, ".trigger-meta.xml") {
			text = strings.ReplaceAll(text, "50.0", api)
		}
		files[filepath.ToSlash(name)] = text
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// TestUpsertOrderMatchesNative upserts lists of new and stored rows and logs
// every trigger run, the roll-up of their parent and the marks of a flow.
//
// NATIVE upsert_order/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0.
func TestUpsertOrderMatchesNative(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/upsert_order/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	native := map[string]map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.SplitN(line, "\t", 4)
		for _, api := range strings.Fields(row[0]) {
			if native[api] == nil {
				native[api] = map[string]string{}
			}
			native[api][row[2]] = strings.ReplaceAll(row[3], `\n`, "\n")
		}
	}
	cache := newConformanceProjectCache(t)
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			files := upsertOrderFiles(t, api)
			seen := 0
			for _, suite := range Run(cache.index(t, api, files), Options{NoDiskCache: true, Parallelism: 4}).Suites {
				for _, result := range suite.Cases {
					want, ok := native[api][result.MethodName]
					if !ok {
						continue
					}
					seen++
					if result.Problem == nil {
						t.Errorf("%s passed", result.MethodName)
						continue
					}
					message := upsertOrderDuplicate.ReplaceAllString(result.Problem.Message, "<unknown> duplicates value on record with id: <unknown>")
					got := upsertOrderCases(strings.TrimPrefix(message, "Assertion Failed: "))
					for name, text := range upsertOrderCases(want) {
						if upsertOrderGap(result.MethodName, name, api) {
							if got[name] == text {
								t.Errorf("%s: %s matches now, remove it from the gaps", result.MethodName, name)
							}
							continue
						}
						if got[name] != text {
							t.Errorf("%s: %s\ngot  %s\nwant %s", result.MethodName, name, got[name], text)
						}
					}
				}
			}
			if seen != len(native[api]) {
				t.Errorf("compared %d methods, native has %d", seen, len(native[api]))
			}
		})
	}
}

// upsertRefusedClass refuses rows of more than one group of a mixed upsert. The
// failBoth rows of upsert_order/org.tsv hold the native answer for one new and
// one stored row. v0.4.3 reported the same rows for two rows refused by
// addError, by a validation rule or for a long name, and for the 402 rows.
const upsertRefusedClass = `@IsTest
private class L2UfRefused {
    static L2Parent__c parent;
    @TestSetup static void access() {
        User me = new User(Id = UserInfo.getUserId());
        System.runAs(me) { insert new PermissionSetAssignment(AssigneeId = me.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Ups'].Id); }
    }
    // Rows at even positions are stored, the others are new.
    static List<L2Row__c> rows(Integer size) {
        parent = new L2Parent__c(Name = 'p'); insert parent;
        List<L2Row__c> l = new List<L2Row__c>(), stored = new List<L2Row__c>();
        for (Integer i = 0; i < size; i++) {
            L2Row__c r = new L2Row__c(Name = 'r' + i, Ext__c = 'k' + i, Parent__c = parent.Id, Amount__c = 1);
            l.add(r); if (Math.mod(i, 2) == 0) stored.add(r);
        }
        insert stored;
        for (L2Row__c r : stored) r.Amount__c = 10;
        return l;
    }
    static void refused(List<L2Row__c> l, List<Integer> want, List<String> codes, String text) {
        Integer stored = (l.size() + 1) / 2;
        List<Id> ids = new List<Id>();
        for (L2Row__c r : l) ids.add(r.Id);
        for (Integer pass = 0; pass < 2; pass++) {
            DmlException caught;
            try { if (pass == 0) upsert l; else Database.upsert(l, true); } catch (DmlException e) { caught = e; }
            System.assertNotEquals(null, caught);
            List<Integer> got = new List<Integer>(); List<String> gotCodes = new List<String>();
            for (Integer i = 0; i < caught.getNumDml(); i++) { got.add(caught.getDmlIndex(i)); gotCodes.add(caught.getDmlStatusCode(i)); System.assertEquals(ids[got[i]], caught.getDmlId(i)); }
            System.assertEquals(want, got);
            System.assertEquals(codes, gotCodes);
            String row = 'Upsert failed. First exception on row ' + want[0] + (ids[want[0]] == null ? '' : ' with id ' + ids[want[0]]) + '; first error: ' + codes[0] + ', ' + text;
            System.assertEquals(row, caught.getMessage().left(row.length()));
            for (Integer i = 0; i < l.size(); i++) System.assertEquals(ids[i], l[i].Id);
            System.assertEquals(stored, [SELECT COUNT() FROM L2Row__c WHERE Amount__c = 1]);
            System.assertEquals(stored, [SELECT COUNT() FROM L2Row__c]);
            System.assertEquals(stored, [SELECT Total__c FROM L2Parent__c].Total__c);
        }
    }
    static final String CUSTOM = 'FIELD_CUSTOM_VALIDATION_EXCEPTION';
    @IsTest static void bothByAddError() {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            List<L2Row__c> l = rows(2);
            l[0].Mode__c = 'nob'; l[1].Mode__c = 'nob';
            refused(l, new List<Integer>{0, 1}, new List<String>{CUSTOM, CUSTOM}, 'refused before: []');
        }
    }
    @IsTest static void beforeAndAfter() {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            List<L2Row__c> l = rows(2);
            l[0].Mode__c = 'nob'; l[1].Mode__c = 'noa';
            refused(l, new List<Integer>{0, 1}, new List<String>{CUSTOM, CUSTOM}, 'refused before: []');
        }
    }
    @IsTest static void bothByRule() {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            List<L2Row__c> l = rows(2);
            l[0].Mode__c = 'rule'; l[1].Mode__c = 'rule';
            refused(l, new List<Integer>{0, 1}, new List<String>{CUSTOM, CUSTOM}, 'refused by rule: []');
        }
    }
    @IsTest static void newRowFirst() {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            List<L2Row__c> l = rows(3);
            l.remove(0); l[0].Mode__c = 'nob'; l[1].Mode__c = 'nob';
            DmlException caught;
            try { upsert l; } catch (DmlException e) { caught = e; }
            System.assertEquals(2, caught.getNumDml());
            System.assertEquals(0, caught.getDmlIndex(0)); System.assertEquals(null, caught.getDmlId(0));
            System.assertEquals(1, caught.getDmlIndex(1)); System.assertEquals(l[1].Id, caught.getDmlId(1));
        }
    }
    @IsTest static void bothNamesTooLong() {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            List<L2Row__c> l = rows(2);
            l[0].Name = 'x'.repeat(81); l[1].Name = 'y'.repeat(81);
            refused(l, new List<Integer>{0, 1}, new List<String>{'STRING_TOO_LONG', 'STRING_TOO_LONG'}, '');
        }
    }
    @IsTest static void firstAndLastOf402() {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            List<L2Row__c> l = rows(402);
            l[0].Mode__c = 'nob'; l[401].Mode__c = 'nob';
            refused(l, new List<Integer>{0, 401}, new List<String>{CUSTOM, CUSTOM}, 'refused before: []');
        }
    }
    // The trigger of the new row deletes one stored row; another one is refused.
    @IsTest static void deletedAndRefused() {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            List<L2Row__c> l = rows(5);
            l[1].Mode__c = 'upa'; l[4].Mode__c = 'nob';
            L2UfLog.nested = new List<L2Row__c>{new L2Row__c(Id = l[2].Id)}; L2UfLog.nestedHow = 'delete';
            DmlException caught;
            try { upsert l; } catch (DmlException e) { caught = e; }
            System.assertEquals(2, caught.getNumDml());
            System.assertEquals(2, caught.getDmlIndex(0)); System.assertEquals('ENTITY_IS_DELETED', caught.getDmlStatusCode(0));
            System.assertEquals(4, caught.getDmlIndex(1)); System.assertEquals(CUSTOM, caught.getDmlStatusCode(1));
            System.assertEquals(3, [SELECT COUNT() FROM L2Row__c WHERE Amount__c = 1]);
        }
    }
    // The same list saves once its rows are repaired.
    @IsTest static void savesAfterRepair() {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            List<L2Row__c> l = rows(4);
            l[1].Mode__c = 'noa'; l[2].Mode__c = 'noa';
            refused(l, new List<Integer>{1, 2}, new List<String>{CUSTOM, CUSTOM}, 'refused after: []');
            l[1].Mode__c = null; l[2].Mode__c = null;
            upsert l;
            System.assertEquals(4, [SELECT COUNT() FROM L2Row__c]);
            System.assertEquals(22, [SELECT Total__c FROM L2Parent__c].Total__c);
        }
    }
}
`

// TestUpsertOrderReportsRefusedRowsOfEveryGroup refuses new and stored rows of
// one all-or-none upsert.
func TestUpsertOrderReportsRefusedRowsOfEveryGroup(t *testing.T) {
	cache := newConformanceProjectCache(t)
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			files := upsertOrderFiles(t, api)
			const class = "force-app/main/default/classes/L2UfRefused.cls"
			files[class] = upsertRefusedClass
			files[class+"-meta.xml"] = strings.ReplaceAll(files["force-app/main/default/classes/L2UfTest.cls-meta.xml"], "50.0", api)
			files["force-app/main/default/objects/L2Row__c/validationRules/Refuse.validationRule-meta.xml"] = `<ValidationRule xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Refuse</fullName><active>true</active><errorConditionFormula>Mode__c = "rule"</errorConditionFormula><errorMessage>refused by rule</errorMessage></ValidationRule>`
			run := Run(cache.index(t, api, files), Options{SelectedClasses: []string{"L2UfRefused"}, NoDiskCache: true, Parallelism: 4})
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					if result.Problem != nil {
						t.Errorf("%s: %s", result.MethodName, result.Problem.Message)
					}
				}
			}
			if summary := run.Summary(); summary.Total != 8 || summary.Passed != 8 {
				t.Errorf("tests: %+v", summary)
			}
		})
	}
}

// upsertThrownClass refuses a row and throws in another group of a mixed
// upsert. NATIVE upsert_order/org.tsv holds the answer for two rows (methods
// refusedNewThrownStored to thrownNewRefusedStored); the 402 rows and the
// fields of the caller's rows follow from it.
const upsertThrownClass = `@IsTest
private class L2UfThrown {
    static List<Account> rows(List<String> names) {
        // s... is stored, all others are new.
        List<Account> l = new List<Account>(), stored = new List<Account>();
        for (String n : names) { Account a = new Account(Name = n.startsWith('s') ? 's' : n); l.add(a); if (n.startsWith('s')) stored.add(a); }
        L2UfAccount.off = true; insert stored; L2UfAccount.off = false;
        List<Account> fresh = new List<Account>();
        for (Integer i = 0; i < l.size(); i++) fresh.add(l[i].Id == null ? l[i] : new Account(Id = l[i].Id, Name = names[i]));
        return fresh;
    }
    static DmlException save(List<Account> l, Boolean statement) {
        try { if (statement) upsert l; else Database.upsert(l, true); } catch (DmlException e) { return e; }
        return null;
    }
    // Both ways to upsert leave every row of the caller as it was.
    static DmlException unchanged(List<Account> l) {
        DmlException last;
        Integer stored = [SELECT COUNT() FROM Account];
        for (Boolean statement : new List<Boolean>{true, false}) {
            List<Account> copies = l.deepClone(true, true, true);
            String text = JSON.serialize(l);
            List<Set<String>> fields = new List<Set<String>>();
            Set<Account> asSet = new Set<Account>(l);
            Map<Account, Integer> asMap = new Map<Account, Integer>();
            for (Integer i = 0; i < l.size(); i++) { asMap.put(l[i], i); fields.add(l[i].getPopulatedFieldsAsMap().keySet().clone()); }
            last = save(l, statement);
            System.assertNotEquals(null, last);
            System.assertEquals(text, JSON.serialize(l));
            for (Integer i = 0; i < l.size(); i++) {
                System.assert(l[i] == copies[i], 'row ' + i + ' changed: ' + l[i]);
                System.assert(asSet.contains(l[i]), 'set ' + i);
                System.assertEquals(i, asMap.get(l[i]));
                System.assertEquals(fields[i], l[i].getPopulatedFieldsAsMap().keySet());
            }
            System.assertEquals(stored, [SELECT COUNT() FROM Account]);
        }
        return last;
    }
    @IsTest static void refusedBefore() { unchanged(rows(new List<String>{'s nob', 'n'})); }
    @IsTest static void refusedByRule() { unchanged(rows(new List<String>{'s rule', 'n'})); }
    @IsTest static void refusedAfter() { unchanged(rows(new List<String>{'s noa', 'n', 's'})); }
    @IsTest static void newRowRefused() { unchanged(rows(new List<String>{'n', 'n nob', 's'})); }
    @IsTest static void thrownAfter() { unchanged(rows(new List<String>{'n', 's boom', 'n2'})); }
    @IsTest static void ownerOfCallerStays() {
        List<Account> l = rows(new List<String>{'s nob', 'n', 'n2'});
        l[1].OwnerId = UserInfo.getUserId();
        unchanged(l);
        System.assertEquals(UserInfo.getUserId(), l[1].OwnerId);
        System.assertEquals(false, l[2].isSet('OwnerId'));
        l[0].Name = 's';
        upsert l;
        System.assertEquals(3, [SELECT COUNT() FROM Account WHERE OwnerId = :UserInfo.getUserId()]);
    }
    static List<Account> many(Map<Integer, String> modes) {
        List<String> names = new List<String>();
        for (Integer i = 0; i < 402; i++) names.add((Math.mod(i, 2) == 0 ? 's' : 'n') + i + (modes.containsKey(i) ? ' ' + modes.get(i) : ''));
        return rows(names);
    }
    // Row 300 throws for the 100 stored rows of the second round, row 400 for
    // itself only.
    @IsTest static void refusedThenThrownIn402() {
        for (String mode : new List<String>{'nob', 'noa', 'rule'}) for (Integer thrown : new List<Integer>{300, 400}) {
            DmlException e = unchanged(many(new Map<Integer, String>{1 => mode, thrown => 'boom'}));
            System.assertEquals(thrown == 300 ? 101 : 2, e.getNumDml());
            System.assertEquals(1, e.getDmlIndex(0));
            System.assertEquals('FIELD_CUSTOM_VALIDATION_EXCEPTION', e.getDmlStatusCode(0));
            for (Integer i = 1; i < e.getNumDml(); i++) {
                System.assertEquals(thrown == 300 ? 198 + 2 * i : 400, e.getDmlIndex(i));
                System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', e.getDmlStatusCode(i));
            }
            System.assert(e.getMessage().startsWith('Upsert failed. First exception on row 1; first error: FIELD_CUSTOM_VALIDATION_EXCEPTION, refused'), e.getMessage());
            delete [SELECT Id FROM Account];
        }
    }
    @IsTest static void limitEndsAtOnce() {
        save(rows(new List<String>{'s nob', 'n limit'}), true);
        System.assert(false, 'caught');
    }
}
`

const upsertThrownTrigger = `trigger L2UfAccountRow on Account (before insert, before update, after insert, after update) {
    if (L2UfAccount.off) return;
    for (Account a : Trigger.new) {
        if (Trigger.isBefore && a.Name.endsWith(' nob')) a.addError('refused before');
        if (Trigger.isAfter && a.Name.endsWith(' noa')) a.addError('refused after');
        if (Trigger.isAfter && a.Name.endsWith(' boom')) throw new L2UfLog.BoomException('boom');
        if (a.Name.endsWith(' limit')) for (Integer i = 0; i < 200; i++) { Integer n = [SELECT COUNT() FROM Account]; }
    }
}
`

// TestUpsertOrderRefusalAndException refuses rows and throws in one mixed
// upsert and compares the caller's rows before and after.
func TestUpsertOrderRefusalAndException(t *testing.T) {
	cache := newConformanceProjectCache(t)
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			files := upsertOrderFiles(t, api)
			meta := strings.ReplaceAll(files["force-app/main/default/classes/L2UfTest.cls-meta.xml"], "50.0", api)
			for name, source := range map[string]string{"L2UfThrown": upsertThrownClass, "L2UfAccount": "public class L2UfAccount { public static Boolean off = false; }"} {
				files["force-app/main/default/classes/"+name+".cls"] = source
				files["force-app/main/default/classes/"+name+".cls-meta.xml"] = meta
			}
			files["force-app/main/default/triggers/L2UfAccountRow.trigger"] = upsertThrownTrigger
			files["force-app/main/default/triggers/L2UfAccountRow.trigger-meta.xml"] = files["force-app/main/default/triggers/L2UfRow.trigger-meta.xml"]
			files["force-app/main/default/objects/Account/validationRules/Refuse.validationRule-meta.xml"] = `<ValidationRule xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Refuse</fullName><active>true</active><errorConditionFormula>RIGHT(Name, 5) = " rule"</errorConditionFormula><errorMessage>refused by rule</errorMessage></ValidationRule>`
			run := Run(cache.index(t, api, files), Options{SelectedClasses: []string{"L2UfThrown"}, NoDiskCache: true, Parallelism: 4})
			seen := 0
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					seen++
					if result.MethodName == "limitEndsAtOnce" {
						if result.Problem == nil || !strings.Contains(result.Problem.Message, "Too many SOQL queries: 101") {
							t.Errorf("limitEndsAtOnce: %+v", result.Problem)
						}
						continue
					}
					if result.Problem != nil {
						t.Errorf("%s: %s", result.MethodName, result.Problem.Message)
					}
				}
			}
			if seen != 8 {
				t.Errorf("ran %d methods", seen)
			}
		})
	}
}
