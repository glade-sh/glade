package gladecli

import (
	"context"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/dap"
	"github.com/glade-sh/glade/internal/vm"
)

func dapCleanupProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app/main/default/classes/Cleanup.cls")
	writeTestFile(t, class, `public class Cleanup implements Queueable {
    public void execute(QueueableContext ctx) {
        delete [SELECT Id FROM Account WHERE Name='New subscription'];
    }
}`)
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>")
	return root
}

func TestDAPRejectedLaunchKeepsLaterWrite(t *testing.T) {
	org, runtime, api, err := loadDAPStartupState(dapCleanupProject(t))
	if err != nil {
		t.Fatal(err)
	}
	machine := vm.New(nil)
	machine.SetOrg(&org)
	if err := apextest.RegisterCompiledProjectRuntimeForRequest(machine, runtime); err != nil {
		t.Fatal(err)
	}
	handler := dap.NewHandler(dap.Snapshot{})
	launch := func(source string) error {
		t.Helper()
		program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-handler.StartLiveSession(machine, program).Done():
			return err
		case <-time.After(dapTestTimeout):
			t.Fatal("debugger did not terminate")
			return nil
		}
	}
	if err := launch("System.enqueueJob(new Cleanup()); throw new IllegalArgumentException('rejected');"); err == nil {
		t.Fatal("expected the first launch to fail")
	}
	if err := launch("insert new Account(Name='New subscription');"); err != nil {
		t.Fatal(err)
	}
	if err := launch("System.assertEquals(1, [SELECT count() FROM Account WHERE Name='New subscription']);"); err != nil {
		t.Fatalf("rejected callback removed the next launch's Account: %v", err)
	}
}

func TestDAPCallbackPreservesInterveningCommit(t *testing.T) {
	root := dapCleanupProject(t)
	db := filepath.Join(root, "state.sqlite")
	ctx, cancel := context.WithTimeout(t.Context(), dapTestTimeout)
	defer cancel()
	handler := dap.NewHandler(dap.Snapshot{})
	handler.Handle(dap.Request{Command: dap.CommandSetBreakpoints, Arguments: []byte(`{"source":{"name":"Cleanup.cls"},"lines":[3]}`)})
	source := "insert new Account(Name='Submission'); System.enqueueJob(new Cleanup());"
	if err := handleDAPLaunch(ctx, handler, dap.LaunchRequest{AnonymousBody: source}, root, db, false); err != nil {
		t.Fatal(err)
	}
	handler.Handle(dap.Request{Command: dap.CommandConfigurationDone})
	defer handler.Handle(dap.Request{Command: dap.CommandDisconnect})
	exec := func(source string) {
		t.Helper()
		if err := runExec(ctx, []string{"--project", root, "--db", db, "--json", source}, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	// The independent writer commits as soon as the submission is visible,
	// either at the callback breakpoint or on termination without a callback.
	wrote := false
	for {
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case event := <-handler.Events():
			switch event.Event {
			case "output":
				if body, ok := event.Body.(map[string]any); ok && body["category"] == "stderr" {
					t.Fatalf("debugger: %v", body["output"])
				}
			case "stopped", "terminated":
				if !wrote {
					if event.Event == "terminated" {
						exec("System.assertEquals(0, [SELECT count() FROM AsyncApexJob WHERE JobType='Queueable' AND Status='Completed'], 'callback missed its breakpoint');")
					}
					exec("System.assertEquals(1, [SELECT count() FROM Account WHERE Name='Submission']); insert new Contact(LastName='Independent writer');")
					wrote = true
				}
				if event.Event == "terminated" {
					exec("System.assertEquals(1, [SELECT count() FROM Contact WHERE LastName='Independent writer']);")
					return
				}
				handler.Handle(dap.Request{Command: dap.CommandContinue})
			}
		}
	}
}
