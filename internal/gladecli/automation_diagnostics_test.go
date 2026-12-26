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
