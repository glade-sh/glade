package apextest

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var nestedRollupCase = regexp.MustCompile(`^(\w+ [\w:+,]*)=`)

// nestedRollupGaps are the cases with a difference, by method. None is about the
// roll-ups themselves:
//   - A plain insert runs no roll-up trigger before a retry or after a refusal
//     (part, caught and insertpart cases).
//   - An undelete whose after trigger throws still runs the roll-up triggers
//     natively, before it is undone (guardLessUndelete).
//   - A child saved by its own parent's before update trigger is refused with
//     SELF_REFERENCE_FROM_TRIGGER (parent methods, PB cases).
var nestedRollupGaps = map[string][]string{
	"afterDelete4":      {"delete AD:caught", "delete AD:part"},
	"afterInsert4":      {"insert AI:caught", "insert AI:part"},
	"afterUndelete4":    {"undelete AN:caught", "undelete AN:part"},
	"afterUpdate4":      {"update AU:caught", "update AU:part"},
	"afterUpsert4":      {"upsert AI:caught", "upsert AI:part"},
	"guardLessUndelete": {"undelete AN:delete", "undelete AN:less"},
	"parentDelete":      {"delete PB:insert"},
	"parentInsert":      {"insert PB:insert"},
	"parentUndelete":    {"undelete PB:insert"},
	"parentUpdate":      {"update PB:insert"},
	"parentUpsert":      {"upsert PB:insert"},
	"partial":           {"insertpart AI:insert", "insertpart AI:update", "insertpart AI:upsert"},
}

// nestedRollupCases maps each case of an outcome to its text.
func nestedRollupCases(outcome string) map[string]string {
	cases, name := map[string]string{}, ""
	for _, line := range strings.Split(outcome, "\n") {
		if match := nestedRollupCase.FindStringSubmatch(line); match != nil {
			name = match[1]
			line = line[len(match[0]):]
		} else {
			line = "\n" + line
		}
		cases[name] += line
	}
	return cases
}

// TestNestedRollupMatchesNative saves child rows whose triggers save more child
// rows. The parent's update trigger logs its old and new roll-ups, and queries
// log the stored ones.
//
// NATIVE nested_rollup/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0.
func TestNestedRollupMatchesNative(t *testing.T) {
	replayRollupRows(t, "testdata/conformance/nested_rollup", nestedRollupGaps)
}

// replayRollupRows runs a captured project at each of its API versions and
// compares every case, after same has taken a known difference out of both texts.
// A listed gap must still differ.
func replayRollupRows(t *testing.T, dir string, gaps map[string][]string, same ...func(string) string) {
	t.Helper()
	data, err := os.ReadFile(dir + "/org.tsv")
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
			files := capturedProjectFiles(t, dir, api)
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
					message := strings.TrimPrefix(result.Problem.Message, "Assertion Failed: ")
					for _, f := range same {
						want, message = f(want), f(message)
					}
					got := nestedRollupCases(message)
					for name, text := range nestedRollupCases(want) {
						if slices.Contains(gaps[result.MethodName], name) {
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

// nestedRollupMixedClass saves rows of two objects in one upsert, which has a
// path of its own. No capture holds this list; every parent update must start
// from the roll-ups that the one before it ended with, as in all captured rows.
const nestedRollupMixedClass = `@IsTest
private class L2NrMixed {
    static void go(List<String> plan, Integer total, Integer cnt) {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            insert new PermissionSetAssignment(AssigneeId = UserInfo.getUserId(), PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Nr'].Id);
        }
        System.runAs(new User(Id = UserInfo.getUserId())) {
            L2NrTop__c t = new L2NrTop__c(Name = 't'); insert t;
            L2NrLog.ps = new List<L2NrParent__c>{new L2NrParent__c(Name = 'p', Top__c = t.Id), new L2NrParent__c(Name = 'q', Top__c = t.Id)};
            insert L2NrLog.ps;
            List<L2NrRow__c> l = new List<L2NrRow__c>{L2NrLog.row('a', 1, 0), L2NrLog.row('b', 2, 0), L2NrLog.row('c', 3, 0)};
            insert l;
            L2NrLog.rs = new Map<String, L2NrRow__c>();
            for (L2NrRow__c r : l) L2NrLog.rs.put(r.Name, r);
            L2NrLog.plan = plan; L2NrLog.tops = true; L2NrLog.off = false;
            upsert new List<SObject>{new L2NrRow__c(Id = l[2].Id, Amount__c = 103), L2NrLog.row('o', 100, 0), new Account(Name = 'a')};
            L2NrLog.off = true;
            String all = String.join(L2NrLog.events, '\n'), p = '6/3', top = '6';
            System.assert(L2NrLog.plan.isEmpty(), all);
            for (String e : L2NrLog.events) {
                if (!e.startsWith('P') && !e.startsWith('T')) continue;
                String old = e.substringBetween(' ', '>'), now = e.substringAfter('>').substringBefore(' ');
                Boolean isBefore = e.substring(1, 2) == 'B';
                if (e.startsWith('P')) { old = old.substringAfter(' '); System.assertEquals(p, old, e + ' in ' + all); System.assert(e.contains('| p ' + (isBefore ? old : now) + ' '), e); if (!isBefore) p = now; }
                else { System.assertEquals(top, old, e + ' in ' + all); System.assert(e.endsWith('| ' + (isBefore ? old : now)), e); if (!isBefore) top = now; }
            }
            System.assertEquals(total + '/' + cnt, p, all);
            System.assertEquals('' + total, top, all);
            System.assert(L2NrLog.stored().startsWith('p ' + p + ' '), L2NrLog.stored());
        }
    }
    @IsTest static void plain() { go(new List<String>(), 206, 4); }
    @IsTest static void insertInInsert() { go(new List<String>{'AI:insert'}, 213, 5); }
    @IsTest static void insertInUpdate() { go(new List<String>{'AU:insert'}, 213, 5); }
    @IsTest static void updateInBoth() { go(new List<String>{'AI:update', 'AU:insert'}, 216, 5); }
}
`

// TestNestedRollupInUpsertOfTwoObjects upserts a list of several object types.
func TestNestedRollupInUpsertOfTwoObjects(t *testing.T) {
	files := capturedProjectFiles(t, "testdata/conformance/nested_rollup", "62.0")
	const class = "force-app/main/default/classes/L2NrMixed.cls"
	files[class] = nestedRollupMixedClass
	files[class+"-meta.xml"] = files["force-app/main/default/classes/L2NrTest.cls-meta.xml"]
	// Glade gives the trigger of the first object every row of such a list.
	files["force-app/main/default/triggers/L2NrRowRun.trigger"] = `trigger L2NrRowRun on L2NrRow__c (after insert, after update) {
    List<L2NrRow__c> l = new List<L2NrRow__c>();
    for (SObject o : Trigger.new) if (o instanceof L2NrRow__c) l.add((L2NrRow__c) o);
    L2NrLog.rows(false, Trigger.isInsert ? 'I' : 'U', l);
}
`
	run := Run(newConformanceProjectCache(t).index(t, "62.0", files), Options{SelectedClasses: []string{"L2NrMixed"}, NoDiskCache: true, Parallelism: 4})
	for _, suite := range run.Suites {
		for _, result := range suite.Cases {
			if result.Problem != nil {
				t.Errorf("%s: %s", result.MethodName, result.Problem.Message)
			}
		}
	}
	if summary := run.Summary(); summary.Total != 4 || summary.Passed != 4 {
		t.Errorf("tests: %+v", summary)
	}
}
