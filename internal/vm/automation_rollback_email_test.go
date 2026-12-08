package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestAfterSaveFailureRollsBackBeforeTriggerEmail(t *testing.T) {
	for _, route := range []string{"flow", "process", "flow update refire"} {
		t.Run(route, func(t *testing.T) {
			org := testDataOrg()
			account := org.Objects["Account"]
			account.Definition.FlowRules = []storage.FlowRule{{
				Name: "RejectAccount", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
				Steps: []storage.FlowStep{{Kind: "customError", CustomError: storage.FlowCustomError{
					Messages: []storage.FlowCustomErrorMessage{{Message: "Rejected after save"}},
				}}},
			}}
			if route == "flow update refire" {
				account.Definition.FlowRules[0].Steps = []storage.FlowStep{{
					Kind: "fieldUpdate", FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "Description", LiteralValue: "Updated"}},
				}}
			}
			if route == "process" {
				account.Definition.FlowRules = append(account.Definition.FlowRules, storage.FlowRule{
					Name: "ActiveProcess", Active: true, ProcessType: "Workflow", TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
				})
			}
			org.Objects["Account"] = account
			machine := New(nil)
			machine.SetOrg(&org)
			trigger, err := CompileAnonymous(rollbackTestEmail("before insert"))
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterTrigger(Trigger{Name: "Notify", Object: "Account", Timing: triggerTimingBefore, Operation: "insert", Program: trigger}); err != nil {
				t.Fatal(err)
			}
			if route == "flow update refire" {
				reject, err := CompileAnonymous("Trigger.new[0].addError('Rejected after save');")
				if err != nil {
					t.Fatal(err)
				}
				if err := machine.RegisterTrigger(Trigger{Name: "RejectUpdate", Object: "Account", Timing: triggerTimingBefore, Operation: "update", Program: reject}); err != nil {
					t.Fatal(err)
				}
			}
			insert, err := CompileAnonymous("insert new Account(Name = 'Rejected');")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(insert); err == nil || !strings.Contains(err.Error(), "Rejected after save") {
				t.Fatalf("insert error = %v, want after-save rejection", err)
			}
			if _, ok := machine.Org.Objects["Account"]; !ok {
				t.Error("outer rollback lost Account metadata")
			}
			if got := len(machine.Org.Objects["Account"].Records); got != 0 {
				t.Fatalf("stored %d accounts after rollback", got)
			}
			if stored, captured := len(machine.Org.Objects["EmailMessage"].Records), len(machine.capturedEmails); stored != 0 || captured != 0 {
				t.Fatalf("after rollback: %d stored messages and %d captures, want zero of each", stored, captured)
			}
		})
	}
}
