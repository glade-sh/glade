package apextest

import (
	"strings"
	"testing"
)

// Local safety checks: the same flow can follow a chain of records.
// A cycle must hit the existing flow limit and unwind the save.
func TestFlowCriteriaUpdateReentry(t *testing.T) {
	const flow = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
<apiVersion>62.0</apiVersion><label>Follow</label><processType>AutoLaunchedFlow</processType>
<recordUpdates><name>Next</name><label>Next</label><filterLogic>and</filterLogic>
<filters><field>Name</field><operator>EqualTo</operator><value><elementReference>$Record.Description</elementReference></value></filters>
<inputAssignments><field>Site</field><value><stringValue>visited</stringValue></value></inputAssignments>
<object>Account</object></recordUpdates>
<start><connector><targetReference>Next</targetReference></connector>
<object>Account</object><recordTriggerType>Update</recordTriggerType><triggerType>RecordAfterSave</triggerType></start>
<status>Active</status></Flow>`
	classes := map[string]string{
		"Visits": `public class Visits { public static String log = ''; }`,
		"FollowTest": `@IsTest private class FollowTest {
    @IsTest static void chain() {
        Account a = new Account(Name='first', Description='second');
        insert new List<Account>{a, new Account(Name='second', Description='third'), new Account(Name='third', Description='last')};
        a.Site='start';
        update a;
        System.assertEquals('first second third ', Visits.log);
        System.assertEquals(2, [SELECT count() FROM Account WHERE Site='visited']);
    }
}`,
	}
	files := map[string]string{
		"force-app/main/default/flows/Follow.flow-meta.xml": flow,
		"force-app/main/default/triggers/Track.trigger": `trigger Track on Account (after update) {
    for (Account row : Trigger.new) Visits.log += row.Name + ' ';
}`,
		"force-app/main/default/triggers/Track.trigger-meta.xml": `<ApexTrigger><apiVersion>68.0</apiVersion><status>Active</status></ApexTrigger>`,
	}
	inBothTiers(t, func(t *testing.T) {
		index := flowRefsIndex(t, "68.0", classes, files)
		run := Run(index, Options{SelectedClasses: []string{"FollowTest"}, NoDiskCache: true, Parallelism: 1})
		if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
			t.Fatalf("reentry: %+v %s", summary, firstRunProblem(run))
		}
		// The depth guard returns a VM error outside the Apex catch block.
		org := capturedFixtureOrg(t, index, "68.0")
		runtime := CompileProjectRuntimeForRequest(index)
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
		machine := runner.newMachine()
		_, err := runAnonymousObservationOnMachine(t, machine, index, `
			Account a = new Account(Name='first', Description='second');
			insert new List<Account>{a, new Account(Name='second', Description='first')};
			a.Site='start';
			update a;`, "68.0")
		if err == nil || !strings.Contains(err.Error(), "flow field update recursion limit exceeded") {
			t.Fatalf("cycle: %v", err)
		}
		rows := machine.Org.Objects["Account"].Records
		if len(rows) != 2 {
			t.Fatalf("cycle left %d records, want two", len(rows))
		}
		for _, row := range rows {
			if row.Fields["Site"].String != "" {
				t.Fatal("cycle left a changed site")
			}
		}
	})
}
