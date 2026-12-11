package vm_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestLoggedFlowEmailTimingNativeConformance(t *testing.T) {
	const fixture = "../dml/testdata/logged_flow_activity/timing/"
	index, err := automation.LoadProject(project.Project{FlowFiles: []string{
		"../apextest/testdata/conformance/email_activity_routes/project/force-app/main/default/flows/ActivityEmailTrue.flow-meta.xml",
		fixture + "ActivityReadback.flow-meta.xml",
	}})
	if err != nil || len(index.Diagnostics) != 0 {
		t.Fatalf("load email Flows: %v, %v", err, index.Diagnostics)
	}
	rows := executionCaptureTable(t, fixture, "org.tsv", "api|route|after_insert_link|after_insert_task_count|keep_subject|keep_messages|keep_tasks|self_subject|self_messages|self_tasks|self_recycle_messages|self_recycle_tasks|self_task_delete_triggers|later_recycle_messages|later_recycle_tasks|later_task_delete_triggers")
	if len(rows) != 38 {
		t.Fatalf("expected 38 route/version rows, got %d", len(rows))
	}
	for _, row := range rows {
		for _, route := range []string{"interview", "action"} {
			t.Run(row[0]+"/"+row[1]+"/"+route, func(t *testing.T) {
				org := storage.NewOrgState()
				org.APIVersion = row[0]
				storage.EnsureDeterministicPlatformData(&org)
				for _, name := range []string{"Account", "EmailMessage", "EmailMessageRelation", "Task"} {
					storage.EnsureStandardObject(&org, name)
				}
				automation.ApplyToOrg(&org, index)
				machine := vm.New(nil)
				machine.SetOrg(&org)
				if row[1] == "isTest" {
					machine.EnableTestContext()
				}
				registerTrigger := func(object, timing, operation, body string) {
					t.Helper()
					prog, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: "62.0"})
					if err != nil {
						t.Fatal(err)
					}
					if err := machine.RegisterTrigger(vm.Trigger{Name: "Observe" + object, Object: object, Timing: timing, Operation: operation, APIVersion: "62.0", Program: prog}); err != nil {
						t.Fatal(err)
					}
				}
				registerTrigger("Task", "before", "delete", "insert new Account(Name='Task delete trigger');")
				registerTrigger("EmailMessage", "after", "insert", `EmailMessage message = Trigger.new[0];
                    System.debug(message.ActivityId != null);
                    System.debug([SELECT COUNT() FROM Task WHERE WhatId = :message.RelatedToId]);`)
				// Hosted actions admit Send Email in a child Flow.
				if len(org.Metadata.Flows) != 1 || org.Metadata.Flows[0].Name != "ActivityEmailTrue" {
					t.Fatal("expected the ActivityEmailTrue autolaunched Flow")
				}
				send := org.Metadata.Flows[0]
				child := storage.FlowSubflow{Name: "Send", FlowName: send.Name}
				for _, variable := range send.Variables {
					if variable.IsInput {
						child.InputAssignments = append(child.InputAssignments, storage.WorkflowFieldUpdate{Field: variable.Name, SourceField: variable.Name})
					}
				}
				org.Metadata.Flows = append(org.Metadata.Flows, storage.FlowRule{Name: "SendViaChild", Active: true, ProcessType: "AutoLaunchedFlow", Variables: send.Variables, Steps: []storage.FlowStep{{Kind: "subflow", Subflow: child}}})
				call := `Flow.Interview.createInterview('ActivityEmailTrue', inputs).start();`
				if route == "action" {
					// The hosted action declares RelatedId as a String.
					call = `inputs.put('RelatedId', parent.Id.to15());
                        Invocable.Action action = Invocable.Action.createCustomAction('flow','SendViaChild');
                        action.setInvocations(new List<Map<String,Object>>{inputs});
                        System.assert(action.invoke()[0].isSuccess());`
				}
				source := `Id keep;
for (String subject : new List<String>{'Keep','SelfDelete','LaterDelete'}) {
    Account parent = new Account(Name=subject);
    insert parent;
    Map<String,Object> inputs = new Map<String,Object>{'Address'=>'recipient@example.com','Subject'=>subject,'Body'=>'Flow body','RelatedId'=>parent.Id};
    SEND
    if (subject == 'Keep') keep = parent.Id;
    if (subject == 'LaterDelete') {
        delete [SELECT Id FROM EmailMessage WHERE RelatedToId = :parent.Id];
    } else {
        Account reloaded = [SELECT Description FROM Account WHERE Id = :parent.Id];
        System.debug(reloaded.Description);
        System.debug([SELECT COUNT() FROM EmailMessage WHERE RelatedToId = :parent.Id]);
        System.debug([SELECT COUNT() FROM Task WHERE WhatId = :parent.Id]);
    }
    if (subject != 'Keep') {
        System.debug([SELECT COUNT() FROM EmailMessage WHERE RelatedToId = :parent.Id AND IsDeleted = true ALL ROWS]);
        System.debug([SELECT COUNT() FROM Task WHERE WhatId = :parent.Id AND IsDeleted = true ALL ROWS]);
        System.debug([SELECT COUNT() FROM Account WHERE Name = 'Task delete trigger']);
    }
}
System.assertEquals(1, [SELECT COUNT() FROM Task WHERE WhatId = :keep]);`
				prog, err := vm.CompileAnonymousWithOptions(strings.Replace(source, "SEND", call, 1), vm.CompileOptions{APIVersion: row[0]})
				if err != nil {
					t.Fatal(err)
				}
				result, err := machine.Execute(prog)
				// The trigger emits the link and Task count before each send's readback.
				want := slices.Concat(row[2:7], row[2:4], row[7:13], row[2:4], row[13:])
				if err != nil || !slices.Equal(result.Debug, want) {
					t.Errorf("Apex readback %v (%v), native %v", result.Debug, err, want)
				}
			})
		}
	}
}
