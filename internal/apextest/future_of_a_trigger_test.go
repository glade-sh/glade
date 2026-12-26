package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The everyday form: a trigger hands the keys of Trigger.newMap to a future,
// which runs at Test.stopTest() or after the test method, long after the
// trigger. The job has to find the Ids of its own trigger run, in a call for
// each of several saves too.
func TestFutureOfATriggerHasTheKeysOfItsMap(t *testing.T) {
	for _, api := range []string{"50.0", "67.0"} {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
		base := filepath.Join(root, "force-app/main/default")
		meta := `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><status>Active</status></ApexClass>`
		writeFile(t, filepath.Join(base, "classes/KeysLater.cls"), `public class KeysLater {
	public static String trail = '';
	static String names(Set<Id> ids) { List<String> found = new List<String>(); for (Account a : [SELECT Name FROM Account WHERE Id IN :ids ORDER BY Name]) { found.add(a.Name); } return ids.size() + ' ' + String.join(found, ','); }
	@future public static void ofKeys(Set<Id> ids) { trail += 'keys ' + names(ids) + '; '; }
	@future public static void ofList(List<Id> ids) { trail += 'list ' + names(new Set<Id>(ids)) + '; '; }
}`)
		writeFile(t, filepath.Join(base, "classes/KeysLater.cls-meta.xml"), meta)
		writeFile(t, filepath.Join(base, "triggers/KeysAccount.trigger"), `trigger KeysAccount on Account (after insert, after update) {
	if (System.isFuture()) { return; }
	KeysLater.ofKeys(Trigger.newMap.keySet());
	KeysLater.ofList(new List<Id>(Trigger.newMap.keySet()));
}`)
		writeFile(t, filepath.Join(base, "triggers/KeysAccount.trigger-meta.xml"), strings.ReplaceAll(meta, "ApexClass", "ApexTrigger"))
		writeFile(t, filepath.Join(base, "classes/KeysLaterTest.cls"), `@IsTest private class KeysLaterTest {
	@IsTest static void twoSaves() {
		Test.startTest();
		insert new List<Account>{ new Account(Name = 'a'), new Account(Name = 'b') };
		insert new Account(Name = 'c');
		Test.stopTest();
		System.debug(KeysLater.trail);
	}
	@IsTest static void insertAndUpdate() {
		Account a = new Account(Name = 'a'); Account b = new Account(Name = 'b');
		Test.startTest();
		insert new List<Account>{ a, b };
		update b;
		Test.stopTest();
		System.debug(KeysLater.trail);
	}
	@IsTest static void afterTheTest() {
		insert new List<Account>{ new Account(Name = 'a'), new Account(Name = 'b') };
	}
}`)
		writeFile(t, filepath.Join(base, "classes/KeysLaterTest.cls-meta.xml"), meta)
		said := map[string][]string{}
		run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(_, method string, lines []string) { said[method] = slices.Clone(lines) }})
		for _, excluded := range run.ExcludedClasses {
			t.Errorf("API %s: %s line %d: %s", api, excluded.ClassName, excluded.Line, excluded.Message)
		}
		for _, suite := range run.Suites {
			for _, c := range suite.Cases {
				if c.Problem != nil {
					t.Errorf("API %s: %s: %s", api, c.MethodName, c.Problem.Message)
				}
			}
		}
		for method, want := range map[string]string{
			"twoSaves":        "keys 2 a,b; list 2 a,b; keys 1 c; list 1 c; ",
			"insertAndUpdate": "keys 2 a,b; list 2 a,b; keys 1 b; list 1 b; ",
		} {
			if got := said[method]; len(got) == 0 || got[len(got)-1] != want {
				t.Errorf("API %s: %s: got %q, want %q", api, method, got, want)
			}
		}
	}
}
