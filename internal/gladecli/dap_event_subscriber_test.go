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

func TestDAPNamedLaunchUsesConfiguredEventSubscriberOrder(t *testing.T) {
	t.Run("direct", func(t *testing.T) { checkDAPEventOrderProject(t, "") })
	t.Run("redirected", func(t *testing.T) { checkDAPEventOrderProject(t, "app") })
}

func checkDAPEventOrderProject(t *testing.T, redirect string) {
	t.Helper()
	root := t.TempDir()
	app := filepath.Join(root, redirect)
	if redirect != "" {
		writeTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  root: app\ntest:\n  eventSubscribers: [ElementSignal__e/ApexTrigger, ElementSignal__e/Flow]\n")
	}
	if err := os.CopyFS(app, os.DirFS("../apextest/testdata/conformance/platform_event_flow_elements/project")); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(app, "sfdx-project.json"), `{"sourceApiVersion":"51.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	const order = "ElementSignal__e/Flow, ElementSignal__e/ApexTrigger"
	writeTestFile(t, filepath.Join(app, "glade.yml"), "test:\n  eventSubscribers: ["+order+"]\n")
	if redirect != "" {
		t.Run("reported_order", func(t *testing.T) { checkReportedEventSubscriberOrder(t, root, order) })
	}
	writeTestFile(t, filepath.Join(app, "force-app/main/default/classes/DapEventOrderTest.cls"), `
		@IsTest private class DapEventOrderTest {
			@IsTest static void probe() {
				System.assert(ElementProbe.publish('order-key','order'));
				Test.getEventBus().deliver();
				List<ElementLog__c> logs = [SELECT Phase__c FROM ElementLog__c WHERE Name='order-key' ORDER BY CreatedDate, Id];
				System.assertEquals(2, logs.size());
				System.assertEquals('flow', logs[0].Phase__c);
				System.assertEquals('trigger', logs[1].Phase__c);
				System.debug('DAP_EVENT_ORDER_OK');
			}
		}`)
	cache := filepath.Join(root, ".glade", "dap", "startup.json")
	t.Run("cold", func(t *testing.T) { checkDAPEventOrderLaunch(t, root) })
	builtAt := readDAPCacheEntry(t, cache).BuiltAt
	t.Run("warm", func(t *testing.T) { checkDAPEventOrderLaunch(t, root) })
	if readDAPCacheEntry(t, cache).BuiltAt != builtAt {
		t.Fatal("second launch rebuilt the debugger cache")
	}
}

func checkDAPEventOrderLaunch(t *testing.T, root string) {
	t.Helper()
	request := dap.LaunchRequest{
		ClassName: "DapEventOrderTest", MethodName: "probe", AnonymousBody: "DapEventOrderTest.probe();",
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	handler := dap.NewHandler(dap.Snapshot{})
	if err := handleDAPLaunch(ctx, handler, request, root, "", true); err != nil {
		t.Fatal(err)
	}
	handler.Handle(dap.Request{Command: dap.CommandConfigurationDone})
	defer handler.Handle(dap.Request{Command: dap.CommandDisconnect})
	passed := false
	for {
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case event := <-handler.Events():
			switch event.Event {
			case "output":
				body := event.Body.(map[string]any)
				if body["category"] == "stderr" {
					t.Error(body["output"])
				}
				if output, ok := body["output"].(string); ok && strings.Contains(output, "DAP_EVENT_ORDER_OK") {
					passed = true
				}
			case "terminated":
				if !passed {
					t.Error("named test did not complete its subscriber order assertions")
				}
				return
			}
		}
	}
}
