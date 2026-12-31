package gladecli

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCheckReportsUnparsableFlowFileAsWarning(t *testing.T) {
	t.Cleanup(checkSemanticResults.Reset)
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/A.cls"), `public class A {}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/flows/Broken_Flow.flow-meta.xml"), `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><status>Active</status><start><object>Account</object>`)

	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-progress", "--no-cache"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 for a warning; stderr=%q stdout=%q", code, stderr.String(), stdout.String())
	}
	out := stdout.String()
	if !strings.Contains(out, `"code": "GLADEAUTO003"`) || !strings.Contains(out, "Broken_Flow.flow-meta.xml") || !strings.Contains(out, `"severity": "warning"`) {
		t.Fatalf("stdout = %s", out)
	}
}

func TestRunCheckAllValidFlowsAddNoAutomationDiagnostics(t *testing.T) {
	t.Cleanup(checkSemanticResults.Reset)
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/A.cls"), `public class A {}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/flows/Account_Status.flow-meta.xml"), `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
  <processType>AutoLaunchedFlow</processType>
  <status>Active</status>
  <start>
    <object>Account</object>
    <triggerType>RecordBeforeSave</triggerType>
    <connector><targetReference>Set_Status</targetReference></connector>
  </start>
  <assignments>
    <name>Set_Status</name>
    <assignmentItems>
      <assignToReference>$Record.Description</assignToReference>
      <operator>Assign</operator>
      <value><stringValue>flowed</stringValue></value>
    </assignmentItems>
  </assignments>
</Flow>`)

	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-progress", "--no-cache"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d; stderr=%q stdout=%q", code, stderr.String(), stdout.String())
	}
	if strings.Contains(stdout.String(), "GLADEAUTO") {
		t.Fatalf("stdout = %s", stdout.String())
	}
}

// A flow with a part that Glade leaves out is named by check, and one line says so when
// anonymous Apex runs. The part has no diagnostic of its own: the action is accepted and
// does nothing.
func TestCheckAndExecSayWhichFlowsDoNotRunFully(t *testing.T) {
	t.Cleanup(checkSemanticResults.Reset)
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/A.cls"), `public class A {}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/flows/Account_Task.flow-meta.xml"), `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
  <processType>AutoLaunchedFlow</processType>
  <status>Active</status>
  <start>
    <object>Account</object>
    <triggerType>RecordAfterSave</triggerType>
    <recordTriggerType>Create</recordTriggerType>
    <connector><targetReference>New_Task</targetReference></connector>
  </start>
  <actionCalls>
    <name>New_Task</name>
    <actionName>NewTask</actionName>
    <actionType>quickAction</actionType>
  </actionCalls>
</Flow>`)

	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-progress", "--no-cache"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d; stderr=%q stdout=%q", code, stderr.String(), stdout.String())
	}
	if out := stdout.String(); !strings.Contains(out, `"code": "GLADEAUTO002"`) || !strings.Contains(out, "New_Task") || !strings.Contains(out, "is not carried out") {
		t.Fatalf("check: %s", out)
	}
	stdout.Reset()
	stderr.Reset()
	if code := Run(context.Background(), []string{"exec", "--project", root, "System.debug('ran');"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d; stderr=%q stdout=%q", code, stderr.String(), stdout.String())
	}
	if n := strings.Count(stderr.String(), "1 flow of this project does not run as in Salesforce (in part)"); n != 1 {
		t.Fatalf("exec said it %d times: %q", n, stderr.String())
	}
}
