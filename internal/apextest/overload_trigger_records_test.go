package apextest

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

// Trigger.new is a list of the trigger's own object in the trigger body, as the
// checker types it, and a list of SObject in a class that the trigger calls. A
// count is a number and a clone has the type of its record.
func TestOverloadsOfTriggerRecordsCountsAndClones(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(base, "classes/Told.cls"), `public class Told {
 public static String log = '';
 public static String f(Object a) { return 'Object'; }
 public static String f(Integer a) { return 'Integer'; }
 public static String f(SObject a) { return 'SObject'; }
 public static String f(Account a) { return 'Account'; }
 public static String f(List<SObject> a) { return 'records'; }
 public static String f(List<Account> a) { return 'accounts'; }
 public static void called() { log += f(Trigger.new) + ',' + f(Trigger.new[0]) + ';'; }
}`)
	writeFile(t, filepath.Join(base, "classes/ToldTest.cls"), `@IsTest private class ToldTest {
 @IsTest static void triggerRecords() { insert new Account(Name='a'); System.assertEquals('accounts,Account,Account;records,SObject;', Told.log); }
 @IsTest static void count() { System.assertEquals('Integer', Told.f([SELECT COUNT() FROM Account])); }
 @IsTest static void clone() { Account a = new Account(); SObject s = a; System.assertEquals('Account,SObject', Told.f(a.clone()) + ',' + Told.f(s.clone())); }
}`)
	writeFile(t, filepath.Join(base, "triggers/ToldTrigger.trigger"), `trigger ToldTrigger on Account (after insert) {
 Told.log += Told.f(Trigger.new) + ',' + Told.f(Trigger.new[0]) + ',' + Told.f(Trigger.newMap.values()[0]) + ';';
 Told.called();
}`)
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	if got := run.Summary(); got.Total != 3 || got.Passed != 3 {
		data, _ := json.Marshal(run)
		t.Fatalf("%d of %d tests passed: %s", got.Passed, got.Total, data)
	}
}
