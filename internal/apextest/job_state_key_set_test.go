package apextest

import (
	"path/filepath"
	"slices"
	"testing"
)

// A job keeps what its fields held when it was submitted. That is also so for
// the key set of a map that the caller changes afterwards.
//
// NATIVE internal/apextest/testdata/conformance/job_state_at_enqueue/org.tsv JobT.schedule istest 50.0, 62.0, 67.0, 68.0
func TestJobKeepsTheKeySetOfItsSubmission(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	for name, source := range map[string]string{
		"KeyTimer": `public class KeyTimer implements Schedulable {
	Set<String> keys;
	public KeyTimer(Set<String> keys) { this.keys = keys; }
	public void execute(SchedulableContext c) { System.debug('timer ' + keys.size() + keys.contains('a') + keys.contains('b')); }
}`,
		"KeyQueue": `public class KeyQueue implements Queueable {
	Set<String> keys;
	public KeyQueue(Set<String> keys) { this.keys = keys; }
	public void execute(QueueableContext c) { System.debug('queue ' + keys.size() + keys.contains('a') + keys.contains('b')); }
}`,
		"KeyJobTest": `@IsTest private class KeyJobTest {
	@IsTest static void timer() {
		Map<String, Integer> m = new Map<String, Integer>{ 'a' => 1 };
		Test.startTest();
		System.schedule('keys', '0 0 0 1 1 ? 2099', new KeyTimer(m.keySet()));
		m.put('b', 2);
		m.remove('a');
		Test.stopTest();
		System.debug('caller ' + m.keySet());
	}
	@IsTest static void queue() {
		Map<String, Integer> m = new Map<String, Integer>{ 'a' => 1 };
		Test.startTest();
		System.enqueueJob(new KeyQueue(m.keySet()));
		m.put('b', 2);
		m.remove('a');
		Test.stopTest();
		System.debug('caller ' + m.keySet());
	}
}`,
	} {
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	}
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		t.Run(tier, func(t *testing.T) {
			said := runProgram(t, root, bound, bound)
			for _, kind := range []string{"timer", "queue"} {
				if got, want := said["KeyJobTest."+kind], []string{kind + " 1truefalse", "caller {b}", "ends pass"}; !slices.Equal(got, want) {
					t.Errorf("%s\ngot  %q\nwant %q", kind, got, want)
				}
			}
		})
	}
}
