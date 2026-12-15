package gladecli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/dap"
)

func TestDAPTestLaunchExplicitCDCQueueablePrincipal(t *testing.T) {
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "cdc_async_chain", "project")
	for _, tc := range []struct{ api, principal string }{
		{"58.0", "testRunner"},
		{"59.0", "automatedProcess"},
	} {
		t.Run(tc.api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(fixture)); err != nil {
				t.Fatal(err)
			}
			paths, err := filepath.Glob(filepath.Join(root, "force-app", "main", "default", "*", "*-meta.xml"))
			if err != nil {
				t.Fatal(err)
			}
			for _, path := range append(paths, filepath.Join(root, "sfdx-project.json")) {
				body, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				writeTestFile(t, path, strings.ReplaceAll(string(body), "62.0", tc.api))
			}

			// Supply the test body directly so delivery has no named method frame.
			source := `
				insert new Obs__c(Name='seed');
				Test.enableChangeDataCapture();
				Test.startTest();
				insert new Cdc__c(Name='source');
				Test.getEventBus().deliver();
				Test.stopTest();
				Obs__c row = [SELECT Data__c FROM Obs__c WHERE Name='cdc_queueable'];
				Map<String, Object> data = (Map<String, Object>) JSON.deserializeUntyped(row.Data__c);
				System.assertEquals('` + tc.principal + `', data.get('userId'), 'Queueable principal');
			`
			handler := dap.NewHandler(dap.Snapshot{})
			launch := dap.LaunchRequest{
				ProjectRoot: root, ClassName: "CdcProbeTest", MethodName: "cdcDeliverEnabled", AnonymousBody: source,
			}
			if err := handleDAPLaunch(context.Background(), handler, launch, root, "", true); err != nil {
				t.Fatal(err)
			}
			handler.Handle(dap.Request{Command: dap.CommandConfigurationDone})
			defer handler.Handle(dap.Request{Command: dap.CommandDisconnect})
			timeout := time.NewTimer(dapTestTimeout)
			defer timeout.Stop()
			for {
				select {
				case event := <-handler.Events():
					if event.Event == "terminated" {
						return
					}
					if body, ok := event.Body.(map[string]any); ok && event.Event == "output" && body["category"] == "stderr" {
						t.Fatalf("debugger reported %s", body["output"])
					}
				case <-timeout.C:
					t.Fatal("debugger test did not terminate")
				}
			}
		})
	}
}
