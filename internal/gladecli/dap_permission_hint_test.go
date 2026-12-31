package gladecli

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/dap"
)

// A test that fails for a missing right says which one in the debugger too, in
// an output of its own after the exception.
func TestDAPNamedTestNamesMissingRight(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	root := t.TempDir()
	const ns = ` xmlns="http://soap.sforce.com/2006/04/metadata"`
	base := filepath.Join(root, "force-app/main/default")
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(base, "objects/Invoice__c/Invoice__c.object-meta.xml"), `<CustomObject`+ns+`><label>Invoice</label><pluralLabel>Invoices</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	writeTestFile(t, filepath.Join(base, "classes/RightsTest.cls-meta.xml"), `<ApexClass`+ns+`><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	writeTestFile(t, filepath.Join(base, "classes/RightsTest.cls"), `@IsTest private class RightsTest {
 @IsTest static void run() {
  Profile p = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce'];
  User u = new User(Alias='hint', Email='debug@example.com', LastName='debug', Username='debug@hint.example.com',
   ProfileId=p.Id, TimeZoneSidKey='GMT', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
  insert u;
  System.runAs(u) { List<Invoice__c> rows = [SELECT Id FROM Invoice__c WITH USER_MODE]; }
 }
}`)
	handler := dap.NewHandler(dap.Snapshot{})
	if err := handleDAPLaunch(t.Context(), handler, dap.LaunchRequest{Source: "run();", ClassName: "RightsTest", MethodName: "run"}, root, "", false); err != nil {
		t.Fatal(err)
	}
	handler.Handle(dap.Request{Command: dap.CommandConfigurationDone})
	var outputs []string
	timeout := time.After(dapTestTimeout)
	for {
		select {
		case <-timeout:
			t.Fatal("debugger did not terminate")
		case event := <-handler.Events():
			if body, ok := event.Body.(map[string]any); ok && event.Event == "output" && body["category"] == "stderr" {
				outputs = append(outputs, body["output"].(string))
			}
			if event.Event != "terminated" {
				continue
			}
			if len(outputs) != 2 || strings.Contains(outputs[0], "Glade hint") || !strings.HasPrefix(outputs[1], "Glade hint: user debug@hint.example.com") || !strings.Contains(outputs[1], "read object Invoice__c") {
				t.Fatalf("outputs: %q", outputs)
			}
			return
		}
	}
}
