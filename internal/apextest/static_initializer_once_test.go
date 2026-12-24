package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

// A static initializer that throws runs once in a transaction. The first use of
// the class gets the exception, whoever catches it; every later one, in another
// trigger, after Test.startTest or in a job, finds the variable null. The next
// test starts anew.
//
// NATIVE once testdata/conformance/static-initializer-once/org.tsv istest 50.0, 62.0, 67.0, 68.0
func TestFailedStaticInitializerRunsOnce(t *testing.T) {
	classes := map[string]string{
		"GstOnce": `public class GstOnce {
    public class RefusedException extends Exception { }
    public static String before = 'before';
    public static String source = refuse();
    public static String after = 'after';
    public static Integer runs = 0;
    private static String refuse() { GstLog.calls++; throw new RefusedException('refused'); }
}`,
		"GstLog": `public class GstLog {
    public static Integer calls = 0;
    public static List<String> lines = new List<String>();
    public static void touch(String tag) {
        try { lines.add(tag + ':' + GstOnce.source); } catch (Exception e) { lines.add(tag + ':' + e.getMessage()); }
    }
}`,
		"GstJob": `public class GstJob implements Queueable {
    public void execute(QueueableContext context) { GstLog.touch('job'); }
}`,
		"GstTest": `@IsTest
private class GstTest {
    @TestSetup static void make() { insert new Contact(LastName = 'setup'); }
    private static void check(String expected) { System.assertEquals(expected, String.join(GstLog.lines, ',') + ' ' + GstLog.calls); }
    @IsTest static void triggerFirst() {
        insert new Contact(LastName = 'a');
        GstLog.touch('test');
        delete [SELECT Id FROM Contact WHERE LastName = 'a'];
        check('insert:refused,test:null,delete:null 1');
        System.assertEquals('beforenullnull', GstOnce.before + GstOnce.after + GstOnce.runs);
    }
    @IsTest static void deleteFirst() {
        delete [SELECT Id FROM Contact WHERE LastName = 'setup'];
        GstLog.touch('test');
        check('delete:refused,test:null 1');
    }
    @IsTest static void acrossStart() {
        GstLog.touch('test');
        Test.startTest();
        GstLog.touch('started');
        insert new Contact(LastName = 'b');
        System.enqueueJob(new GstJob());
        Test.stopTest();
        GstLog.touch('stopped');
        check('test:refused,started:null,insert:null,job:null,stopped:null 1');
    }
    @IsTest static void nextTest() {
        GstLog.touch('test');
        check('test:refused 1');
    }
}`,
	}
	const trigger = `trigger GstContact on Contact (before insert, before delete) { GstLog.touch(Trigger.isDelete ? 'delete' : 'insert'); }`
	for _, namespace := range []string{"", "gst"} {
		for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
			t.Run(fmt.Sprintf("namespace=%q/%s", namespace, api), func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"namespace":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api, namespace))
				base := filepath.Join(root, "force-app", "main", "default")
				for name, body := range classes {
					path := filepath.Join(base, "classes", name+".cls")
					writeFile(t, path, body)
					writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				}
				path := filepath.Join(base, "triggers", "GstContact.trigger")
				writeFile(t, path, trigger)
				writeFile(t, path+"-meta.xml", "<ApexTrigger><apiVersion>"+api+"</apiVersion><status>Active</status></ApexTrigger>")
				run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
				for _, suite := range run.Suites {
					for _, testCase := range suite.Cases {
						if testCase.Problem != nil {
							t.Errorf("%s: %s", testCase.MethodName, testCase.Problem.Message)
						}
					}
				}
				if summary := run.Summary(); summary.Total != 4 || summary.Passed != 4 {
					t.Errorf("summary = %+v, want 4 passed", summary)
				}
			})
		}
	}
}
