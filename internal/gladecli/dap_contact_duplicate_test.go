package gladecli

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/dap"
)

func TestDAPNamedDeveloperContactDuplicate(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	const contactCheck = `
		insert new Contact(LastName='Block', Email='dup@example.invalid');
		Database.SaveResult result = Database.insert(new Contact(LastName='Block', Email='dup@example.invalid'), false);
		System.assertEquals(false, result.isSuccess());
		System.assertEquals('DUPLICATES_DETECTED', String.valueOf(result.getErrors()[0].getStatusCode()));
	`
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/DuplicateTest.cls"),
		`@IsTest private class DuplicateTest {
			@IsTest static void checks() {`+contactCheck+`}
			@IsTest(SeeAllData=true) static void visible() {`+contactCheck+`}
		}`)
	named := dap.LaunchRequest{ClassName: "DuplicateTest", MethodName: "checks", AnonymousBody: "checks();"}
	for _, tc := range []struct {
		name    string
		request dap.LaunchRequest
		dbPath  string
	}{
		{"cold", named, ""},
		{"warm", named, ""},
		{"db", named, filepath.Join(t.TempDir(), "dev.sqlite")},
		{"seeAllData", dap.LaunchRequest{ClassName: "DuplicateTest", MethodName: "visible", AnonymousBody: "visible();"}, ""},
		{"anonymous", dap.LaunchRequest{AnonymousBody: contactCheck}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runDAPTestLaunch(t, root, tc.request, tc.dbPath)
		})
	}
}

func TestDAPNamedCaseSensitiveSeeAllData(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct{ unit, class, annotation, visible string }{
		{"a", "OwnerTest", "@IsTest(SeeAllData=true)", "true"},
		{"b", "ownerTest", "@IsTest", "false"},
	} {
		unit := filepath.Join(root, tc.unit)
		writeTestFile(t, filepath.Join(unit, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
		writeTestFile(t, filepath.Join(unit, "force-app/main/default/classes", tc.class+".cls"),
			`@IsTest private class `+tc.class+` { `+tc.annotation+` static void checkOwner() {
				insert new Task(Subject='Owner visibility');
				Task task = [SELECT Id, OwnerId, Owner.Name FROM Task LIMIT 1];
				System.assertEquals(`+tc.visible+`, task.Owner != null);
			}}`)
	}
	for _, class := range []string{"OwnerTest", "ownerTest"} {
		t.Run(class, func(t *testing.T) {
			runDAPTestLaunch(t, root, dap.LaunchRequest{ClassName: class, MethodName: "checkOwner", AnonymousBody: "checkOwner();"}, "")
		})
	}
}

func runDAPTestLaunch(t *testing.T, root string, request dap.LaunchRequest, dbPath string) {
	t.Helper()
	handler := dap.NewHandler(dap.Snapshot{})
	if err := handleDAPLaunch(context.Background(), handler, request, root, dbPath, true); err != nil {
		t.Fatal(err)
	}
	handler.Handle(dap.Request{Command: dap.CommandConfigurationDone})
	deadline := time.After(dapTestTimeout)
	for {
		select {
		case e := <-handler.Events():
			if e.Event == "terminated" {
				return
			}
			if e.Event == "output" {
				if body := e.Body.(map[string]any); body["category"] == "stderr" {
					t.Errorf("debugger execution: %v", body["output"])
				}
			}
		case <-deadline:
			t.Fatal("DAP launch did not terminate")
		}
	}
}
